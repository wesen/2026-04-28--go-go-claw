# devctl workflow

This repo has a devctl startup system for the Claw/pi streaming dashboard runtime.

## Profiles

The shared `.devctl.yaml` defines three profiles:

| Profile | What it runs | Main URLs |
| --- | --- | --- |
| `fullstack` (default) | Backend API/WebSocket server + Vite dashboard frontend | Backend: `http://127.0.0.1:8787`, Web: `http://127.0.0.1:5173` |
| `backend` | Backend API/WebSocket server only | `http://127.0.0.1:8787` |
| `storybook` | Storybook only, using MSW mocks and os-core macos1 theme | `http://127.0.0.1:6009` |

List profiles and inspect the active profile:

```bash
devctl profiles list
devctl profiles active
```

## Start the default full stack

```bash
devctl up --force --timeout 900s
```

The default `fullstack` profile will:

1. run `pnpm install --frozen-lockfile` in `web/`,
2. run `go test ./...`,
3. run `make docker-build` unless `CLAW_DEVCTL_DOCKER_BUILD=0`,
4. run `pnpm typecheck` in `web/`,
5. start the backend service:

```bash
go run ./cmd/claw-agent serve \
  --addr :8787 \
  --runs-dir .claw-runs/devctl \
  --dashboard-db .claw-runs/devctl/dashboard-sessionstream.db
```

6. start the Vite dashboard frontend:

```bash
cd web && pnpm dev --host 127.0.0.1 --port 5173
```

Open the dashboard at:

```text
http://127.0.0.1:5173
```

The Vite proxy sends `/api`, `/healthz`, and `/api/dashboard/ws` traffic to the backend target `http://127.0.0.1:8787`.

## Backend-only profile

```bash
devctl up --profile backend --force --timeout 900s
```

Useful when manually testing the HTTP/WebSocket API or connecting a separately started frontend.

Health check:

```bash
curl -s http://127.0.0.1:8787/healthz | jq
```

WebSocket smoke check:

```bash
printf '{"type":"subscribe","sessionId":"demo-run","sinceOrdinal":"0"}\n' \
  | websocat --max-messages-rev 3 ws://127.0.0.1:8787/api/dashboard/ws
```

Preset API smoke checks:

```bash
# List protobuf-shaped preset catalog JSON.
curl -s http://127.0.0.1:8787/api/dashboard/presets | jq '.presets[].id'

# Preview the Invoice Audit prompt/schema without creating files.
curl -s -X POST http://127.0.0.1:8787/api/dashboard/presets/invoice-audit-v1/preview \
  -H 'Content-Type: application/json' \
  -d '{"parameters":{"task":"Find overdue invoices above $750.","minimumAmountCents":75000}}' \
  | jq '{valid, presetId, renderedPrompt: (.renderedPrompt | length), fieldErrors}'

# Start a real dashboard/sessionstream run from generated preset DBs.
# The response runId is also the sessionstream sessionId.
curl -s -X POST http://127.0.0.1:8787/api/dashboard/presets/invoice-audit-v1/start \
  -H 'Content-Type: application/json' \
  -d '{"runId":"invoice-demo-001","parameters":{"task":"Find overdue invoices above $750.","minimumAmountCents":75000},"piMode":"rpc"}' \
  | jq

# Subscribe to live progress for the returned run/session id.
printf '{"type":"subscribe","sessionId":"invoice-demo-001","sinceOrdinal":"0"}\n' \
  | websocat --max-messages-rev 5 ws://127.0.0.1:8787/api/dashboard/ws
```

Generated preset run layout:

```text
.claw-runs/devctl/preset-runs/{runId}/
  input.db      # deterministic scenario input data
  output.db     # Claw run-log schema + preset provenance + scenario output tables
  preset.json   # materialization metadata for debugging
  prompt.md     # rendered prompt sent to pi
  session.jsonl # pi session log path used by the runtime
```

Cleanup policy: generated preset runs are disposable local artifacts under `.claw-runs/`. Remove individual run directories or the whole `.claw-runs/devctl/preset-runs/` tree when you want a fresh scenario set. Reusing an existing `runId` returns a conflict unless overwrite support is added later.

## Storybook profile

```bash
devctl up --profile storybook --force --timeout 300s
```

Open Storybook at:

```text
http://127.0.0.1:6009
```

Storybook uses MSW mocks, so it does not require the backend profile.

## Common inspection commands

```bash
devctl plugins list
devctl plan --timeout 60s
devctl plan --profile storybook --timeout 60s
devctl status --tail-lines 10
devctl logs --service claw-dashboard --follow
devctl logs --service claw-web --follow
devctl logs --service claw-storybook --follow
```

Stop everything:

```bash
devctl down
```

## Local overrides

Create `.devctl.override.yaml` for local-only changes (ignored by Git), for example:

```yaml
profiles:
  fullstack:
    env:
      CLAW_AGENT_PORT: "18887"
      CLAW_WEB_PORT: "15173"
      CLAW_DEVCTL_DOCKER_BUILD: "0"
```

## Notes

- `.devctl/` is local runtime state and is ignored by Git.
- `.devctl.override.yaml` is local config and is ignored by Git.
- `.claw-runs/` contains run DBs/session logs and is ignored by Git.
- `static/dist/` is generated frontend build output and is ignored by Git.
- `Dockerfile.pi-agent` pins the pi package versions used by the mounted `~/.pi/agent/settings.json` package list.
