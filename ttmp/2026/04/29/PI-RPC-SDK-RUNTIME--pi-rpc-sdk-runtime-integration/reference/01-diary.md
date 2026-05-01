---
Title: Diary
Ticket: PI-RPC-SDK-RUNTIME
Status: active
Topics:
    - pi
    - agents
    - rpc
    - sdk
    - streaming
    - containers
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/design-doc/01-pi-rpc-sdk-runtime-integration-design-and-implementation-guide.md:Main design guide created during this diary step
ExternalSources:
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/sdk.md
    - /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/rpc.md
Summary: "Diary for the PI-RPC-SDK-RUNTIME ticket, recording research, design, validation, and upload steps."
LastUpdated: 2026-04-29T14:20:00-04:00
WhatFor: "Use this to resume work on replacing pi --print orchestration with pi RPC/SDK streaming integration."
WhenToUse: "Read before implementing RPC client, SDK worker, event mapping, streaming dashboard, or control endpoints."
---

# Diary

## Goal

This diary records the design work for the new `PI-RPC-SDK-RUNTIME` ticket. The goal is to move the Claw/pi runtime from opaque `pi --print` execution toward managed pi RPC/SDK integration with live structured events, better streaming, and explicit control commands.

## Step 3: Wire opt-in RPC mode and validate a real Dockerized run

This step connected the RPC primitives to the runtime without removing print mode. A new `pi_mode` request field and `--pi-mode` CLI flag allow a run to choose `print` or `rpc`. In RPC mode the runtime starts `pi --mode rpc`, sends the initial prompt over stdin, stores every RPC frame in `rpc_events`, maps basic lifecycle events into the dashboard events table, and derives final transcript messages from `agent_end`.

The first real RPC smoke test exposed an important Docker detail: RPC mode requires an open stdin. Without `docker run -i`, Docker closes stdin immediately and pi exits before receiving the prompt. Adding `-i` to the Docker RPC command fixed the run.

### Prompt Context

**User prompt (verbatim):** (same as Step 2)

**Assistant interpretation:** Continue implementation by wiring the first usable RPC execution path, not just parser primitives.

**Inferred user intent:** The user wants the documented RPC design to become a working, validated code path.

**Commit (code):** pending at diary update time.

### What I did

- Added `PiMode string` to `runtime.StartRequest` with default `print`.
- Added a Glazed CLI flag:
  - `--pi-mode print|rpc`
- Added `executeRPC` in `internal/runtime/runtime.go`.
- Added Docker RPC command construction:

```bash
docker run --rm -i \
  --mount type=bind,src=<input>,dst=/data/input.db,readonly \
  --mount type=bind,src=<output>,dst=/data/output.db \
  --mount type=bind,src=<session-dir>,dst=/session \
  --mount type=bind,src=<pi-home>,dst=/root/.pi/agent \
  claw-pi-agent:latest \
  --mode rpc \
  --session /session/session.jsonl
```

- Added `internal/runtime/rpc_mapping.go` for minimal conversion from RPC frames to final dashboard messages.
- Added `GET /v1/runs/{run_id}/rpc-events` to inspect raw RPC frames through the API.
- Ran a real smoke test:

```bash
go run ./cmd/claw-agent run start \
  --input-db tmp/input.db \
  --output-db tmp/rpc-output.db \
  --session-path tmp/rpc-session.jsonl \
  --pi-mode rpc \
  --wait \
  --prompt 'Use bash to run: sqlite3 /data/input.db "select name from project limit 1;". Then answer exactly: RPC MODE OK <name>' \
  --output json
```

- Validated the output database contained:
  - run status `succeeded`,
  - raw RPC event types including `agent_start`, `message_update`, `tool_execution_start`, `tool_execution_update`, `tool_execution_end`, and `agent_end`,
  - final dashboard messages for user, assistant, tool result, and final answer.
- Validated the new API endpoint by serving on port `8877` and calling:

```bash
GET /v1/runs/<run-id>/rpc-events?limit=3
GET /v1/runs/<run-id>/messages
```

### Why

This establishes the first real bridge from the Go runtime to pi RPC mode. It keeps print mode as the stable default while proving that Dockerized RPC execution works and produces the structured events needed by the next dashboard iteration.

### What worked

- A real Dockerized pi RPC run completed successfully.
- The runtime persisted every raw frame in `rpc_events`.
- The smoke prompt successfully ran `sqlite3 /data/input.db` inside the container and returned `RPC MODE OK rpc-mode-smoke`.
- The API could return raw RPC events as JSON.

### What didn't work

- The first RPC run failed with status `failed` and error `pi RPC process exited before agent_end`.
- The output database showed only an `extension_ui_request` frame before the process exited.
- Root cause: Docker closed stdin because the RPC docker command did not include `-i`.
- Fix: add `-i` to `docker run` only for RPC mode.
- A second issue produced duplicate messages because the mapper inserted messages from both `message_end` and `agent_end`. The current fix stores raw `message_end` frames but only derives transcript messages from `agent_end` until streaming upserts are implemented.

### What I learned

- RPC mode is viable in the current container image and mounted pi config setup.
- Docker stdin handling is part of the RPC protocol boundary. If stdin is closed, RPC mode exits cleanly but prematurely.
- `extension_ui_request` events can be frequent even for fire-and-forget notifications, so the dashboard should not treat every extension UI request as a blocking modal.

### What was tricky to build

The tricky part was deciding when to consider a run complete. In print mode, process exit means completion. In RPC mode, process exit can mean failure because the RPC server is long-lived. The current prototype treats `agent_end` as success and then closes the client. This is appropriate for one-prompt one-run semantics but will need to change when we support multi-prompt sessions.

### What warrants a second pair of eyes

- The client is killed after `agent_end`; this may surface as a benign process error internally. Review whether graceful stdin close or RPC abort/exit should be used instead.
- Message derivation currently happens only from `agent_end`, so live assistant deltas are persisted raw but not yet upserted into `messages`.
- The new `rpc-events` endpoint returns raw pi payloads. That is good for debugging but may need filtering or access control later.

### What should be done in the future

- Implement streaming message upserts from `message_update` and `message_end`.
- Add `tool_executions` persistence for tool start/update/end events.
- Add control endpoints for abort, steer, follow-up, and get_state.
- Add SSE streaming so the browser does not need to poll raw events.

### Code review instructions

Review in this order:

1. `internal/runtime/runtime.go` for mode selection and Docker RPC command construction.
2. `internal/runtime/rpc_mapping.go` for minimal message derivation.
3. `internal/api/server.go` for the raw RPC events endpoint.
4. `internal/commands/root.go` for the `--pi-mode` CLI flag.

Validate with:

```bash
go test ./...
go run ./cmd/claw-agent run start --input-db tmp/input.db --output-db tmp/rpc-output.db --session-path tmp/rpc-session.jsonl --pi-mode rpc --wait --prompt 'Use bash to run: sqlite3 /data/input.db "select name from project limit 1;". Then answer exactly: RPC MODE OK <name>' --output json
```

### Technical details

The runtime stores every RPC frame before mapping it:

```go
_ = st.AddRPCEvent(ctx, store.RPCEvent{
    RunID: runID,
    EventType: frame.Type,
    CorrelationID: firstNonEmpty(frame.ID, frame.Command),
    RawJSON: frame.Raw,
})
```

The successful smoke test produced these event classes:

```text
agent_end
agent_start
extension_ui_request
message_end
message_start
message_update
response
tool_execution_end
tool_execution_start
tool_execution_update
turn_end
turn_start
```

## Step 2: Implement RPC JSONL primitives and raw event persistence

This step began the implementation path described by the design guide. Instead of immediately changing the running Docker orchestration, it created the small, testable foundation needed for RPC mode: reading pi JSONL frames, writing pi commands, classifying response versus event frames, and storing raw RPC events in SQLite.

The important design choice was to keep the RPC package deliberately thin. It does not try to understand every pi event yet. It preserves the raw JSON and exposes only discriminator fields such as `type`, `id`, and `command`. Higher layers can map those frames into dashboard events, messages, tool executions, and extension UI rows later.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Continue from the documented next step: start implementing the pi RPC client foundation described in the new ticket.

**Inferred user intent:** The user wants progress beyond documentation, beginning with a safe implementation slice that can be tested without running a real model.

**Commit (code):** pending at diary update time.

### What I did

- Added `internal/pi/rpc_types.go` with:
  - `Frame`,
  - `Command`,
  - helper constructors for prompt, abort, and get_state commands.
- Added `internal/pi/jsonl.go` with:
  - `ReadFrame`,
  - `WriteCommand`,
  - LF/CRLF-aware JSONL parsing,
  - large-frame support without `bufio.Scanner` token limits.
- Added `internal/pi/rpc_client.go` with:
  - `RPCClient`,
  - process start,
  - stdin command writing,
  - stdout JSONL reading,
  - stderr line handling,
  - lifecycle `Done()` channel.
- Added `internal/pi/jsonl_test.go` covering:
  - response frame classification,
  - event frame classification,
  - CRLF stripping,
  - long frame parsing,
  - malformed JSON as protocol error,
  - command serialization.
- Extended `internal/store/store.go` with:
  - `RPCEvent` type,
  - `rpc_events` table,
  - `AddRPCEvent`,
  - `ListRPCEvents`.
- Added `internal/store/store_test.go` with an RPC event round-trip test.
- Ran:

```bash
gofmt -w internal
go test ./...
```

### Why

RPC mode's first hard requirement is a robust JSONL boundary. If the parser is fragile, every later feature will inherit that fragility. Pi's RPC docs specifically warn about newline framing and large message/tool-result payloads, so the implementation avoids `bufio.Scanner` for stdout RPC frames.

Raw event persistence is equally important. The mapper will evolve, and early versions will miss details. Storing raw frames means future code can replay or re-map events without losing information.

### What worked

- The parser tests passed, including the long-frame case.
- Store migration remained idempotent because the new table uses `CREATE TABLE IF NOT EXISTS` and `CREATE INDEX IF NOT EXISTS`.
- The full Go test suite passed.

### What didn't work

- The first RPC client sketch closed `frames` and `errs` from the process wait goroutine. That could race with stdout/stderr reader goroutines still draining pipes. I changed the lifecycle contract so `Done()` is the process lifecycle signal and the frame/error channels are not closed by `wait()`.

### What I learned

- It is better to treat the pi RPC client as a transport adapter, not an event semantics package.
- `json.RawMessage` should be preserved at the boundary because downstream schema choices are still evolving.
- The previous SQLite JSON scan issue is a useful reminder: store JSON as text, scan as string, then convert to `json.RawMessage` when returning API structs.

### What was tricky to build

The channel lifecycle is the sharp edge. A process can exit while stdout/stderr goroutines are still draining buffered output. Closing shared channels too early would create a panic. The current implementation uses `Done()` as the stable signal and leaves channel closing for a later, coordinated design if consumers need it.

### What warrants a second pair of eyes

- `RPCClient.Close()` currently kills the process if it exists. That is acceptable for an early client, but the final supervisor should decide graceful abort versus hard kill.
- The current command struct covers only common fields. Future commands may need a more flexible raw map or per-command structs.
- The frame size limit is 64 MiB. This is intentionally generous, but it should be reviewed against expected tool outputs and memory behavior.

### What should be done in the future

- Add a fake RPC subprocess integration test around `RPCClient`, not just `ReadFrame`.
- Wire `RPCClient` behind a runtime mode flag such as `pi_mode=rpc`.
- Map raw RPC events into dashboard `events`, `messages`, and future `tool_executions` rows.
- Add HTTP endpoints for abort, steer, follow-up, and get state.

### Code review instructions

Start with `internal/pi/jsonl.go`, because the JSONL boundary is the correctness-critical piece. Then read `internal/pi/rpc_client.go` for process lifecycle and `internal/store/store.go` for raw event persistence.

Validate with:

```bash
go test ./...
```

### Technical details

The parser reads frames with `ReadBytes('\n')`, trims only `\n` and optional `\r`, unmarshals discriminator fields, and preserves the raw frame.

The new persistence table is:

```sql
CREATE TABLE IF NOT EXISTS rpc_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  ts TEXT NOT NULL,
  event_type TEXT NOT NULL,
  correlation_id TEXT,
  raw_json TEXT NOT NULL,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
```

## Step 1: Create ticket and research pi RPC/SDK integration

This step created the ticket workspace and gathered the pi documentation needed to design the next runtime architecture. The current implementation already works with Dockerized `pi --print`, but the user wants a more manageable integration for live events and streaming.

The main design decision from this step is to recommend RPC mode first because the current backend is Go and pi RPC is specifically documented as a language-agnostic subprocess protocol. The SDK remains important as a second-phase Node worker option when we want deeper typed access to `AgentSession` and `AgentSessionRuntime`.

### Prompt Context

**User prompt (verbatim):** "Ok, let's create a new ticket to use pi rpc/sdk for better management of events and streaming and stuff. 

 reate a detailed analysis / design / implementation guide that is very detailed for a new intern, explaining all the parts of the     
 system needed to understand what it is, with prose paragraphs and bullet                                                              
 point sand pseudocode and diagrams and api references and file                                                                        
   references.                                                                                                                         
   It should be very clear and detailed. Store in the ticket and the nupload to remarkable.   

Keep a diary as you work"

**Assistant interpretation:** Create a new docmgr ticket and write a long, intern-facing design/implementation guide for replacing or augmenting the current pi CLI print-mode integration with pi RPC/SDK integration. Include clear architecture, APIs, pseudocode, diagrams, file references, and upload the result to reMarkable. Keep a diary while working.

**Inferred user intent:** The user wants the next technical planning artifact before implementation, focused on making the Claw/pi dashboard truly live and manageable through structured pi events rather than post-run session ingestion.

**Commit (code):** N/A — documentation-only step at creation time.

### What I did

- Created docmgr ticket `PI-RPC-SDK-RUNTIME` titled `Pi RPC SDK Runtime Integration`.
- Added a design document:
  - `ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/design-doc/01-pi-rpc-sdk-runtime-integration-design-and-implementation-guide.md`
- Added this diary document:
  - `ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/reference/01-diary.md`
- Added initial ticket tasks for research, guide writing, diary/changelog, validation, and upload.
- Read pi SDK documentation from:
  - `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/sdk.md`
- Read pi RPC documentation from:
  - `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/rpc.md`
- Read SDK examples:
  - `examples/sdk/README.md`
  - `examples/sdk/12-full-control.ts`
  - `examples/sdk/13-session-runtime.ts`
- Wrote a detailed design guide covering:
  - current print-mode architecture,
  - RPC vs SDK options,
  - recommended phased migration,
  - RPC protocol commands/events,
  - SDK concepts,
  - proposed Go package layout,
  - SQLite schema changes,
  - HTTP control endpoints,
  - SSE streaming,
  - worker lifecycle,
  - Docker command changes,
  - event mapping,
  - testing strategy,
  - implementation phases,
  - open questions.

### Why

The current runtime can only ingest structured pi messages after the run completes. To build a useful dashboard, the server needs live structured events: assistant deltas, tool execution updates, queue updates, compaction/retry events, extension UI requests, and explicit abort/steer/follow-up controls.

### What worked

- The pi docs contain exactly the needed RPC event and command protocol.
- The SDK docs clarify when direct TypeScript integration is preferable.
- The existing project structure maps cleanly to an adapter design: keep Go as the HTTP server and add an `internal/pi` client package.

### What didn't work

- No command failure occurred in this step.
- The only caveat is that the docs are long and should be validated/uploaded after writing.

### What I learned

- RPC mode already exposes the event stream the dashboard needs: `message_update`, `tool_execution_*`, `agent_*`, `turn_*`, queue, compaction, retry, and extension UI events.
- The SDK is more powerful but should probably be introduced as a Node worker after the RPC integration has proven the event mapping and UI flow.
- `AgentSessionRuntime` requires re-subscribing after session replacement, which is an important gotcha for a future SDK worker.

### What was tricky to build

The tricky part was choosing a recommended path without prematurely committing to either RPC or SDK. RPC is better for Go integration and incremental migration; SDK is better for deep TypeScript control. The guide therefore proposes an interface-based design where a Go `PiClient` can later be backed by either an RPC subprocess or a Node SDK worker.

### What warrants a second pair of eyes

- The proposed database schema additions should be reviewed before implementation, especially whether `rpc_events` should store every `message_update` indefinitely.
- The extension UI request flow needs careful review because it can block agent-side extension code until the dashboard responds.
- The SSE vs WebSocket recommendation should be revisited once the desired dashboard interactions are clearer.

### What should be done in the future

- Start implementation with `internal/pi/rpc_client.go` and fake RPC tests before running real pi.
- Keep print mode as fallback until RPC mode has an end-to-end smoke test.
- Add SSE only after raw RPC event persistence works.

### Code review instructions

- Start with the design doc, especially sections `Recommended Architecture`, `RPC Protocol Summary`, `Database Design Changes`, and `Implementation Plan`.
- Compare the proposed changes against current files:
  - `internal/runtime/runtime.go`
  - `internal/store/store.go`
  - `internal/api/server.go`
- Validate by running docmgr frontmatter validation and checking the reMarkable upload result.

### Validation and upload

After writing the guide and diary, I validated both frontmatter blocks:

```bash
docmgr validate frontmatter --doc 2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/design-doc/01-pi-rpc-sdk-runtime-integration-design-and-implementation-guide.md --suggest-fixes
docmgr validate frontmatter --doc 2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/reference/01-diary.md --suggest-fixes
```

Both returned `Frontmatter OK`.

I dry-ran the reMarkable upload and then uploaded the design guide as:

- remote directory: `/ai/2026/04/29/PI-RPC-SDK-RUNTIME`
- document name: `Pi RPC SDK Runtime Integration Design`

Verification command:

```bash
remarquee cloud ls /ai/2026/04/29/PI-RPC-SDK-RUNTIME --long --non-interactive
```

Result included:

```text
[f] Pi RPC SDK Runtime Integration Design
```

### Technical details

Key RPC command examples from the guide:

```json
{"id":"req-1","type":"prompt","message":"Inspect /data/input.db and summarize it."}
{"id":"req-2","type":"steer","message":"Stop exploring and summarize now."}
{"id":"req-3","type":"follow_up","message":"After finishing, list assumptions."}
{"id":"req-4","type":"abort"}
{"id":"req-5","type":"get_state"}
```

Key implementation recommendation:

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
