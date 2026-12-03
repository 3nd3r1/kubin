---
id: TASK-69
title: Add structured detail views for Node, ConfigMap, and Ingress
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - ui
  - tier:3
milestone: m-5
dependencies: []
priority: medium
type: enhancement
ordinal: 67000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
While `PodPage` has a rich debugging view, other frequently inspected kinds (`Node`, `ConfigMap`, and `Ingress`) fall back to the generic `ResourcePage` showing only metadata badges and raw YAML. Structured summaries for these three kinds would bring the viewer much closer to Lens.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Node detail view shows conditions, capacity/allocatable resources, taints/addresses/version info, and links to pods scheduled on that node
- [ ] #2 ConfigMap detail view renders data keys with readable formatted/preformatted values (rather than escaped YAML strings) and copy actions
- [ ] #3 Ingress detail view displays hosts, TLS entries, and path-to-backend Service links
- [ ] #4 All three views keep Events, Related Resources, and YAML accessible, with UI unit tests covering each kind
<!-- AC:END -->
