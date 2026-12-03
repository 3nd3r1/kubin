---
id: TASK-73
title: Add optional upload-only shared token (SERVER_UPLOAD_TOKEN)
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - server
  - cli
  - deploy
  - tier:4
milestone: m-5
dependencies: []
priority: medium
type: feature
ordinal: 71000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Teams self-hosting Kubin internally often want to prevent arbitrary callers on the network from uploading snapshots without introducing full user accounts or login screens (which remain parked in doc-1). A single shared upload token lets operators gate `POST /api/v1/snapshots` while keeping snapshot links frictionless and viewable by anyone with the link.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 When `SERVER_UPLOAD_TOKEN` is configured, `POST /api/v1/snapshots` requires `Authorization: Bearer <token>` (using constant-time comparison) and returns `401 Unauthorized` otherwise
- [ ] #2 When `SERVER_UPLOAD_TOKEN` is unset, uploads remain open (preserving existing default behavior)
- [ ] #3 Read routes (`GET /api/v1/snapshots/...`, `/s/{id}`) and delete-by-delete-token continue working without the upload token
- [ ] #4 CLI supports `--token` / `KUBIN_TOKEN` when uploading (`kubin create`, and `kubin upload` once added)
- [ ] #5 Documented in `docs/self-hosting.md` and covered by server and CLI tests
<!-- AC:END -->
