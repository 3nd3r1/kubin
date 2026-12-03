---
id: TASK-50.4
title: Add a Homebrew tap
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-01T09:32:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - marketing
  - cli
  - tier:2
milestone: m-4
dependencies: []
parent_task_id: TASK-50
priority: high
type: feature
ordinal: 49000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Many Mac users install CLIs only through brew; curl | sh puts some of them off. A tap is cheap and can be generated from the release pipeline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 brew install 3nd3r1/tap/kubin installs the latest release
- [ ] #2 The tap formula is updated automatically on release
- [ ] #3 README install section mentions brew
<!-- AC:END -->
