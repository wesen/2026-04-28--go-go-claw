package api

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"go.yaml.in/yaml/v3"
	"google.golang.org/protobuf/proto"

	_ "modernc.org/sqlite"
)

type timelineExport struct {
	SchemaVersion   string                 `json:"schemaVersion" yaml:"schemaVersion"`
	RunID           string                 `json:"runId" yaml:"runId"`
	SessionID       string                 `json:"sessionId" yaml:"sessionId"`
	SnapshotOrdinal string                 `json:"snapshotOrdinal" yaml:"snapshotOrdinal"`
	ExportedAt      string                 `json:"exportedAt" yaml:"exportedAt"`
	Entities        []timelineExportEntity `json:"entities" yaml:"entities"`
}

type timelineExportEntity struct {
	Kind             string `json:"kind" yaml:"kind"`
	ID               string `json:"id" yaml:"id"`
	CreatedOrdinal   string `json:"createdOrdinal" yaml:"createdOrdinal"`
	LastEventOrdinal string `json:"lastEventOrdinal" yaml:"lastEventOrdinal"`
	Tombstone        bool   `json:"tombstone" yaml:"tombstone"`
	PayloadType      string `json:"payloadType" yaml:"payloadType"`
	Payload          any    `json:"payload" yaml:"payload"`
}

type runArtifacts struct {
	RunID        string            `json:"runId"`
	InputDB      string            `json:"inputDb,omitempty"`
	OutputDB     string            `json:"outputDb,omitempty"`
	SessionJSONL string            `json:"sessionJsonl,omitempty"`
	Prompt       string            `json:"prompt,omitempty"`
	PresetJSON   string            `json:"presetJson,omitempty"`
	HydrationDB  string            `json:"hydrationDb,omitempty"`
	Missing      map[string]string `json:"missing,omitempty"`
}

type bundleManifest struct {
	SchemaVersion string                 `json:"schemaVersion"`
	RunID         string                 `json:"runId"`
	SessionID     string                 `json:"sessionId"`
	CreatedAt     string                 `json:"createdAt"`
	Artifacts     []bundleManifestEntry  `json:"artifacts"`
	Notes         map[string]interface{} `json:"notes,omitempty"`
}

type bundleManifestEntry struct {
	Name      string `json:"name"`
	Path      string `json:"path,omitempty"`
	Available bool   `json:"available"`
	Source    string `json:"source,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

func (s *Server) exportDashboardTimeline(w http.ResponseWriter, r *http.Request) {
	runID := strings.TrimSpace(r.PathValue("id"))
	export, err := s.buildTimelineExport(r.Context(), runID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "json"
	}
	filename := "claw-timeline-" + safeFilenamePart(runID) + "." + format
	if r.URL.Query().Get("download") == "true" {
		w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	}
	switch format {
	case "json":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(export)
	case "yaml", "yml":
		w.Header().Set("Content-Type", "application/yaml")
		body, err := yaml.Marshal(export)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		_, _ = w.Write(body)
	default:
		writeErrText(w, http.StatusBadRequest, "unsupported format")
	}
}

func (s *Server) exportDashboardSessionJSONL(w http.ResponseWriter, r *http.Request) {
	runID := strings.TrimSpace(r.PathValue("id"))
	artifacts, err := s.resolveRunArtifacts(r.Context(), runID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	serveArtifactFile(w, r, artifacts.SessionJSONL, "claw-session-"+safeFilenamePart(runID)+".jsonl", "application/x-ndjson")
}

func (s *Server) exportDashboardArtifact(w http.ResponseWriter, r *http.Request) {
	runID := strings.TrimSpace(r.PathValue("id"))
	name := strings.TrimSpace(r.PathValue("name"))
	artifacts, err := s.resolveRunArtifacts(r.Context(), runID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	path, filename, contentType, ok := artifactByName(artifacts, name)
	if !ok {
		writeErrText(w, http.StatusNotFound, "artifact not available")
		return
	}
	serveArtifactFile(w, r, path, filename, contentType)
}

func (s *Server) exportDashboardRPCEvents(w http.ResponseWriter, r *http.Request) {
	runID := strings.TrimSpace(r.PathValue("id"))
	artifacts, err := s.resolveRunArtifacts(r.Context(), runID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	rows, err := readRPCEvents(r.Context(), artifacts.OutputDB)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "json"
	}
	if r.URL.Query().Get("download") == "true" {
		w.Header().Set("Content-Disposition", `attachment; filename="claw-rpc-events-`+safeFilenamePart(runID)+`.`+format+`"`)
	}
	switch format {
	case "json":
		writeJSON(w, http.StatusOK, map[string]any{"schemaVersion": "claw.rpcEvents.v1", "runId": runID, "events": rows})
	case "jsonl":
		w.Header().Set("Content-Type", "application/x-ndjson")
		for _, row := range rows {
			body, _ := json.Marshal(row)
			_, _ = w.Write(append(body, '\n'))
		}
	default:
		writeErrText(w, http.StatusBadRequest, "unsupported format")
	}
}

func (s *Server) exportDashboardBundle(w http.ResponseWriter, r *http.Request) {
	runID := strings.TrimSpace(r.PathValue("id"))
	timeline, err := s.buildTimelineExport(r.Context(), runID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	artifacts, err := s.resolveRunArtifacts(r.Context(), runID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	manifest := bundleManifest{SchemaVersion: "claw.debugBundle.v1", RunID: runID, SessionID: runID, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), Notes: map[string]interface{}{"source": "dashboard export"}}
	addJSONToZip(zw, "timeline/snapshot.json", timeline, &manifest, "sessionstream snapshot")
	addYAMLToZip(zw, "timeline/snapshot.yaml", timeline, &manifest, "sessionstream snapshot")
	addJSONLToZip(zw, "timeline/entities.jsonl", timeline.Entities, &manifest, "sessionstream snapshot")
	addArtifactToZip(zw, "runtime/session.jsonl", artifacts.SessionJSONL, &manifest, "run session jsonl")
	addArtifactToZip(zw, "artifacts/input.db", artifacts.InputDB, &manifest, "preset input database")
	addArtifactToZip(zw, "artifacts/output.db", artifacts.OutputDB, &manifest, "preset output database")
	addArtifactToZip(zw, "artifacts/prompt.md", artifacts.Prompt, &manifest, "preset prompt")
	addArtifactToZip(zw, "artifacts/preset.json", artifacts.PresetJSON, &manifest, "preset metadata")
	addArtifactToZip(zw, "hydration/sessionstream.db", artifacts.HydrationDB, &manifest, "dashboard hydration sqlite")
	if rows, err := readRPCEvents(r.Context(), artifacts.OutputDB); err == nil {
		addJSONLToZip(zw, "runtime/rpc-events.jsonl", rows, &manifest, "output.db rpc_events")
		addJSONToZip(zw, "runtime/rpc-events.json", rows, &manifest, "output.db rpc_events")
	}
	addStringToZip(zw, "README.md", bundleReadme(runID), &manifest, "generated readme")
	addJSONToZip(zw, "manifest.json", manifest, nil, "")
	if err := zw.Close(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	filename := "claw-debug-" + safeFilenamePart(runID) + ".zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) buildTimelineExport(ctx context.Context, runID string) (timelineExport, error) {
	if runID == "" {
		return timelineExport{}, fmt.Errorf("missing run id")
	}
	snap, err := s.dashboard.Snapshot(ctx, sessionstream.SessionId(runID))
	if err != nil {
		return timelineExport{}, err
	}
	out := timelineExport{SchemaVersion: "claw.dashboard.timelineExport.v1", RunID: runID, SessionID: string(snap.SessionId), SnapshotOrdinal: strconv.FormatUint(uint64(snap.SnapshotOrdinal), 10), ExportedAt: time.Now().UTC().Format(time.RFC3339Nano), Entities: make([]timelineExportEntity, 0, len(snap.Entities))}
	for _, ent := range snap.Entities {
		out.Entities = append(out.Entities, timelineExportEntity{Kind: ent.Kind, ID: ent.Id, CreatedOrdinal: strconv.FormatUint(uint64(ent.CreatedOrdinal), 10), LastEventOrdinal: strconv.FormatUint(uint64(ent.LastEventOrdinal), 10), Tombstone: ent.Tombstone, PayloadType: protoPayloadType(ent.Payload), Payload: encodeProtoJSON(ent.Payload)})
	}
	return out, nil
}

func (s *Server) resolveRunArtifacts(ctx context.Context, runID string) (runArtifacts, error) {
	run, err := s.dashboardRunEntity(ctx, runID)
	if err != nil {
		return runArtifacts{}, err
	}
	out := runArtifacts{RunID: runID, Missing: map[string]string{}}
	out.InputDB = existingFileOrMissing("input-db", run.InputDbPath, out.Missing)
	out.OutputDB = existingFileOrMissing("output-db", run.OutputDbPath, out.Missing)
	if out.OutputDB != "" {
		dir := filepath.Dir(out.OutputDB)
		out.SessionJSONL = existingFileOrMissing("session-jsonl", filepath.Join(dir, "session.jsonl"), out.Missing)
		out.Prompt = existingFileOrMissing("prompt", filepath.Join(dir, "prompt.md"), out.Missing)
		out.PresetJSON = existingFileOrMissing("preset-json", filepath.Join(dir, "preset.json"), out.Missing)
	} else {
		out.Missing["session-jsonl"] = "output db path is not available, cannot infer run directory"
	}
	out.HydrationDB = existingFileOrMissing("hydration-db", s.dashboard.SQLitePath(), out.Missing)
	return out, nil
}

func (s *Server) dashboardRunEntity(ctx context.Context, runID string) (*dashboardv1.ClawRunEntity, error) {
	snap, err := s.dashboard.Snapshot(ctx, sessionstream.SessionId(runID))
	if err != nil {
		return nil, err
	}
	for _, ent := range snap.Entities {
		if run, ok := ent.Payload.(*dashboardv1.ClawRunEntity); ok && run.RunId == runID {
			return run, nil
		}
	}
	// Fall back to aggregate dashboard session when the per-run session has no run entity yet.
	snap, err = s.dashboard.Snapshot(ctx, sessionstream.SessionId("dashboard"))
	if err != nil {
		return nil, err
	}
	for _, ent := range snap.Entities {
		if run, ok := ent.Payload.(*dashboardv1.ClawRunEntity); ok && run.RunId == runID {
			return run, nil
		}
	}
	return nil, fmt.Errorf("run entity %q not found", runID)
}

func artifactByName(a runArtifacts, name string) (path, filename, contentType string, ok bool) {
	safeRun := safeFilenamePart(a.RunID)
	switch name {
	case "input-db":
		return a.InputDB, "claw-input-" + safeRun + ".db", "application/vnd.sqlite3", a.InputDB != ""
	case "output-db":
		return a.OutputDB, "claw-output-" + safeRun + ".db", "application/vnd.sqlite3", a.OutputDB != ""
	case "session-jsonl":
		return a.SessionJSONL, "claw-session-" + safeRun + ".jsonl", "application/x-ndjson", a.SessionJSONL != ""
	case "prompt":
		return a.Prompt, "claw-prompt-" + safeRun + ".md", "text/markdown; charset=utf-8", a.Prompt != ""
	case "preset-json":
		return a.PresetJSON, "claw-preset-" + safeRun + ".json", "application/json", a.PresetJSON != ""
	case "hydration-db":
		return a.HydrationDB, "claw-hydration-" + safeRun + ".db", "application/vnd.sqlite3", a.HydrationDB != ""
	default:
		return "", "", "", false
	}
}

func serveArtifactFile(w http.ResponseWriter, r *http.Request, path, filename, contentType string) {
	if path == "" {
		writeErrText(w, http.StatusNotFound, "artifact not available")
		return
	}
	f, err := os.Open(path)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		writeErrText(w, http.StatusNotFound, "artifact not available")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	http.ServeContent(w, r, filename, st.ModTime(), f)
}

func readRPCEvents(ctx context.Context, dbPath string) ([]map[string]any, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("output db not available")
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, `SELECT * FROM rpc_events ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := map[string]any{}
		for i, col := range cols {
			row[col] = sqliteValue(values[i])
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func sqliteValue(v any) any {
	switch t := v.(type) {
	case []byte:
		return string(t)
	default:
		return t
	}
}

func existingFileOrMissing(name, path string, missing map[string]string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		missing[name] = "path is empty"
		return ""
	}
	clean := filepath.Clean(path)
	st, err := os.Stat(clean)
	if err != nil {
		missing[name] = err.Error()
		return ""
	}
	if st.IsDir() {
		missing[name] = "path is a directory"
		return ""
	}
	return clean
}

func protoPayloadType(msg proto.Message) string {
	if msg == nil {
		return ""
	}
	return string(msg.ProtoReflect().Descriptor().FullName())
}

func safeFilenamePart(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "session"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func addJSONToZip(zw *zip.Writer, name string, v any, manifest *bundleManifest, source string) {
	body, _ := json.MarshalIndent(v, "", "  ")
	addBytesToZip(zw, name, body, manifest, source)
}

func addYAMLToZip(zw *zip.Writer, name string, v any, manifest *bundleManifest, source string) {
	body, _ := yaml.Marshal(v)
	addBytesToZip(zw, name, body, manifest, source)
}

func addJSONLToZip[T any](zw *zip.Writer, name string, rows []T, manifest *bundleManifest, source string) {
	var buf bytes.Buffer
	for _, row := range rows {
		body, _ := json.Marshal(row)
		buf.Write(body)
		buf.WriteByte('\n')
	}
	addBytesToZip(zw, name, buf.Bytes(), manifest, source)
}

func addStringToZip(zw *zip.Writer, name, body string, manifest *bundleManifest, source string) {
	addBytesToZip(zw, name, []byte(body), manifest, source)
}

func addBytesToZip(zw *zip.Writer, name string, body []byte, manifest *bundleManifest, source string) {
	w, err := zw.Create(name)
	if err == nil {
		_, _ = w.Write(body)
	}
	if manifest != nil {
		manifest.Artifacts = append(manifest.Artifacts, bundleManifestEntry{Name: name, Path: name, Available: err == nil, Source: source, Reason: errorString(err)})
	}
}

func addArtifactToZip(zw *zip.Writer, name, path string, manifest *bundleManifest, source string) {
	if path == "" {
		manifest.Artifacts = append(manifest.Artifacts, bundleManifestEntry{Name: name, Available: false, Source: source, Reason: "not available"})
		return
	}
	f, err := os.Open(path)
	if err != nil {
		manifest.Artifacts = append(manifest.Artifacts, bundleManifestEntry{Name: name, Available: false, Source: source, Reason: err.Error()})
		return
	}
	defer f.Close()
	w, err := zw.Create(name)
	if err != nil {
		manifest.Artifacts = append(manifest.Artifacts, bundleManifestEntry{Name: name, Available: false, Source: source, Reason: err.Error()})
		return
	}
	_, err = io.Copy(w, f)
	manifest.Artifacts = append(manifest.Artifacts, bundleManifestEntry{Name: name, Path: name, Available: err == nil, Source: source, Reason: errorString(err)})
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func bundleReadme(runID string) string {
	return "# Claw dashboard debug bundle\n\nRun ID: `" + runID + "`\n\nThis bundle contains timeline exports, available run artifacts, SQLite databases, and runtime RPC events for debugging dashboard rendering and agent execution.\n"
}
