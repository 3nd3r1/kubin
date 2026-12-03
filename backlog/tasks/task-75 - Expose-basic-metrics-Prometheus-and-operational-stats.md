---
id: TASK-75
title: Expose basic /metrics (Prometheus) and operational stats
status: To Do
assignee: []
created_date: '2026-12-03T11:27:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - server
  - deploy
  - tier:3
milestone: m-5
dependencies: []
priority: low
type: feature
ordinal: 73000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Operating the public Kubin instance or a self-hosted Helm deployment currently relies only on `/healthz`, `/readyz`, and logs. Basic operational metrics make it easy to spot upload spikes, rate-limit hits, error rates, and growing disk usage before an outage happens.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Server exposes a Prometheus-format `/metrics` endpoint (configurable or opt-in/documented in `docs/self-hosting.md` so public instances do not unintentionally expose internal metrics if unwanted)
- [ ] #2 Tracks core operational counters and gauges: HTTP requests by route/status, snapshot uploads/deletes/expirations, upload rate-limit rejections, active snapshot count, and stored bytes
- [ ] #3 `/metrics` stays out of search engine indexes and does not leak snapshot IDs or cluster names as high-cardinality labels
- [ ] #4 Tests verify metric output and label hygiene
<!-- AC:END -->
