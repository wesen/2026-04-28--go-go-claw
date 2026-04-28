---
Title: Agent Container Runtime Design and Implementation Guide
Ticket: CLAW-AGENT-CONTAINER-SETUP
Status: active
Topics:
    - claw
    - agents
    - containers
    - architecture
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: .dockerignore
      Note: Keeps local DBs and run artifacts out of Docker build context
    - Path: Dockerfile.pi-agent
      Note: Builds the pi-coding-agent runtime image
    - Path: Makefile
      Note: Developer build/test/docker-build commands
    - Path: internal/api/server.go
      Note: HTTP API and simple dashboard UI
    - Path: internal/commands/root.go
      Note: Glazed CLI command wiring
    - Path: internal/runtime/runtime.go
      Note: Host orchestration for Docker/pi agent runs
    - Path: internal/session/ingest.go
      Note: Pi session JSONL to dashboard message ingestion
    - Path: internal/store/store.go
      Note: Output SQLite events/messages schema
ExternalSources: []
Summary: Design and implementation guide for a Go-based Claw agent runtime that runs one Dockerized agent loop over an input read-only SQLite database and writes outputs to a read-write SQLite database behind an HTTP API and Glazed CLI.
LastUpdated: 2026-04-28T17:40:00-04:00
WhatFor: Use this to onboard a new intern to the desired Claw/agent-container runtime, explain the parts, and guide implementation.
WhenToUse: Use before implementing the Go service, CLI, Docker runtime, SQLite schemas, agent loop, and HTTP API.
---



# Agent Container Runtime Design and Implementation Guide

## Executive Summary

We want to build a small but robust **agent container runtime** for Claw. The runtime takes an **input read-only SQLite database**, starts a **Docker container**, and uses the existing **pi-coding-agent** as the process that runs the actual agent loop. The host provides a configurable loop prompt to pi and records only the minimum live dashboard state into an **output read-write SQLite database**.

The important simplification is that we do **not** reimplement an agent loop, tool-call protocol, LLM settings surface, or action ledger in Go. Pi already owns the loop, tools, turns, tool calls, model calls, and full session log. The Go service is an orchestration and observation layer around pi:

- A **Go library/runtime** validates paths, creates output DBs, starts Docker, and ingests pi session logs.
- A **Glazed CLI** provides local developer operations.
- An **HTTP API** lets a front-end create runs and poll status.
- A tiny **web UI dashboard** polls events/messages for live visibility.
- A minimal **output SQLite schema** stores only `events` and `messages` to start.
- The full authoritative transcript remains pi's JSONL session log, which can be parsed later for tool calls, turns, costs, and detailed message content.

In plain English: the host prepares an input DB and an output DB, starts a Docker container with pi installed, gives pi a prompt, and watches the run. As pi writes its session JSONL log, the host or a sidecar ingestion step copies high-level user/assistant/tool messages and status events into the output SQLite DB so a UI can show progress. The database is not the source of truth for every tool call; it is the lightweight dashboard index.

This design is intentionally simple at first. It avoids requiring Postgres, distributed queues, Kubernetes, custom LLM settings, or a custom agent loop. Those can be added later if needed. The first version should be understandable by a new intern and runnable on one developer machine with Go, Docker, SQLite, and pi.

## Source Image Interpretation

The initial hand-drawn sketch shows this system shape:

```text
                         +-----------+
                         | Postgres  |
                         +-----------+
                               |
                               v
                         +-----------+       HTTP request
                         | Projects  | <------------------+
                         +-----------+                    |
                               |                          |
                               v                          |
                     +------------------+                 |
                     | RO SQLite DB     |  created on     |
                     +------------------+  demand         |
                               |                          |
                               v                          |
              +----------------------------------+        |
              | Docker container                 |        |
              |                                  |        |
LLM proxy --->|  agent loop                      |        |
              |       |                          |        |
              |       v                          |        |
              |  event bus                       |        |
              |       |                          |        |
              |       v                          |        |
              |  proxy / controlled egress -----> Google |
              +----------------------------------+        |
                                                        |
                     +------------------+                |
                     | RW SQLite DB     |  created on    |
                     | action table     |  demand        |
                     +------------------+                |
                               |                         |
                               v                         |
                         +-------------+                 |
                         | world       |                 |
                         | actions     |                 |
                         +-------------+                 |
```

For this design, we narrow the first build to the concrete pieces the user asked for:

- **Input**: one read-only SQLite database.
- **Output**: one read-write SQLite database containing only `events` and `messages` initially.
- **Execution**: one Docker container per run.
- **Behavior**: pi-coding-agent runs the loop; the host only provides a configurable prompt and input/output paths.
- **Control plane**: HTTP API around it.
- **Implementation language**: Go.
- **CLI framework**: Glazed commands.
- **UI**: simple static dashboard served by the Go HTTP server.

The Postgres and Projects boxes from the sketch can remain a future upstream producer of the read-only SQLite input DB. The first implementation does not need Postgres; it only needs to accept an already-created input SQLite file.

## Problem Statement

We need a repeatable way to run agent loops against structured project context without letting the agent directly mutate the host system. A normal coding-agent setup often has too much ambient authority: direct filesystem access, direct network access, shell access, and unstructured logs. This makes runs hard to reproduce and hard to audit.

This runtime solves the problem by forcing a clean boundary:

1. **The agent reads from a read-only database.**
   - The input state is frozen for the run.
   - The agent cannot accidentally mutate its source context.
   - The exact input can be archived and replayed.

2. **The agent writes to a separate output database.**
   - Actions, events, messages, tool calls, and results are structured.
   - The host can inspect outputs before applying anything to the real world.
   - The run artifact is easy to store, diff, copy, and debug.

3. **The agent runs in Docker.**
   - The container has a narrow mount set.
   - The runtime can choose network mode, environment variables, CPU/memory limits, and cleanup policy.
   - The host controls which paths are mounted read-only versus writable.

4. **The agent loop prompt is configurable.**
   - Different projects can use different personas, tool policies, or output contracts.
   - Prompt changes do not require recompiling the runtime.

5. **The system has both CLI and HTTP API control surfaces.**
   - The CLI is good for local debugging and automation.
   - The HTTP API is good for integrating with a UI, scheduler, or larger Claw service.

## Glossary

- **Agent**: A process that repeatedly reads state, asks an LLM what to do next, optionally calls tools, and records results.
- **Agent loop**: The repeated cycle of load context, build prompt, call model, parse result, execute or record action, and update state.
- **Claw**: The larger project/system this runtime belongs to. In this design, Claw is the controller that starts and observes agent runs.
- **Input DB / RO DB**: A SQLite file mounted read-only into the container. It contains project context and run instructions.
- **Output DB / RW DB**: A SQLite file mounted read-write into the container. It contains all generated outputs and run telemetry.
- **Run**: One invocation of an agent container against a specific input DB and output DB.
- **Runtime**: The Go host-side service/library that validates configs, creates output DBs, starts Docker, exposes HTTP, and tracks runs.
- **World action**: A structured action proposed or emitted by the agent that may affect the outside world, such as editing a file, calling an API, opening a URL, or creating a task.
- **Glazed command**: A Go CLI command built using `github.com/go-go-golems/glazed`, with structured flags and output processors.

## Core Design

### High-Level Architecture

```text
+----------------------+          +-----------------------------+
| User / UI / Script   |          | Glazed CLI                  |
|                      |          | claw-agent run/list/show    |
+----------+-----------+          +--------------+--------------+
           |                                     |
           | HTTP                                | Go call / HTTP
           v                                     v
+---------------------------------------------------------------+
| Go runtime service                                            |
|                                                               |
|  - validates input DB                                         |
|  - creates or opens output DB                                 |
|  - renders agent prompt/config                                |
|  - starts Docker container                                    |
|  - tracks run status                                          |
|  - exposes logs/events/results                                |
+----------------------+----------------------+-----------------+
                       |                      |
                       | docker run           | sqlite inspect
                       v                      v
+----------------------------------+    +------------------------+
| Agent Docker container           |    | Output RW SQLite DB    |
|                                  |    |                        |
|  /data/input.db       read-only  |    | runs                   |
|  /data/output.db      read-write |--->| events                 |
|  /config/agent.yaml   read-only  |    | messages               |
|                                  |    | tool_calls             |
|  agent-loop binary               |    | actions                |
|  model client                    |    | artifacts              |
+------------------+---------------+    +------------------------+
                   |
                   | reads
                   v
          +---------------------+
          | Input RO SQLite DB  |
          | projects            |
          | files               |
          | tasks               |
          | instructions        |
          +---------------------+
```

### Lifecycle of One Run

A single run should behave like this:

1. Caller sends a request to start a run.
2. Runtime validates paths and config.
3. Runtime opens the input DB read-only and verifies the expected schema.
4. Runtime creates the output DB if it does not exist.
5. Runtime initializes output tables and inserts a `runs` row with status `starting`.
6. Runtime writes a temporary agent config file containing prompt, model endpoint, budget, and DB paths.
7. Runtime starts Docker with:
   - input DB mounted read-only,
   - output DB mounted read-write,
   - config mounted read-only,
   - optional network settings,
   - optional CPU/memory limits.
8. Container starts the agent loop.
9. Agent loop reads input context.
10. Agent loop writes messages, events, tool calls, and proposed actions into output DB.
11. Runtime monitors the container.
12. Runtime updates the `runs` row to `succeeded`, `failed`, `cancelled`, or `timed_out`.
13. Caller inspects output DB through CLI, HTTP API, or direct SQLite.

```text
start request
   |
   v
validate input/config
   |
   v
create output DB + runs row
   |
   v
start Docker container
   |
   v
agent loop writes output DB
   |
   v
container exits
   |
   v
runtime records final status
   |
   v
inspect events/actions/artifacts
```

## SQLite Database Design

### Input Read-Only DB

The input DB is the agent's world snapshot. It should be treated as immutable during a run. It answers: **what does the agent know at the start?**

Minimum schema for v1:

```sql
CREATE TABLE metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE project (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT,
  created_at TEXT,
  updated_at TEXT
);

CREATE TABLE instructions (
  id TEXT PRIMARY KEY,
  priority INTEGER NOT NULL DEFAULT 0,
  title TEXT NOT NULL,
  body TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE files (
  path TEXT PRIMARY KEY,
  language TEXT,
  summary TEXT,
  content TEXT,
  content_sha256 TEXT,
  size_bytes INTEGER,
  updated_at TEXT
);

CREATE TABLE tasks (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  body TEXT,
  status TEXT NOT NULL DEFAULT 'open',
  priority INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT
);
```

Recommended metadata keys:

- `schema_name`: for example `claw_input`.
- `schema_version`: for example `1`.
- `generated_at`: RFC3339 timestamp.
- `project_id`: logical project identifier.
- `source`: where this input DB came from, such as `manual`, `postgres-export`, or `test-fixture`.

Example query the agent might run:

```sql
SELECT title, body
FROM instructions
ORDER BY priority DESC, created_at ASC;

SELECT path, summary
FROM files
ORDER BY path;

SELECT id, title, body
FROM tasks
WHERE status = 'open'
ORDER BY priority DESC, created_at ASC;
```

### Output Read-Write DB

The output DB is the live dashboard index for a run. It answers: **what status events happened, and what messages should the front-end display?**

It deliberately does **not** store detailed tool-call rows, action rows, usage accounting, or every pi-internal turn field in v1. Pi's JSONL session log is the authoritative detailed transcript. The output DB is a compact polling target for the Go API and web UI.

Minimum schema for v1:

```sql
CREATE TABLE metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE runs (
  id TEXT PRIMARY KEY,
  input_db_path TEXT NOT NULL,
  output_db_path TEXT NOT NULL,
  session_path TEXT,
  agent_image TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TEXT NOT NULL,
  finished_at TEXT,
  error TEXT
);

CREATE TABLE events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  ts TEXT NOT NULL,
  level TEXT NOT NULL,
  type TEXT NOT NULL,
  message TEXT NOT NULL,
  payload_json TEXT,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);

CREATE TABLE messages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  session_entry_id TEXT,
  parent_entry_id TEXT,
  ts TEXT NOT NULL,
  role TEXT NOT NULL,
  content TEXT NOT NULL,
  raw_json TEXT,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
```

Recommended indexes:

```sql
CREATE INDEX idx_events_run_id_ts ON events(run_id, ts);
CREATE INDEX idx_messages_run_id_ts ON messages(run_id, ts);
CREATE UNIQUE INDEX idx_messages_run_entry ON messages(run_id, session_entry_id)
  WHERE session_entry_id IS NOT NULL;
```

The `raw_json` column can store the original pi session message entry for debugging. The UI should normally read `role` and `content`; deeper tooling can read the original pi JSONL session file.

### Why Two SQLite DBs?

Keeping input and output separate is one of the most important design decisions.

Benefits:

- The input DB can be mounted read-only at the Docker level.
- The output DB can be inspected without wondering whether input state was modified.
- Run outputs are portable artifacts.
- Multiple runs can reuse the same input DB while producing different output DBs.
- It is easier to implement approval workflows: the agent proposes actions, but another process applies them.

Avoid combining them in v1. A combined database is convenient but weakens the mental model and makes accidental mutation more likely.

## Pi Agent Loop Design

The agent loop is pi-coding-agent running inside the container. We should not create a second agent loop in Go. The host runtime only needs to decide:

- where the input DB is mounted,
- where the output DB is mounted,
- which prompt text to send to pi,
- where pi should write its session JSONL log,
- how to ingest that JSONL log into `messages`,
- how to emit coarse `events` for the UI.

### Agent Config File

The runtime should render an agent config file and mount it read-only into the container.

Example `agent.yaml`:

```yaml
run_id: "run_01JZ..."
input_db: "/data/input.db"
output_db: "/data/output.db"
max_iterations: 12
timeout_seconds: 900
prompt:
  name: "default-coding-agent"
  system: |
    You are a careful coding agent. Read the input database for context.
    Do not mutate the host directly. Write proposed actions into the output database.
  loop: |
    Inspect open tasks and project files. Decide the next useful action.
    Emit exactly one structured action or finish.
model:
  base_url: "http://host.docker.internal:8081/v1"
  model: "gpt-4.1-mini"
  api_key_env: "OPENAI_API_KEY"
policy:
  require_approval_for_actions: true
  allow_network: false
  allowed_tools:
    - query_input_db
    - write_action
    - write_event
```

### Loop Pseudocode

```text
function main():
    cfg = load_yaml("/config/agent.yaml")
    input = open_sqlite_readonly(cfg.input_db)
    output = open_sqlite_readwrite(cfg.output_db)

    write_event(output, cfg.run_id, "info", "agent_started", "Agent loop started")

    context = load_context(input)
    conversation = [
        system_message(cfg.prompt.system),
        user_message(render_initial_user_prompt(context, cfg.prompt.loop)),
    ]

    for iteration in 1..cfg.max_iterations:
        write_event(output, cfg.run_id, "info", "iteration_started", "Starting iteration", {iteration})

        response = call_llm(cfg.model, conversation)
        write_message(output, cfg.run_id, "assistant", response.text)

        decision = parse_agent_response(response.text)

        if decision.type == "finish":
            write_event(output, cfg.run_id, "info", "agent_finished", decision.summary)
            return success

        if decision.type == "action":
            action_id = write_action(output, cfg.run_id, decision.action)
            conversation.append(user_message("Recorded action " + action_id + ". Continue or finish."))
            continue

        if decision.type == "tool_call":
            result = execute_allowed_tool(decision.tool)
            write_tool_call(output, cfg.run_id, decision.tool, result)
            conversation.append(tool_result_message(result))
            continue

        write_event(output, cfg.run_id, "warn", "unrecognized_decision", response.text)
        conversation.append(user_message("Your previous response was not valid. Use the required JSON format."))

    write_event(output, cfg.run_id, "warn", "max_iterations_reached", "Stopping")
    return success
```

### Agent Output Format

The prompt should require the model to output machine-readable JSON for decisions.

Example decision:

```json
{
  "type": "action",
  "action": {
    "action_type": "create_patch",
    "title": "Add README section for container runtime",
    "body": "The README should explain how to run the agent container locally.",
    "payload": {
      "path": "README.md",
      "patch": "... unified diff ..."
    },
    "approval_required": true
  }
}
```

Example finish:

```json
{
  "type": "finish",
  "summary": "I inspected the project context and proposed two documentation actions."
}
```

The v1 runtime should prefer observing pi session output instead of inventing a separate action protocol. If future work needs approvals or world actions, those can be derived from pi messages/tool calls or added as a later table once the dashboard loop is stable.

## Docker Runtime Design

The host runtime starts the agent container. It should use either the Docker CLI first or the Docker Engine API later. For v1, using the Docker CLI from Go is acceptable if we keep it clean and testable behind an interface.

### Container Mounts

The container should see these paths:

```text
/container path       host source                         mode
-------------        -----------                         ----
/data/input.db       absolute path to input SQLite DB     read-only
/data/output.db      absolute path to output SQLite DB    read-write
/session             generated run session directory      read-write
/root/.pi/agent      host pi config/credential directory  read-write by default
/workspace           container working directory          image-local by default
```

For the current prototype we mount the host pi agent folder, usually `~/.pi/agent`, into `/root/.pi/agent` in the container. This carries pi settings, model configuration, auth tokens/keys, MCP configuration, and other pi runtime state into the container. The CLI exposes this as `--pi-home`; it defaults to `~/.pi/agent`. The `--pi-home-readonly` flag can make the mount read-only, but the default is writable for now because pi may update auth/config caches.

Important: do not bake real credentials into source control. The runtime may mount credentials at execution time, and a local developer image may contain credentials during prototyping, but Dockerfiles, examples, and committed files must not include secrets.

Example Docker command for the pi-backed prototype:

```bash
docker run --rm \
  --mount type=bind,src=/abs/path/input.db,dst=/data/input.db,readonly \
  --mount type=bind,src=/abs/path/output.db,dst=/data/output.db \
  --mount type=bind,src=/abs/path/.claw-runs/run_01JZ,dst=/session \
  --mount type=bind,src=$HOME/.pi/agent,dst=/root/.pi/agent \
  claw-pi-agent:latest \
  --print \
  --session /session/session.jsonl \
  "Read /data/input.db for context and complete the requested task."
```

The image is built from `Dockerfile.pi-agent`:

```bash
make docker-build
```

If the model endpoint is outside the container, `--network none` will not work. In that case use a controlled network mode and route model calls through a local proxy:

```bash
docker run --rm \
  --add-host=host.docker.internal:host-gateway \
  --network bridge \
  ...
```

### Runtime Safety Defaults

For v1, use conservative defaults:

- Mount input DB read-only.
- Mount only the output DB file as writable, not the whole project.
- Do not mount the host Docker socket into the agent container.
- Do not mount SSH keys or cloud credentials.
- Pass only the model/proxy credentials needed for this run.
- Prefer `--network none` unless the agent needs LLM/network access from inside the container.
- If network is required, use a proxy and document it.

### Container Status Mapping

The runtime should translate container state into run status:

```text
Docker event / condition      output runs.status
------------------------      ------------------
container created             starting
container running             running
exit code 0                   succeeded
exit code non-zero            failed
runtime cancellation          cancelled
timeout exceeded              timed_out
Docker daemon error           failed
```

## Go Package Layout

Recommended repository layout:

```text
.
├── cmd/
│   └── claw-agent/
│       └── main.go                         # CLI entrypoint and root command wiring
├── internal/
│   ├── api/
│   │   ├── server.go                       # HTTP server setup
│   │   ├── routes.go                       # route registration
│   │   ├── handlers_runs.go                # run lifecycle endpoints
│   │   └── dto.go                          # request/response structs
│   ├── agentconfig/
│   │   ├── config.go                       # AgentConfig struct
│   │   └── render.go                       # render config files
│   ├── docker/
│   │   ├── runner.go                       # DockerRunner interface
│   │   ├── cli_runner.go                   # docker CLI implementation
│   │   └── types.go                        # container options/status
│   ├── runtime/
│   │   ├── service.go                      # StartRun/GetRun/ListRuns orchestration
│   │   ├── types.go                        # RunRequest, Run, Status
│   │   ├── validate.go                     # path/config/schema validation
│   │   └── monitor.go                      # wait for container completion
│   ├── sqlite/
│   │   ├── input_schema.go                 # validate input DB schema
│   │   ├── output_schema.go                # create/migrate output DB schema
│   │   ├── queries.go                      # query helpers
│   │   └── migrations/
│   │       ├── input_v1.sql                # reference schema for fixtures
│   │       └── output_v1.sql               # output schema creation
│   ├── commands/
│   │   ├── root.go                         # Glazed/Cobra root
│   │   ├── run/
│   │   │   ├── root.go                     # `claw-agent run ...` group
│   │   │   ├── start.go                    # start a run
│   │   │   ├── status.go                   # show run status
│   │   │   └── list.go                     # list runs
│   │   └── db/
│   │       ├── root.go                     # `claw-agent db ...` group
│   │       ├── init_output.go              # create output DB
│   │       └── inspect.go                  # inspect events/actions
│   └── version/
│       └── version.go
├── pkg/
│   └── client/
│       └── client.go                       # optional HTTP client library
├── agent/
│   ├── cmd/
│   │   └── agent-loop/
│   │       └── main.go                     # binary that runs inside container
│   └── internal/
│       ├── loop/
│       ├── llm/
│       └── store/
├── Dockerfile.agent                        # builds the container image
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

This layout intentionally separates **host runtime** code from **in-container agent loop** code. They can share types later if useful, but the mental model should stay separate:

- `internal/runtime`: host-side orchestration.
- `internal/docker`: host-side container execution.
- `internal/api`: host-side HTTP API.
- `internal/commands`: host-side CLI.
- `agent/...`: in-container program.

## Go Interfaces and Types

### Runtime Service

The runtime service is the core application API. CLI and HTTP should both call it.

```go
type RunStatus string

const (
    RunStatusStarting  RunStatus = "starting"
    RunStatusRunning   RunStatus = "running"
    RunStatusSucceeded RunStatus = "succeeded"
    RunStatusFailed    RunStatus = "failed"
    RunStatusCancelled RunStatus = "cancelled"
    RunStatusTimedOut  RunStatus = "timed_out"
)

type StartRunRequest struct {
    InputDBPath     string            `json:"input_db_path"`
    OutputDBPath    string            `json:"output_db_path"`
    AgentImage      string            `json:"agent_image"`
    PromptName      string            `json:"prompt_name"`
    SystemPrompt    string            `json:"system_prompt"`
    LoopPrompt      string            `json:"loop_prompt"`
    MaxIterations   int               `json:"max_iterations"`
    TimeoutSeconds  int               `json:"timeout_seconds"`
    ModelBaseURL    string            `json:"model_base_url"`
    ModelName       string            `json:"model_name"`
    Env             map[string]string `json:"env"`
    NetworkMode     string            `json:"network_mode"`
    CPULimit        string            `json:"cpu_limit"`
    MemoryLimit     string            `json:"memory_limit"`
}

type Run struct {
    ID           string    `json:"id"`
    Status       RunStatus `json:"status"`
    InputDBPath  string    `json:"input_db_path"`
    OutputDBPath string    `json:"output_db_path"`
    AgentImage   string    `json:"agent_image"`
    StartedAt    time.Time `json:"started_at"`
    FinishedAt   *time.Time `json:"finished_at,omitempty"`
    Error        string    `json:"error,omitempty"`
}

type Service interface {
    StartRun(ctx context.Context, req StartRunRequest) (*Run, error)
    GetRun(ctx context.Context, id string) (*Run, error)
    ListRuns(ctx context.Context) ([]*Run, error)
    CancelRun(ctx context.Context, id string) error
}
```

### Docker Runner Interface

Hide Docker details behind an interface so tests can fake it.

```go
type ContainerSpec struct {
    Name         string
    Image        string
    Command      []string
    Env          map[string]string
    Mounts       []Mount
    NetworkMode  string
    MemoryLimit  string
    CPULimit     string
    Timeout      time.Duration
}

type Mount struct {
    Source   string
    Target   string
    ReadOnly bool
}

type ContainerResult struct {
    ContainerID string
    ExitCode    int
    Stdout      string
    Stderr      string
    StartedAt   time.Time
    FinishedAt  time.Time
}

type Runner interface {
    Run(ctx context.Context, spec ContainerSpec) (*ContainerResult, error)
}
```

The first implementation can use `exec.CommandContext(ctx, "docker", args...)`. Later, replace it with the Docker Engine SDK if needed.

### Output Store Interface

The runtime needs to create and update output DB rows.

```go
type OutputStore interface {
    Init(ctx context.Context) error
    InsertRun(ctx context.Context, run *Run) error
    UpdateRunStatus(ctx context.Context, id string, status RunStatus, errMsg string) error
    ListEvents(ctx context.Context, runID string, limit int) ([]Event, error)
    ListActions(ctx context.Context, runID string, status string) ([]Action, error)
}
```

## HTTP API Design

The HTTP API wraps the runtime service. It should be boring, explicit, and JSON-only for v1.

### Base URL

```text
http://localhost:8787
```

### Endpoints

#### Health

```http
GET /healthz
```

Response:

```json
{
  "ok": true,
  "version": "dev"
}
```

#### Start Run

```http
POST /v1/runs
Content-Type: application/json
```

Request:

```json
{
  "input_db_path": "/home/user/project-input.db",
  "output_db_path": "/home/user/runs/run-001-output.db",
  "agent_image": "claw-agent:latest",
  "prompt_name": "default-coding-agent",
  "system_prompt": "You are a careful agent...",
  "loop_prompt": "Read tasks and propose actions...",
  "max_iterations": 12,
  "timeout_seconds": 900,
  "model_base_url": "http://host.docker.internal:8081/v1",
  "model_name": "gpt-4.1-mini",
  "network_mode": "bridge",
  "memory_limit": "1g",
  "cpu_limit": "1"
}
```

Response `202 Accepted`:

```json
{
  "id": "run_01JZEXAMPLE",
  "status": "starting",
  "input_db_path": "/home/user/project-input.db",
  "output_db_path": "/home/user/runs/run-001-output.db",
  "agent_image": "claw-agent:latest",
  "started_at": "2026-04-28T21:00:00Z"
}
```

Question for implementation: should `POST /v1/runs` block until the container exits, or return immediately? Recommended v1 behavior: **return immediately** and run the container in a goroutine, because long-running HTTP requests are fragile. Provide a separate endpoint for status.

#### Get Run

```http
GET /v1/runs/{run_id}
```

Response:

```json
{
  "id": "run_01JZEXAMPLE",
  "status": "running",
  "input_db_path": "/home/user/project-input.db",
  "output_db_path": "/home/user/runs/run-001-output.db",
  "agent_image": "claw-agent:latest",
  "started_at": "2026-04-28T21:00:00Z"
}
```

#### List Runs

```http
GET /v1/runs?limit=50
```

Response:

```json
{
  "runs": [
    {
      "id": "run_01JZEXAMPLE",
      "status": "succeeded",
      "started_at": "2026-04-28T21:00:00Z",
      "finished_at": "2026-04-28T21:02:03Z"
    }
  ]
}
```

#### Cancel Run

```http
POST /v1/runs/{run_id}/cancel
```

Response:

```json
{
  "id": "run_01JZEXAMPLE",
  "status": "cancelled"
}
```

#### List Events

```http
GET /v1/runs/{run_id}/events?limit=200
```

Response:

```json
{
  "events": [
    {
      "id": 1,
      "ts": "2026-04-28T21:00:01Z",
      "level": "info",
      "type": "agent_started",
      "message": "Agent loop started",
      "payload": {}
    }
  ]
}
```

#### List Messages

```http
GET /v1/runs/{run_id}/messages?limit=200
```

Response:

```json
{
  "messages": [
    {
      "id": 1,
      "session_entry_id": "a1b2c3d4",
      "ts": "2026-04-28T21:00:31Z",
      "role": "assistant",
      "content": "I inspected the input database and will now summarize the project."
    }
  ]
}
```

### HTTP Handler Pseudocode

```go
func (h *RunsHandler) StartRun(w http.ResponseWriter, r *http.Request) {
    var req runtime.StartRunRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
        return
    }

    run, err := h.Service.StartRun(r.Context(), req)
    if err != nil {
        writeError(w, statusForError(err), "start_run_failed", err.Error())
        return
    }

    writeJSON(w, http.StatusAccepted, run)
}
```

Use only Go's standard `net/http` for v1 unless there is a strong reason to add a router dependency. Go 1.22+ supports useful method/path patterns on `http.ServeMux`.

## Glazed CLI Design

The CLI should be built with Glazed so commands have structured output modes (`json`, `yaml`, tables, fields selection) and consistent flags.

### CLI Shape

```text
claw-agent
  serve                         Start HTTP API server
  run start                     Start a containerized agent run
  run status                    Show one run
  run list                      List known runs
  run events                    Show events for one run
  run messages                  Show dashboard messages for one run
  db init-output                Create or migrate an output DB
  db inspect                    Inspect an output DB directly
  db validate-input             Validate an input DB schema
```

### Root Command Requirements

Follow the Glazed root initialization pattern:

- Root command is Cobra.
- Add Glazed logging section.
- Initialize logging in `PersistentPreRunE`.
- Add help system.
- Build subcommands from Glazed command structs.

Sketch:

```go
func NewRootCommand() (*cobra.Command, error) {
    rootCmd := &cobra.Command{
        Use:   "claw-agent",
        Short: "Run Dockerized Claw agent loops over SQLite inputs",
        PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
            return logging.InitLoggerFromCobra(cmd)
        },
    }

    if err := logging.AddLoggingSectionToRootCommand(rootCmd, "claw-agent"); err != nil {
        return nil, err
    }

    helpSystem := help.NewHelpSystem()
    // Later: doc.AddDocToHelpSystem(helpSystem)
    help_cmd.SetupCobraRootCommand(helpSystem, rootCmd)

    runGroup, err := run.NewCommand()
    if err != nil { return nil, err }
    rootCmd.AddCommand(runGroup)

    dbGroup, err := db.NewCommand()
    if err != nil { return nil, err }
    rootCmd.AddCommand(dbGroup)

    return rootCmd, nil
}
```

### Example Glazed Command: `run start`

Settings:

```go
type StartRunSettings struct {
    InputDBPath    string `glazed:"input-db"`
    OutputDBPath   string `glazed:"output-db"`
    AgentImage     string `glazed:"agent-image"`
    PromptFile     string `glazed:"prompt-file"`
    SystemPrompt   string `glazed:"system-prompt"`
    LoopPrompt     string `glazed:"loop-prompt"`
    MaxIterations  int    `glazed:"max-iterations"`
    TimeoutSeconds int    `glazed:"timeout-seconds"`
    ModelBaseURL   string `glazed:"model-base-url"`
    ModelName      string `glazed:"model-name"`
    NetworkMode    string `glazed:"network-mode"`
    MemoryLimit    string `glazed:"memory-limit"`
    CPULimit       string `glazed:"cpu-limit"`
    Wait           bool   `glazed:"wait"`
}
```

Constructor sketch:

```go
func NewStartCommand(service runtime.Service) (*StartCommand, error) {
    glazedSection, err := settings.NewGlazedSchema()
    if err != nil { return nil, err }

    commandSettingsSection, err := cli.NewCommandSettingsSection()
    if err != nil { return nil, err }

    cmdDesc := cmds.NewCommandDescription(
        "start",
        cmds.WithShort("Start a Dockerized agent run"),
        cmds.WithLong(`
Start a Dockerized Claw agent loop.

The command validates an input read-only SQLite database, creates or opens an output
read-write SQLite database, renders an agent config, and starts a Docker container.

Examples:
  claw-agent run start \
    --input-db ./fixtures/project.db \
    --output-db ./runs/run-001.db \
    --agent-image claw-agent:latest \
    --system-prompt "You are a careful agent" \
    --loop-prompt "Inspect tasks and propose actions" \
    --output json
`),
        cmds.WithFlags(
            fields.New("input-db", fields.TypeString, fields.WithHelp("Path to input SQLite DB mounted read-only"), fields.WithRequired(true)),
            fields.New("output-db", fields.TypeString, fields.WithHelp("Path to output SQLite DB mounted read-write"), fields.WithRequired(true)),
            fields.New("agent-image", fields.TypeString, fields.WithDefault("claw-agent:latest"), fields.WithHelp("Docker image for the in-container agent loop")),
            fields.New("prompt-file", fields.TypeString, fields.WithHelp("Optional YAML/Markdown prompt file")),
            fields.New("system-prompt", fields.TypeString, fields.WithHelp("System prompt text")),
            fields.New("loop-prompt", fields.TypeString, fields.WithHelp("Loop prompt text")),
            fields.New("max-iterations", fields.TypeInteger, fields.WithDefault(12), fields.WithHelp("Maximum agent loop iterations")),
            fields.New("timeout-seconds", fields.TypeInteger, fields.WithDefault(900), fields.WithHelp("Run timeout in seconds")),
            fields.New("model-base-url", fields.TypeString, fields.WithDefault("http://host.docker.internal:8081/v1"), fields.WithHelp("OpenAI-compatible model API base URL")),
            fields.New("model-name", fields.TypeString, fields.WithDefault("gpt-4.1-mini"), fields.WithHelp("Model name")),
            fields.New("network-mode", fields.TypeString, fields.WithDefault("bridge"), fields.WithHelp("Docker network mode: none, bridge, host")),
            fields.New("memory-limit", fields.TypeString, fields.WithDefault("1g"), fields.WithHelp("Docker memory limit")),
            fields.New("cpu-limit", fields.TypeString, fields.WithDefault("1"), fields.WithHelp("Docker CPU limit")),
            fields.New("wait", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Wait for run completion before returning")),
        ),
        cmds.WithSections(glazedSection, commandSettingsSection),
    )

    return &StartCommand{CommandDescription: cmdDesc, Service: service}, nil
}
```

Run implementation sketch:

```go
func (c *StartCommand) RunIntoGlazeProcessor(
    ctx context.Context,
    vals *values.Values,
    gp middlewares.Processor,
) error {
    s := &StartRunSettings{}
    if err := vals.DecodeSectionInto(schema.DefaultSlug, s); err != nil {
        return err
    }

    req := runtime.StartRunRequest{
        InputDBPath:    s.InputDBPath,
        OutputDBPath:   s.OutputDBPath,
        AgentImage:     s.AgentImage,
        SystemPrompt:   s.SystemPrompt,
        LoopPrompt:     s.LoopPrompt,
        MaxIterations:  s.MaxIterations,
        TimeoutSeconds: s.TimeoutSeconds,
        ModelBaseURL:   s.ModelBaseURL,
        ModelName:      s.ModelName,
        NetworkMode:    s.NetworkMode,
        MemoryLimit:    s.MemoryLimit,
        CPULimit:       s.CPULimit,
    }

    run, err := c.Service.StartRun(ctx, req)
    if err != nil {
        return err
    }

    return gp.AddRow(ctx, types.NewRow(
        types.MRP("id", run.ID),
        types.MRP("status", run.Status),
        types.MRP("input_db", run.InputDBPath),
        types.MRP("output_db", run.OutputDBPath),
        types.MRP("agent_image", run.AgentImage),
        types.MRP("started_at", run.StartedAt.Format(time.RFC3339)),
    ))
}
```

### Building Cobra Commands From Glazed Commands

For each Glazed command:

```go
cobraCmd, err := cli.BuildCobraCommandFromCommand(cmd,
    cli.WithParserConfig(cli.CobraParserConfig{
        ShortHelpSections: []string{schema.DefaultSlug},
        MiddlewaresFunc:  cli.CobraCommandDefaultMiddlewares,
    }),
)
```

Important Glazed conventions for the intern:

- Use `fields.New`, not older parameter constructors.
- Use `glazed:"flag-name"` struct tags.
- Decode with `vals.DecodeSectionInto(schema.DefaultSlug, settings)`.
- Add `settings.NewGlazedSchema()` so `--output json`, `--fields`, etc. work.
- Add `cli.NewCommandSettingsSection()` for debugging parsed fields and schemas.
- Do not read Cobra flags directly inside Glazed commands unless absolutely necessary.

## Implementation Plan

### Phase 0: Repository Bootstrap

Goal: create a compilable Go CLI with no runtime behavior yet.

Tasks:

- Create `go.mod`.
- Add dependencies:
  - `github.com/go-go-golems/glazed/pkg/...`
  - SQLite driver, likely `modernc.org/sqlite` for CGO-free builds or `github.com/mattn/go-sqlite3` if CGO is acceptable.
  - `github.com/spf13/cobra` if not already brought through Glazed.
  - `gopkg.in/yaml.v3` for config rendering.
- Create `cmd/claw-agent/main.go`.
- Create `internal/commands/root.go`.
- Add `claw-agent --help` and `claw-agent help`.

Acceptance criteria:

```bash
go run ./cmd/claw-agent --help
go run ./cmd/claw-agent help
```

### Phase 1: SQLite Schemas and Validation

Goal: create and validate input/output DBs.

Tasks:

- Add `internal/sqlite/output_schema.go`.
- Add `internal/sqlite/input_schema.go`.
- Add `db init-output` command.
- Add `db validate-input` command.
- Add test fixtures under `testdata/`.

Pseudocode:

```go
func ValidateInputDB(ctx context.Context, path string) error {
    db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
    if err != nil { return err }
    defer db.Close()

    requiredTables := []string{"metadata", "project", "instructions", "files", "tasks"}
    for _, table := range requiredTables {
        if !tableExists(ctx, db, table) {
            return fmt.Errorf("input DB missing required table %s", table)
        }
    }

    version := getMetadata(ctx, db, "schema_version")
    if version != "1" {
        return fmt.Errorf("unsupported input schema version %q", version)
    }
    return nil
}
```

Acceptance criteria:

```bash
claw-agent db init-output --output-db ./tmp/output.db
claw-agent db validate-input --input-db ./testdata/input-v1.db
```

### Phase 2: Docker Runner

Goal: run a container with correct mounts.

Tasks:

- Implement `internal/docker/runner.go` interface.
- Implement `internal/docker/cli_runner.go` using `exec.CommandContext`.
- Add unit tests that verify generated Docker args.
- Add an integration test gated behind `DOCKER_TESTS=1`.

Docker args builder pseudocode:

```go
func buildDockerArgs(spec ContainerSpec) []string {
    args := []string{"run", "--rm", "--name", spec.Name}

    if spec.NetworkMode != "" {
        args = append(args, "--network", spec.NetworkMode)
    }
    if spec.MemoryLimit != "" {
        args = append(args, "--memory", spec.MemoryLimit)
    }
    if spec.CPULimit != "" {
        args = append(args, "--cpus", spec.CPULimit)
    }

    for k, v := range spec.Env {
        args = append(args, "-e", k+"="+v)
    }

    for _, m := range spec.Mounts {
        mount := "type=bind,src=" + m.Source + ",dst=" + m.Target
        if m.ReadOnly { mount += ",readonly" }
        args = append(args, "--mount", mount)
    }

    args = append(args, spec.Image)
    args = append(args, spec.Command...)
    return args
}
```

Acceptance criteria:

```bash
claw-agent run start \
  --input-db ./testdata/input-v1.db \
  --output-db ./tmp/output.db \
  --agent-image alpine:latest \
  --loop-prompt "test" \
  --wait
```

For the earliest smoke test, the container image can be `alpine` with command `sh -c 'ls -l /data && exit 0'` before the real agent image exists.

### Phase 3: Runtime Service

Goal: implement `StartRun`, `GetRun`, `ListRuns`, and `CancelRun`.

Tasks:

- Generate run IDs.
- Validate absolute paths.
- Initialize output DB.
- Insert `runs` row.
- Render config file in a run temp directory.
- Start Docker through the runner.
- Monitor completion and update status.

StartRun pseudocode:

```go
func (s *Service) StartRun(ctx context.Context, req StartRunRequest) (*Run, error) {
    if err := validateStartRunRequest(req); err != nil {
        return nil, err
    }
    if err := sqlite.ValidateInputDB(ctx, req.InputDBPath); err != nil {
        return nil, err
    }
    if err := sqlite.InitOutputDB(ctx, req.OutputDBPath); err != nil {
        return nil, err
    }

    run := NewRun(req)
    if err := s.Store.InsertRun(ctx, run); err != nil {
        return nil, err
    }

    configPath, err := s.ConfigRenderer.Render(run, req)
    if err != nil {
        s.Store.UpdateRunStatus(ctx, run.ID, RunStatusFailed, err.Error())
        return nil, err
    }

    spec := BuildContainerSpec(run, req, configPath)

    go s.monitorRun(context.Background(), run.ID, spec)

    return run, nil
}
```

Acceptance criteria:

- A run row appears immediately after `StartRun`.
- The status changes when the container exits.
- Errors are recorded in `runs.error`.

### Phase 4: Agent Loop Container

Goal: implement the in-container `agent-loop` binary.

Tasks:

- Create `agent/cmd/agent-loop/main.go`.
- Load `/config/agent.yaml`.
- Open input DB read-only.
- Open output DB read-write.
- Write `agent_started` event.
- Load instructions/tasks/files.
- Call the model endpoint or use a fake model for tests.
- Parse JSON decisions.
- Write actions/events/messages.

For testing without an LLM, implement a fake mode:

```yaml
model:
  provider: "fake"
  fake_response: |
    {"type":"finish","summary":"fake run complete"}
```

Acceptance criteria:

```bash
docker build -f Dockerfile.agent -t claw-agent:latest .
claw-agent run start \
  --input-db ./testdata/input-v1.db \
  --output-db ./tmp/output.db \
  --agent-image claw-agent:latest \
  --system-prompt "You are a test agent" \
  --loop-prompt "Finish immediately" \
  --wait
claw-agent run events --output-db ./tmp/output.db --run-id <id> --output json
```

### Phase 5: HTTP API

Goal: expose the runtime over HTTP.

Tasks:

- Implement `internal/api/server.go`.
- Add routes under `/v1`.
- Add JSON error helpers.
- Add `serve` CLI command.
- Add request logging.
- Add graceful shutdown.

Acceptance criteria:

```bash
claw-agent serve --addr :8787
curl http://localhost:8787/healthz
curl -X POST http://localhost:8787/v1/runs \
  -H 'Content-Type: application/json' \
  -d @examples/start-run.json
```

### Phase 6: Inspection and Developer UX

Goal: make runs easy to inspect.

Tasks:

- `run list`
- `run status`
- `run events`
- `run messages`
- `db inspect`
- Pretty table output defaults.
- JSON output for scripts.

Example:

```bash
claw-agent run actions --output-db ./tmp/output.db --run-id run_01JZ --output table
claw-agent run actions --output-db ./tmp/output.db --run-id run_01JZ --output json | jq '.[]'
```

### Phase 7: Hardening

Goal: make it safe enough for real work.

Tasks:

- Path allowlist for DB files.
- Configurable run directory root.
- Better cancellation: stop container by name or ID.
- Timeouts.
- Secrets handling.
- Network policy.
- Container log capture.
- Output DB locking handling.
- Integration tests.

## Error Handling Guide

A new intern should know the likely failure modes.

### Input DB Missing or Invalid

Symptoms:

- `ValidateInputDB` fails.
- HTTP `POST /v1/runs` returns `400`.

Recommended message:

```text
input DB missing required table instructions
```

### Docker Not Installed or Daemon Not Running

Symptoms:

- `exec: "docker": executable file not found`
- `Cannot connect to the Docker daemon`

HTTP status:

- `500` if the server is misconfigured.
- Potentially `503` if Docker is temporarily unavailable.

### Output DB Locked

SQLite permits multiple readers but only one writer at a time. The agent loop and runtime may both write. Use short transactions and set busy timeout:

```sql
PRAGMA busy_timeout = 5000;
PRAGMA journal_mode = WAL;
```

For v1, the runtime should mostly write before and after the container runs, while the agent writes during the run. If the runtime also tails events, it should read only.

### Container Exits Non-Zero

Record:

- exit code,
- stdout,
- stderr,
- error message,
- final status `failed`.

Also insert an `events` row of type `container_failed`.

## Security and Isolation Notes

This design provides useful isolation, but v1 should not be marketed as a hardened hostile-code sandbox.

### Safer Defaults

- Read-only input DB.
- Dedicated output DB.
- No host project mount by default.
- No Docker socket in container.
- Limited environment variables.
- Optional network disabled.
- CPU and memory limits.

### Still Not Enough For Hostile Agents

Docker alone is not a perfect security boundary. If agents are untrusted or adversarial, later work should consider:

- rootless Docker or Podman,
- gVisor or Firecracker,
- seccomp/AppArmor profiles,
- read-only container root filesystem,
- dropping Linux capabilities,
- no-new-privileges,
- network egress proxy with allowlists,
- separate low-privilege user on the host.

## Testing Strategy

### Unit Tests

- Validate input schema checks.
- Validate output schema creation.
- Validate Docker args builder.
- Validate config rendering.
- Validate HTTP request decoding and response status.
- Validate Glazed command settings decoding.

### Integration Tests

- Create temp input DB.
- Create temp output DB.
- Run fake Docker runner.
- Run real Docker runner if `DOCKER_TESTS=1`.
- Run agent-loop with fake model provider.

### Golden Tests

Use golden files for:

- rendered `agent.yaml`,
- Docker CLI args,
- JSON HTTP responses,
- sample output DB rows.

## Intern Onboarding: How to Understand the System

A new intern should learn the system in this order:

1. **Read this document fully.**
2. **Understand the two-DB model.** Input is immutable; output is the ledger.
3. **Run the CLI help.** Learn the intended user surface.
4. **Inspect the SQLite schemas.** Understand what data crosses the container boundary.
5. **Read the runtime service.** It is the center of the system.
6. **Read the Docker runner.** It is the isolation adapter.
7. **Read the agent loop.** It is intentionally simple and should not control the host.
8. **Run the fake-model smoke test.** Verify everything works without real LLM credentials.
9. **Run an HTTP start request.** Verify the API wraps the same runtime service as CLI.
10. **Inspect output actions.** Understand how proposed world changes are represented.

## Design Decisions

### Decision 1: Start With SQLite Inputs, Not Postgres

The sketch includes Postgres and Projects, but the requested build starts with input RO SQLite and output RW SQLite. This keeps the runtime easy to test and decoupled from upstream systems.

### Decision 2: Separate Host Runtime and Container Agent

The host should start and observe containers. The container should run the agent loop. This prevents accidental circular dependencies and makes testing easier.

### Decision 3: Glazed CLI Calls the Same Service as HTTP

Do not duplicate logic between CLI and HTTP handlers. Both should call `runtime.Service`.

### Decision 4: Agent Writes Proposed Actions, Not Direct Host Mutations

The first version should be safe and auditable. Actions can later be approved and applied by a separate component.

### Decision 5: Docker CLI First, Docker SDK Later

Using the Docker CLI is faster to implement and easier for an intern to debug. Keep it behind an interface so it can be replaced.

## Alternatives Considered

### Single SQLite Database

Rejected for v1 because it blurs input and output boundaries. Read-only mounting becomes harder, and replay/debugging become less clear.

### Agent Directly Edits Project Files

Rejected for v1 because it increases risk. Proposed changes should go into the output action table first.

### Kubernetes Jobs

Rejected for v1 because it adds operational complexity. Docker on one host is enough for the initial implementation.

### Postgres as the Run Ledger

Rejected for v1 because the user asked for RW SQLite output. Postgres can later ingest output DBs.

### Plain Cobra CLI Without Glazed

Rejected because the project should use Glazed commands. Glazed gives structured output, schema printing, fields selection, and consistency with related Go tooling.

## File References

The repository currently contains the docmgr ticket and no implementation files. The following file references are proposed implementation targets:

- `cmd/claw-agent/main.go`: CLI entrypoint.
- `internal/commands/root.go`: Glazed/Cobra root command setup.
- `internal/commands/run/start.go`: `claw-agent run start`.
- `internal/commands/run/status.go`: `claw-agent run status`.
- `internal/commands/run/list.go`: `claw-agent run list`.
- `internal/commands/run/events.go`: `claw-agent run events`.
- `internal/commands/run/messages.go`: `claw-agent run messages`.
- `internal/commands/db/init_output.go`: `claw-agent db init-output`.
- `internal/commands/db/validate_input.go`: `claw-agent db validate-input`.
- `internal/api/server.go`: HTTP server.
- `internal/api/handlers_runs.go`: run lifecycle handlers.
- `internal/runtime/service.go`: orchestration logic.
- `internal/docker/cli_runner.go`: Docker CLI implementation.
- `internal/sqlite/input_schema.go`: input DB validation.
- `internal/sqlite/output_schema.go`: output DB creation/migration.
- `agent/cmd/agent-loop/main.go`: in-container agent entrypoint.
- `Dockerfile.agent`: builds the agent image.
- `testdata/input-v1.db`: fixture input DB.
- `examples/start-run.json`: sample HTTP request.

## Open Questions

These should be answered before or during implementation:

1. Should the first agent-loop binary be in the same Go module as the host runtime, or split into a separate module later?
2. Which SQLite driver should be used: CGO-free `modernc.org/sqlite` or CGO-based `github.com/mattn/go-sqlite3`?
3. Should `POST /v1/runs` always be asynchronous, or should it support a `wait=true` mode?
4. Should output DBs be per run only, or can one output DB contain many runs?
5. Which pi invocation mode should be the default in Docker: print mode, JSON mode, RPC mode, or SDK wrapper?
6. Should network default to `none` and require explicit enablement, or default to `bridge` so pi can reach model providers?
7. How should pi credentials and subscription state be passed into the container without leaking host secrets?
8. Should action execution be added later, or should the runtime remain a dashboard-only observer around pi?

## References

- Ticket index: `ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/index.md`
- Image analysis doc: `ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/analysis/01-image-analysis-and-discovery-questions.md`
- This design doc: `ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/design-doc/01-agent-container-runtime-design-and-implementation-guide.md`
- Glazed command authoring skill: `/home/manuel/.pi/agent/skills/glazed-command-authoring/SKILL.md`
- reMarkable upload skill: `/home/manuel/.pi/agent/skills/remarkable-upload/SKILL.md`
