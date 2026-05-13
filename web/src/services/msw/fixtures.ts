import type { ClawRunEntity, ClawMessageEntity, ClawToolExecutionEntity, ClawBashExecutionEntity, ClawThinkingEntity, ClawRawFrameEntity } from '@/types';

export const fixtures = {
  runs: [
    {
      runId: 'run-1',
      inputDbPath: 'tmp/input.db',
      outputDbPath: 'tmp/output.db',
      agentImage: 'claw-pi-agent:latest',
      status: 'running',
      error: '',
      startedAtMs: Date.now() - 5000,
      finishedAtMs: 0,
      durationMs: 0,
      prompt: 'Inspect /data/input.db and summarize what you found.',
    },
    {
      runId: 'run-2',
      inputDbPath: 'tmp/orders.db',
      outputDbPath: 'tmp/output2.db',
      agentImage: 'claw-pi-agent:latest',
      status: 'completed',
      error: '',
      startedAtMs: Date.now() - 60000,
      finishedAtMs: Date.now() - 40000,
      durationMs: 20000,
      prompt: 'Count rows in all tables and report the largest.',
    },
    {
      runId: 'run-3',
      inputDbPath: 'tmp/failed.db',
      outputDbPath: 'tmp/output3.db',
      agentImage: 'claw-pi-agent:latest',
      status: 'failed',
      error: 'container exited with code 1',
      startedAtMs: Date.now() - 120000,
      finishedAtMs: Date.now() - 119000,
      durationMs: 1000,
      prompt: 'Analyze query performance.',
    },
  ] satisfies ClawRunEntity[],

  message: {
    messageId: 'msg-1',
    runId: 'run-1',
    role: 'assistant',
    text: 'I found 3 tables in the database:\n\n| Table | Rows |\n|---|---|\n| users | 1,240 |\n| orders | 8,900 |\n| products | 340 |',
    streaming: false,
    finishReason: 'stop',
    parentMessageId: '',
    createdAtMs: Date.now() - 2000,
    updatedAtMs: Date.now(),
  } satisfies ClawMessageEntity,

  streamingMessage: {
    messageId: 'msg-2',
    runId: 'run-1',
    role: 'assistant',
    text: 'I need to check the',
    streaming: true,
    finishReason: '',
    parentMessageId: '',
    createdAtMs: Date.now() - 500,
    updatedAtMs: Date.now(),
  } satisfies ClawMessageEntity,

  thinking: {
    messageId: 'think-1',
    runId: 'run-1',
    text: 'I need to inspect the database schema first. Let me check the available tables and their foreign key relationships before making recommendations.',
    streaming: false,
    parentMessageId: '',
  } satisfies ClawThinkingEntity,

  toolExecution: {
    toolCallId: 'tc-1',
    runId: 'run-1',
    toolName: 'read_file',
    input: '{"path": "/data/input.db"}',
    result: 'OK',
    status: 'completed',
    startedAtMs: Date.now() - 2000,
    finishedAtMs: Date.now(),
    durationMs: 2000,
  } satisfies ClawToolExecutionEntity,

  bashExecution: {
    executionId: 'bash-1',
    runId: 'run-1',
    command: 'sqlite3 /data/input.db ".tables"',
    output: 'users          orders         products',
    exitCode: 0,
    executedAtMs: Date.now() - 3000,
  } satisfies ClawBashExecutionEntity,

  rawFrame: {
    frameId: 'rf-1',
    runId: 'run-1',
    frameType: 'compaction_progress',
    rawJson: '{"type":"compaction_progress","percent":42}',
    observedAtMs: Date.now(),
  } satisfies ClawRawFrameEntity,
};
