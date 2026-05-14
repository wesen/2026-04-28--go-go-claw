import { describe, expect, it } from 'vitest';
import { decodeServerFrame, encodePingFrame, encodeSubscribeFrame, encodeUnsubscribeFrame } from './protobuf';

describe('dashboard sessionstream protobuf helpers', () => {
  it('encodes subscribe as sessionstream protobuf JSON oneof', () => {
    expect(JSON.parse(encodeSubscribeFrame('dashboard', 42))).toEqual({
      subscribe: {
        sessionId: 'dashboard',
        sinceSnapshotOrdinal: '42',
      },
    });
  });

  it('encodes unsubscribe and ping as sessionstream protobuf JSON oneofs', () => {
    expect(JSON.parse(encodeUnsubscribeFrame('run-1'))).toEqual({
      unsubscribe: { sessionId: 'run-1' },
    });
    expect(JSON.parse(encodePingFrame('nonce-1'))).toEqual({
      ping: { nonce: 'nonce-1' },
    });
  });

  it('decodes a protobuf JSON uiEvent frame with Any payload', () => {
    const frame = decodeServerFrame({
      uiEvent: {
        sessionId: 'dashboard',
        eventOrdinal: '3',
        name: 'ClawRunUpsert',
        payload: {
          '@type': 'type.googleapis.com/claw.dashboard.v1.ClawRunUpsert',
          run: {
            runId: 'run-1',
            status: 'running',
            startedAtMs: '1710000000000',
          },
        },
      },
    });

    expect(frame.frame.case).toBe('uiEvent');
    if (frame.frame.case !== 'uiEvent') {
      throw new Error(`expected uiEvent, got ${String(frame.frame.case)}`);
    }
    expect(frame.frame.value.sessionId).toBe('dashboard');
    expect(frame.frame.value.eventOrdinal).toBe(3n);
    expect(frame.frame.value.name).toBe('ClawRunUpsert');
    expect(frame.frame.value.payload?.typeUrl).toBe('type.googleapis.com/claw.dashboard.v1.ClawRunUpsert');
  });
});
