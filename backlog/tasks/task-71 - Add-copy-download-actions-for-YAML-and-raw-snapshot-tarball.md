---
id: TASK-71
title: Add copy/download actions for YAML and raw snapshot tarball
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
priority: medium
type: enhancement
ordinal: 69000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Engineers reviewing a Kubin snapshot often want to paste a resource YAML into a ticket/PR or run local tools like `jq`, `yq`, or `grep` against the raw snapshot tarball. Currently neither YAML copy/download nor downloading the raw `.tar.gz` is exposed in the UI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 YAML panel provides one-click Copy YAML (with confirmation feedback) and Download `.yaml` buttons
- [ ] #2 Server exposes a download endpoint for the stored snapshot tarball (respecting expiry/410/404 and `X-Robots-Tag: noindex`) and the snapshot header offers a Download `.tar.gz` action
- [ ] #3 Server and UI tests verify tarball download (including expired/missing snapshots) and YAML copy/download controls
<!-- AC:END -->
