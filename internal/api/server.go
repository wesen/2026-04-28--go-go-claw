package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-go-golems/claw-agent-runtime/internal/dashboard"
	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
)

type Server struct {
	runtime      *runtime.Service
	dashboard    *dashboard.Service
	materializer *presets.Materializer
}

type Option func(*Server)

func WithDashboard(d *dashboard.Service) Option {
	return func(s *Server) { s.dashboard = d }
}

func WithPresetMaterializer(m *presets.Materializer) Option {
	return func(s *Server) { s.materializer = m }
}

func New(rt *runtime.Service, opts ...Option) *Server {
	s := &Server{runtime: rt}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Server) Handler() http.Handler {
	if s == nil || s.runtime == nil {
		panic(fmt.Errorf("api server requires runtime service"))
	}
	if s.dashboard == nil {
		panic(fmt.Errorf("api server requires dashboard service"))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "default_output_db": s.runtime.DefaultOutputDB})
	})
	mux.HandleFunc("POST /api/dashboard/sessions", s.createDashboardSession)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}", s.getDashboardSession)
	mux.HandleFunc("POST /api/dashboard/sessions/{id}/stop", s.stopDashboardSession)
	mux.HandleFunc("POST /api/dashboard/sessions/{id}/abort", s.abortDashboardSession)
	mux.HandleFunc("GET /api/dashboard/ws", s.dashboardWS)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/timeline", s.exportDashboardTimeline)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/session-jsonl", s.exportDashboardSessionJSONL)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/rpc-events", s.exportDashboardRPCEvents)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/artifact/{name}", s.exportDashboardArtifact)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/bundle.zip", s.exportDashboardBundle)
	mux.HandleFunc("GET /api/dashboard/presets", s.listPresets)
	mux.HandleFunc("GET /api/dashboard/presets/{presetId}", s.getPreset)
	mux.HandleFunc("POST /api/dashboard/presets/{presetId}/preview", s.previewPreset)
	mux.HandleFunc("POST /api/dashboard/presets/{presetId}/start", s.startPreset)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) { writeErrText(w, code, err.Error()) }

func writeErrText(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}
