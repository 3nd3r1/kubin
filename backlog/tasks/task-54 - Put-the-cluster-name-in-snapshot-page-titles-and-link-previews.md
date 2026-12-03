---
id: TASK-54
title: Put the cluster name in snapshot page titles and link previews
status: To Do
assignee: []
created_date: '2026-12-01T12:51:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - server
  - ui
  - tier:2
milestone: m-4
dependencies: []
priority: high
type: enhancement
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Snapshot links are what people paste into tickets and chats, but every page serves the same generic title and preview because the UI fills the page in with JavaScript, and link unfurlers don't run it. The server already fills the instance address into index.html (web.Handler), so it can also fill in the snapshot's cluster name for /s/<id> paths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Opening /s/<id> in a link unfurler shows the cluster name in the title, e.g. 'kind-kubin-demo · Kubin snapshot'
- [ ] #2 Unknown or expired IDs fall back to the generic title without an error page
- [ ] #3 Cluster names are HTML-escaped; a test covers a name with quotes and angle brackets
- [ ] #4 The browser tab title also shows the cluster name on snapshot pages
<!-- AC:END -->
