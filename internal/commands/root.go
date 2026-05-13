package commands

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-go-golems/claw-agent-runtime/internal/api"
	"github.com/go-go-golems/claw-agent-runtime/internal/dashboard"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/go-go-golems/glazed/pkg/cmds/schema"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/help"
	help_cmd "github.com/go-go-golems/glazed/pkg/help/cmd"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/settings"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/spf13/cobra"
)

func NewRootCommand() (*cobra.Command, error) {
	root := &cobra.Command{Use: "claw-agent", Short: "Run pi-coding-agent in Docker over SQLite inputs", PersistentPreRunE: func(cmd *cobra.Command, args []string) error { return logging.InitLoggerFromCobra(cmd) }}
	if err := logging.AddLoggingSectionToRootCommand(root, "claw-agent"); err != nil {
		return nil, err
	}
	help_cmd.SetupCobraRootCommand(help.NewHelpSystem(), root)
	root.AddCommand(newServeCommand())
	runGroup := &cobra.Command{Use: "run", Short: "Run lifecycle commands"}
	start, err := NewRunStartCommand()
	if err != nil {
		return nil, err
	}
	startCobra, err := build(start)
	if err != nil {
		return nil, err
	}
	runGroup.AddCommand(startCobra)
	root.AddCommand(runGroup)
	dbGroup := &cobra.Command{Use: "db", Short: "SQLite helper commands"}
	initCmd, err := NewDBInitCommand()
	if err != nil {
		return nil, err
	}
	initCobra, err := build(initCmd)
	if err != nil {
		return nil, err
	}
	dbGroup.AddCommand(initCobra)
	root.AddCommand(dbGroup)
	return root, nil
}

func build(c cmds.Command) (*cobra.Command, error) {
	return cli.BuildCobraCommandFromCommand(c, cli.WithParserConfig(cli.CobraParserConfig{ShortHelpSections: []string{schema.DefaultSlug}, MiddlewaresFunc: cli.CobraCommandDefaultMiddlewares}))
}

func newServeCommand() *cobra.Command {
	var addr, runsDir, outputDB string
	cmd := &cobra.Command{Use: "serve", Short: "Serve HTTP API and dashboard", RunE: func(cmd *cobra.Command, args []string) error {
		rt := runtime.New(runsDir)
		if outputDB != "" {
			rt.DefaultOutputDB = outputDB
		}
		if err := os.MkdirAll(runsDir, 0o755); err != nil {
			return err
		}
		dash, err := dashboard.NewService(dashboard.WithRuntime(rt), dashboard.WithSQLitePath(filepath.Join(runsDir, "dashboard-sessionstream.db")))
		if err != nil {
			return err
		}
		defer dash.Close()
		srv := &http.Server{Addr: addr, Handler: api.New(rt, api.WithDashboard(dash)).Handler(), ReadHeaderTimeout: 5 * time.Second}
		return srv.ListenAndServe()
	}}
	cmd.Flags().StringVar(&addr, "addr", ":8787", "listen address")
	cmd.Flags().StringVar(&runsDir, "runs-dir", ".claw-runs", "run scratch directory")
	cmd.Flags().StringVar(&outputDB, "output-db", "", "default output SQLite DB for API/UI (default: <runs-dir>/claw-output.db)")
	return cmd
}

type RunStartCommand struct{ *cmds.CommandDescription }
type RunStartSettings struct {
	InputDB        string `glazed:"input-db"`
	OutputDB       string `glazed:"output-db"`
	AgentImage     string `glazed:"agent-image"`
	Prompt         string `glazed:"prompt"`
	SessionPath    string `glazed:"session-path"`
	PiHomePath     string `glazed:"pi-home"`
	PiHomeReadOnly bool   `glazed:"pi-home-readonly"`
	NoDocker       bool   `glazed:"no-docker"`
	PiMode         string `glazed:"pi-mode"`
	Wait           bool   `glazed:"wait"`
	RunsDir        string `glazed:"runs-dir"`
}

func NewRunStartCommand() (*RunStartCommand, error) {
	gs, err := settings.NewGlazedSchema()
	if err != nil {
		return nil, err
	}
	cs, err := cli.NewCommandSettingsSection()
	if err != nil {
		return nil, err
	}
	d := cmds.NewCommandDescription("start", cmds.WithShort("Start a Dockerized pi agent run"), cmds.WithLong("Starts pi-coding-agent in a Docker container, mounts the input DB read-only, mounts the host pi config/credential folder at /root/.pi/agent, writes dashboard events/messages to the output DB, and stores detailed turns in the pi session JSONL log."), cmds.WithFlags(fields.New("input-db", fields.TypeString, fields.WithRequired(true), fields.WithHelp("Input SQLite DB mounted read-only")), fields.New("output-db", fields.TypeString, fields.WithRequired(true), fields.WithHelp("Output SQLite DB for events/messages")), fields.New("agent-image", fields.TypeString, fields.WithDefault("claw-pi-agent:latest"), fields.WithHelp("Docker image containing pi-coding-agent")), fields.New("prompt", fields.TypeString, fields.WithHelp("Prompt passed to pi --print")), fields.New("session-path", fields.TypeString, fields.WithHelp("Host path for pi JSONL session log")), fields.New("pi-home", fields.TypeString, fields.WithHelp("Host pi agent config/credential directory mounted to /root/.pi/agent; defaults to ~/.pi/agent")), fields.New("pi-home-readonly", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Mount pi home read-only; default false because auth/config caches may be updated")), fields.New("no-docker", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Run local pi instead of Docker, useful for development")), fields.New("pi-mode", fields.TypeString, fields.WithDefault("print"), fields.WithHelp("pi integration mode: print or rpc")), fields.New("wait", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Wait for the container to finish before returning")), fields.New("runs-dir", fields.TypeString, fields.WithDefault(".claw-runs"), fields.WithHelp("Scratch directory for generated session logs"))), cmds.WithSections(gs, cs))
	return &RunStartCommand{d}, nil
}

func (c *RunStartCommand) RunIntoGlazeProcessor(ctx context.Context, vals *values.Values, gp middlewares.Processor) error {
	s := &RunStartSettings{}
	if err := vals.DecodeSectionInto(schema.DefaultSlug, s); err != nil {
		return err
	}
	rt := runtime.New(s.RunsDir)
	run, err := rt.StartRun(ctx, runtime.StartRequest{InputDBPath: s.InputDB, OutputDBPath: s.OutputDB, AgentImage: s.AgentImage, Prompt: s.Prompt, SessionPath: s.SessionPath, PiHomePath: s.PiHomePath, PiHomeReadOnly: s.PiHomeReadOnly, NoDocker: s.NoDocker, PiMode: s.PiMode, Wait: s.Wait})
	if err != nil {
		return err
	}
	return gp.AddRow(ctx, types.NewRow(types.MRP("id", run.ID), types.MRP("status", run.Status), types.MRP("output_db", run.OutputDBPath), types.MRP("session_path", run.SessionPath)))
}

type DBInitCommand struct{ *cmds.CommandDescription }
type DBInitSettings struct {
	OutputDB string `glazed:"output-db"`
}

func NewDBInitCommand() (*DBInitCommand, error) {
	gs, err := settings.NewGlazedSchema()
	if err != nil {
		return nil, err
	}
	cs, err := cli.NewCommandSettingsSection()
	if err != nil {
		return nil, err
	}
	d := cmds.NewCommandDescription("init-output", cmds.WithShort("Create or migrate an output SQLite DB"), cmds.WithFlags(fields.New("output-db", fields.TypeString, fields.WithRequired(true), fields.WithHelp("Output SQLite DB path"))), cmds.WithSections(gs, cs))
	return &DBInitCommand{d}, nil
}
func (c *DBInitCommand) RunIntoGlazeProcessor(ctx context.Context, vals *values.Values, gp middlewares.Processor) error {
	s := &DBInitSettings{}
	if err := vals.DecodeSectionInto(schema.DefaultSlug, s); err != nil {
		return err
	}
	st, err := store.Open(s.OutputDB)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Init(ctx); err != nil {
		return err
	}
	return gp.AddRow(ctx, types.NewRow(types.MRP("output_db", s.OutputDB), types.MRP("status", "ready")))
}
