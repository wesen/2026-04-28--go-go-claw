// Protocol types matching the sessionstream WebSocket transport
// as documented in the frontend handoff and sessionstream/ws/server.go

// ─── Entity kinds ────────────────────────────────────────────────────────────

export type EntityKind =
  | 'ClawRun'
  | 'ClawMessage'
  | 'ClawToolExecution'
  | 'ClawBashExecution'
  | 'ClawThinking'
  | 'ClawRawFrame';

// ─── Protobuf payload shapes (lowerCamelCase from protojson) ────────────────

export interface ClawRunEntity {
  runId: string;
  inputDbPath: string;
  outputDbPath: string;
  agentImage: string;
  status: string;
  error: string;
  startedAtMs: number;
  finishedAtMs: number;
  durationMs: number;
  prompt: string;
}

export interface ClawMessageEntity {
  messageId: string;
  runId: string;
  role: string;
  text: string;
  streaming: boolean;
  finishReason: string;
  parentMessageId: string;
  createdAtMs: number;
  updatedAtMs: number;
}

export interface ClawToolExecutionEntity {
  toolCallId: string;
  runId: string;
  toolName: string;
  input: string;
  result: string;
  status: string;
  startedAtMs: number;
  finishedAtMs: number;
  durationMs: number;
}

export interface ClawBashExecutionEntity {
  executionId: string;
  runId: string;
  command: string;
  output: string;
  exitCode: number;
  executedAtMs: number;
}

export interface ClawThinkingEntity {
  messageId: string;
  runId: string;
  text: string;
  streaming: boolean;
  parentMessageId: string;
}

export interface ClawRawFrameEntity {
  frameId: string;
  runId: string;
  frameType: string;
  rawJson: string;
  observedAtMs: number;
}

// ─── Timeline entity (what the store holds) ──────────────────────────────────

export interface TimelineEntity {
  kind: EntityKind | string;
  id: string;
  tombstone: boolean;
  payload: Record<string, unknown>;
}

// ─── UI event names ─────────────────────────────────────────────────────────

export type UIEventName =
  | 'ClawRunUpsert'
  | 'ClawMessageUpsert'
  | 'ClawToolExecutionUpsert'
  | 'ClawBashExecutionUpsert'
  | 'ClawThinkingUpsert'
  | 'ClawRawFrameUpsert'
  | 'ClawRunListChanged';

// ─── WebSocket frame types ──────────────────────────────────────────────────

export interface HelloFrame {
  type: 'hello';
  connectionId: string;
}

export interface SnapshotFrame {
  type: 'snapshot';
  sessionId: string;
  ordinal: string;
  entities?: SnapshotEntity[];
}

export interface SubscribedFrame {
  type: 'subscribed';
  sessionId: string;
  sinceOrdinal: string;
}

export interface UnsubscribedFrame {
  type: 'unsubscribed';
  sessionId: string;
}

export interface UIEventFrame {
  type: 'ui-event';
  sessionId: string;
  ordinal: string;
  name: UIEventName | string;
  payload: Record<string, unknown>;
}

export interface ErrorFrame {
  type: 'error';
  sessionId?: string;
  error: string;
}

export interface PingFrame {
  type: 'ping';
}

export interface PongFrame {
  type: 'pong';
}

export type ServerFrame =
  | HelloFrame
  | SnapshotFrame
  | SubscribedFrame
  | UnsubscribedFrame
  | UIEventFrame
  | ErrorFrame
  | PingFrame
  | PongFrame
  | Record<string, unknown>;

export interface SnapshotEntity {
  kind: string;
  id: string;
  tombstone?: boolean;
  payload?: Record<string, unknown>;
}

// ─── Client → server frames ─────────────────────────────────────────────────

export interface ClientSubscribeFrame {
  type: 'subscribe';
  sessionId: string;
  sinceOrdinal: string;
}

export interface ClientUnsubscribeFrame {
  type: 'unsubscribe';
  sessionId: string;
}

// ─── HTTP response shapes ───────────────────────────────────────────────────

export interface DashboardSessionResponse {
  sessionId: string;
  runId: string;
  accepted: boolean;
  status: string;
}

export interface DashboardSnapshotResponse {
  sessionId: string;
  snapshotOrdinal: string;
  status: string;
  entities: SnapshotEntity[];
}

export interface StartRunRequest {
  run_id?: string;
  input_db_path?: string;
  output_db_path?: string;
  agent_image?: string;
  prompt?: string;
  session_path?: string;
  pi_home_path?: string;
  pi_home_read_only?: boolean;
  no_docker?: boolean;
  pi_mode?: string;
}
