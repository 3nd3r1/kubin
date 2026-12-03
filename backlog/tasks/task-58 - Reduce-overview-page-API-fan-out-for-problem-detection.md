---
id: TASK-58
title: Reduce overview page API fan-out for problem detection
status: To Do
assignee: []
created_date: '2026-12-03T11:26:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - server
  - ui
  - tier:4
milestone: m-5
dependencies: []
priority: medium
type: enhancement
ordinal: 56000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The snapshot overview page (ui/src/pages/overview.tsx) currently issues up to ~11 separate `listResources` requests—fetching full Kubernetes JSON objects for Pods, Events, Services, Nodes, Deployments, StatefulSets, DaemonSets, ReplicaSets, Jobs, PVCs, and PVs—just to detect unhealthy resources and render the problems-first summary. On larger clusters this creates noticeable latency and bandwidth overhead.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Loading `/s/{id}` makes significantly fewer HTTP requests and transfers substantially less data than fetching every full resource object across 11 separate calls
- [ ] #2 All existing overview sections (failing pods, flagged workloads/nodes/PVCs/PVs, orphan Services selecting no pods, recent warning events, and namespace filtering via `?ns=`) behave identically
- [ ] #3 Tests cover overview problem detection with and without a namespace filter
<!-- AC:END -->
