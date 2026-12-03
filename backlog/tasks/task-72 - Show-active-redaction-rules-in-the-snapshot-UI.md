---
id: TASK-72
title: Show active redaction rules in the snapshot UI
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - ui
  - tier:2
milestone: m-5
dependencies: []
priority: low
type: enhancement
ordinal: 70000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Snapshots record which redaction rules ran in `manifest.redaction` (such as `secret-data`, `env-values`, `last-applied-configuration`), and `env` values are stripped by default. Without surfacing this in the UI, viewers can be confused why container env values are missing or unsure whether secrets were stripped.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The snapshot header or overview displays a subtle redaction indicator summarizing what was redacted based on `manifest.redaction` (and notes when `--keep-env-values` was used)
- [ ] #2 Pod/resource YAML or env views clearly indicate when env values were redacted rather than unset
- [ ] #3 UI tests cover snapshots with default redaction rules, `--keep-env-values`, and older manifests without a redaction field
<!-- AC:END -->
