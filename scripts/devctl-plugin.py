#!/usr/bin/env python3
import json
import os
import shutil
import subprocess
import sys
import time
from pathlib import Path

PLUGIN = "claw-agent-runtime"
IMAGE = os.environ.get("CLAW_PI_AGENT_IMAGE", "claw-pi-agent:latest")
MODE = os.environ.get("CLAW_DEVCTL_MODE", "fullstack")
BACKEND_PORT = int(os.environ.get("CLAW_AGENT_PORT", "8787"))
WEB_PORT = int(os.environ.get("CLAW_WEB_PORT", "5173"))
STORYBOOK_PORT = int(os.environ.get("CLAW_STORYBOOK_PORT", "6009"))
RUNS_DIR = os.environ.get("CLAW_AGENT_RUNS_DIR", ".claw-runs/devctl")
DASHBOARD_DB = os.environ.get("CLAW_DASHBOARD_DB", f"{RUNS_DIR}/dashboard-sessionstream.db")
DOCKER_BUILD = os.environ.get("CLAW_DEVCTL_DOCKER_BUILD", "1") not in ("0", "false", "False", "no", "NO")


def emit(obj):
    sys.stdout.write(json.dumps(obj, separators=(",", ":")) + "\n")
    sys.stdout.flush()


def log(msg):
    sys.stderr.write(f"[{PLUGIN}] {msg}\n")
    sys.stderr.flush()


def repo(ctx):
    return Path(ctx.get("repo_root") or os.getcwd()).resolve()


def mode_services():
    if MODE == "backend":
        return {"backend"}
    if MODE == "web":
        return {"web"}
    if MODE == "storybook":
        return {"storybook"}
    # default/fullstack
    return {"backend", "web"}


def needs_web():
    return bool(mode_services() & {"web", "storybook"})


def deadline_timeout(ctx, default):
    deadline = ctx.get("deadline_ms")
    if not deadline:
        return default
    remaining = (int(deadline) / 1000) - time.time() - 1
    # devctl may pass an operation/global deadline that is already nearly
    # expired by the time later build steps run. Returning 1 second here makes
    # long-but-expected steps such as `make docker-build` fail immediately even
    # though the operator did not request a one-second subprocess timeout.
    # In that near-expired case, let the subprocess use its normal step budget;
    # devctl itself can still enforce the outer operation timeout.
    if remaining <= 5:
        log(f"deadline nearly expired ({remaining:.1f}s remaining); using step timeout {default}s")
        return default
    return min(default, remaining)


def run_step(name, cmd, cwd, dry_run=False, timeout=None):
    start = time.time()
    log(f"{name}: {' '.join(cmd)} (cwd={cwd})")
    if dry_run:
        return {"name": name, "ok": True, "duration_ms": 0, "skipped": True}
    proc = subprocess.run(cmd, cwd=str(cwd), text=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout)
    if proc.stdout:
        log(proc.stdout.rstrip())
    if proc.stderr:
        log(proc.stderr.rstrip())
    return {"name": name, "ok": proc.returncode == 0, "duration_ms": int((time.time() - start) * 1000), "exit_code": proc.returncode}


def handle_config(rid):
    services = mode_services()
    patch = {
        "devctl.mode": MODE,
        "artifacts.pi_agent_image": IMAGE,
    }
    if "backend" in services:
        patch.update({
            "services.claw.port": BACKEND_PORT,
            "services.claw.url": f"http://127.0.0.1:{BACKEND_PORT}",
            "services.claw.runs_dir": RUNS_DIR,
            "services.claw.dashboard_db": DASHBOARD_DB,
        })
    if "web" in services:
        patch.update({
            "services.web.port": WEB_PORT,
            "services.web.url": f"http://127.0.0.1:{WEB_PORT}",
            "services.web.backend_target": f"http://127.0.0.1:{BACKEND_PORT}",
        })
    if "storybook" in services:
        patch.update({
            "services.storybook.port": STORYBOOK_PORT,
            "services.storybook.url": f"http://127.0.0.1:{STORYBOOK_PORT}",
        })
    emit({"type": "response", "request_id": rid, "ok": True, "output": {"config_patch": {"set": patch, "unset": []}}})


def handle_validate(rid, ctx):
    root = repo(ctx)
    errors = []
    warnings = []
    services = mode_services()

    for tool in ["python3"]:
        if not shutil.which(tool):
            errors.append({"code": "E_MISSING_TOOL", "message": f"missing required tool: {tool}"})

    if "backend" in services:
        for tool in ["go"]:
            if not shutil.which(tool):
                errors.append({"code": "E_MISSING_TOOL", "message": f"missing required tool: {tool}"})
        if DOCKER_BUILD:
            for tool in ["docker", "make"]:
                if not shutil.which(tool):
                    errors.append({"code": "E_MISSING_TOOL", "message": f"missing required tool: {tool}"})
            if shutil.which("docker"):
                try:
                    subprocess.run(["docker", "info"], stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True, timeout=10, check=True)
                except Exception as e:
                    errors.append({"code": "E_DOCKER_UNAVAILABLE", "message": f"docker daemon is not available: {e}"})
        pi_home = Path.home() / ".pi" / "agent"
        if not pi_home.exists():
            warnings.append({"code": "W_PI_HOME_MISSING", "message": f"pi home not found at {pi_home}; runs may not have credentials"})

    if needs_web():
        for tool in ["node", "pnpm"]:
            if not shutil.which(tool):
                errors.append({"code": "E_MISSING_TOOL", "message": f"missing required tool: {tool}"})
        if not (root / "web" / "package.json").exists():
            errors.append({"code": "E_WEB_PACKAGE_MISSING", "message": "web/package.json not found"})
        if not (root / "web" / "node_modules").exists():
            warnings.append({"code": "W_WEB_NODE_MODULES_MISSING", "message": "web/node_modules missing; prepare.run will run pnpm install"})

    emit({"type": "response", "request_id": rid, "ok": True, "output": {"valid": len(errors) == 0, "errors": errors, "warnings": warnings}})


def handle_prepare(rid, ctx):
    root = repo(ctx)
    dry_run = bool(ctx.get("dry_run", False))
    steps = []
    try:
        if needs_web():
            steps.append(run_step("pnpm-install", ["pnpm", "install", "--frozen-lockfile"], root / "web", dry_run=dry_run, timeout=deadline_timeout(ctx, 180)))
        emit({"type": "response", "request_id": rid, "ok": True, "output": {"steps": steps}})
    except Exception as e:
        emit({"type": "response", "request_id": rid, "ok": False, "error": {"code": "E_PREPARE_FAILED", "message": str(e)}})


def handle_build(rid, ctx):
    root = repo(ctx)
    dry_run = bool(ctx.get("dry_run", False))
    steps = []
    services = mode_services()
    try:
        if "backend" in services:
            steps.append(run_step("go-test", ["go", "test", "./..."], root, dry_run=dry_run, timeout=deadline_timeout(ctx, 120)))
            if steps[-1]["ok"] and DOCKER_BUILD:
                steps.append(run_step("docker-build", ["make", "docker-build"], root, dry_run=dry_run, timeout=deadline_timeout(ctx, 600)))
        if needs_web():
            steps.append(run_step("web-typecheck", ["pnpm", "typecheck"], root / "web", dry_run=dry_run, timeout=deadline_timeout(ctx, 120)))
        emit({"type": "response", "request_id": rid, "ok": True, "output": {"steps": steps, "artifacts": {"pi_agent_image": IMAGE}}})
    except Exception as e:
        emit({"type": "response", "request_id": rid, "ok": False, "error": {"code": "E_BUILD_FAILED", "message": str(e)}})


def service_backend():
    cmd = (
        f"mkdir -p {shell_quote(RUNS_DIR)} && "
        f"exec go run ./cmd/claw-agent serve "
        f"--addr :{BACKEND_PORT} "
        f"--runs-dir {shell_quote(RUNS_DIR)} "
        f"--dashboard-db {shell_quote(DASHBOARD_DB)}"
    )
    return {
        "name": "claw-dashboard",
        "command": ["bash", "--noprofile", "--norc", "-lc", cmd],
        "env": {"CLAW_PI_AGENT_IMAGE": IMAGE},
        "health": {"type": "http", "url": f"http://127.0.0.1:{BACKEND_PORT}/healthz", "timeout_ms": 30000},
    }


def service_web():
    return {
        "name": "claw-web",
        "cwd": "web",
        "command": ["bash", "--noprofile", "--norc", "-lc", f"exec pnpm dev --host 127.0.0.1 --port {WEB_PORT}"],
        "env": {"VITE_BACKEND_TARGET": f"http://127.0.0.1:{BACKEND_PORT}"},
        "health": {"type": "http", "url": f"http://127.0.0.1:{WEB_PORT}", "timeout_ms": 30000},
    }


def service_storybook():
    return {
        "name": "claw-storybook",
        "cwd": "web",
        "command": ["bash", "--noprofile", "--norc", "-lc", f"exec pnpm storybook --port {STORYBOOK_PORT} --host 127.0.0.1"],
        "health": {"type": "http", "url": f"http://127.0.0.1:{STORYBOOK_PORT}", "timeout_ms": 45000},
    }


def shell_quote(value):
    return "'" + str(value).replace("'", "'\\''") + "'"


def handle_launch(rid):
    services = []
    selected = mode_services()
    if "backend" in selected:
        services.append(service_backend())
    if "web" in selected:
        services.append(service_web())
    if "storybook" in selected:
        services.append(service_storybook())
    emit({"type": "response", "request_id": rid, "ok": True, "output": {"services": services}})


def main():
    emit({
        "type": "handshake",
        "protocol_version": "v2",
        "plugin_name": PLUGIN,
        "capabilities": {"ops": ["config.mutate", "validate.run", "prepare.run", "build.run", "launch.plan"]},
    })
    for line in sys.stdin:
        if not line.strip():
            continue
        req = {}
        try:
            req = json.loads(line)
            rid = req.get("request_id", "")
            op = req.get("op", "")
            ctx = req.get("ctx", {}) or {}
            if op == "config.mutate":
                handle_config(rid)
            elif op == "validate.run":
                handle_validate(rid, ctx)
            elif op == "prepare.run":
                handle_prepare(rid, ctx)
            elif op == "build.run":
                handle_build(rid, ctx)
            elif op == "launch.plan":
                handle_launch(rid)
            else:
                emit({"type": "response", "request_id": rid, "ok": False, "error": {"code": "E_UNSUPPORTED", "message": f"unsupported op: {op}"}})
        except Exception as e:
            emit({"type": "response", "request_id": req.get("request_id", "") if isinstance(req, dict) else "", "ok": False, "error": {"code": "E_PLUGIN", "message": str(e)}})


if __name__ == "__main__":
    main()
