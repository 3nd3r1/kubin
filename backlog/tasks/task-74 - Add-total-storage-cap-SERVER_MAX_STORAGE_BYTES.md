---
id: TASK-74
title: Add total storage cap (SERVER_MAX_STORAGE_BYTES)
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T12:52:00Z'
labels:
  - server
  - deploy
  - tier:3
milestone: m-4
dependencies: []
priority: high
type: feature
ordinal: 72000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Today Kubin caps individual upload size (`SERVER_MAX_UPLOAD_BYTES`) and per-IP upload rate, and cleans up expired snapshots periodically, but has no ceiling on total stored bytes. On a single-volume deployment like the public Coolify instance, a burst of uploads from multiple IPs can fill the disk and break SQLite and the host.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Server supports `SERVER_MAX_STORAGE_BYTES` (disabled/unlimited by default so local setups keep working unchanged) tracking stored blob bytes
- [ ] #2 When an upload would exceed the configured cap, the server enforces the configured limit deterministically (rejecting with `507 Insufficient Storage` or evicting oldest snapshots first, clearly documented)
- [ ] #3 Accounting stays accurate across uploads, expiry cleanup, and `DELETE /api/v1/snapshots/{id}`
- [ ] #4 Documented in `docs/self-hosting.md` (and Helm chart values if applicable), with unit tests covering enforcement and recovery after deletions
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 cd server && make test && make lint passes
<!-- DOD:END -->
