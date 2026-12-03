---
id: TASK-59
title: Add kubin upload to upload an existing snapshot tarball
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - tier:3
milestone: m-5
dependencies: []
priority: high
type: feature
ordinal: 57000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`kubin create --output <file>` lets users capture a snapshot in an air-gapped environment or inspect a tarball before sharing it, but there is currently no CLI command to upload that saved tarball afterward. Users have to fall back to `curl` and lose delete-token persistence, public-instance confirmation, and `--expire` handling.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `kubin upload <file>` uploads an existing `.tar.gz` snapshot to `--server` / `KUBIN_SERVER` (or the default public instance with the same confirmation flow as `kubin create`) and prints only the URL to stdout
- [ ] #2 Supports `--server`, `--expire`, `--max-size`, and `--yes` flags consistent with `kubin create`
- [ ] #3 Saves the returned delete token via the local token store so `kubin delete <url>` works
- [ ] #4 Returns a clear error if the file does not exist or is not a valid snapshot tarball
- [ ] #5 Unit tests cover upload, confirmation, expiry, max-size, and token persistence
<!-- AC:END -->
