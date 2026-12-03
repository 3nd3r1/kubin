---
id: TASK-68
title: Add text filtering and column sorting to kind tables
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - ui
  - tier:3
milestone: m-5
dependencies: []
priority: high
type: enhancement
ordinal: 66000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Kind list pages (ui/src/pages/kind.tsx and ui/src/pages/pods.tsx) render static tables with fixed ordering and no inline search. Finding one pod or ConfigMap among hundreds or sorting pods by restart count or age currently requires browser find-in-page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Kind tables (including Pods and generic kind tables) include a filter input that narrows rows by name, namespace, or status text
- [ ] #2 Clicking column headers sorts rows ascending/descending with a clear sort indicator (including numeric sorting for counts/restarts and chronological sorting for age)
- [ ] #3 Problem-first default ordering is preserved until the user explicitly chooses a column sort
- [ ] #4 UI tests cover filtering and sorting across Pod and generic tables
<!-- AC:END -->
