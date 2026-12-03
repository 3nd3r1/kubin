---
id: TASK-74
title: Add total storage cap (SERVER_MAX_STORAGE_BYTES)
status: Done
assignee:
  - '@agy'
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T12:58:00Z'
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
- [x] #1 Server supports `SERVER_MAX_STORAGE_BYTES` (disabled/unlimited by default so local setups keep working unchanged) tracking stored blob bytes
- [x] #2 When an upload would exceed the configured cap, the server enforces the configured limit deterministically (rejecting with `507 Insufficient Storage` or evicting oldest snapshots first, clearly documented)
- [x] #3 Accounting stays accurate across uploads, expiry cleanup, and `DELETE /api/v1/snapshots/{id}`
- [x] #4 Documented in `docs/self-hosting.md` (and Helm chart values if applicable), with unit tests covering enforcement and recovery after deletions
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 cd server && make test && make lint passes
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add SERVER_MAX_STORAGE_BYTES (default 0 / unlimited, non-negative validation) to server/internal/config.
2. Add SQLite migration 0004_logs_size_bytes.sql adding logs_size_bytes to snapshots (backfilled from logs) and add TotalStorageBytes / SnapshotTx.SetLogsSize + SnapshotTx.TotalStorageBytes to store.
3. Enforce MaxStorageBytes in snapshot.Service.Upload (fast-fail check on compressed size + authoritative check inside the write transaction on size_bytes + logs_size_bytes), returning StorageFullError without storing blobs or committing rows.
4. Map StorageFullError to 507 Insufficient Storage in api/snapshots.go and wire MaxStorageBytes in server/cmd/main.go.
5. Document SERVER_MAX_STORAGE_BYTES in docs/self-hosting.md, charts/kubin/values.yaml, deploy/compose/docker-compose.yml, and deploy/hosted/README.md.
6. Add unit tests in config, store, snapshot (enforcement, logs accounting, Delete recovery, DeleteExpired recovery, concurrent uploads), and api (507 response + DELETE recovery), and run make test && make lint.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added SERVER_MAX_STORAGE_BYTES (default 0 / unlimited) to cap total stored blob bytes (compressed tarballs + extracted logs blobs). Added SQLite migration 0004_logs_size_bytes.sql (backfilling existing rows from logs) and database-backed TotalStorageBytes queries so accounting stays exact across uploads, rollbacks, owner DELETE, expiry cleanup, and restarts. Uploads that would exceed the cap are checked both fast-fail on compressed size and authoritatively inside the SQLite write transaction after logs extraction, returning 507 Insufficient Storage without writing blobs or committing rows. Documented in docs/self-hosting.md, charts/kubin/values.yaml, deploy/compose/docker-compose.yml, and deploy/hosted/README.md. Verified with cd server && make test && make lint and go test -race -count=1 ./....
<!-- SECTION:FINAL_SUMMARY:END -->
