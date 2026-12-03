---
id: TASK-70
title: >-
  Improve pod log viewer: line wrap, errors-only filter, download, and copy-link
  feedback
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - ui
  - tier:3
milestone: m-5
dependencies: []
priority: medium
type: enhancement
ordinal: 68000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The log viewer (ui/src/components/pod/logs.tsx) handles virtualization, search, and line deep-links, but misses several everyday debugging controls: long JSON log lines force horizontal scrolling without a wrap toggle, noisy logs cannot be filtered down to error lines, logs cannot be downloaded locally, and clicking a line number updates the URL silently with no copy feedback.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Toolbar includes a wrap-lines toggle that works smoothly with scrolling and search highlighting
- [ ] #2 Toolbar includes an errors-only filter toggle showing lines matching error patterns (with match counts and jump support)
- [ ] #3 Toolbar includes a download button that saves the currently viewed container log as a `.log` file
- [ ] #4 Clicking a line number copies the direct URL to the clipboard (when available) and shows brief visual confirmation
- [ ] #5 UI tests cover wrap toggle, errors-only filtering, and line-link feedback
<!-- AC:END -->
