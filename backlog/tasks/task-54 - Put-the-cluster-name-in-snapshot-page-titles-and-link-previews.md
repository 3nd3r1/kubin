---
id: TASK-54
title: Put the cluster name in snapshot page titles and link previews
status: Done
assignee:
  - '@agy'
created_date: '2026-12-01T12:51:00Z'
updated_date: '2026-12-10T13:12:00Z'
labels:
  - server
  - ui
  - tier:2
milestone: m-4
dependencies: []
priority: high
type: enhancement
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Snapshot links are what people paste into tickets and chats, but every page serves the same generic title and preview because the UI fills the page in with JavaScript, and link unfurlers don't run it. The server already fills the instance address into index.html (web.Handler), so it can also fill in the snapshot's cluster name for /s/<id> paths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Opening /s/<id> in a link unfurler shows the cluster name in the title, e.g. 'kind-kubin-demo · Kubin snapshot'
- [x] #2 Unknown or expired IDs fall back to the generic title without an error page
- [x] #3 Cluster names are HTML-escaped; a test covers a name with quotes and angle brackets
- [x] #4 The browser tab title also shows the cluster name on snapshot pages
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Update server/internal/web/web.go (and server/cmd/main.go) so Handler accepts Options with Origin, Snapshots, and Now. For /s/<id> paths, look up the snapshot, ignore missing/expired ones, read cluster.name (falling back to cluster.context), HTML-escape '<name> · Kubin snapshot', and replace the default title in index.html (<title>, og:title, twitter:title).
2. Add snapshotTitle helper in ui/src/lib/snapshot.ts and set/restore document.title via useEffect in ui/src/pages/snapshot.tsx.
3. Add server tests in server/internal/web/web_test.go (valid snapshot, nested /s/<id>/... route, unknown ID, expired ID, fallback to context, HTML-escaping quotes and angle brackets) and UI tests in ui/src/lib/snapshot.test.ts.
4. Run make check and finalize TASK-54.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Updated web.Handler (via Options{Origin, Snapshots, Now} wired to db in server/cmd/main.go) to look up non-expired snapshots on /s/<id> paths and replace the default title in index.html (<title>, og:title, twitter:title) with an HTML-escaped '<cluster> · Kubin snapshot' title, falling back to the generic title for unknown or expired IDs. Added snapshotTitle and document.title management in SnapshotLayout. Verified with make check (Go web tests including escaping/expiry/unknown cases, 103 Vitest tests, lint, typecheck, and UI build).
<!-- SECTION:FINAL_SUMMARY:END -->
