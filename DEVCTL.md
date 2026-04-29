# devctl workflow

This repo has a devctl startup system for the Claw/pi dashboard runtime.

## Start everything

```bash
devctl up --force --timeout 900s
```

The devctl plugin will:

1. run `go test ./...`,
2. run `make docker-build` to ensure `claw-pi-agent:latest` exists and includes pinned pi packages,
3. start the dashboard service:

```bash
go run ./cmd/claw-agent serve --addr :8787 --runs-dir .claw-runs/devctl
```

The dashboard is available at:

```text
http://127.0.0.1:8787/
```

The default output DB for the devctl-managed server is:

```text
.claw-runs/devctl/claw-output.db
```

## Inspect status and logs

```bash
devctl status
devctl logs --service claw-dashboard
devctl logs --service claw-dashboard --stderr
devctl logs --service claw-dashboard --follow
```

## Stop everything

```bash
devctl down
```

## Useful checks

```bash
devctl plugins list
devctl plan --timeout 60s
curl http://127.0.0.1:8787/healthz
```

## Notes

- `.devctl/` is local runtime state and is ignored by Git.
- `.claw-runs/` contains run DBs/session logs and is ignored by Git.
- `Dockerfile.pi-agent` pins the pi package versions used by the mounted `~/.pi/agent/settings.json` package list.
