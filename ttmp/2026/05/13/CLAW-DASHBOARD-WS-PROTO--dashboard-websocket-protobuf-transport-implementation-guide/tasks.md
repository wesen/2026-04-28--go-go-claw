# Tasks

## Completed

- [x] Document the GEC/CoinVault-inspired protobuf-over-WebSocket target architecture
- [x] Write backend migration steps for sessionstream Any payloads and schema registration
- [x] Write frontend migration steps for generated sessionstream/dashboard TS decoding
- [x] Record implementation diary and relate source/reference files

## Future implementation tasks

- [ ] Add/copy generated `web/src/pb/external/sessionstream/transport_pb.ts`
- [ ] Restore generated dashboard TypeScript in `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts`
- [ ] Add frontend protobuf helpers, snapshot mapping, UI event mapping, and tests
- [ ] Rewrite dashboard `wsManager.ts` to generated `ServerFrame`/`ClientFrame` oneof handling
- [ ] Add backend WebSocket wire-shape tests for sessionstream protobuf JSON and `Any` type URLs
- [ ] Update generated artifact docs and run full validation
