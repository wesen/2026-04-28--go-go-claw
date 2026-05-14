export function dashboardSessionExportBaseUrl(runId: string): string {
  return `/api/dashboard/sessions/${encodeURIComponent(runId)}/export`;
}

export function dashboardExportUrls(runId: string) {
  const base = dashboardSessionExportBaseUrl(runId);
  return {
    timelineJSON: `${base}/timeline?format=json&download=true`,
    timelineYAML: `${base}/timeline?format=yaml&download=true`,
    sessionJSONL: `${base}/session-jsonl`,
    rpcEventsJSON: `${base}/rpc-events?format=json&download=true`,
    rpcEventsJSONL: `${base}/rpc-events?format=jsonl&download=true`,
    inputDB: `${base}/artifact/input-db`,
    outputDB: `${base}/artifact/output-db`,
    prompt: `${base}/artifact/prompt`,
    presetJSON: `${base}/artifact/preset-json`,
    hydrationDB: `${base}/artifact/hydration-db`,
    bundleZIP: `${base}/bundle.zip`,
  };
}
