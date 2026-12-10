---
id: TASK-55
title: Collapse or hide giant annotations on resource detail pages
status: Done
assignee:
  - '@agy'
created_date: '2026-12-03T11:26:00Z'
updated_date: '2026-12-10T13:19:00Z'
labels:
  - ui
  - tier:2
milestone: m-4
dependencies: []
priority: high
type: enhancement
ordinal: 53000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On resource detail pages (ui/src/pages/resource.tsx), every annotation is rendered as a full pill badge. Real-world Kubernetes objects created with `kubectl apply`, Helm, or GitOps tools carry multi-kilobyte JSON annotations like `kubectl.kubernetes.io/last-applied-configuration`, turning the top of the page into a wall of unreadable JSON before Related Resources, Events, and YAML.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Large annotations (including `kubectl.kubernetes.io/last-applied-configuration`) no longer expand into an unreadable wall above Related Resources, Events, and YAML
- [x] #2 Short annotations remain visible at a glance, while long annotation values are collapsed, truncated with an expand toggle, or relegated to the YAML view
- [x] #3 UI tests cover both normal short annotations and oversized annotations
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add ui/src/lib/annotations.ts with isLargeAnnotation, partitionAnnotations, and formatAnnotationSize (collapsing kubectl.kubernetes.io/last-applied-configuration, multiline values, and values > 120 chars).
2. Add ui/src/lib/annotations.test.ts covering short annotations, oversized/multiline annotations, last-applied-configuration, and size formatting.
3. Update ui/src/pages/resource.tsx to render short annotations as inline badges and large annotations as compact collapsible <details> rows with capped-height scrollable <pre> bodies.
4. Run make check and finalize TASK-55.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added ui/src/lib/annotations.ts (isLargeAnnotation, partitionAnnotations, formatAnnotationSize) and updated ui/src/pages/resource.tsx so short single-line annotations (<= 120 chars) remain inline badges while kubectl.kubernetes.io/last-applied-configuration, multi-line annotations, and values over 120 chars render as compact collapsible <details> rows with byte-size labels and capped-height scrollable <pre> bodies. Added 7 Vitest unit tests in ui/src/lib/annotations.test.ts and verified with make check (110/110 UI tests, lint, typecheck, Go checks, and UI build).
<!-- SECTION:FINAL_SUMMARY:END -->
