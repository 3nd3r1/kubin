---
id: TASK-50.5
title: Launch on Show HN
status: To Do
assignee:
  - '@human'
created_date: '2026-12-01T09:32:00Z'
updated_date: '2026-12-03T12:31:00Z'
labels:
  - marketing
  - human
milestone: m-4
dependencies:
  - TASK-74
references:
  - https://news.ycombinator.com/showhn.html
parent_task_id: TASK-50
priority: high
type: task
ordinal: 50000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Show HN is the one channel where a new account with a good demo link can reach the front page without prior community presence. A front-page day typically brings 100-500 stars and can push the repo onto GitHub Trending for Go, and newsletter editors often pick tools from there. The cost is staying around about four hours to answer comments. Expect the top comment to be about uploading cluster data to a stranger's server.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Example snapshot on kubin.ender.fi is pinned before posting
- [ ] #2 Title and first comment written in plain voice; the link goes to https://kubin.ender.fi
- [ ] #3 A ready answer covers data handling: Secrets not collected, env values dropped, consent prompt before upload, ConfigMaps are collected, self-hosting is one docker run
- [ ] #4 Posted Tuesday-Thursday morning US Eastern and comments answered for the first few hours
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Folded from TASK-52: an agent can draft the plain-voice title, first comment, and data-handling FAQ for human review before posting.
<!-- SECTION:NOTES:END -->
