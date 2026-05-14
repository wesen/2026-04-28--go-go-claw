# Tasks

## TODO

- [x] Phase 1: Capture current dashboard event ordering and rendering behavior from the inventory reorder RPC run.
- [x] Phase 2: Add canonical timeline ordering metadata from sessionstream ordinals or projected entity ordering.
- [x] Phase 3: Render thinking blocks as markdown and keep them expanded by default.
- [x] Phase 4: Add date/time headers to message, thinking, tool, bash, raw-frame, and run blocks.
- [x] Phase 5: Group tool call starts, updates, and results into one coherent tool card using `toolCallId`.
- [x] Phase 6: Display tool call arguments separately from tool results.
- [x] Phase 7: Fix code block CSS so code is readable and not visually underlined by inherited/button styles.
- [x] Phase 8: Explain or replace the `Show raw frames` control with an explicit developer-mode/debug affordance.
- [x] Phase 9: Fix dashboard layout so the debug/sidebar panes do not overlap the main timeline and the timeline shrinks to available width.
- [x] Phase 10: Add Storybook fixtures and UI tests for interleaved thinking/tool/message order and long code blocks.
- [x] Phase 11: Validate with the real `inventory-reorder-v1-20260514T194913.819471434` RPC run or an equivalent replay fixture.
- [x] Phase 12: Show timeline entity IDs, ordinals, and tool call IDs in the UI.
- [ ] Phase 13: Redesign ToolCard around command preview, arguments, result text, raw JSON, and metadata sections.
- [ ] Phase 14: Add frontend stream debug recording and downloadable frontend event exports.
- [ ] Phase 15: Add backend dashboard exports for timeline JSON/YAML, session JSONL, runtime/RPC events, SQLite artifacts, and full ZIP bundles.
- [ ] Phase 16: Add export menu UI and validate with inventory reorder run.
