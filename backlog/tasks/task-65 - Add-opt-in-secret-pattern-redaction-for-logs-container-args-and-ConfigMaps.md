---
id: TASK-65
title: Add opt-in secret-pattern redaction for logs, container args, and ConfigMaps
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - tier:4
milestone: m-5
dependencies: []
priority: high
type: feature
ordinal: 63000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Today `redact.Redactor` strips Secret values, container env values, and `last-applied-configuration`, while logs, container `args`, and ConfigMaps are untouched (docs/architecture.md). Users sharing snapshots on the public instance worry about accidental leaks like Bearer tokens, JWTs, AWS keys, private key blocks, or `password=`/`token=` flags in logs, args, or ConfigMaps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `kubin create` supports opt-in secret-pattern redaction (e.g. `--redact-patterns` and/or `--redact-configmaps` / `--redact-logs`) covering common credential patterns (JWTs, Bearer/Basic auth headers, AWS access keys, PEM private keys, and key=value secret flags in container args and logs)
- [ ] #2 Applied redaction rules are recorded in `manifest.json` under `redaction.rules` and documented in `docs/snapshot-format.md`
- [ ] #3 Default behavior remains documented and predictable; no false-positive corruption of object structure or JSON validity
- [ ] #4 Unit tests cover each redaction pattern across logs, container args, and ConfigMaps
<!-- AC:END -->
