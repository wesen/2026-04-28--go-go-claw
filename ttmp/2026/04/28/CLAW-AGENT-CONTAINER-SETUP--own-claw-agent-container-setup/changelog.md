# Changelog

## 2026-04-28

- Initial workspace created


## 2026-04-28

Created detailed agent container runtime design guide covering RO input SQLite, RW output SQLite, Docker execution, configurable agent loop prompts, HTTP API, Go package layout, and Glazed CLI implementation; validated frontmatter and uploaded PDF to reMarkable.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/design-doc/01-agent-container-runtime-design-and-implementation-guide.md — Detailed design and implementation guide uploaded to reMarkable


## 2026-04-28

Updated the design for pi-coding-agent as the loop owner, simplified output DB to events/messages, and scaffolded the Go runtime with Glazed CLI, SQLite store, Docker/pi launcher, session JSONL ingestion, HTTP API, and simple polling dashboard.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/api/server.go — HTTP API and static polling dashboard
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/commands/root.go — Glazed CLI root
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Docker/pi run orchestration
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/session/ingest.go — Pi session JSONL ingestion into messages
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/store/store.go — Output SQLite schema and query helpers


## 2026-04-28

Marked remaining design-update task complete after committing the initial pi-backed runtime scaffold in commit 40a782ccb736444dc6d3af228bd930b3979f66d7.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/tasks.md — Ticket task checklist now complete for this pass


## 2026-04-28

Added a Dockerfile and Makefile target for the pi-coding-agent image, and updated runtime/CLI start options to mount the host pi agent config/credential directory into /root/.pi/agent inside the container.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/Dockerfile.pi-agent — Container image with Node
- /home/manuel/code/wesen/2026-04-28--go-go-claw/Makefile — Docker build target for claw-pi-agent image
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/commands/root.go — Glazed run start flags for pi home mount
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Docker run mounts input DB


## 2026-04-28

Validated the Docker image build and pi installation with the mounted pi config directory; pi reported version 0.70.6 inside the container.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/log/01-implementation-diary.md — Docker validation and next validation notes


## 2026-04-28

Added CLI wait mode, ran a real Dockerized pi smoke test against /data/input.db with mounted ~/.pi/agent credentials, ingested the pi session log into output SQLite, and fixed HTTP API scanning for JSON payload/raw message columns.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/commands/root.go — Glazed --wait flag for run start
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Wait mode and synchronous smoke-test execution
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/store/store.go — Fixed JSON column scanning for API polling


## 2026-04-29

Updated the server to manage a default output DB under runs-dir, made API polling use that DB by default, added a dashboard start/run selection flow, streamed Docker/pi stdout and stderr into messages while runs execute, and validated a default-DB server run end-to-end.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/api/server.go — Default DB API behavior and dashboard start/list/poll UI
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/commands/root.go — Serve --output-db default override
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Default output DB resolution and live process stream ingestion


## 2026-04-29

Diagnosed slow Dockerized pi startup as pi package npm installs from mounted settings, and configured docker runs to persist global npm installs under the mounted pi home via NPM_CONFIG_PREFIX=/root/.pi/agent/npm-global.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Docker environment now persists pi npm package installs in mounted pi home
- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/28/CLAW-AGENT-CONTAINER-SETUP--own-claw-agent-container-setup/log/01-implementation-diary.md — Startup slowness investigation notes


## 2026-04-29

Pinned and baked the configured pi npm packages into Dockerfile.pi-agent, removed the runtime npm prefix workaround, rebuilt the image, verified package versions, and validated a run without repeated npm install stderr noise.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/Dockerfile.pi-agent — Pinned pi and provider/package versions installed at image build time
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Removed runtime npm prefix workaround now that packages are baked into image


## 2026-04-29

Added a devctl startup system with a repo-local plugin that validates prerequisites, runs Go tests, builds the pinned pi Docker image, and supervises the dashboard server with an HTTP health check; validated devctl up/status/health and a smoke run through the devctl-managed server.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/.devctl.yaml — devctl plugin wiring
- /home/manuel/code/wesen/2026-04-28--go-go-claw/.gitignore — Ignore devctl runtime state
- /home/manuel/code/wesen/2026-04-28--go-go-claw/DEVCTL.md — Developer workflow for devctl up/status/logs/down
- /home/manuel/code/wesen/2026-04-28--go-go-claw/scripts/devctl-plugin.py — Repo-specific devctl plugin for validation

