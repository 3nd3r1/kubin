---
id: TASK-66
title: 'Add CLI ergonomics: --open, --dry-run, and kubin completion'
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - tier:2
milestone: m-5
dependencies: []
priority: low
type: enhancement
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Small everyday ergonomics make `kubin` feel polished alongside `kubectl`: opening the newly created snapshot directly in the browser, previewing what a snapshot would contain and how big it would be before uploading, and having shell tab-completion for flags and subcommands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `kubin create --open` opens the uploaded snapshot URL in the system default browser after printing it to stdout
- [ ] #2 `kubin create --dry-run` collects and packs locally, prints a breakdown of collected counts, log count, and tarball size to stderr, and exits without uploading or writing an output file
- [ ] #3 `kubin completion <bash|zsh|fish|powershell>` outputs valid shell completion scripts via Cobra
- [ ] #4 Unit tests cover `--dry-run` (verifying no upload occurs) and completion generation
<!-- AC:END -->
