package runtime

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-go-golems/claw-agent-runtime/internal/session"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	pirpc "github.com/go-go-golems/claw-agent-runtime/pkg/pirpc"
)

const DefaultPiMode = "rpc"

type Service struct {
	RunsDir         string
	DefaultOutputDB string
	Observer        Observer
}

type Mount struct {
	HostPath      string `json:"host_path"`
	ContainerPath string `json:"container_path"`
	ReadOnly      bool   `json:"read_only"`
}

type StartRequest struct {
	RunID          string   `json:"run_id"`
	InputDBPath    string   `json:"input_db_path"`
	OutputDBPath   string   `json:"output_db_path"`
	AgentImage     string   `json:"agent_image"`
	Prompt         string   `json:"prompt"`
	SessionPath    string   `json:"session_path"`
	PiHomePath     string   `json:"pi_home_path"`
	PiHomeReadOnly bool     `json:"pi_home_read_only"`
	NoDocker       bool     `json:"no_docker"`
	PiMode         string   `json:"pi_mode"`
	Wait           bool     `json:"wait"`
	Provider       string   `json:"provider"`
	Model          string   `json:"model"`
	NoExtensions   bool     `json:"no_extensions"`
	Extensions     []string `json:"extensions"`
	ExtraPiArgs    []string `json:"extra_pi_args"`
	Mounts         []Mount  `json:"mounts"`
}

func New(runsDir string) *Service {
	if runsDir == "" {
		runsDir = ".claw-runs"
	}
	return &Service{RunsDir: runsDir, DefaultOutputDB: filepath.Join(runsDir, "claw-output.db")}
}

func (s *Service) WithObserver(observer Observer) *Service {
	if s != nil {
		s.Observer = observer
	}
	return s
}

func (s *Service) ResolveOutputDB(path string) string {
	if path != "" {
		return path
	}
	return s.DefaultOutputDB
}

func (s *Service) StartRun(ctx context.Context, req StartRequest) (*store.Run, error) {
	req.OutputDBPath = s.ResolveOutputDB(req.OutputDBPath)
	if req.InputDBPath == "" {
		return nil, fmt.Errorf("input_db_path is required")
	}
	if req.AgentImage == "" {
		req.AgentImage = "claw-pi-agent:latest"
	}
	if req.PiHomePath == "" {
		if home, err := os.UserHomeDir(); err == nil {
			req.PiHomePath = filepath.Join(home, ".pi", "agent")
		}
	}
	if req.Prompt == "" {
		req.Prompt = "Read /data/input.db for context, complete the requested task, and explain progress clearly."
	}
	if req.PiMode == "" {
		req.PiMode = DefaultPiMode
	}
	if err := store.ValidateInput(ctx, req.InputDBPath); err != nil {
		return nil, fmt.Errorf("validate input DB: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputDBPath), 0o755); err != nil && filepath.Dir(req.OutputDBPath) != "." {
		return nil, err
	}
	st, err := store.Open(req.OutputDBPath)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	if err := st.Init(ctx); err != nil {
		return nil, err
	}
	runID := strings.TrimSpace(req.RunID)
	if runID == "" {
		runID = "run_" + time.Now().UTC().Format("20060102T150405.000000000")
	}
	runDir := filepath.Join(s.RunsDir, runID)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return nil, err
	}
	if req.SessionPath == "" {
		req.SessionPath = filepath.Join(runDir, "session.jsonl")
	}
	r := store.Run{ID: runID, InputDBPath: req.InputDBPath, OutputDBPath: req.OutputDBPath, SessionPath: req.SessionPath, AgentImage: req.AgentImage, Status: "starting", StartedAt: time.Now().UTC()}
	if err := st.InsertRun(ctx, r); err != nil {
		return nil, err
	}
	s.notifyRunCreated(ctx, r)
	_ = st.AddEvent(ctx, runID, "info", "run_created", "Run created", map[string]any{"input_db": req.InputDBPath, "output_db": req.OutputDBPath})
	if req.Wait {
		s.execute(ctx, req, runID)
		if completed, err := st.GetRun(ctx, runID); err == nil {
			return completed, nil
		}
	} else {
		go s.execute(context.Background(), req, runID)
	}
	return &r, nil
}

func (s *Service) execute(ctx context.Context, req StartRequest, runID string) {
	st, err := store.Open(req.OutputDBPath)
	if err != nil {
		return
	}
	defer st.Close()
	_ = st.UpdateRun(ctx, runID, "running", req.SessionPath, "", false)
	s.notifyRunStatusChanged(ctx, runID, "running", "", false)
	if req.PiMode == "rpc" {
		s.executeRPC(ctx, st, req, runID)
		return
	}
	_ = st.AddEvent(ctx, runID, "info", "container_starting", "Starting pi container", map[string]any{"image": req.AgentImage, "pi_mode": req.PiMode})
	cmd := s.buildCommand(ctx, req)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		s.notifyRunStatusChanged(ctx, runID, "failed", err.Error(), true)
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		s.notifyRunStatusChanged(ctx, runID, "failed", err.Error(), true)
		return
	}
	if err := cmd.Start(); err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		s.notifyRunStatusChanged(ctx, runID, "failed", err.Error(), true)
		_ = st.AddEvent(ctx, runID, "error", "run_failed", err.Error(), nil)
		return
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go s.streamLines(ctx, &wg, stdout, st, runID, "process_stdout")
	go s.streamLines(ctx, &wg, stderr, st, runID, "process_stderr")
	err = cmd.Wait()
	wg.Wait()
	if _, ingestErr := os.Stat(req.SessionPath); ingestErr == nil {
		if n, err := session.IngestFile(ctx, st, runID, req.SessionPath); err != nil {
			_ = st.AddEvent(ctx, runID, "warn", "session_ingest_failed", err.Error(), nil)
		} else {
			_ = st.AddEvent(ctx, runID, "info", "session_ingested", "Imported pi session messages", map[string]any{"count": n})
		}
	}
	if err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		s.notifyRunStatusChanged(ctx, runID, "failed", err.Error(), true)
		_ = st.AddEvent(ctx, runID, "error", "run_failed", strings.TrimSpace(err.Error()), nil)
		return
	}
	_ = st.UpdateRun(ctx, runID, "succeeded", req.SessionPath, "", true)
	s.notifyRunStatusChanged(ctx, runID, "succeeded", "", true)
	_ = st.AddEvent(ctx, runID, "info", "run_succeeded", "Run completed", nil)
}

func (s *Service) executeRPC(ctx context.Context, st *store.Store, req StartRequest, runID string) {
	_ = st.AddEvent(ctx, runID, "info", "rpc_starting", "Starting pi RPC container", map[string]any{"image": req.AgentImage, "pi_mode": "rpc"})
	name, args := s.buildRPCCommandArgs(req)
	client := pirpc.NewRPCClient(ctx, name, args...)
	client.SetStderrHandler(func(line string) {
		if strings.TrimSpace(line) != "" {
			_ = st.AddMessage(ctx, store.Message{RunID: runID, Role: "process_stderr", Content: line})
			s.notifyProcessOutput(ctx, runID, "stderr", line)
		}
	})
	if err := client.Start(); err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		s.notifyRunStatusChanged(ctx, runID, "failed", err.Error(), true)
		_ = st.AddEvent(ctx, runID, "error", "rpc_start_failed", err.Error(), nil)
		return
	}
	_ = st.AddEvent(ctx, runID, "info", "rpc_started", "pi RPC process started", nil)
	if err := client.Send(pirpc.PromptCommand("initial-prompt", req.Prompt)); err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		s.notifyRunStatusChanged(ctx, runID, "failed", err.Error(), true)
		_ = st.AddEvent(ctx, runID, "error", "rpc_prompt_failed", err.Error(), nil)
		_ = client.Close()
		return
	}

	succeeded := false
	for {
		select {
		case frame := <-client.Frames():
			if frame.Raw == nil {
				continue
			}
			s.notifyRPCFrame(ctx, runID, frame)
			s.handleRPCFrame(ctx, st, runID, frame)
			if frame.Type == "agent_end" {
				succeeded = true
				_ = client.Close()
			}
		case err := <-client.Errors():
			if err != nil && !succeeded {
				_ = st.AddEvent(ctx, runID, "warn", "rpc_client_error", err.Error(), nil)
			}
		case <-client.Done():
			if succeeded {
				_ = st.UpdateRun(ctx, runID, "succeeded", req.SessionPath, "", true)
				s.notifyRunStatusChanged(ctx, runID, "succeeded", "", true)
				_ = st.AddEvent(ctx, runID, "info", "run_succeeded", "RPC run completed", nil)
			} else {
				errMsg := "pi RPC process exited before agent_end"
				_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, errMsg, true)
				s.notifyRunStatusChanged(ctx, runID, "failed", errMsg, true)
				_ = st.AddEvent(ctx, runID, "error", "run_failed", errMsg, nil)
			}
			return
		case <-ctx.Done():
			_ = client.Close()
			_ = st.UpdateRun(ctx, runID, "cancelled", req.SessionPath, ctx.Err().Error(), true)
			s.notifyRunStatusChanged(ctx, runID, "cancelled", ctx.Err().Error(), true)
			_ = st.AddEvent(ctx, runID, "warn", "run_cancelled", ctx.Err().Error(), nil)
			return
		}
	}
}

func (s *Service) buildRPCCommandArgs(req StartRequest) (string, []string) {
	if req.NoDocker {
		return "pi", appendPiArgs([]string{"--mode", "rpc", "--session", req.SessionPath}, req)
	}
	absIn, _ := filepath.Abs(req.InputDBPath)
	absOut, _ := filepath.Abs(req.OutputDBPath)
	absSess, _ := filepath.Abs(req.SessionPath)
	_ = os.MkdirAll(filepath.Dir(absSess), 0o755)
	// RPC mode requires an open stdin. Without docker -i, Docker closes stdin
	// immediately and pi exits before it can receive the prompt command.
	args := []string{"run", "--rm", "-i",
		"--mount", "type=bind,src=" + absIn + ",dst=/data/input.db,readonly",
		"--mount", "type=bind,src=" + absOut + ",dst=/data/output.db",
		"--mount", "type=bind,src=" + filepath.Dir(absSess) + ",dst=/session"}
	if req.PiHomePath != "" {
		absPiHome, _ := filepath.Abs(req.PiHomePath)
		piMount := "type=bind,src=" + absPiHome + ",dst=/root/.pi/agent"
		if req.PiHomeReadOnly {
			piMount += ",readonly"
		}
		args = append(args, "--mount", piMount)
	}
	for _, mount := range req.Mounts {
		if strings.TrimSpace(mount.HostPath) == "" || strings.TrimSpace(mount.ContainerPath) == "" {
			continue
		}
		absHost, _ := filepath.Abs(mount.HostPath)
		spec := "type=bind,src=" + absHost + ",dst=" + mount.ContainerPath
		if mount.ReadOnly {
			spec += ",readonly"
		}
		args = append(args, "--mount", spec)
	}
	args = append(args, req.AgentImage)
	args = append(args, appendPiArgs([]string{"--mode", "rpc", "--session", "/session/" + filepath.Base(absSess)}, req)...)
	return "docker", args
}

func appendPiArgs(args []string, req StartRequest) []string {
	if req.Provider != "" {
		args = append(args, "--provider", req.Provider)
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	if req.NoExtensions {
		args = append(args, "--no-extensions")
	}
	for _, extension := range req.Extensions {
		if strings.TrimSpace(extension) != "" {
			args = append(args, "--extension", extension)
		}
	}
	args = append(args, req.ExtraPiArgs...)
	return args
}

func (s *Service) handleRPCFrame(ctx context.Context, st *store.Store, runID string, frame pirpc.Frame) {
	_ = st.AddRPCEvent(ctx, store.RPCEvent{RunID: runID, EventType: frame.Type, CorrelationID: firstNonEmpty(frame.ID, frame.Command), RawJSON: frame.Raw})
	if frame.IsResponse() {
		_ = st.AddEvent(ctx, runID, "debug", "rpc_response", "RPC command response: "+frame.Command, map[string]any{"id": frame.ID, "command": frame.Command})
		return
	}
	switch frame.Type {
	case "agent_start":
		_ = st.AddEvent(ctx, runID, "info", "agent_start", "Agent started", nil)
	case "agent_end":
		_ = st.AddEvent(ctx, runID, "info", "agent_end", "Agent finished", nil)
		for _, m := range messagesFromAgentEnd(runID, frame.Raw) {
			_ = st.AddMessage(ctx, m)
		}
	case "message_end":
		// Keep the raw message_end frame in rpc_events. For this first RPC slice,
		// derived dashboard messages are inserted from agent_end to avoid duplicate
		// transcript rows while we do not yet maintain streaming message upserts.
		_ = st.AddEvent(ctx, runID, "debug", frame.Type, "pi RPC event: "+frame.Type, nil)
	case "tool_execution_start", "tool_execution_update", "tool_execution_end", "turn_start", "turn_end", "message_start", "message_update", "queue_update", "compaction_start", "compaction_end", "auto_retry_start", "auto_retry_end", "extension_ui_request", "extension_error":
		_ = st.AddEvent(ctx, runID, "debug", frame.Type, "pi RPC event: "+frame.Type, nil)
	default:
		_ = st.AddEvent(ctx, runID, "debug", "rpc_event", "pi RPC event: "+frame.Type, nil)
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func (s *Service) buildCommand(ctx context.Context, req StartRequest) *exec.Cmd {
	if req.NoDocker {
		return exec.CommandContext(ctx, "pi", "--print", "--session", req.SessionPath, req.Prompt)
	}
	absIn, _ := filepath.Abs(req.InputDBPath)
	absOut, _ := filepath.Abs(req.OutputDBPath)
	absSess, _ := filepath.Abs(req.SessionPath)
	_ = os.MkdirAll(filepath.Dir(absSess), 0o755)
	args := []string{"run", "--rm",
		"--mount", "type=bind,src=" + absIn + ",dst=/data/input.db,readonly",
		"--mount", "type=bind,src=" + absOut + ",dst=/data/output.db",
		"--mount", "type=bind,src=" + filepath.Dir(absSess) + ",dst=/session"}
	if req.PiHomePath != "" {
		absPiHome, _ := filepath.Abs(req.PiHomePath)
		piMount := "type=bind,src=" + absPiHome + ",dst=/root/.pi/agent"
		if req.PiHomeReadOnly {
			piMount += ",readonly"
		}
		args = append(args, "--mount", piMount)
	}
	args = append(args, req.AgentImage, "--print", "--session", "/session/"+filepath.Base(absSess), req.Prompt)
	return exec.CommandContext(ctx, "docker", args...)
}

func (s *Service) streamLines(ctx context.Context, wg *sync.WaitGroup, r io.Reader, st *store.Store, runID, role string) {
	defer wg.Done()
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		_ = st.AddMessage(ctx, store.Message{RunID: runID, Role: role, Content: line})
		source := strings.TrimPrefix(role, "process_")
		s.notifyProcessOutput(ctx, runID, source, line)
	}
}

func OpenStore(path string) (*store.Store, error) { return store.Open(path) }
