import { useState } from 'react';
import { dashboardExportUrls } from '@/services/exportUrls';
import { downloadFrontendDebugJSON, getStreamDebugEntries } from '@/ws/streamDebug';
import './RunExportMenu.css';

export interface RunExportMenuProps {
  runId: string;
}

export function RunExportMenu({ runId }: RunExportMenuProps) {
  const [open, setOpen] = useState(false);
  const urls = dashboardExportUrls(runId);
  const frontendCount = getStreamDebugEntries().length;

  return (
    <span className="run-export-menu">
      <button type="button" className="run-export-menu__button" onClick={() => setOpen((prev) => !prev)}>
        Export ▾
      </button>
      {open ? (
        <>
          <button type="button" aria-label="Close export menu" className="run-export-menu__backdrop" onClick={() => setOpen(false)} />
          <div className="run-export-menu__menu" role="menu">
            <ExportLink label="Timeline JSON" href={urls.timelineJSON} onClick={() => setOpen(false)} />
            <ExportLink label="Timeline YAML" href={urls.timelineYAML} onClick={() => setOpen(false)} />
            <ExportLink label="Session JSONL" href={urls.sessionJSONL} onClick={() => setOpen(false)} />
            <ExportLink label="RPC Events JSON" href={urls.rpcEventsJSON} onClick={() => setOpen(false)} />
            <ExportLink label="RPC Events JSONL" href={urls.rpcEventsJSONL} onClick={() => setOpen(false)} />
            <ExportLink label="Input DB" href={urls.inputDB} onClick={() => setOpen(false)} />
            <ExportLink label="Output DB" href={urls.outputDB} onClick={() => setOpen(false)} />
            <ExportLink label="Prompt Markdown" href={urls.prompt} onClick={() => setOpen(false)} />
            <ExportLink label="Preset JSON" href={urls.presetJSON} onClick={() => setOpen(false)} />
            <ExportLink label="Hydration DB" href={urls.hydrationDB} onClick={() => setOpen(false)} />
            <ExportButton label={`Frontend Events JSON (${frontendCount})`} onClick={() => { downloadFrontendDebugJSON(runId); setOpen(false); }} />
            <ExportLink label="Full Debug ZIP" href={urls.bundleZIP} onClick={() => setOpen(false)} strong />
          </div>
        </>
      ) : null}
    </span>
  );
}

function ExportLink({ label, href, onClick, strong = false }: { label: string; href: string; onClick: () => void; strong?: boolean }) {
  return <a className="run-export-menu__item" data-strong={strong || undefined} href={href} download onClick={onClick}>{label}</a>;
}

function ExportButton({ label, onClick }: { label: string; onClick: () => void }) {
  return <button type="button" className="run-export-menu__item" onClick={onClick}>{label}</button>;
}
