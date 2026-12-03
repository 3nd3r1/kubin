---
id: TASK-62
title: Add --include-kind for opt-in CRD and custom resource collection
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - tier:4
milestone: m-5
dependencies: []
priority: medium
type: feature
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Real clusters rely heavily on CRDs like ArgoCD `Application`, cert-manager `Certificate`, Flux `Kustomization`, and Gateway API `HTTPRoute`. Collecting all CRDs by default would bloat snapshots and risk leaking custom secret-like objects, so users need an explicit opt-in flag to include specific kinds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `kubin create` accepts repeatable/comma-separated `--include-kind` (supporting kind or group/kind, e.g. `Certificate` or `cert-manager.io/Certificate`) and resolves them via cluster discovery
- [ ] #2 Refuses `Secret` (core) even if requested via `--include-kind`, and runs all collected custom resources through `redact.Redactor`
- [ ] #3 Unknown or inaccessible requested kinds produce a clear warning without aborting the snapshot
- [ ] #4 Tests cover valid CRDs, ambiguous/group-qualified names, secret refusal, and RBAC 403 handling
<!-- AC:END -->
