import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { KindCount } from "./api";
import {
    DEFAULT_TITLE,
    formatExpiry,
    selectCounts,
    snapshotTitle,
} from "./snapshot";

const NOW = new Date("2026-11-25T12:00:00Z");

describe("formatExpiry", () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.setSystemTime(NOW);
    });

    afterEach(() => {
        vi.useRealTimers();
    });

    it("returns null when expires_at is missing or invalid", () => {
        expect(formatExpiry(undefined)).toBeNull();
        expect(formatExpiry("")).toBeNull();
        expect(formatExpiry("not-a-date")).toBeNull();
    });

    it("returns expired when expires_at is now or in the past", () => {
        expect(formatExpiry("2026-11-25T12:00:00Z")).toBe("expired");
        expect(formatExpiry("2026-11-24T12:00:00Z")).toBe("expired");
    });

    it("formats relative durations for future expiries", () => {
        expect(formatExpiry("2026-11-25T12:00:20Z")).toBe(
            "expires in less than a minute"
        );
        expect(formatExpiry("2026-11-25T12:01:00Z")).toBe(
            "expires in 1 minute"
        );
        expect(formatExpiry("2026-11-25T12:15:00Z")).toBe(
            "expires in 15 minutes"
        );
        expect(formatExpiry("2026-11-25T13:00:00Z")).toBe("expires in 1 hour");
        expect(formatExpiry("2026-11-25T17:00:00Z")).toBe("expires in 5 hours");
        expect(formatExpiry("2026-11-26T12:00:00Z")).toBe("expires in 1 day");
        expect(formatExpiry("2026-11-28T12:00:00Z")).toBe("expires in 3 days");
    });
});

describe("selectCounts", () => {
    const clusterWide: KindCount[] = [
        { group: "core", version: "v1", kind: "Node", count: 3 },
        { group: "core", version: "v1", kind: "Pod", count: 10 },
    ];
    const filtered: KindCount[] = [
        { group: "core", version: "v1", kind: "Node", count: 3 },
        { group: "core", version: "v1", kind: "Pod", count: 2 },
    ];

    it("returns cluster-wide counts when no namespace filter is active", () => {
        expect(selectCounts(clusterWide, "", null)).toBe(clusterWide);
        expect(selectCounts(clusterWide, "", filtered)).toBe(clusterWide);
    });

    it("returns filtered counts when a namespace filter is active and loaded", () => {
        expect(selectCounts(clusterWide, "default", filtered)).toBe(filtered);
    });

    it("falls back to cluster-wide counts while filtered counts are loading", () => {
        expect(selectCounts(clusterWide, "default", null)).toBe(clusterWide);
    });
});

describe("snapshotTitle", () => {
    it("uses cluster name when present", () => {
        expect(snapshotTitle({ name: "kind-kubin-demo", context: "ctx" })).toBe(
            "kind-kubin-demo · Kubin snapshot"
        );
    });

    it("falls back to context when cluster name is blank", () => {
        expect(snapshotTitle({ name: "  ", context: "prod-eu" })).toBe(
            "prod-eu · Kubin snapshot"
        );
    });

    it("falls back to the default title when both are empty", () => {
        expect(snapshotTitle({ name: "", context: "" })).toBe(DEFAULT_TITLE);
    });
});
