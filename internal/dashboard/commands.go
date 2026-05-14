package dashboard

import (
	"context"
	"fmt"
	"strings"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
)

func (s *Service) registerCommands() error {
	for name, handler := range map[string]sessionstream.CommandHandler{
		CommandStartRun:    s.handleStartRun,
		CommandStopRun:     s.handleUnsupportedControl(CommandStopRun),
		CommandAbortRun:    s.handleUnsupportedControl(CommandAbortRun),
		CommandGetRunState: s.handleUnsupportedControl(CommandGetRunState),
	} {
		if err := s.hub.RegisterCommand(name, handler); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) handleStartRun(ctx context.Context, cmd sessionstream.Command, _ *sessionstream.Session, pub sessionstream.EventPublisher) error {
	payload, ok := cmd.Payload.(*dashboardv1.StartRunCommand)
	if !ok || payload == nil {
		return fmt.Errorf("start_run payload has type %T", cmd.Payload)
	}
	runID := strings.TrimSpace(payload.GetRunId())
	if runID == "" {
		runID = string(cmd.SessionId)
		payload = clone(payload)
		payload.RunId = runID
	}
	if runID == "" {
		return fmt.Errorf("start_run missing run id")
	}
	if strings.TrimSpace(payload.GetPiMode()) == "" {
		payload = clone(payload)
		payload.PiMode = runtime.DefaultPiMode
	}
	if cmd.SessionId != sessionstream.SessionId(runID) {
		return fmt.Errorf("start_run run_id/session mismatch: run_id=%q session_id=%q", runID, cmd.SessionId)
	}
	if s == nil || s.runtime == nil || s.obs == nil {
		return fmt.Errorf("dashboard service is not initialized")
	}
	s.obs.register(runID, pub, payload)
	_, err := s.runtime.StartRun(ctx, runtime.StartRequest{
		RunID:          runID,
		InputDBPath:    payload.GetInputDbPath(),
		OutputDBPath:   payload.GetOutputDbPath(),
		AgentImage:     payload.GetAgentImage(),
		Prompt:         payload.GetPrompt(),
		SessionPath:    payload.GetSessionPath(),
		PiHomePath:     payload.GetPiHomePath(),
		PiHomeReadOnly: payload.GetPiHomeReadOnly(),
		NoDocker:       payload.GetNoDocker(),
		PiMode:         payload.GetPiMode(),
		Wait:           false,
	})
	return err
}

func (s *Service) handleUnsupportedControl(name string) sessionstream.CommandHandler {
	return func(context.Context, sessionstream.Command, *sessionstream.Session, sessionstream.EventPublisher) error {
		return fmt.Errorf("dashboard command %q is not supported by current runtime", name)
	}
}

func (s *Service) SubmitStartRun(ctx context.Context, sid sessionstream.SessionId, cmd *dashboardv1.StartRunCommand) error {
	if s == nil || s.hub == nil {
		return fmt.Errorf("dashboard service is not initialized")
	}
	return s.hub.Submit(ctx, sid, CommandStartRun, cmd)
}

func (s *Service) SubmitStopRun(ctx context.Context, sid sessionstream.SessionId, cmd *dashboardv1.StopRunCommand) error {
	if s == nil || s.hub == nil {
		return fmt.Errorf("dashboard service is not initialized")
	}
	return s.hub.Submit(ctx, sid, CommandStopRun, cmd)
}

func (s *Service) SubmitAbortRun(ctx context.Context, sid sessionstream.SessionId, cmd *dashboardv1.AbortRunCommand) error {
	if s == nil || s.hub == nil {
		return fmt.Errorf("dashboard service is not initialized")
	}
	return s.hub.Submit(ctx, sid, CommandAbortRun, cmd)
}

func (s *Service) SubmitGetRunState(ctx context.Context, sid sessionstream.SessionId, cmd *dashboardv1.GetRunStateCommand) error {
	if s == nil || s.hub == nil {
		return fmt.Errorf("dashboard service is not initialized")
	}
	return s.hub.Submit(ctx, sid, CommandGetRunState, cmd)
}
