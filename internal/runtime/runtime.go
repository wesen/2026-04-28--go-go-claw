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
)

type Service struct {
	RunsDir         string
	DefaultOutputDB string
}

type StartRequest struct {
	InputDBPath    string `json:"input_db_path"`
	OutputDBPath   string `json:"output_db_path"`
	AgentImage     string `json:"agent_image"`
	Prompt         string `json:"prompt"`
	SessionPath    string `json:"session_path"`
	PiHomePath     string `json:"pi_home_path"`
	PiHomeReadOnly bool   `json:"pi_home_read_only"`
	NoDocker       bool   `json:"no_docker"`
	Wait           bool   `json:"wait"`
}

func New(runsDir string) *Service {
	if runsDir == "" {
		runsDir = ".claw-runs"
	}
	return &Service{RunsDir: runsDir, DefaultOutputDB: filepath.Join(runsDir, "claw-output.db")}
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
	runID := "run_" + time.Now().UTC().Format("20060102T150405.000000000")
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
	_ = st.AddEvent(ctx, runID, "info", "container_starting", "Starting pi container", map[string]any{"image": req.AgentImage})
	cmd := s.buildCommand(ctx, req)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		return
	}
	if err := cmd.Start(); err != nil {
		_ = st.UpdateRun(ctx, runID, "failed", req.SessionPath, err.Error(), true)
		_ = st.AddEvent(ctx, runID, "error", "run_failed", err.Error(), nil)
		return
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go streamLines(ctx, &wg, stdout, st, runID, "process_stdout")
	go streamLines(ctx, &wg, stderr, st, runID, "process_stderr")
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
		_ = st.AddEvent(ctx, runID, "error", "run_failed", strings.TrimSpace(err.Error()), nil)
		return
	}
	_ = st.UpdateRun(ctx, runID, "succeeded", req.SessionPath, "", true)
	_ = st.AddEvent(ctx, runID, "info", "run_succeeded", "Run completed", nil)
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
		"-e", "NPM_CONFIG_PREFIX=/root/.pi/agent/npm-global",
		"-e", "PATH=/root/.pi/agent/npm-global/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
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

func streamLines(ctx context.Context, wg *sync.WaitGroup, r io.Reader, st *store.Store, runID, role string) {
	defer wg.Done()
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for s.Scan() {
		line := s.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		_ = st.AddMessage(ctx, store.Message{RunID: runID, Role: role, Content: line})
	}
}

func OpenStore(path string) (*store.Store, error) { return store.Open(path) }
