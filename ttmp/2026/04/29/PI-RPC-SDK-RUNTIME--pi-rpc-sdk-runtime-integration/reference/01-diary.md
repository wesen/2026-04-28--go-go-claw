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
