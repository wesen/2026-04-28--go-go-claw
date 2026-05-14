import { describe, expect, it } from 'vitest';
import { decodeServerFrame } from './protobuf';
import { parseSnapshotEntities } from './snapshotMapping';
import { parseUIEventEntities } from './uiEventMapping';

function uiEventFrame(raw: unknown) {
  const frame = decodeServerFrame(raw);
  if (frame.frame.case !== 'uiEvent') {
    throw new Error(`expected uiEvent, got ${String(frame.frame.case)}`);
  }
  return frame.frame.value;
}

function snapshotFrame(raw: unknown) {
  const frame = decodeServerFrame(raw);
  if (frame.frame.case !== 'snapshot') {
    throw new Error(`expected snapshot, got ${String(frame.frame.case)}`);
  }
  return frame.frame.value;
}

describe('dashboard protobuf websocket mapping', () => {
  it('maps ClawRunUpsert Any payloads into store entities', () => {
    const entities = parseUIEventEntities(uiEventFrame({
      uiEvent: {
        sessionId: 'dashboard',
        eventOrdinal: '3',
        name: 'ClawRunUpsert',
        payload: {
          '@type': 'type.googleapis.com/claw.dashboard.v1.ClawRunUpsert',
          run: {
            runId: 'run-1',
            status: 'running',
            inputDbPath: '/tmp/input.db',
            outputDbPath: '/tmp/output.db',
            startedAtMs: '1710000000000',
          },
        },
      },
    }));

    expect(entities).toHaveLength(1);
    expect(entities[0]).toMatchObject({
      kind: 'ClawRun',
      id: 'run-1',
      tombstone: false,
      sortTimeMs: 1710000000000,
      payload: {
        runId: 'run-1',
        inputDbPath: '/tmp/input.db',
        outputDbPath: '/tmp/output.db',
        agentImage: '',
        status: 'running',
        error: '',
        startedAtMs: 1710000000000,
        finishedAtMs: 0,
        durationMs: 0,
        prompt: '',
      },
    });
  });

  it('maps ClawRunListChanged into ClawRun entity upserts', () => {
    const entities = parseUIEventEntities(uiEventFrame({
      uiEvent: {
        sessionId: 'dashboard',
        eventOrdinal: '9',
        name: 'ClawRunListChanged',
        payload: {
          '@type': 'type.googleapis.com/claw.dashboard.v1.ClawRunListChanged',
          runs: [
            { runId: 'run-1', status: 'running' },
            { runId: 'run-2', status: 'completed', durationMs: '50' },
          ],
        },
      },
    }));

    expect(entities.map((entity) => [entity.id, entity.payload.status, entity.payload.durationMs])).toEqual([
      ['run-1', 'running', 0],
      ['run-2', 'completed', 50],
    ]);
  });

  it('maps snapshot Any payloads into store entities', () => {
    const entities = parseSnapshotEntities(snapshotFrame({
      snapshot: {
        sessionId: 'run-1',
        snapshotOrdinal: '11',
        entities: [{
          kind: 'ClawMessage',
          id: 'msg-1',
          createdOrdinal: '7',
          lastEventOrdinal: '8',
          payload: {
            '@type': 'type.googleapis.com/claw.dashboard.v1.ClawMessageEntity',
            messageId: 'msg-1',
            runId: 'run-1',
            role: 'assistant',
            text: 'hello',
            streaming: true,
            createdAtMs: '1710000000001',
            updatedAtMs: '1710000000002',
          },
        }],
      },
    }));

    expect(entities).toHaveLength(1);
    expect(entities[0]).toMatchObject({
      kind: 'ClawMessage',
      id: 'msg-1',
      tombstone: false,
      firstOrdinal: 7,
      lastOrdinal: 8,
      sortTimeMs: 1710000000001,
      payload: {
        messageId: 'msg-1',
        runId: 'run-1',
        role: 'assistant',
        text: 'hello',
        streaming: true,
        createdAtMs: 1710000000001,
        updatedAtMs: 1710000000002,
      },
    });
  });
});
