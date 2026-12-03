---
id: TASK-50.3
title: Publish Kubin as a krew plugin
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-01T09:32:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - marketing
  - cli
  - tier:3
milestone: m-4
dependencies: []
references:
  - https://krew.sigs.k8s.io/docs/developer-guide/
parent_task_id: TASK-50
priority: medium
type: feature
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Krew is where kubectl users browse for plugins, so being in the krew index is the most relevant package-manager listing for a Kubernetes tool. A kubectl plugin is any kubectl-<name> binary on the PATH, so kubectl kubin create can reuse the existing CLI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Release assets include what a krew manifest needs (per-platform archives with sha256)
- [ ] #2 A krew manifest is validated with krew locally and `kubectl kubin create` works after install
- [ ] #3 PR opened to kubernetes-sigs/krew-index
<!-- AC:END -->
