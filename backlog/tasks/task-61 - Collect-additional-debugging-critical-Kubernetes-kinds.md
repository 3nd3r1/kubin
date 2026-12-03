---
id: TASK-61
title: Collect additional debugging-critical Kubernetes kinds
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - ui
  - tier:4
milestone: m-5
dependencies: []
priority: high
type: enhancement
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`collector.Kinds` (cli/pkg/collector/resources.go) currently collects 16 kinds and omits several resources that frequently cause production incidents: `HorizontalPodAutoscaler` (autoscaling surprises), `PodDisruptionBudget` (stuck node drains/upgrades), `NetworkPolicy` (blocked pod traffic), `StorageClass` (pending PVCs), `ResourceQuota` and `LimitRange` (rejected/pending pods), and `ServiceAccount` (RBAC/workload identity issues). Every new kind must respect the no-secrets rule.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `collector.Kinds` includes `HorizontalPodAutoscaler`, `PodDisruptionBudget`, `NetworkPolicy`, `StorageClass`, `ResourceQuota`, `LimitRange`, and `ServiceAccount`, with credential-handling documented on the collector
- [ ] #2 Permissions errors (403) or missing API groups on any of these kinds are skipped with a warning, matching existing collector behavior
- [ ] #3 The UI sidebar groups and displays these kinds with sensible kubectl-like table columns and problem flags where applicable (e.g. HPA unable to scale, PDB with zero disruptions allowed)
- [ ] #4 CLI and UI tests cover collection and rendering of the new kinds
<!-- AC:END -->
