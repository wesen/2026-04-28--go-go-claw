package clawrun

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	"github.com/go-go-golems/claw-agent-runtime/pkg/pirpc"
)

type Mount = runtime.Mount

type StartRequest struct {
	RunID          string
	InputDBPath    string
	OutputDBPath   string
	AgentImage     string
	Prompt         string
	SessionPath    string
	PiHomePath     string
	PiHomeReadOnly bool
	NoDocker       bool
	PiMode         string
	Wait           bool
	Provider       string
	Model          string
	NoExtensions   bool
	Extensions     []string
	ExtraPiArgs    []string
	Mounts         []Mount
	Observer       Observer
}

type Run struct {
	ID           string     `json:"id"`
	InputDBPath  string     `json:"input_db_path"`
	OutputDBPath string     `json:"output_db_path"`
	SessionPath  string     `json:"session_path,omitempty"`
	AgentImage   string     `json:"agent_image"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	Error        string     `json:"error,omitempty"`
}

type Event struct {
	ID          int64           `json:"id"`
	RunID       string          `json:"run_id"`
	TS          time.Time       `json:"ts"`
	Level       string          `json:"level"`
	Type        string          `json:"type"`
	Message     string          `json:"message"`
	PayloadJSON json.RawMessage `json:"payload,omitempty"`
}

type RPCEvent struct {
	ID            int64           `json:"id"`
	RunID         string          `json:"run_id"`
	TS            time.Time       `json:"ts"`
	EventType     string          `json:"event_type"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	RawJSON       json.RawMessage `json:"raw_json"`
}

type Observer interface {
	RunCreated(ctx context.Context, run Run)
	RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool)
	ProcessOutput(ctx context.Context, runID string, source string, line string)
	RPCFrame(ctx context.Context, runID string, frame pirpc.Frame)
	ToolResult(ctx context.Context, runID string, tool pirpc.ToolResult)
}

type ObserverHooks struct {
	OnRunCreated       func(ctx context.Context, run Run)
	OnRunStatusChanged func(ctx context.Context, runID string, status string, errMsg string, finished bool)
	OnProcessOutput    func(ctx context.Context, runID string, source string, line string)
	OnRPCFrame         func(ctx context.Context, runID string, frame pirpc.Frame)
	OnToolResult       func(ctx context.Context, runID string, tool pirpc.ToolResult)
}

func (h ObserverHooks) RunCreated(ctx context.Context, run Run) {
	if h.OnRunCreated != nil {
		h.OnRunCreated(ctx, run)
	}
}
func (h ObserverHooks) RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool) {
	if h.OnRunStatusChanged != nil {
		h.OnRunStatusChanged(ctx, runID, status, errMsg, finished)
	}
}
func (h ObserverHooks) ProcessOutput(ctx context.Context, runID string, source string, line string) {
	if h.OnProcessOutput != nil {
		h.OnProcessOutput(ctx, runID, source, line)
	}
}
func (h ObserverHooks) RPCFrame(ctx context.Context, runID string, frame pirpc.Frame) {
	if h.OnRPCFrame != nil {
		h.OnRPCFrame(ctx, runID, frame)
	}
}
func (h ObserverHooks) ToolResult(ctx context.Context, runID string, tool pirpc.ToolResult) {
	if h.OnToolResult != nil {
		h.OnToolResult(ctx, runID, tool)
	}
}

type Runtime struct {
	service *runtime.Service
}

func New(runsDir string) *Runtime {
	return &Runtime{service: runtime.New(runsDir)}
}

func (r *Runtime) DefaultOutputDB() string {
	if r == nil || r.service == nil {
		return ""
	}
	return r.service.DefaultOutputDB
}

func (r *Runtime) StartRun(ctx context.Context, req StartRequest) (*Run, error) {
	if r == nil || r.service == nil {
		r = New("")
	}
	if req.Observer != nil {
		r.service.WithObserver(observerAdapter{observer: req.Observer})
	}
	run, err := r.service.StartRun(ctx, runtime.StartRequest{
		RunID:          req.RunID,
		InputDBPath:    req.InputDBPath,
		OutputDBPath:   req.OutputDBPath,
		AgentImage:     req.AgentImage,
		Prompt:         req.Prompt,
		SessionPath:    req.SessionPath,
		PiHomePath:     req.PiHomePath,
		PiHomeReadOnly: req.PiHomeReadOnly,
		NoDocker:       req.NoDocker,
		PiMode:         req.PiMode,
		Wait:           req.Wait,
		Provider:       req.Provider,
		Model:          req.Model,
		NoExtensions:   req.NoExtensions,
		Extensions:     append([]string(nil), req.Extensions...),
		ExtraPiArgs:    append([]string(nil), req.ExtraPiArgs...),
		Mounts:         append([]runtime.Mount(nil), req.Mounts...),
	})
	if err != nil {
		return nil, err
	}
	out := runFromInternal(*run)
	return &out, nil
}

func InitOutputDB(ctx context.Context, outputDBPath string) error {
	if dir := filepath.Dir(outputDBPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	st, err := store.Open(outputDBPath)
	if err != nil {
		return err
	}
	defer st.Close()
	return st.Init(ctx)
}

func ListEvents(ctx context.Context, outputDBPath string, runID string, afterID int64, limit int) ([]Event, error) {
	st, err := store.Open(outputDBPath)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	rows, err := st.ListEvents(ctx, runID, afterID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Event, len(rows))
	for i, row := range rows {
		out[i] = Event(row)
	}
	return out, nil
}

func ListRPCEvents(ctx context.Context, outputDBPath string, runID string, afterID int64, limit int) ([]RPCEvent, error) {
	st, err := store.Open(outputDBPath)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	rows, err := st.ListRPCEvents(ctx, runID, afterID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]RPCEvent, len(rows))
	for i, row := range rows {
		out[i] = RPCEvent(row)
	}
	return out, nil
}

func runFromInternal(run store.Run) Run {
	return Run{
		ID:           run.ID,
		InputDBPath:  run.InputDBPath,
		OutputDBPath: run.OutputDBPath,
		SessionPath:  run.SessionPath,
		AgentImage:   run.AgentImage,
		Status:       run.Status,
		StartedAt:    run.StartedAt,
		FinishedAt:   run.FinishedAt,
		Error:        run.Error,
	}
}

type observerAdapter struct {
	observer Observer
}

func (a observerAdapter) RunCreated(ctx context.Context, run store.Run) {
	a.observer.RunCreated(ctx, runFromInternal(run))
}
func (a observerAdapter) RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool) {
	a.observer.RunStatusChanged(ctx, runID, status, errMsg, finished)
}
func (a observerAdapter) ProcessOutput(ctx context.Context, runID string, source string, line string) {
	a.observer.ProcessOutput(ctx, runID, source, line)
}
func (a observerAdapter) RPCFrame(ctx context.Context, runID string, frame pirpc.Frame) {
	a.observer.RPCFrame(ctx, runID, frame)
	if tool, ok := pirpc.ParseToolResult(frame); ok {
		a.observer.ToolResult(ctx, runID, tool)
	}
}
