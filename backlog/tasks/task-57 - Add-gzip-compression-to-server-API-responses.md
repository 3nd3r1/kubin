---
id: TASK-57
title: Add gzip compression to server API responses
status: To Do
assignee: []
created_date: '2026-12-03T11:26:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - server
  - tier:2
milestone: m-4
dependencies: []
priority: medium
type: enhancement
ordinal: 55000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The server currently serves raw uncompressed JSON and log payloads from `/api/v1/...`. Endpoints like `GET /api/v1/snapshots/{id}/resources` return full Kubernetes objects that repeat field names and metadata across hundreds of items, making responses much larger than necessary over the network.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 API responses under `/api/` are gzip-compressed when the client sends `Accept-Encoding: gzip`
- [ ] #2 Responses include `Content-Encoding: gzip` and `Vary: Accept-Encoding` when compressed, and remain uncompressed when the client does not accept gzip
- [ ] #3 Tests verify compressed and uncompressed responses for JSON and text/plain log endpoints
<!-- AC:END -->
