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
PORT = int(os.environ.get("CLAW_AGENT_PORT", "8787"))
RUNS_DIR = os.environ.get("CLAW_AGENT_RUNS_DIR", ".claw-runs/devctl")


def emit(obj):
    sys.stdout.write(json.dumps(obj, separators=(",", ":")) + "\n")
    sys.stdout.flush()


def log(msg):
    sys.stderr.write(f"[{PLUGIN}] {msg}\n")
    sys.stderr.flush()


def repo(ctx):
    return Path(ctx.get("repo_root") or os.getcwd()).resolve()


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
    emit({"type": "response", "request_id": rid, "ok": True, "output": {"config_patch": {"set": {
        "services.claw.port": PORT,
        "services.claw.url": f"http://127.0.0.1:{PORT}",
        "services.claw.runs_dir": RUNS_DIR,
        "artifacts.pi_agent_image": IMAGE,
    }, "unset": []}}})


def handle_validate(rid):
    errors = []
    warnings = []
    for tool in ["go", "docker", "make"]:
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
    emit({"type": "response", "request_id": rid, "ok": True, "output": {"valid": len(errors) == 0, "errors": errors, "warnings": warnings}})


def handle_build(rid, ctx):
    root = repo(ctx)
    dry_run = bool(ctx.get("dry_run", False))
    steps = []
    try:
        steps.append(run_step("go-test", ["go", "test", "./..."], root, dry_run=dry_run, timeout=120))
        if steps[-1]["ok"]:
            steps.append(run_step("docker-build", ["make", "docker-build"], root, dry_run=dry_run, timeout=600))
        ok = all(s.get("ok") for s in steps)
        emit({"type": "response", "request_id": rid, "ok": True, "output": {"steps": steps, "artifacts": {"pi_agent_image": IMAGE}}})
    except Exception as e:
        emit({"type": "response", "request_id": rid, "ok": False, "error": {"code": "E_BUILD_FAILED", "message": str(e)}})


def handle_launch(rid):
    emit({"type": "response", "request_id": rid, "ok": True, "output": {"services": [{
        "name": "claw-dashboard",
        "command": ["go", "run", "./cmd/claw-agent", "serve", "--addr", f":{PORT}", "--runs-dir", RUNS_DIR],
        "env": {"CLAW_PI_AGENT_IMAGE": IMAGE},
        "health": {"type": "http", "url": f"http://127.0.0.1:{PORT}/healthz", "timeout_ms": 30000},
    }]}})


def main():
    emit({
        "type": "handshake",
        "protocol_version": "v2",
        "plugin_name": PLUGIN,
        "capabilities": {"ops": ["config.mutate", "validate.run", "build.run", "launch.plan"]},
    })
    for line in sys.stdin:
        if not line.strip():
            continue
        try:
            req = json.loads(line)
            rid = req.get("request_id", "")
            op = req.get("op", "")
            ctx = req.get("ctx", {}) or {}
            if op == "config.mutate":
                handle_config(rid)
            elif op == "validate.run":
                handle_validate(rid)
            elif op == "build.run":
                handle_build(rid, ctx)
            elif op == "launch.plan":
                handle_launch(rid)
            else:
                emit({"type": "response", "request_id": rid, "ok": False, "error": {"code": "E_UNSUPPORTED", "message": f"unsupported op: {op}"}})
        except Exception as e:
            emit({"type": "response", "request_id": req.get("request_id", "") if 'req' in locals() else "", "ok": False, "error": {"code": "E_PLUGIN", "message": str(e)}})


if __name__ == "__main__":
    main()
