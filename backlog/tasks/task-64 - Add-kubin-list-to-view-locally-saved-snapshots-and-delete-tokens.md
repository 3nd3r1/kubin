---
id: TASK-64
title: Add kubin list to view locally saved snapshots and delete tokens
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - tier:3
milestone: m-5
dependencies: []
priority: low
type: feature
ordinal: 62000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The CLI already saves delete tokens locally in `<user config dir>/kubin` (cli/pkg/tokens/tokens.go) after each upload, but users have no way to inspect what they uploaded without digging through terminal history or manually reading the config file. Making stored uploads listable makes `kubin delete` practical.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Upload metadata (such as URL, cluster name, created/uploaded time, and expiry when returned by the server) is recorded alongside the delete token
- [ ] #2 `kubin list` prints saved snapshots with URL, cluster, and expiry status (marking expired entries clearly), and supports pruning expired/deleted entries
- [ ] #3 Backward-compatible with existing token files written by older CLI versions
- [ ] #4 Unit tests cover reading legacy token files, listing active and expired entries, and pruning
<!-- AC:END -->
