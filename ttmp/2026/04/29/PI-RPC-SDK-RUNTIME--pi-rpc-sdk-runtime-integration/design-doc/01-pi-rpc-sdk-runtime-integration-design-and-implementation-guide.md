---
Title: Pi RPC SDK Runtime Integration Design and Implementation Guide
Ticket: PI-RPC-SDK-RUNTIME
Status: active
Topics:
    - pi
    - agents
    - rpc
    - sdk
    - streaming
    - containers
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go:Current Docker CLI-print orchestration to replace or extend
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/store/store.go:Current runs/events/messages output database schema
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/api/server.go:Current HTTP API and dashboard polling implementation
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/Dockerfile.pi-agent:Current pinned pi container image
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/DEVCTL.md:Current devctl startup workflow
ExternalSources:
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/sdk.md
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/rpc.md
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/examples/sdk/README.md
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/examples/sdk/12-full-control.ts
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/examples/sdk/13-session-runtime.ts
Summary: "Design and implementation guide for replacing the current pi --print Docker run with a managed pi RPC/SDK worker that streams events, tool progress, queue state, and session lifecycle into the Go dashboard runtime."
LastUpdated: 2026-04-29T14:15:00-04:00
WhatFor: "Use this to guide implementation of a better-managed pi integration with live event streaming and explicit control of sessions, prompts, aborts, steering, and state polling."
WhenToUse: "Read before changing the current Go runtime away from one-shot pi --print execution toward pi RPC mode or a Node SDK worker."
---

# Pi RPC SDK Runtime Integration Design and Implementation Guide

## Executive Summary

The current Claw agent runtime works: a Go server starts a Docker container, runs `pi --print --session ... <prompt>`, streams process stdout/stderr into SQLite messages, waits for pi to finish, and then ingests the pi JSONL session log into the dashboard database. This is a good prototype because it is simple, but it is not the right long-term control plane for a web dashboard.

The next step is to integrate with pi through **RPC mode** or the **TypeScript SDK** so the Go runtime can receive structured events while the agent is still running. Instead of treating pi as an opaque command that emits stdout and writes a session file at the end, the runtime should manage a live pi process or worker and stream first-class pi events into the dashboard:

- `agent_start` / `agent_end`
- `turn_start` / `turn_end`
- `message_start` / `message_update` / `message_end`
- `tool_execution_start` / `tool_execution_update` / `tool_execution_end`
- `queue_update`
- `compaction_start` / `compaction_end`
- `auto_retry_start` / `auto_retry_end`
- `extension_ui_request` and `extension_ui_response`

This document explains the current state, the pi RPC and SDK APIs, the proposed architecture, database changes, HTTP/WebSocket/SSE API changes, implementation phases, pseudocode, diagrams, and review instructions. It is written for a new intern who needs to understand both why the change matters and how to implement it safely.

Recommended implementation path:

1. **Phase 1: implement pi RPC subprocess integration inside the container.**
   - Keep the Go runtime as the main server.
   - Start `pi --mode rpc` instead of `pi --print`.
   - Send JSON commands to pi stdin.
   - Read JSON events/responses from pi stdout.
   - Store structured events/messages/tool updates in SQLite as they arrive.
   - Expose live events to the browser through polling first, then Server-Sent Events or WebSocket.

2. **Phase 2: optionally introduce a Node SDK worker.**
   - Use `createAgentSessionRuntime()` and `AgentSession` directly.
   - Expose a small local JSON protocol between Go and the worker.
   - This gives type-safe direct control and avoids subprocess RPC limitations, but it adds another service boundary and build artifact.

The reason to do RPC first is pragmatic: the current backend is Go, and RPC mode is explicitly designed for language-agnostic subprocess integration. The SDK should be used when we want a custom Node process that owns deeper pi lifecycle logic.

## Current System Context

The current repo implements a Go service called `claw-agent`. It has:

- a Docker image containing pinned pi packages,
- a Go runtime that launches Docker,
- an output SQLite database,
- an HTTP API,
- a simple browser dashboard,
- a devctl startup workflow.

Current key files:

```text
cmd/claw-agent/main.go                         CLI entrypoint
internal/commands/root.go                      Glazed/Cobra command wiring
internal/runtime/runtime.go                    Current Docker/pi orchestration
internal/store/store.go                        SQLite store: runs/events/messages
internal/session/ingest.go                     pi JSONL session log ingestion
internal/api/server.go                         HTTP API and dashboard
Dockerfile.pi-agent                            Pinned pi container image
Makefile                                       build/test/docker-build targets
.devctl.yaml                                   devctl plugin wiring
scripts/devctl-plugin.py                       devctl validation/build/launch plugin
DEVCTL.md                                      devctl workflow docs
```

Current run flow:

```text
Browser / CLI
    |
    v
Go HTTP API / Glazed CLI
    |
    v
internal/runtime.StartRun
    |
    v
Docker container starts pi --print
    |
    +--> stdout/stderr streamed into messages as process_stdout/process_stderr
    |
    +--> pi writes JSONL session file under /session/session.jsonl
    |
    v
Container exits
    |
    v
Go ingests JSONL session file into messages
    |
    v
Dashboard polls SQLite messages/events
```

This flow is fine for one-shot smoke tests. It is weak for live management because the Go server only gets true structured pi events after the run finishes.

## Problem Statement

The current `pi --print` integration has five problems.

### Problem 1: Structured events arrive too late

`pi --print` writes a session JSONL file, but our runtime ingests it after the command exits. The dashboard can show process stdout/stderr while the run is active, but not structured assistant deltas, turn boundaries, tool execution start/end, queue updates, compaction, or retry events.

### Problem 2: stdout is too coarse

Process stdout is not an API contract. It may include final answer text, npm noise, extension logs, warnings, or formatting intended for humans. The UI needs structured event types, not just lines of text.

### Problem 3: control commands are awkward

With `pi --print`, it is hard to steer, follow up, abort, switch models, query state, get messages, or handle extension UI requests while a run is active. The only control mechanism is process termination.

### Problem 4: session lifecycle is indirect

The current system stores `session_path` and later ingests it. It cannot ask the running pi process for current state, queue length, context usage, available commands, or live session stats.

### Problem 5: browser UX cannot become truly live

Polling SQLite rows works, but it is only as live as the rows we insert. If the runtime receives structured pi events as they occur, we can provide a much better dashboard:

- live assistant token deltas,
- live tool-call progress,
- abort button,
- steer/follow-up input,
- model/thinking state,
- pending queues,
- extension confirmations,
- compaction/retry status.

## Goals

The new integration should:

- run pi in a long-enough-lived managed mode,
- send prompts programmatically,
- receive structured events while the agent is running,
- store enough event data in SQLite for replay and dashboard polling,
- support live browser streaming through SSE or WebSockets,
- allow control commands such as abort, steer, follow-up, get state, get messages,
- keep Docker isolation and mounted pi credentials/config,
- keep the Go server as the primary HTTP API for now,
- preserve the existing `runs`, `events`, and `messages` database mental model,
- make migration incremental so the current `--print` mode can remain as fallback during development.

## Non-Goals

The first RPC/SDK integration should not:

- rewrite the entire dashboard as a complex SPA,
- implement a custom LLM/tool loop outside pi,
- duplicate pi's session tree implementation,
- replace pi's auth/model/settings logic,
- build Kubernetes or multi-host orchestration,
- solve hostile sandbox security,
- implement all extension UI widgets perfectly on day one.

## Glossary

- **pi print mode**: `pi --print`, a non-interactive one-shot mode that processes prompts and exits.
- **pi RPC mode**: `pi --mode rpc`, a JSONL protocol over stdin/stdout for commands, responses, and events.
- **pi SDK**: TypeScript API from `@mariozechner/pi-coding-agent`, including `createAgentSession()`, `createAgentSessionRuntime()`, and `AgentSession`.
- **AgentSession**: SDK object that owns prompt execution, messages, model state, event subscriptions, queueing, compaction, and abort.
- **AgentSessionRuntime**: SDK object that can replace the active session for new-session, switch-session, fork, clone, and import flows.
- **Run**: A Claw-managed execution instance mapped to one pi session/process.
- **Worker**: A long-running process that owns pi RPC or SDK state for one or more runs.
- **Event**: A structured pi lifecycle update, tool update, message update, or runtime status notification.
- **Message**: A user/assistant/tool/process message suitable for displaying in the dashboard.
- **Control command**: An API request that changes a running session, such as prompt, steer, follow-up, abort, set model, or extension UI response.

## Pi Integration Options

There are three possible integration levels.

### Option A: Current print mode

```bash
pi --print --session /session/session.jsonl "prompt"
```

Pros:

- simple,
- already implemented,
- easy to debug manually,
- pi writes normal session logs.

Cons:

- no structured live events,
- poor control while running,
- session ingestion happens after completion,
- stdout is not a stable event API.

Use only as fallback while building RPC/SDK.

### Option B: RPC mode as subprocess

```bash
pi --mode rpc --session-dir /session
```

Go starts the process, writes commands as JSON lines to stdin, and reads responses/events from stdout.

Pros:

- language-agnostic and Go-friendly,
- built for subprocess integration,
- structured JSON events,
- supports prompt/steer/follow_up/abort/state/model/session commands,
- keeps process isolation,
- easier incremental migration from current Docker run.

Cons:

- still a subprocess protocol,
- requires careful JSONL framing,
- extension UI sub-protocol must be implemented,
- subscriptions/state are through events and commands, not direct objects.

Recommended first implementation.

### Option C: Node SDK worker

A custom Node/TypeScript process imports `@mariozechner/pi-coding-agent` and uses:

```typescript
createAgentSession()
createAgentSessionRuntime()
session.subscribe(...)
session.prompt(...)
session.abort()
runtime.newSession()
runtime.switchSession(...)
```

Pros:

- direct typed access to `AgentSession`,
- direct event subscription,
- direct session state access,
- easier custom tools/resource loaders,
- can implement richer worker protocol than generic RPC.

Cons:

- adds a TypeScript service we must build/package,
- Go still needs a protocol to talk to the Node worker,
- more code to own,
- harder than RPC as a first step.

Recommended second phase if RPC mode becomes limiting.

## Recommended Architecture

### Phase 1 Architecture: Go + Docker + pi RPC

```text
+---------------------------+        HTTP/SSE/WebSocket        +-------------------+
| Browser Dashboard         | <------------------------------> | Go API Server     |
|                           |                                  |                   |
| - run list                |                                  | internal/api      |
| - live transcript         |                                  | internal/runtime  |
| - tool progress           |                                  | internal/store    |
| - abort/steer/follow-up   |                                  +---------+---------+
+---------------------------+                                            |
                                                                         |
                                                                         | docker run
                                                                         v
                                                          +------------------------------+
                                                          | claw-pi-agent container      |
                                                          |                              |
                                                          | /data/input.db      RO       |
                                                          | /data/output.db     RW       |
                                                          | /session            RW       |
                                                          | /root/.pi/agent     mounted  |
                                                          |                              |
                                                          | pi --mode rpc                |
                                                          +---------------+--------------+
                                                                          ^
                                                                          |
                                                    stdin JSON commands    | stdout JSON events/responses
                                                                          |
                                                          +---------------+--------------+
                                                          | Go RPC client/adapter        |
                                                          +------------------------------+
```

In this architecture the Go runtime owns a `RunSupervisor` for each active run. The supervisor starts the Docker container with `pi --mode rpc`, then keeps two goroutines alive:

- a writer goroutine that sends JSON commands to pi stdin,
- a reader goroutine that parses JSON events/responses from pi stdout.

The reader converts pi events into SQLite rows and forwards them to any browser subscribers.

### Phase 2 Architecture: Go + Docker + Node SDK Worker

```text
+------------------+      HTTP/SSE/WS      +------------------+
| Browser          | <-------------------> | Go API Server    |
+------------------+                       +--------+---------+
                                                   |
                                                   | local JSON protocol
                                                   v
                                       +------------------------+
                                       | Node SDK Worker        |
                                       |                        |
                                       | createAgentSession()   |
                                       | session.subscribe()    |
                                       | session.prompt()       |
                                       | session.abort()        |
                                       +-----------+------------+
                                                   |
                                                   | inside Docker container
                                                   v
                                      mounted input/output/session/pi home
```

This is a better long-term shape if we want to own custom resource loading, custom tools, or a richer worker protocol. It is not necessary for the first structured streaming milestone.

## RPC Protocol Summary

Pi RPC mode starts with:

```bash
pi --mode rpc [options]
```

Commands are JSON objects sent to stdin, one per line. Responses and events are JSON objects emitted on stdout, one per line.

Important framing rule from pi docs:

- split records on `\n` only,
- strip optional trailing `\r`,
- do not use line readers that split on Unicode separators,
- every stdout line is JSON.

### Core Commands We Need

#### prompt

```json
{"id":"req-1","type":"prompt","message":"Inspect /data/input.db and summarize it."}
```

Response after acceptance:

```json
{"id":"req-1","type":"response","command":"prompt","success":true}
```

Events continue asynchronously.

#### steer

```json
{"id":"req-2","type":"steer","message":"Stop exploring and summarize now."}
```

#### follow_up

```json
{"id":"req-3","type":"follow_up","message":"After you finish, list assumptions."}
```

#### abort

```json
{"id":"req-4","type":"abort"}
```

#### get_state

```json
{"id":"req-5","type":"get_state"}
```

Returns model, thinking level, streaming state, session path, queue count, compaction state, and more.

#### get_messages

```json
{"id":"req-6","type":"get_messages"}
```

Returns the current `AgentMessage[]`.

#### get_session_stats

```json
{"id":"req-7","type":"get_session_stats"}
```

Returns token usage, cost, context usage, message/tool counts, and session file.

#### set_model

```json
{"id":"req-8","type":"set_model","provider":"openai-codex","modelId":"gpt-5.5"}
```

#### set_thinking_level

```json
{"id":"req-9","type":"set_thinking_level","level":"medium"}
```

### Core Events We Need

#### message_update

```json
{
  "type": "message_update",
  "message": { "role": "assistant", "content": [ ... ] },
  "assistantMessageEvent": {
    "type": "text_delta",
    "contentIndex": 0,
    "delta": "hello"
  }
}
```

Use this for live assistant text streaming.

#### tool_execution_start

```json
{
  "type": "tool_execution_start",
  "toolCallId": "call_abc123",
  "toolName": "bash",
  "args": { "command": "sqlite3 /data/input.db ..." }
}
```

#### tool_execution_update

```json
{
  "type": "tool_execution_update",
  "toolCallId": "call_abc123",
  "toolName": "bash",
  "partialResult": {
    "content": [{ "type": "text", "text": "partial output so far" }]
  }
}
```

The update contains accumulated output so the UI can replace its display.

#### tool_execution_end

```json
{
  "type": "tool_execution_end",
  "toolCallId": "call_abc123",
  "toolName": "bash",
  "result": { "content": [ ... ] },
  "isError": false
}
```

#### agent_end

```json
{
  "type": "agent_end",
  "messages": [ ... ]
}
```

Use this to mark the run finished and reconcile stored messages.

#### extension_ui_request

```json
{
  "type": "extension_ui_request",
  "id": "uuid-1",
  "method": "confirm",
  "title": "Allow dangerous command?",
  "message": "...",
  "timeout": 10000
}
```

The dashboard must eventually respond:

```json
{"type":"extension_ui_response","id":"uuid-1","confirmed":true}
```

This is important if extensions request confirmation or input.

## SDK Summary

The SDK provides direct TypeScript APIs. A minimal session:

```typescript
import { AuthStorage, createAgentSession, ModelRegistry, SessionManager } from "@mariozechner/pi-coding-agent";

const authStorage = AuthStorage.create();
const modelRegistry = ModelRegistry.create(authStorage);

const { session } = await createAgentSession({
  sessionManager: SessionManager.inMemory(),
  authStorage,
  modelRegistry,
});

session.subscribe((event) => {
  if (event.type === "message_update" && event.assistantMessageEvent.type === "text_delta") {
    process.stdout.write(event.assistantMessageEvent.delta);
  }
});

await session.prompt("What files are in the current directory?");
```

The direct SDK is best if a Node worker owns the pi runtime. The Go server should not try to embed TypeScript directly. Instead, it should talk to a Node worker over one of:

- stdin/stdout JSONL,
- HTTP on localhost inside the container,
- Unix socket,
- WebSocket.

For runtime-backed session replacement, the SDK example uses:

```typescript
createAgentSessionRuntime()
createAgentSessionServices()
createAgentSessionFromServices()
SessionManager.create(process.cwd())
```

Important SDK detail: when `AgentSessionRuntime` replaces the active session, existing event subscriptions are bound to the old session. The worker must unsubscribe and re-subscribe after `newSession()`, `switchSession()`, `fork()`, or `clone()`.

## Proposed Go Package Changes

Current `internal/runtime/runtime.go` mixes Docker process construction, stdout/stderr streaming, session ingestion, and status management. For RPC/SDK, split it into smaller adapters.

Recommended layout:

```text
internal/runtime/
  service.go                 StartRun/GetRun/ListRuns orchestration
  supervisor.go              active run lifecycle and cancellation
  types.go                   StartRequest, RunStatus, control request types
  docker.go                  Docker command construction

internal/pi/
  rpc_client.go              JSONL client for pi --mode rpc
  rpc_types.go               typed command/response/event structs or RawMessage wrappers
  event_mapper.go            pi event -> store rows/dashboard events
  sdk_worker_protocol.go     future Go<->Node worker protocol types

internal/store/
  store.go                   existing store
  migrations.go              schema creation/migration

internal/api/
  server.go                  existing HTTP server
  handlers_runs.go           start/list/get runs
  handlers_control.go        prompt/steer/follow-up/abort/state endpoints
  handlers_stream.go         SSE/WebSocket event streaming
```

The intern should not attempt a huge rewrite in one commit. First extract an interface while keeping print mode working.

## Database Design Changes

The current DB has `runs`, `events`, and `messages`. Keep that, but add enough columns/tables to represent live RPC events.

### Keep existing tables

```sql
runs(id, input_db_path, output_db_path, session_path, agent_image, status, started_at, finished_at, error)
events(id, run_id, ts, level, type, message, payload_json)
messages(id, run_id, session_entry_id, parent_entry_id, ts, role, content, raw_json)
```

### Add rpc_events table

This stores raw pi events exactly as received. It gives us replay/debuggability even when our derived `messages` rows are imperfect.

```sql
CREATE TABLE rpc_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  ts TEXT NOT NULL,
  event_type TEXT NOT NULL,
  correlation_id TEXT,
  raw_json TEXT NOT NULL,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);

CREATE INDEX idx_rpc_events_run_id_id ON rpc_events(run_id, id);
CREATE INDEX idx_rpc_events_run_id_type ON rpc_events(run_id, event_type);
```

### Add tool_executions table

This supports a dashboard panel for active tool calls.

```sql
CREATE TABLE tool_executions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  tool_call_id TEXT NOT NULL,
  tool_name TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  finished_at TEXT,
  args_json TEXT,
  partial_result_json TEXT,
  result_json TEXT,
  is_error INTEGER NOT NULL DEFAULT 0,
  FOREIGN KEY(run_id) REFERENCES runs(id),
  UNIQUE(run_id, tool_call_id)
);
```

Statuses:

- `running`
- `succeeded`
- `failed`
- `aborted`

### Add stream_chunks table or derive from events?

For text deltas, there are two options:

1. Store every `message_update` as raw RPC event only and update a single assistant message row.
2. Store deltas separately for replay.

Recommended v1: store raw RPC events and maintain a derived `messages` row for UI display. Avoid a separate `stream_chunks` table unless replay fidelity becomes important.

### Add extension_ui_requests table

```sql
CREATE TABLE extension_ui_requests (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  method TEXT NOT NULL,
  title TEXT,
  message TEXT,
  status TEXT NOT NULL,
  request_json TEXT NOT NULL,
  response_json TEXT,
  created_at TEXT NOT NULL,
  responded_at TEXT,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
```

Statuses:

- `pending`
- `answered`
- `cancelled`
- `timed_out`

## HTTP API Design

Keep the existing endpoints, add control endpoints.

### Existing endpoints

```http
GET  /healthz
POST /v1/runs
GET  /v1/runs
GET  /v1/runs/{run_id}
GET  /v1/runs/{run_id}/events
GET  /v1/runs/{run_id}/messages
```

### New control endpoints

#### Prompt

```http
POST /v1/runs/{run_id}/prompt
Content-Type: application/json

{
  "message": "Inspect /data/input.db and summarize tasks.",
  "streaming_behavior": "steer"
}
```

Maps to RPC:

```json
{"type":"prompt","message":"...","streamingBehavior":"steer"}
```

#### Steer

```http
POST /v1/runs/{run_id}/steer

{
  "message": "Stop exploring and summarize now."
}
```

#### Follow up

```http
POST /v1/runs/{run_id}/follow-up

{
  "message": "After finishing, list assumptions."
}
```

#### Abort

```http
POST /v1/runs/{run_id}/abort
```

#### State

```http
GET /v1/runs/{run_id}/state
```

Should return the last cached state plus optionally issue `get_state` to the live RPC process.

#### Session stats

```http
GET /v1/runs/{run_id}/stats
```

#### Tool executions

```http
GET /v1/runs/{run_id}/tools
```

#### Extension UI response

```http
POST /v1/runs/{run_id}/extension-ui/{request_id}/response

{
  "confirmed": true
}
```

Maps to RPC:

```json
{"type":"extension_ui_response","id":"uuid-1","confirmed":true}
```

### Streaming endpoint

Polling works, but a live dashboard should use SSE first because it is simpler than WebSockets and fits server-to-browser event streams.

```http
GET /v1/runs/{run_id}/stream
Accept: text/event-stream
```

Example SSE frames:

```text
event: rpc_event
data: {"id":123,"type":"message_update",...}


event: message
data: {"id":45,"role":"assistant","content":"hello"}


event: tool_update
data: {"tool_call_id":"call_abc","status":"running"}
```

Use WebSocket later if the browser needs bidirectional low-latency control over the same connection. For v1, POST endpoints are enough for control and SSE is enough for live updates.

## Runtime Control Model

The Go server should maintain an in-memory map of active run supervisors:

```go
type RuntimeService struct {
    store *store.StoreFactory
    supervisors map[string]*RunSupervisor
    mu sync.RWMutex
}

type RunSupervisor struct {
    RunID string
    OutputDB string
    Client PiClient
    Done chan struct{}
    Err error
}
```

The `PiClient` interface hides whether we are using RPC subprocess or SDK worker:

```go
type PiClient interface {
    Start(ctx context.Context) error
    Send(ctx context.Context, cmd PiCommand) error
    Events() <-chan PiEvent
    Responses() <-chan PiResponse
    Abort(ctx context.Context) error
    Close() error
}
```

RPC implementation:

```go
type RPCClient struct {
    cmd *exec.Cmd
    stdin io.WriteCloser
    stdout io.ReadCloser
    stderr io.ReadCloser
    events chan PiEvent
    responses chan PiResponse
}
```

SDK worker implementation later:

```go
type SDKWorkerClient struct {
    cmd *exec.Cmd // node worker.js
    conn WorkerProtocol
}
```

## RPC Client Pseudocode

### Start process

```go
func (c *RPCClient) Start(ctx context.Context) error {
    cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
        "--mount", "type=bind,src="+inputDB+",dst=/data/input.db,readonly",
        "--mount", "type=bind,src="+outputDB+",dst=/data/output.db",
        "--mount", "type=bind,src="+sessionDir+",dst=/session",
        "--mount", "type=bind,src="+piHome+",dst=/root/.pi/agent",
        image,
        "--mode", "rpc",
        "--session-dir", "/session",
    )

    stdin, err := cmd.StdinPipe()
    stdout, err := cmd.StdoutPipe()
    stderr, err := cmd.StderrPipe()

    c.stdin = stdin
    c.stdout = stdout
    c.stderr = stderr

    if err := cmd.Start(); err != nil { return err }

    go c.readStdoutJSONL()
    go c.readStderrLogs()
    go c.waitForExit()
    return nil
}
```

### Send command

```go
func (c *RPCClient) Send(ctx context.Context, cmd RPCCommand) error {
    b, err := json.Marshal(cmd)
    if err != nil { return err }
    b = append(b, '\n')
    _, err = c.stdin.Write(b)
    return err
}
```

### Read JSONL

Do not use a scanner with too-small buffer. Pi events can contain large messages/tool results.

```go
func (c *RPCClient) readStdoutJSONL() {
    reader := bufio.ReaderSize(c.stdout, 1024*1024)
    for {
        line, err := reader.ReadBytes('\n')
        if len(line) > 0 {
            line = bytes.TrimSuffix(line, []byte("\n"))
            line = bytes.TrimSuffix(line, []byte("\r"))
            c.handleFrame(line)
        }
        if err != nil {
            if err != io.EOF { c.emitError(err) }
            return
        }
    }
}
```

### Classify frame

```go
func (c *RPCClient) handleFrame(line []byte) {
    var base struct {
        Type string `json:"type"`
        ID string `json:"id"`
        Command string `json:"command"`
    }
    if err := json.Unmarshal(line, &base); err != nil {
        c.events <- PiEvent{Type: "protocol_error", Raw: line}
        return
    }

    if base.Type == "response" {
        c.responses <- PiResponse{ID: base.ID, Command: base.Command, Raw: line}
        return
    }

    c.events <- PiEvent{Type: base.Type, Raw: line}
}
```

## Event Mapping Design

The event mapper turns raw pi frames into database rows and dashboard updates.

### Always store raw events

For every non-response frame from pi stdout:

```sql
INSERT INTO rpc_events(run_id, ts, event_type, correlation_id, raw_json)
VALUES (?, now, event.type, event.id or toolCallId, raw_json)
```

### Map lifecycle events to events table

```text
agent_start        -> events: info agent_start "Agent started"
agent_end          -> events: info agent_end "Agent finished"
turn_start         -> events: debug turn_start "Turn started"
turn_end           -> events: debug turn_end "Turn ended"
compaction_start   -> events: info compaction_start
compaction_end     -> events: info/warn compaction_end
extension_error    -> events: error extension_error
```

### Map assistant deltas to messages table

Maintain an in-memory active assistant buffer per run:

```go
type ActiveMessageBuffer struct {
    MessageKey string
    Role string
    Text strings.Builder
    RawLatest json.RawMessage
    DBMessageID int64
}
```

For `message_update` with `text_delta`:

- append `delta` to buffer,
- upsert/update a `messages` row for current assistant message,
- broadcast a `message_delta` to SSE clients.

For `message_end`:

- normalize full message content,
- update the final row,
- clear active buffer.

### Map tool events to tool_executions table

```text
tool_execution_start  -> insert/upsert status=running
tool_execution_update -> update partial_result_json and updated_at
tool_execution_end    -> update status=succeeded/failed, result_json, finished_at
```

Also emit human-readable messages for dashboard transcript, for example:

```text
[tool bash started] sqlite3 /data/input.db ...
[tool bash output] server-default-db
[tool bash finished]
```

But keep raw structured tool info in `tool_executions`.

### Map extension UI requests

For `extension_ui_request`:

- insert into `extension_ui_requests`,
- emit event `extension_ui_request`,
- dashboard shows a modal/card.

When browser responds:

- update row status,
- send `extension_ui_response` command to pi stdin.

## Worker Lifecycle

### One process per run

Start with one pi RPC process per run. This matches the current one-container-per-run mental model.

Pros:

- simple isolation,
- easy cleanup,
- clear run boundaries,
- one SQLite run row maps to one pi process.

Cons:

- startup still costs Docker + Node + pi initialization,
- multiple concurrent runs need multiple containers.

### Long-lived pool later

A later optimization could keep a worker container alive and create new sessions inside it using RPC `new_session` or SDK runtime `newSession()`. That would reduce startup time but adds complexity around cleanup and resource isolation.

Recommended: one process per run for RPC v1, then evaluate long-lived workers after event streaming works.

## Docker Command Changes

Current Docker command ends with:

```text
claw-pi-agent:latest --print --session /session/session.jsonl <prompt>
```

RPC command should end with:

```text
claw-pi-agent:latest --mode rpc --session-dir /session
```

Then the Go runtime sends:

```json
{"id":"start-1","type":"prompt","message":"..."}
```

to stdin.

### Important Docker image detail

`Dockerfile.pi-agent` currently uses:

```dockerfile
ENTRYPOINT ["pi"]
```

That means Docker args after the image are pi arguments. So the final command is:

```bash
docker run ... claw-pi-agent:latest --mode rpc --session-dir /session
```

not:

```bash
docker run ... claw-pi-agent:latest pi --mode rpc
```

The intern should be careful not to accidentally pass an extra `pi` argument.

## Browser Dashboard Changes

The dashboard should evolve from a polling transcript into a live control panel.

### Current panels

- Start run
- Runs list
- Events
- Messages

### New panels

#### Run header

Show:

- run ID,
- status,
- model/provider,
- thinking level,
- session file,
- token/cost summary,
- queue count,
- active/idle state.

#### Live transcript

Show:

- user messages,
- assistant streaming text,
- thinking blocks collapsed by default,
- tool calls inline,
- tool results collapsed/expandable.

#### Tool execution panel

Show active and completed tools:

```text
bash        running     sqlite3 /data/input.db ...
read        succeeded   /data/input.db metadata
```

For each tool call:

- args,
- partial output,
- final result,
- error state.

#### Control bar

Buttons/inputs:

- Abort
- Steer
- Follow-up
- Prompt again
- Refresh state
- Compact

#### Extension UI panel

When pi emits `extension_ui_request`, show:

- confirm dialog,
- select dropdown,
- input field,
- editor field,
- notification card.

## Implementation Plan

### Phase 0: keep current system stable

Before starting, ensure current devctl system is working:

```bash
devctl up --force --timeout 900s
devctl status
curl http://127.0.0.1:8787/healthz
```

Do not remove print mode until RPC smoke tests are green.

### Phase 1: add RPC client package

Files:

```text
internal/pi/rpc_client.go
internal/pi/rpc_types.go
internal/pi/jsonl.go
```

Tasks:

- define `RPCClient`,
- start process with stdin/stdout/stderr pipes,
- implement JSONL reader with `ReadBytes('\n')`,
- classify responses vs events,
- expose channels,
- support sending commands with unique IDs,
- write unit tests with fake stdin/stdout pipes.

Acceptance criteria:

- can spawn a local command that echoes JSONL and parse frames,
- malformed JSON becomes a protocol error event,
- large JSON lines do not fail due to scanner limits.

### Phase 2: add RunSupervisor

Files:

```text
internal/runtime/supervisor.go
internal/runtime/service.go
```

Tasks:

- maintain active supervisor map,
- start Docker RPC client per run,
- send initial prompt after RPC starts,
- update run status,
- handle process exit,
- abort process on request,
- cleanup active map.

Acceptance criteria:

- `POST /v1/runs` starts RPC mode run,
- run status transitions starting -> running -> succeeded/failed,
- `POST /v1/runs/{id}/abort` aborts an active run.

### Phase 3: event persistence

Files:

```text
internal/store/migrations.go
internal/store/rpc_events.go
internal/store/tool_executions.go
internal/pi/event_mapper.go
```

Tasks:

- add tables `rpc_events`, `tool_executions`, `extension_ui_requests`,
- store every raw RPC event,
- map lifecycle events to `events`,
- map message deltas to `messages`,
- map tool events to `tool_executions`.

Acceptance criteria:

- live assistant text appears before run completion,
- active tool output updates while tool runs,
- final session messages match pi state from `get_messages`.

### Phase 4: HTTP control endpoints

Files:

```text
internal/api/handlers_control.go
internal/api/handlers_stream.go
```

Tasks:

- add prompt/steer/follow-up/abort endpoints,
- add state/stats endpoints,
- add tools endpoint,
- add extension UI response endpoint.

Acceptance criteria:

- dashboard can abort a running prompt,
- dashboard can queue follow-up while agent runs,
- `GET /state` returns model/thinking/session state.

### Phase 5: SSE streaming

Tasks:

- add in-memory pub/sub per run,
- broadcast mapped event rows and message updates,
- implement `GET /v1/runs/{id}/stream`,
- reconnect with `Last-Event-ID` or `after_id` fallback.

Acceptance criteria:

- browser receives live text/tool updates without polling,
- reconnect catches up from SQLite.

### Phase 6: dashboard UI update

Tasks:

- add run status header,
- add live transcript with assistant deltas,
- add active tool panel,
- add abort/steer/follow-up controls,
- add extension UI request handling.

Acceptance criteria:

- smoke test can be started from browser,
- tool call appears immediately,
- final assistant answer streams live,
- abort button works.

### Phase 7: SDK worker spike

Only after RPC is stable.

Files:

```text
worker/package.json
worker/src/main.ts
worker/src/protocol.ts
worker/src/pi-session.ts
```

Tasks:

- create Node worker using `createAgentSessionRuntime()`,
- subscribe to SDK events,
- expose local JSONL protocol compatible with Go's `PiClient`,
- compare event fidelity vs RPC.

Acceptance criteria:

- same Go runtime can use either RPC client or SDK worker client through interface,
- document tradeoffs.

## SDK Worker Pseudocode

```typescript
import {
  createAgentSessionFromServices,
  createAgentSessionRuntime,
  createAgentSessionServices,
  getAgentDir,
  SessionManager,
} from "@mariozechner/pi-coding-agent";

const createRuntime = async ({ cwd, sessionManager, sessionStartEvent }) => {
  const services = await createAgentSessionServices({ cwd });
  return {
    ...(await createAgentSessionFromServices({ services, sessionManager, sessionStartEvent })),
    services,
    diagnostics: services.diagnostics,
  };
};

const runtime = await createAgentSessionRuntime(createRuntime, {
  cwd: process.cwd(),
  agentDir: getAgentDir(),
  sessionManager: SessionManager.create(process.cwd()),
});

let unsubscribe;
function bind() {
  unsubscribe?.();
  const session = runtime.session;
  unsubscribe = session.subscribe((event) => {
    emit({ type: "event", event });
  });
}

bind();

for await (const command of readJsonLines(process.stdin)) {
  switch (command.type) {
    case "prompt":
      await runtime.session.prompt(command.message, command.options);
      emit({ type: "response", id: command.id, success: true });
      break;
    case "abort":
      await runtime.session.abort();
      emit({ type: "response", id: command.id, success: true });
      break;
    case "new_session":
      await runtime.newSession();
      bind();
      emit({ type: "response", id: command.id, success: true });
      break;
  }
}
```

## Error Handling

### RPC process fails to start

- mark run failed,
- store stderr in messages/events,
- include Docker command summary in error payload without secrets.

### Malformed JSON frame

- store process line as `process_stdout` if clearly non-JSON,
- emit `protocol_error`,
- consider failing the run because RPC stdout should be pure JSON.

### Command response failure

Example:

```json
{"type":"response","command":"set_model","success":false,"error":"Model not found"}
```

- store in `events` with level `error`,
- return HTTP 400/409 depending on context,
- do not kill the run unless the command is required for startup.

### Browser disconnects from SSE

- do not stop the run,
- keep writing to SQLite,
- allow reconnect using `after_id`.

### Server restarts while run is active

This is hard with subprocesses. For v1:

- mark unknown active runs as `orphaned` or `failed` on startup if their process is gone,
- do not attempt to reattach to old RPC stdin/stdout,
- session file remains for postmortem.

Long-lived worker reattach can be a future ticket.

## Testing Strategy

### Unit tests

- JSONL parser handles `\n`, `\r\n`, long lines, malformed JSON.
- RPC frame classifier separates responses/events.
- Event mapper handles text deltas, tool start/update/end, agent_end.
- Store migrations create new tables idempotently.

### Integration tests without LLM

Use a fake RPC process script that emits canned pi events:

```text
prompt response
agent_start
message_update text_delta
message_end
agent_end
```

This lets tests validate Go runtime and UI persistence without model cost.

### Integration tests with real pi

Run only when explicitly requested:

```bash
PI_REAL_TESTS=1 go test ./... -run TestRealPiRPC
```

Prompt:

```text
Use bash to run: sqlite3 /data/input.db "select name from project limit 1;". Answer exactly: RPC OK <name>
```

Acceptance:

- run succeeds,
- tool execution rows appear,
- live assistant delta rows appear before final agent_end,
- final answer is correct.

### Manual validation

```bash
devctl up --force --timeout 900s
curl http://127.0.0.1:8787/healthz
open http://127.0.0.1:8787/
```

Start a run from the UI and watch live events.

## Security Notes

RPC/SDK integration improves control but does not automatically improve sandboxing. Keep the current container boundary:

- input DB read-only,
- output DB read-write,
- session directory read-write,
- pi home mounted from host,
- no Docker socket mounted,
- pinned pi packages baked into image.

For extension UI requests, never auto-confirm dangerous operations without policy. Initially surface all requests to the dashboard or use conservative defaults.

## Design Decisions

### Decision 1: implement RPC before SDK worker

RPC is the best next step because the current runtime is Go and RPC is explicitly documented as the language-agnostic subprocess integration path.

### Decision 2: keep raw RPC events

Do not rely only on derived message rows. Raw event storage protects us when the mapper has bugs and makes future UI features possible.

### Decision 3: use SSE before WebSocket

SSE is simpler, debuggable with curl, and matches server-to-browser event streaming. Control can stay as POST requests.

### Decision 4: keep one process per run initially

This preserves isolation and simple cleanup. Long-lived workers can reduce startup latency later.

### Decision 5: keep print mode as fallback during migration

Do not break the working prototype while building RPC support. Add a mode flag such as `--pi-mode print|rpc|sdk-worker`.

## Alternatives Considered

### Continue with print mode only

Rejected because it cannot provide structured live streaming or control.

### Jump directly to SDK worker

Deferred because it adds a TypeScript service boundary before we have proven the event mapping and UI requirements.

### WebSocket-only API

Deferred because SSE plus POST control is simpler and sufficient for v1.

### Store only final messages, not raw events

Rejected because tool progress, extension UI, compaction, retry, and debugging all need raw event fidelity.

## Intern Onboarding Checklist

A new intern should do this in order:

1. Read this document.
2. Read `docs/rpc.md` in the pi docs.
3. Read `docs/sdk.md` in the pi docs.
4. Run the current system with `devctl up --force --timeout 900s`.
5. Start a smoke run from the dashboard.
6. Inspect `internal/runtime/runtime.go` to understand current print-mode execution.
7. Inspect `internal/store/store.go` to understand how rows are stored.
8. Create a fake RPC process test before touching Docker.
9. Implement `internal/pi/rpc_client.go`.
10. Add RPC as an opt-in mode.
11. Validate with fake RPC.
12. Validate with real pi RPC using a low-cost smoke prompt.

## File References

Current implementation files to read:

- `/home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go`
- `/home/manuel/code/wesen/2026-04-28--go-go-claw/internal/store/store.go`
- `/home/manuel/code/wesen/2026-04-28--go-go-claw/internal/api/server.go`
- `/home/manuel/code/wesen/2026-04-28--go-go-claw/internal/session/ingest.go`
- `/home/manuel/code/wesen/2026-04-28--go-go-claw/Dockerfile.pi-agent`
- `/home/manuel/code/wesen/2026-04-28--go-go-claw/scripts/devctl-plugin.py`

Pi references read for this guide:

- `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/sdk.md`
- `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/rpc.md`
- `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/examples/sdk/README.md`
- `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/examples/sdk/12-full-control.ts`
- `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/examples/sdk/13-session-runtime.ts`

## Open Questions

1. Should RPC mode become the default immediately after a smoke test, or remain opt-in until the dashboard is updated?
2. Should we store every `message_update` raw event indefinitely, or prune/compress after `message_end`?
3. Should extension UI requests be automatically denied by default or block waiting for browser response?
4. Should one run equal one container forever, or should we introduce a long-lived worker pool?
5. Should the Node SDK worker live in this repo as `worker/`, or should it be a separate package/image?
6. Should the Go API expose WebSockets instead of SSE if we add bidirectional interaction?
7. Should pi package settings be sourced from mounted `~/.pi/agent/settings.json` or from a dedicated container-specific pi home?

## Appendix: Minimal RPC Smoke Test Plan

1. Start dashboard with devctl:

```bash
devctl up --force --timeout 900s
```

2. Create input DB:

```bash
python3 - <<'PY'
import sqlite3
conn=sqlite3.connect('tmp/input.db')
conn.execute('create table if not exists project(id text primary key, name text)')
conn.execute('insert or replace into project values (?,?)',('p1','rpc-smoke'))
conn.commit(); conn.close()
PY
```

3. Start run in RPC mode:

```bash
curl -X POST http://127.0.0.1:8787/v1/runs \
  -H 'Content-Type: application/json' \
  -d '{
    "input_db_path":"tmp/input.db",
    "pi_mode":"rpc",
    "prompt":"Use bash to run: sqlite3 /data/input.db \"select name from project limit 1;\". Answer exactly: RPC OK <name>"
  }'
```

4. Watch SSE:

```bash
curl -N http://127.0.0.1:8787/v1/runs/<run-id>/stream
```

5. Expected final assistant text:

```text
RPC OK rpc-smoke
```
