---
id: TASK-63
title: Parallelize resource listing in kubin create
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - cli
  - tier:3
milestone: m-5
dependencies: []
priority: medium
type: enhancement
ordinal: 61000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`ResourcesCollector.Collect` (cli/pkg/collector/resources.go) currently lists every kind and namespace sequentially in a single loop. On real clusters with 16+ kinds or multiple `--namespace` filters, sequential API calls add avoidable wait time to `kubin create`.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Resource listing runs concurrently with a bounded worker pool (similar to `LogsCollector`) so API server load stays controlled
- [ ] #2 Output ordering in the snapshot tarball and manifest remains deterministic regardless of completion order
- [ ] #3 Context cancellation and error/warning behavior (including 403 skipping) are preserved
- [ ] #4 Tests verify concurrency safety (`go test -race`) and deterministic output
<!-- AC:END -->
