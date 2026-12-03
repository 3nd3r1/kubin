---
id: TASK-67
title: Add global quick-search (Cmd+K / /) across snapshot resources
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - ui
  - server
  - tier:3
milestone: m-5
dependencies: []
priority: high
type: feature
ordinal: 65000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Debugging a cluster with dozens or hundreds of resources requires jumping directly to a pod, service, deployment, or configmap by name. Right now users have to pick the kind in the sidebar and visually scan the table, which feels slow compared to Lens or k9s.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pressing `Cmd+K` / `Ctrl+K` (or `/` outside inputs) opens a quick-search palette on any snapshot page, with a visible search trigger in the UI as well
- [ ] #2 Typing matches resources across all kinds in the snapshot by name, namespace, or kind, and supports keyboard navigation (up/down/Enter/Esc)
- [ ] #3 Selecting a result navigates directly to that resource detail page, respecting or linking to its namespace
- [ ] #4 Tests cover search matching, keyboard navigation, and empty/no-results states
<!-- AC:END -->
