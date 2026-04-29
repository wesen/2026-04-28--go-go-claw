---
Title: Implementation Diary
Ticket: CLAW-AGENT-CONTAINER-SETUP
Status: active
Topics:
    - claw
    - agents
    - containers
    - architecture
DocType: log
Intent: long-term
Owners: []
RelatedFiles:
    - /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/design-doc/01-agent-container-runtime-design-and-implementation-guide.md:Main design deliverable
ExternalSources: []
Summary: "Chronological notes for the Claw agent container setup design ticket."
LastUpdated: 2026-04-28T17:31:00-04:00
WhatFor: "Use this to resume the design/implementation work and remember what was generated/uploaded."
WhenToUse: "Read before continuing implementation of the Go runtime, Glazed CLI, HTTP API, Docker runner, or SQLite schemas."
---

# Implementation Diary

## 2026-04-29 - devctl startup system

- Ran `devctl help --all` and read the devctl user/scripting/plugin-authoring guidance.
- Added `.devctl.yaml` pointing to `scripts/devctl-plugin.py`.
- Implemented a repo-local devctl plugin with protocol v2 handshake and ops:
  - `config.mutate`,
  - `validate.run`,
  - `build.run`,
  - `launch.plan`.
- The plugin validates `go`, `docker`, `make`, Docker daemon availability, and warns if `~/.pi/agent` is missing.
- `build.run` runs:
  - `go test ./...`,
  - `make docker-build`.
- `launch.plan` returns a `claw-dashboard` service supervised by devctl:
  - `go run ./cmd/claw-agent serve --addr :8787 --runs-dir .claw-runs/devctl`,
  - HTTP health check: `http://127.0.0.1:8787/healthz`.
- Added `DEVCTL.md` with the daily workflow:
  - `devctl up --force --timeout 900s`,
  - `devctl status`,
  - `devctl logs --service claw-dashboard`,
  - `devctl down`.
- Added `.devctl/` to `.gitignore` because devctl state/logs are local runtime artifacts.
- Stopped the old manually launched server on port 8787 and restarted the dashboard through `devctl up --force --timeout 900s`.
- Validated:
  - `devctl plugins list`,
  - `devctl plan --timeout 60s`,
  - `devctl up --force --timeout 900s`,
  - `devctl status`,
  - `curl http://127.0.0.1:8787/healthz`.
- Ran a smoke request against the devctl-managed server; run `run_20260429T134923.327016951` succeeded with final assistant answer `DEVCTL OK server-default-db` and default output DB `.claw-runs/devctl/claw-output.db`.

## 2026-04-29 - Diagnosed slow startup from pi package installs

- Investigated why Dockerized pi startup is slow and why npm output appears in streamed stderr.
- Found that `~/.pi/agent/settings.json` configures pi packages:
  - `npm:claude-agent-sdk-pi`,
  - `npm:@thesethrose/pi-zai-provider`,
  - `npm:@imsus/pi-extension-minimax-coding-plan-mcp`,
  - `npm:pi-provider-kimi-code`.
- Pi's package manager installs missing npm package sources on startup. Since the container is ephemeral, global npm installs inside the container are lost after each run unless persisted or baked into the image.
- Initially tried Docker environment variables to make pi package installs land under the mounted pi home instead of the container's throwaway global npm prefix.
- Revised the approach after deciding the packages should be installed in the Docker image instead.
- Pinned and baked the current pi package set into `Dockerfile.pi-agent`:
  - `@mariozechner/pi-coding-agent@0.70.6`,
  - `claude-agent-sdk-pi@1.0.20`,
  - `@thesethrose/pi-zai-provider@1.0.0`,
  - `@imsus/pi-extension-minimax-coding-plan-mcp@1.0.2`,
  - `pi-provider-kimi-code@0.3.0`.
- Removed the runtime `NPM_CONFIG_PREFIX` override so pi sees the globally installed packages directly in the image.

## 2026-04-29 - Server defaults and live stdout/stderr streaming

- Answered the UX issue that the dashboard should not require manually entering an output DB and run ID for normal use.
- Added a managed default output DB on the runtime service:
  - default path: `<runs-dir>/claw-output.db`,
  - default serve setup: `.claw-runs/claw-output.db`,
  - override: `claw-agent serve --output-db <path>`.
- Updated API handlers so `output_db` is now optional. If omitted, the server uses its default output DB.
- Updated the dashboard UI so it can:
  - start a run from the browser with input DB + prompt,
  - use the server default output DB automatically,
  - refresh/list runs,
  - click a run to poll its events and messages.
- Replaced `cmd.CombinedOutput()` with `StdoutPipe` / `StderrPipe` readers in `internal/runtime/runtime.go`.
- Process stdout/stderr are now streamed into the `messages` table during execution with roles:
  - `process_stdout`,
  - `process_stderr`.
- Pi JSONL session ingestion still runs at the end and imports structured user/assistant/tool messages.
- Validated by serving with `--runs-dir .claw-runs/server-test`, starting a run via `POST /v1/runs` with no `output_db_path`, and polling without `output_db` query parameters.
- Run `run_20260429T125343.175356834` succeeded using default DB `.claw-runs/server-test/claw-output.db` and returned final assistant answer `SERVER DEFAULT OK server-default-db`.
- Confirmed streamed process messages were written before final session-ingested messages; most were npm setup/deprecation logs on stderr.

## 2026-04-28 - End-to-end Dockerized pi smoke test

- Added a `--wait` option to `claw-agent run start` so CLI smoke tests can block until the Dockerized pi run finishes. Without this, the CLI process could exit before the background goroutine completed.
- Ran a real Dockerized pi smoke test using:
  - input DB: `tmp/input.db`,
  - output DB: `tmp/e2e-output.db`,
  - session log: `tmp/e2e-session.jsonl`,
  - mounted pi home: default `~/.pi/agent` to `/root/.pi/agent`,
  - image: `claw-pi-agent:latest`.
- Prompt instructed pi to run `sqlite3 /data/input.db "select name from project limit 1;"` and answer with `SMOKE TEST OK: <name>`.
- The run succeeded with run ID `run_20260429T021950.663264501`.
- Output DB showed:
  - run status `succeeded`,
  - events `run_created`, `container_starting`, `session_ingested`, `run_succeeded`,
  - messages imported from the pi session log, including the user prompt, assistant bash tool call, tool result `docker-pi-e2e`, and final assistant answer `SMOKE TEST OK: docker-pi-e2e`.
- The pi session log contained 7 JSONL entries and showed provider/model `zai` / `glm-5.1` from the mounted pi config.
- While validating the HTTP API, `/messages` and `/events` initially failed because SQLite returned JSON columns as strings and the code scanned directly into `json.RawMessage`.
- Fixed `internal/store/store.go` to scan JSON columns into strings and convert to `json.RawMessage` afterward.
- Re-ran `go test ./...` and validated:
  - `GET /healthz`,
  - `GET /v1/runs/{id}/events?output_db=tmp/e2e-output.db`,
  - `GET /v1/runs/{id}/messages?output_db=tmp/e2e-output.db`.
- Note: pi printed npm install/deprecation output into process stdout because the mounted pi config appears to trigger package/extension setup inside the container. This is harmless for the smoke test but should be cleaned up later so process logs do not clutter dashboard messages.

## 2026-04-28 - Docker image and pi home mount

- Added `Dockerfile.pi-agent` for a local `claw-pi-agent:latest` image.
- The image is based on `node:22-bookworm-slim` and installs:
  - `@mariozechner/pi-coding-agent`,
  - `git`,
  - `ripgrep`,
  - `sqlite3`,
  - CA certificates and shell basics.
- Added `Makefile` targets:
  - `make docker-build`,
  - `make test`,
  - `make build`,
  - `make run-help`.
- Added `.dockerignore` so local DBs, run directories, and Git internals are not sent into Docker build context.
- Updated the Docker run orchestration to mount:
  - input DB to `/data/input.db` read-only,
  - output DB to `/data/output.db` read-write,
  - run/session directory to `/session`,
  - host pi config/credential directory to `/root/.pi/agent`.
- Added CLI/API settings for the pi home mount:
  - `--pi-home`, defaulting to `~/.pi/agent`,
  - `--pi-home-readonly`, defaulting to false for now so pi can update auth/config caches if needed.
- Validation performed:
  - `gofmt -w internal`,
  - `go test ./...`,
  - `go run ./cmd/claw-agent run start --help`,
  - `make docker-build`,
  - `docker run --rm --mount type=bind,src=$HOME/.pi/agent,dst=/root/.pi/agent claw-pi-agent:latest --version` returned `0.70.6`.
- Did not run a real model-backed `run start` yet to avoid an accidental LLM call; the next safe validation should use either an explicit low-risk prompt/model or a pi test mode if available.

## 2026-04-28 - Pi-loop simplification and first Go runtime scaffold

- Updated the design guide to reflect the new direction: the actual agent loop is the existing `pi-coding-agent`, not a custom Go agent loop.
- Simplified the v1 output database to only:
  - `events` for status/progress polling,
  - `messages` for front-end dashboard display.
- Documented that detailed tool calls, turns, costs, and internal pi state remain in the pi JSONL session log, which can be ingested or parsed later.
- Added ticket tasks for the design update, Go/Glazed scaffold, output DB, Docker/pi orchestration, simple UI, validation, diary, and commits.
- Implemented a first Go scaffold:
  - `go.mod` with Glazed and SQLite dependencies.
  - `cmd/claw-agent/main.go` CLI entrypoint.
  - `internal/commands/root.go` Glazed/Cobra root, `serve`, `run start`, and `db init-output`.
  - `internal/store/store.go` output DB schema and query helpers.
  - `internal/runtime/runtime.go` pi/Docker run orchestration.
  - `internal/session/ingest.go` pi JSONL session ingestion into dashboard messages.
  - `internal/api/server.go` HTTP API and static dashboard UI.
- Validation performed:
  - `gofmt -w cmd internal`
  - `go mod tidy`
  - `go test ./...`
  - `go run ./cmd/claw-agent --help`
  - `go run ./cmd/claw-agent db init-output --output-db tmp/output.db --output json`
- Created a temporary smoke-test DB under `tmp/`; this was ignored by `.gitignore` and not committed.
- Committed the initial implementation and ticket docs as `40a782ccb736444dc6d3af228bd930b3979f66d7` (`Build initial pi-backed agent runtime`).
- Follow-up bookkeeping marked all ticket tasks complete and recorded the commit in the changelog.

## 2026-04-28 - Initial design deliverable created and uploaded

- Created ticket `CLAW-AGENT-CONTAINER-SETUP` for designing Manuel's own Claw / agent container setup.
- Read the provided sketch image via the file reader and interpreted it as a runtime where project state is materialized into a read-only SQLite database, an agent runs inside a Docker container, and generated actions/events are written into a separate read-write SQLite database.
- Asked initial architecture questions in chat, then narrowed the design based on the requested build:
  - input RO SQLite,
  - output RW SQLite,
  - Docker container,
  - configurable agent loop prompt,
  - HTTP API around it,
  - Go implementation,
  - Glazed CLI commands.
- Created the detailed design document at:
  - `ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/design-doc/01-agent-container-runtime-design-and-implementation-guide.md`
- The guide includes:
  - executive summary,
  - source sketch interpretation,
  - problem statement,
  - glossary,
  - architecture diagrams,
  - run lifecycle,
  - input/output SQLite schemas,
  - agent loop pseudocode,
  - Docker runtime design,
  - Go package layout,
  - HTTP API reference,
  - Glazed CLI design and command skeletons,
  - implementation phases,
  - error handling,
  - security notes,
  - testing strategy,
  - intern onboarding sequence,
  - design decisions and alternatives.
- Validated the design document frontmatter successfully with `docmgr validate frontmatter`.
- Uploaded the design document to reMarkable as:
  - remote directory: `/ai/2026/04/28/CLAW-AGENT-CONTAINER-SETUP`
  - document name: `Claw Agent Container Runtime Design.pdf`

## Next continuation point

Start implementation with Phase 0 from the design guide:

1. Create `go.mod`.
2. Add a `cmd/claw-agent/main.go` entrypoint.
3. Add `internal/commands/root.go` using the Glazed root command pattern.
4. Confirm `go run ./cmd/claw-agent --help` works.
