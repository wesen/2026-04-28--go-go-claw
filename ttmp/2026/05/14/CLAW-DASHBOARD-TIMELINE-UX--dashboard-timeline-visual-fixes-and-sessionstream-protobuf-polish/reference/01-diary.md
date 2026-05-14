---
Title: Diary
Ticket: CLAW-DASHBOARD-TIMELINE-UX
Status: active
Topics:
    - dashboard
    - frontend
    - protobuf
    - sessionstream
    - ux
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Chronological diary for the dashboard timeline UX and sessionstream protobuf polish ticket."
LastUpdated: 2026-05-14T16:35:00-04:00
WhatFor: "Use this to understand what was investigated, what was documented, what failed, and how to continue implementing the visual fixes."
WhenToUse: "Before resuming CLAW-DASHBOARD-TIMELINE-UX."
---

# Diary

## Goal

This diary records creation of the `CLAW-DASHBOARD-TIMELINE-UX` ticket and the first design pass for fixing visual timeline issues after the dashboard RPC/protobuf cutover.

## Step 1: Create the timeline UX ticket and implementation guide

The first step was to turn the reported UI problems into a durable docmgr ticket with a concrete implementation plan. The user’s issues all point at one connected subsystem: live pi RPC frames arrive in the right sequence, but the frontend currently normalizes them into kind buckets and then renders those buckets in a fixed kind order. That breaks interleaving, makes tool calls feel detached from results, and hides useful frame fields such as `args`.

I created a ticket, wrote a detailed intern-facing guide, added a task list, and captured evidence from the real inventory reorder run. The guide explains the whole path from pi RPC JSONL frames through Go frame mapping, sessionstream projection, protobuf WebSocket transport, TypeScript normalization, Redux ordering, and React card rendering.

### Prompt Context

**User prompt (verbatim):** "Issues I see:

- render thinking blocks as markdown and leave them expanded as default
- print date / time in the headers of the individual blocks
- use th eproper order of blocks, for interleaving thinking and tool calls / results and messages and all that.
- the code block css has weird underlines that make the text hard to read
- show tool call arguments and group the tool call to match the tool call results
- not sure what show raw frame does (?)
- the sidebar should not overlap the main timeline, the main timeline needs to shrink to its available size

Create a new docmgr ticket for addressing all these visual issues and sessionstream protobuf stuff.

You can look at this session for example to see if you can track what is going on:

 {"message":{"messageId":"054458c2b30445988bcebfbcdb5cd85e","runId":"inventory-reorder-v1-20260514T194913.819471434","role":"assistant","text":"All results have been written to `/data/output.db`. Here' ...

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

Keep a diary as you work"

**Assistant interpretation:** Create a new docmgr ticket for dashboard timeline visual fixes, investigate the referenced inventory reorder run enough to explain likely causes, write a detailed implementation guide for an intern, upload it to reMarkable, and maintain a diary.

**Inferred user intent:** The user wants the next implementer to fix the live dashboard transcript rendering correctly rather than applying isolated cosmetic patches. The design needs to connect UI symptoms to sessionstream protobuf ordering, RPC frame mapping, tool grouping, and layout constraints.

### What I did

- Created docmgr ticket `CLAW-DASHBOARD-TIMELINE-UX` with title `Dashboard timeline visual fixes and sessionstream protobuf polish`.
- Added design document `ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md`.
- Added diary document `ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md`.
- Replaced the placeholder task list with phased implementation tasks.
- Inspected frontend files that shape timeline rendering and layout:
  - `web/src/App.tsx`
  - `web/src/store/dashboardSlice.ts`
  - `web/src/types/dashboard.ts`
  - `web/src/ws/snapshotMapping.ts`
  - `web/src/ws/uiEventMapping.ts`
  - `web/src/components/organisms/Timeline/Timeline.tsx`
  - `web/src/components/molecules/ThinkingCard/ThinkingCard.tsx`
  - `web/src/components/molecules/ToolCard/ToolCard.tsx`
  - `web/src/components/atoms/CollapsibleCode/CollapsibleCode.css`
  - `web/src/components/organisms/DebugPane/DebugPane.css`
- Inspected backend files that map and project RPC frames:
  - `internal/dashboard/frame_mapper.go`
  - `internal/dashboard/projector.go`
  - `proto/claw/dashboard/v1/dashboard.proto`
- Investigated the referenced run at `.claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/`.
- Queried `output.db` and found detailed RPC events in the `rpc_events` table.
- Added source evidence at `sources/01-inventory-reorder-rpc-evidence.md`.

### Why

- The UI symptoms have a shared root: the dashboard needs to preserve event order and entity grouping after protobuf/sessionstream normalization.
- A new intern needs to understand the full system boundary before changing React components, because the correct fix may require mapper, projector, WebSocket, Redux, and CSS changes.
- The referenced run provides real evidence that tool frames include `args`, while the current Go mapper only checks `input`, `arguments`, and `command`.

### What worked

- The docmgr ticket and design/reference documents were created successfully.
- The real run artifacts existed locally.
- The `rpc_events` table clearly showed the interleaved stream and real tool frames.
- The frontend code confirmed that `App.tsx` currently renders entities by `RENDER_ORDER`, which explains incorrect block order.
- The code inspection identified likely implementation targets for each user-visible issue.

### What didn't work

- The first attempt to query RPC event counts used the wrong column name:
  - Command: `sqlite3 ... "select type, count(*) from rpc_events group by type order by count(*) desc;"`
  - Error: `Error: in prepare, no such column: type`
- The correct column is `event_type`, as shown by `.schema rpc_events`.
- `session.jsonl` did not contain the detailed RPC frame types expected for this debugging task; it contained high-level session entries. The detailed stream was in `output.db.rpc_events`.

### What I learned

- The inventory reorder run had `1264` `message_update` frames, `818` `extension_ui_request` frames, `13` tool starts, and `13` tool ends.
- Real tool start frames use `args`, for example `"args":{"command":"sqlite3 /data/input.db \".schema\""}`.
- The current frontend type `TimelineEntity` does not preserve UI event ordinals, so the selected-run timeline cannot sort by the true live sequence after normalization.
- The current `DebugPane` uses `position: fixed`, which explains why it can overlay the timeline instead of shrinking available space.

### What was tricky to build

- The main tricky point was distinguishing three different order concepts: RPC database row order, sessionstream UI event ordinal, and frontend per-kind insertion order. The symptoms are visual, but the fix is not purely CSS. If the implementation only changes component order constants, later tool updates can still jump around or remain grouped incorrectly.
- Another tricky point was that tool grouping is already conceptually correct in the protobuf model because `ClawToolExecutionEntity` is keyed by `toolCallId`; the visible problem is likely a combination of mapper input extraction (`args` not captured) and frontend ordering metadata, not a need for a completely new tool entity type.

### What warrants a second pair of eyes

- The recommendation to use frontend-only `firstOrdinal`/`lastOrdinal` should be reviewed against current sessionstream snapshot semantics. If snapshots can expose true per-entity ordinals, the cleaner long-term fix is to use those rather than infer order in the frontend.
- Any schema-level protobuf changes should be reviewed carefully because the project intentionally separates generated wire types from Redux/view types.
- Layout changes should be checked in Storybook and in a real browser because long code blocks can defeat flex/grid shrink behavior unless `min-width: 0` is applied at the right containers.

### What should be done in the future

- Implement the phases in `tasks.md`.
- Add a replay fixture based on the inventory reorder RPC sequence so ordering can be tested without rerunning a live agent.
- Consider a later backend/sessionstream change to persist entity first/last ordinals in snapshots if reconnect ordering remains insufficient.

### Code review instructions

- Start with the design guide and the source evidence file.
- For backend work, review `internal/dashboard/frame_mapper.go` first, especially `parseToolFrame` and handling of `args`.
- For frontend order work, review `web/src/App.tsx`, `web/src/store/dashboardSlice.ts`, and `web/src/types/dashboard.ts`.
- For rendering work, review `ThinkingCard`, `ToolCard`, `CollapsibleCode`, `Timestamp`, `Timeline`, `DebugPane`, and `DashboardShell`.
- Validate with:
  - `go test ./internal/dashboard ./internal/api`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `cd web && pnpm build`
  - a browser run at `http://127.0.0.1:5173` with the debug pane open.

### Technical details

Useful evidence commands:

```bash
cd /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw
sqlite3 .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db ".schema rpc_events"
sqlite3 .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db \
  "select event_type, count(*) from rpc_events group by event_type order by count(*) desc;"
sqlite3 -json .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db \
  "select id,event_type,raw_json from rpc_events where event_type like 'tool_execution_%' limit 12;"
```

## Step 2: Validate docmgr hygiene and upload the guide to reMarkable

After writing the guide and evidence notes, I ran `docmgr doctor` on the new ticket. The first validation pass found two hygiene issues: `ux` was not yet in the ticket vocabulary, and the manually created evidence source file had no docmgr frontmatter. I fixed both issues, reran the doctor check, and then uploaded the guide bundle to reMarkable.

The uploaded bundle includes the implementation guide, the inventory reorder RPC evidence note, and this diary. It is available on reMarkable at `/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX` as `CLAW_DASHBOARD_TIMELINE_UX_GUIDE.pdf`.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Validate the ticket documentation and publish the new guide to reMarkable for review.

**Inferred user intent:** The user wants the implementation plan to be available both in the repository ticket workspace and on the reading device.

### What I did

- Ran `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.
- Added vocabulary topic `ux` with `docmgr vocab add --category topics --slug ux --description "User experience and visual interaction design"`.
- Added docmgr frontmatter to `sources/01-inventory-reorder-rpc-evidence.md`.
- Reran `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30` successfully.
- Uploaded a bundle with `remarquee upload bundle` to `/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### Why

- Ticket documentation should pass docmgr validation so future searches, vocabulary filters, and frontmatter tools work reliably.
- The user explicitly requested upload to reMarkable.

### What worked

- `docmgr doctor` passed after the vocabulary/frontmatter fixes.
- `remarquee upload bundle` completed successfully and printed `OK: uploaded CLAW_DASHBOARD_TIMELINE_UX_GUIDE.pdf -> /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### What didn't work

- Initial `docmgr doctor` reported:
  - `Unknown vocabulary value for Topics`, value `ux`.
  - `YAML/frontmatter syntax error`, because `sources/01-inventory-reorder-rpc-evidence.md` had no frontmatter delimiters.

### What I learned

- Manually created files under a docmgr ticket should still receive frontmatter if they are intended to be tracked as documentation artifacts.
- `ux` was a useful topic for this ticket but had not been seeded in the local vocabulary.

### What was tricky to build

- The main issue was doc hygiene rather than content. The ticket creation command accepted `ux` as a topic, but the doctor check correctly treated it as out-of-vocabulary until explicitly added. This means future agents should run `docmgr doctor` after creating new topic combinations.

### What warrants a second pair of eyes

- Review whether `ux` should remain in the shared vocabulary or whether this repo prefers more specific topics such as `frontend` and `dashboard` only.

### What should be done in the future

- Commit the new ticket workspace and vocabulary change if the ticket is accepted.
- Implement the phases in `tasks.md`.

### Code review instructions

- Review the uploaded guide source at `design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md`.
- Confirm the evidence note accurately represents the inventory reorder run before using it as a test fixture.
- Validate docs with `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.

### Technical details

Upload command:

```bash
remarquee upload bundle \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/sources/01-inventory-reorder-rpc-evidence.md \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md \
  --name "CLAW DASHBOARD TIMELINE UX GUIDE" \
  --remote-dir "/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX" \
  --toc-depth 2 \
  --non-interactive
```

## Step 3: Add a ruthless sessionstream cleanup guide

After the user clarified that sessionstream has been updated and should remain a general-purpose library usable by Claw, Pinocchio web-chat, and CoinVault, I added a second design document focused on cleanup. This document treats Claw's `internal/dashboard/ws_proto.go` as a temporary duplicate that should now be removed in favor of `sessionstream/pkg/sessionstream/transport/ws.Server`.

The guide is intentionally not a compatibility plan. It identifies the local WebSocket adapter, old inline polling UI, `/v1/runs` HTTP routes, `--disable-dashboard`, nil-dashboard behavior, and duplicate frontend API modules as cleanup targets. It keeps the distinction between deleting legacy dashboard complexity and preserving useful current artifacts such as pi RPC JSON input, runtime evidence tables, preset output tables, and the sessionstream hydration DB.

### Prompt Context

**User prompt (verbatim):** "ok, make a proper cleanup document now that we have the new sessionsteram, ruthlessly remove legacy and complexity. we dont need backwards compatibility or legacy wrappers. Store as design + implementation guide in the ticket and upload to tablet."

**Assistant interpretation:** Create a new design/implementation guide in the existing ticket that explains how to remove Claw-local legacy transport and compatibility code now that sessionstream provides the generic protobuf transport, then upload it to reMarkable.

**Inferred user intent:** The user wants a clear cleanup mandate that keeps sessionstream general-purpose and avoids accumulating app-specific wrappers or backwards-compatibility paths.

### What I did

- Added design document `design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md`.
- Compared the desired Claw architecture against the updated sessionstream transport, Pinocchio web-chat wiring, and CoinVault wiring.
- Defined a strict delete list:
  - `internal/dashboard/ws_proto.go`
  - `internal/dashboard/ws_proto_test.go`
  - inline `indexHTML`/`appJS` polling UI
  - `/v1/runs` polling API routes
  - `--disable-dashboard`
  - nil-dashboard fallback behavior
  - unused duplicate frontend dashboard API modules
- Defined a keep list:
  - pi RPC JSON frame handling
  - runtime output DB where still needed for evidence and preset results
  - sessionstream hydration DB
  - preset protobuf APIs
  - dashboard start API where still needed
- Wrote phased implementation instructions and acceptance criteria.

### Why

- The local sessionstream now provides the protobuf WebSocket transport that Claw previously duplicated locally.
- Keeping both `ws_proto.go` and the generic sessionstream transport would create two transport implementations with the same job.
- The old polling UI and `/v1/runs` routes force future developers to preserve two dashboard models even though the product direction is sessionstream/protobuf.

### What worked

- The updated sessionstream code clearly supports the target architecture: generated `ClientFrame`/`ServerFrame`, `Any` payload packing, real snapshot entity ordinals, and hydration buffering.
- Pinocchio web-chat and CoinVault provide concrete reference implementations that use `wstransport.NewServer` without app-specific WebSocket adapters.

### What didn't work

- No code was changed in this step; this is a design/cleanup guide only.
- The Claw repo still contains the cleanup targets until the implementation phases are executed.

### What I learned

- The latest sessionstream has moved beyond the earlier gap that justified Claw's local `ws_proto.go` adapter.
- CoinVault demonstrates the right way to keep app-specific authorization outside the generic transport: wrap only the `SnapshotProvider`, not the whole WebSocket server.
- Claw can be simplified to match the same app pattern used by web-chat and CoinVault.

### What was tricky to build

- The tricky distinction is between deleting legacy dashboard complexity and deleting useful current storage. pi RPC JSON is not old dashboard transport; it is the upstream agent protocol. The per-run output DB is not automatically legacy either, because it contains preset output tables and useful post-run evidence. The cleanup guide therefore targets duplicate transport/UI/API surfaces rather than all JSON or all SQLite.

### What warrants a second pair of eyes

- Review whether `/v1/runs` should be deleted immediately or whether any external operator workflow still depends on it. The guide recommends deletion because the user explicitly rejected backwards compatibility, but this is still the highest-impact API removal.
- Review whether `GET /api/dashboard/sessions/{id}` should be kept as a debug snapshot endpoint or removed in favor of WebSocket hydration only.
- Review the exact frontend API module deletion after checking imports.

### What should be done in the future

- Implement the cleanup in small commits following the guide:
  1. replace `ws_proto.go` with `wstransport.NewServer`;
  2. update snapshot ordinal handling and generated TS transport artifacts;
  3. remove old HTTP UI/routes;
  4. remove `--disable-dashboard`;
  5. clean frontend duplicate modules and raw-frame UX.

### Code review instructions

- Start review with `design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md`.
- Compare Claw's intended `dashboard.Service` wiring to:
  - `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/pinocchio/cmd/web-chat/app/server.go`
  - `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_server.go`
- Validate implementation later with:
  - `buf lint`
  - `buf generate`
  - `go test ./internal/dashboard ./internal/api ./internal/presets`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `devctl up --force --timeout 900s`

### Technical details

Key target import after cleanup:

```go
wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
```

Target Claw service wiring:

```go
ws, err := wstransport.NewServer(snapshotProvider{store: s.store})
if err != nil {
    _ = s.Close()
    return nil, err
}
s.ws = ws

hub, err := sessionstream.NewHub(
    sessionstream.WithSchemaRegistry(reg),
    sessionstream.WithHydrationStore(s.store),
    sessionstream.WithUIFanout(ws),
)
```

## Step 4: Upload the sessionstream cleanup guide to reMarkable

After validating the ticket, I uploaded the new cleanup guide as a reMarkable bundle. The bundle includes the cleanup guide and this diary so the review copy contains both the implementation plan and the chronology of why the guide was added.

The uploaded file is `CLAW_SESSIONSTREAM_CLEANUP_GUIDE.pdf` in `/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Publish the cleanup guide to the tablet after storing it in the docmgr ticket.

**Inferred user intent:** The user wants the cleanup plan available for reading/review outside the code editor.

### What I did

- Ran `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`; all checks passed.
- Uploaded the cleanup guide and diary with `remarquee upload bundle`.

### Why

- The user explicitly asked to upload the guide to the tablet.
- Running docmgr validation before upload prevents sending malformed ticket documentation.

### What worked

- The upload succeeded with: `OK: uploaded CLAW_SESSIONSTREAM_CLEANUP_GUIDE.pdf -> /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### What didn't work

- N/A

### What I learned

- The existing ticket remains docmgr-clean after adding the second design document and new related file links.

### What was tricky to build

- N/A; this step was publishing and validation only.

### What warrants a second pair of eyes

- Review the uploaded guide before implementation, especially the proposal to delete `/v1/runs` and the old embedded polling UI.

### What should be done in the future

- Commit the new guide and diary updates.
- Start implementation with the generic sessionstream transport replacement.

### Code review instructions

- Validate docs with `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.
- Confirm the reMarkable source is `design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md`.

### Technical details

Upload command:

```bash
remarquee upload bundle \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md \
  --name "CLAW SESSIONSTREAM CLEANUP GUIDE" \
  --remote-dir "/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX" \
  --toc-depth 2 \
  --non-interactive
```
