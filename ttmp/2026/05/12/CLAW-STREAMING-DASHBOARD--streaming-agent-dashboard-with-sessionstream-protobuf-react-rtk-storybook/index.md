---
Title: Streaming Agent Dashboard with Sessionstream, Protobuf, React/RTK/Storybook
Ticket: CLAW-STREAMING-DASHBOARD
Status: active
Topics:
    - sessionstream
    - protobuf
    - react
    - rtk-query
    - storybook
    - streaming
    - dashboard
    - os-core
DocType: index
Intent: long-term
Owners: []
RelatedFiles:
    - Path: internal/api/server.go
      Note: Current API server with inline HTML/JS to be replaced by React SPA
    - Path: internal/pi/rpc_client.go
      Note: Pi RPC subprocess client that reads JSONL frames
    - Path: internal/pi/rpc_types.go
      Note: Pi RPC frame and command type definitions
    - Path: internal/runtime/runtime.go
      Note: Current pi RPC runtime service that will be refactored to use Hub.Submit
    - Path: internal/store/store.go
      Note: Current SQLite store that will be replaced by sessionstream hydration store
ExternalSources: []
Summary: Comprehensive design for replacing the polling-based claw dashboard with a real-time streaming dashboard using sessionstream, protobuf, React/RTK Query/Storybook, and os-core. Includes protobuf schema, projection design, frontend architecture, and phased implementation plan.
LastUpdated: 2026-05-12T19:06:20.012796863-04:00
WhatFor: ""
WhenToUse: ""
---



# Streaming Agent Dashboard with Sessionstream, Protobuf, React/RTK/Storybook

## Overview

This ticket designs a streaming agent dashboard for go-go-claw that replaces the current polling-based HTML/JS UI with a real-time, sessionstream-backed web application. The system uses typed protobuf events, WebSocket transport, and a React SPA built on os-core/os-chat with RTK Query and Storybook.

**Design doc:** [design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md](./design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md)

**Diary:** [reference/01-investigation-diary.md](./reference/01-investigation-diary.md)

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **active**

## Topics

- sessionstream
- protobuf
- react
- rtk-query
- storybook
- streaming
- dashboard
- os-core

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design/ - Architecture and design documents
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
