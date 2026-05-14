import { beforeEach, describe, expect, it } from 'vitest';
import {
  clearStreamDebugEntries,
  frontendDebugExport,
  getStreamDebugEntries,
  recordLifecycle,
  recordRawWS,
  setStreamDebugEnabled,
  streamDebugEnabled,
  toggleStreamDebug,
} from './streamDebug';

describe('streamDebug', () => {
  beforeEach(() => {
    clearStreamDebugEntries();
    setStreamDebugEnabled(false);
  });

  it('records only when enabled', () => {
    recordLifecycle('run-1', 'connect-start');
    expect(getStreamDebugEntries()).toHaveLength(0);

    setStreamDebugEnabled(true);
    recordLifecycle('run-1', 'connect-start');
    expect(getStreamDebugEntries()).toHaveLength(1);
    expect(getStreamDebugEntries()[0].type).toBe('ws-lifecycle');
  });

  it('toggles debug recording', () => {
    expect(streamDebugEnabled()).toBe(false);
    expect(toggleStreamDebug()).toBe(true);
    expect(streamDebugEnabled()).toBe(true);
  });

  it('exports entries with schema and run id', () => {
    setStreamDebugEnabled(true);
    recordRawWS('run-1', '{"hello":true}');
    const exported = frontendDebugExport('run-1');
    expect(exported.schemaVersion).toBe('claw.frontendDebug.v1');
    expect(exported.runId).toBe('run-1');
    expect(exported.entries[0].raw).toBe('{"hello":true}');
  });
});
