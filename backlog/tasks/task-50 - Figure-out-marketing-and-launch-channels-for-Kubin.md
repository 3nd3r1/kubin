---
id: TASK-50
title: Figure out marketing and launch channels for Kubin
status: To Do
assignee:
  - '@human'
created_date: '2026-11-30T15:16:00Z'
updated_date: '2026-12-03T12:31:00Z'
labels:
  - human
milestone: m-4
dependencies: []
references:
  - README.md
  - https://kubin.ender.fi
  - https://www.youtube.com/watch?v=4R4l0JQBz2E
priority: medium
type: task
ordinal: 45000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Kubin v0.1.0 is released, https://kubin.ender.fi is live with an example broken-cluster snapshot on the landing page, and NixOS/nixpkgs#594083 is open. The first batch of newsletters checked (Console.dev, KubeWeekly, DevOps Weekly) were not accepting open submissions, and Reddit requires ongoing human presence to avoid looking like AI slop. Need to pick a small set of low-maintenance channels that fit Kubin and execute a lightweight launch. Note: the live example snapshot (lzzaqohryjoyhxykkjigic5p) expires 2026-12-30 unless pinned in /data/kubin.db (expires_at = NULL) beforehand.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Example snapshot on https://kubin.ender.fi is pinned (expires_at = NULL) or refreshed before sharing
- [ ] #2 A short list of active channels that fit Kubin is chosen (e.g. Show HN, Kubernetes Slack, short native video clip, or active newsletters)
- [ ] #3 Plain-voice launch copy is written and posted to the chosen channels
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Example snapshot lzzaqohryjoyhxykkjigic5p pinned on 2026-12-01 (expires_at = NULL, confirmed via /api/v1/snapshots).
<!-- SECTION:NOTES:END -->
