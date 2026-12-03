---
id: TASK-55
title: Collapse or hide giant annotations on resource detail pages
status: To Do
assignee: []
created_date: '2026-12-03T11:26:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - ui
  - tier:2
milestone: m-4
dependencies: []
priority: high
type: enhancement
ordinal: 53000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On resource detail pages (ui/src/pages/resource.tsx), every annotation is rendered as a full pill badge. Real-world Kubernetes objects created with `kubectl apply`, Helm, or GitOps tools carry multi-kilobyte JSON annotations like `kubectl.kubernetes.io/last-applied-configuration`, turning the top of the page into a wall of unreadable JSON before Related Resources, Events, and YAML.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Large annotations (including `kubectl.kubernetes.io/last-applied-configuration`) no longer expand into an unreadable wall above Related Resources, Events, and YAML
- [ ] #2 Short annotations remain visible at a glance, while long annotation values are collapsed, truncated with an expand toggle, or relegated to the YAML view
- [ ] #3 UI tests cover both normal short annotations and oversized annotations
<!-- AC:END -->
