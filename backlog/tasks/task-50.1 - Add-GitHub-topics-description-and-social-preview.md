---
id: TASK-50.1
title: Add GitHub topics, description and social preview
status: To Do
assignee:
  - '@human'
created_date: '2026-12-01T09:32:00Z'
updated_date: '2026-12-03T12:31:00Z'
labels:
  - marketing
milestone: m-4
dependencies: []
parent_task_id: TASK-50
priority: medium
type: chore
ordinal: 46000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
GitHub topic pages and search are a passive discovery path, and the social preview decides how links to the repo look when shared anywhere. One-time setup that keeps working.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Repo has topics: kubernetes, k8s, debugging, troubleshooting, pastebin, devops, kubectl, self-hosted
- [x] #2 Repo description is one plain sentence matching the README tagline, with https://kubin.ender.fi as the website
- [ ] #3 A social preview image with the logo is set
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-01: topics and description set with gh (also added cli and go topics). Social preview needs a manual upload in GitHub Settings > General > Social preview: use ui/public/og.png (1200x630, the same image the site uses for link previews).
<!-- SECTION:NOTES:END -->
