---
id: TASK-56
title: Make sidebar kind counts reflect the active namespace filter
status: To Do
assignee: []
created_date: '2026-12-03T11:26:00Z'
updated_date: '2026-12-03T13:07:00Z'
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
- [ ] #1 When a namespace filter (`?ns=<name>`) is active, sidebar counts for namespaced kinds reflect only resources in that namespace
- [ ] #2 Cluster-scoped kinds (such as Node, Namespace, PersistentVolume) continue to show their cluster-wide counts
- [ ] #3 Clearing the namespace filter restores cluster-wide counts for all kinds
- [ ] #4 Tests cover filtered and unfiltered counts on both server (if API changes) and UI
<!-- AC:END -->
