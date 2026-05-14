package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	storesqlite "github.com/go-go-golems/sessionstream/pkg/sessionstream/hydration/sqlite"
	wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
)

// Service owns the backend dashboard streaming substrate: protobuf schemas,
// sessionstream Hub, hydration store, websocket fanout, and the runtime observer
// that bridges pi RPC activity into sessionstream events.
type Service struct {
	runtime    *runtime.Service
	reg        *sessionstream.SchemaRegistry
	store      sessionstream.HydrationStore
	sqlitePath string
	closers    []func() error
	ws         *wstransport.Server
	hub        *sessionstream.Hub
	obs        *runtimeObserver

	mu     sync.Mutex
	closed bool
}

type Option func(*Service) error

func WithRuntime(rt *runtime.Service) Option {
	return func(s *Service) error {
		if rt == nil {
			return fmt.Errorf("runtime service is nil")
		}
		s.runtime = rt
		return nil
	}
}

func WithHydrationStore(store sessionstream.HydrationStore, closeFn func() error) Option {
	return func(s *Service) error {
		if store == nil {
			return fmt.Errorf("hydration store is nil")
		}
		s.store = store
		if closeFn != nil {
			s.closers = append(s.closers, closeFn)
		}
		return nil
	}
}

func WithSQLiteDSN(dsn string) Option {
	return func(s *Service) error {
		if dsn == "" {
			return fmt.Errorf("sqlite dsn is empty")
		}
		if s.reg == nil {
			return fmt.Errorf("schema registry must be initialized before sqlite store")
		}
		store, err := storesqlite.New(dsn, s.reg)
		if err != nil {
			return err
		}
		s.store = store
		s.closers = append(s.closers, store.Close)
		return nil
	}
}

func WithSQLitePath(path string) Option {
	return func(s *Service) error {
		dsn, err := storesqlite.FileDSN(path)
		if err != nil {
			return err
		}
		if err := WithSQLiteDSN(dsn)(s); err != nil {
			return err
		}
		s.sqlitePath = path
		return nil
	}
}

// NewService builds a dashboard streaming service. If no hydration store is
// supplied, an in-memory sqlite hydration store is used; production callers
// should provide WithSQLitePath or WithSQLiteDSN.
func NewService(opts ...Option) (*Service, error) {
	reg, err := NewSchemaRegistry()
	if err != nil {
		return nil, err
	}
	s := &Service{reg: reg}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(s); err != nil {
			_ = s.Close()
			return nil, err
		}
	}
	if s.runtime == nil {
		s.runtime = runtime.New("")
	}
	if s.store == nil {
		store, err := storesqlite.NewInMemory(reg)
		if err != nil {
			return nil, err
		}
		s.store = store
		s.closers = append(s.closers, store.Close)
	}

	ws, err := wstransport.NewServer(snapshotProvider{store: s.store})
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	s.ws = ws

	hub, err := sessionstream.NewHub(
		sessionstream.WithSchemaRegistry(reg),
		sessionstream.WithHydrationStore(s.store),
		sessionstream.WithUIFanout(ws),
	)
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	s.hub = hub
	if err := hub.RegisterUIProjection(sessionstream.UIProjectionFunc(UIProjection)); err != nil {
		_ = s.Close()
		return nil, err
	}
	if err := hub.RegisterTimelineProjection(sessionstream.TimelineProjectionFunc(TimelineProjection)); err != nil {
		_ = s.Close()
		return nil, err
	}
	if err := s.registerCommands(); err != nil {
		_ = s.Close()
		return nil, err
	}

	s.obs = newRuntimeObserver()
	s.runtime.WithObserver(s.obs)
	return s, nil
}

func (s *Service) Hub() *sessionstream.Hub { return s.hub }

func (s *Service) WebSocketHandler() http.Handler { return s.ws }

func (s *Service) SQLitePath() string {
	if s == nil {
		return ""
	}
	return s.sqlitePath
}

func (s *Service) Snapshot(ctx context.Context, sid sessionstream.SessionId) (sessionstream.Snapshot, error) {
	if s == nil || s.store == nil {
		return sessionstream.Snapshot{}, fmt.Errorf("dashboard service is not initialized")
	}
	return s.store.Snapshot(ctx, sid, 0)
}

func (s *Service) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	closers := append([]func() error(nil), s.closers...)
	s.mu.Unlock()

	var first error
	for i := len(closers) - 1; i >= 0; i-- {
		if err := closers[i](); err != nil && first == nil {
			first = err
		}
	}
	return first
}

type snapshotProvider struct {
	store sessionstream.HydrationStore
}

func (p snapshotProvider) Snapshot(ctx context.Context, sid sessionstream.SessionId) (sessionstream.Snapshot, error) {
	if p.store == nil {
		return sessionstream.Snapshot{}, fmt.Errorf("snapshot store is nil")
	}
	return p.store.Snapshot(ctx, sid, 0)
}
