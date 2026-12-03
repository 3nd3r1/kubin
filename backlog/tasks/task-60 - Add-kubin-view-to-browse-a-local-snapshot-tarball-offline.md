---
id: TASK-60
title: Add kubin view to browse a local snapshot tarball offline
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - server
  - ui
  - tier:4
milestone: m-5
dependencies: []
priority: medium
type: feature
ordinal: 58000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Privacy-sensitive users or engineers debugging air-gapped clusters often want Kubin's Lens-like UI on a local `.tar.gz` created with `kubin create --output` without uploading the cluster state to any server or deploying a separate server container.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `kubin view <file>` loads a local snapshot tarball into a temporary local viewer bound to localhost and prints (or opens) its URL
- [ ] #2 All snapshot views (overview, kind tables, resource detail, events, logs) work offline with no network upload
- [ ] #3 Temporary data is cleaned up cleanly on exit (SIGINT/SIGTERM)
- [ ] #4 Supports `--port` / `--listen` and `--no-open` (or `--open`) options
- [ ] #5 Tests verify a snapshot created by `kubin create --output` can be served and queried locally
<!-- AC:END -->
