# Reusable Claw Runtime API

This repository exposes two reusable Go packages for agent-run orchestration.

## `pkg/pirpc`

`pkg/pirpc` is the low-level and managed client for `pi --mode rpc`.

Use it when a caller wants to own a pi RPC subprocess directly:

```go
sess, err := pirpc.StartSession(ctx, pirpc.StartOptions{
    Command: "pi",
    Args: []string{"--mode", "rpc", "--session", "run/session.jsonl"},
})
result, err := sess.PromptAndWait(ctx, prompt, pirpc.PromptOptions{
    Timeout: 5 * time.Minute,
})
for _, tool := range result.ToolResults {
    // tool.Details contains the structured tool payload.
}
```

Important properties:

- JSONL frames are read without `bufio.Scanner`, so large frames are supported.
- Raw frames are preserved for audit and replay.
- `PromptAndWait` collects frames until `agent_end`.
- `ParseToolResult` extracts `tool_execution_end.details` without interpreting domain schemas.
- `CloseStdin` and `Kill` separate graceful input close from immediate process termination.

## `pkg/clawrun`

`pkg/clawrun` is the reusable run substrate. A run has:

- an input SQLite database,
- an output SQLite database,
- a pi session file,
- local or Dockerized pi execution,
- optional pi model/provider/extension arguments,
- standard output tables for runs, events, messages, and raw RPC frames.

Use it when a domain tool wants a complete run ledger instead of only a raw pi process:

```go
rt := clawrun.New(".claw-runs")
run, err := rt.StartRun(ctx, clawrun.StartRequest{
    RunID:        "example-run",
    InputDBPath:  "input.db",
    OutputDBPath: "output.db",
    SessionPath:  "session.jsonl",
    Prompt:       "Read /data/input.db and write outputs.",
    PiMode:       "rpc",
    NoDocker:     true,
    Model:        "kimi-coding/kimi-for-coding",
    NoExtensions: true,
    Extensions:   []string{"generated-extension.ts"},
    Wait:         true,
    Observer: clawrun.ObserverHooks{
        OnToolResult: func(ctx context.Context, runID string, tool pirpc.ToolResult) {
            // Domain-specific extraction code can inspect tool.Details here.
        },
    },
})
```

For Dockerized RPC, `StartRun` preserves the required `docker run -i` behavior so pi's stdin remains open.

Domain packages should keep their own domain logic outside this package. For example, a therapist extraction tool should own scenario YAML, provider selection, generated extraction schemas, benchmark rules, and import back into its main database. `clawrun` should only own execution and observability.
