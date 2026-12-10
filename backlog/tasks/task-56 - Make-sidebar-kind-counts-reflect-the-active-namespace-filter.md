---
id: TASK-56
title: Make sidebar kind counts reflect the active namespace filter
status: Done
assignee:
  - '@agy'
created_date: '2026-12-03T11:26:00Z'
updated_date: '2026-12-10T13:04:00Z'
labels:
  - ui
  - server
  - bug
  - tier:3
milestone: m-4
dependencies: []
priority: high
type: bug
ordinal: 54000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the snapshot layout (ui/src/pages/snapshot.tsx), selecting a namespace via `?ns=<name>` filters resource tables, but the sidebar still displays cluster-wide totals from `snapshot.counts`. This misleads users into thinking a namespace has resources of a given kind when it has none or far fewer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When a namespace filter (`?ns=<name>`) is active, sidebar counts for namespaced kinds reflect only resources in that namespace
- [x] #2 Cluster-scoped kinds (such as Node, Namespace, PersistentVolume) continue to show their cluster-wide counts
- [x] #3 Clearing the namespace filter restores cluster-wide counts for all kinds
- [x] #4 Tests cover filtered and unfiltered counts on both server (if API changes) and UI
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Update store.CountResources to accept an optional namespace filter (counting namespace = '' OR namespace = $2 so cluster-scoped kinds keep cluster-wide totals and absent namespaced kinds return 0).
2. Pass optional ?namespace= query param from GET /api/v1/snapshots/{id} to CountResources and update docs/architecture.md.
3. Update ui/src/lib/api.ts and ui/src/pages/snapshot.tsx to fetch namespace-filtered counts when ?ns= is active without unmounting SnapshotLayout, restoring cluster-wide counts when cleared.
4. Add unit/integration tests on server (store + API) and UI (api + count selection/grouping), then run full make check.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added optional ?namespace= filtering to GET /api/v1/snapshots/{id} (via store.CountResources using COUNT(CASE WHEN namespace = '' OR namespace = $2 THEN 1 END)) so namespaced kinds return per-namespace counts (including 0) while cluster-scoped kinds keep cluster-wide totals. Updated SnapshotLayout to fetch filtered counts when ?ns= is active without unmounting the layout and restore cluster-wide counts when cleared. Verified with make check (Go store/API tests, Vitest UI tests, lint, typecheck, and UI build).
<!-- SECTION:FINAL_SUMMARY:END -->
