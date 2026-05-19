import { describe, expect, it } from 'vitest';
import { dashboardExportUrls, dashboardSessionExportBaseUrl } from './exportUrls';

describe('dashboard export urls', () => {
  it('encodes run ids in export paths', () => {
    expect(dashboardSessionExportBaseUrl('run/id with spaces')).toBe('/api/dashboard/sessions/run%2Fid%20with%20spaces/export');
  });

  it('builds expected artifact and bundle urls', () => {
    const urls = dashboardExportUrls('run-1');
    expect(urls.timelineJSON).toBe('/api/dashboard/sessions/run-1/export/timeline?format=json&download=true');
    expect(urls.outputDB).toBe('/api/dashboard/sessions/run-1/export/artifact/output-db');
    expect(urls.bundleZIP).toBe('/api/dashboard/sessions/run-1/export/bundle.zip');
  });
});
