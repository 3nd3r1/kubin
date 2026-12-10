import { describe, expect, it } from "vitest";

import {
    MAX_INLINE_ANNOTATION_LENGTH,
    formatAnnotationSize,
    isLargeAnnotation,
    partitionAnnotations,
} from "./annotations";

describe("isLargeAnnotation", () => {
    it("keeps short single-line annotations inline", () => {
        expect(
            isLargeAnnotation("deployment.kubernetes.io/revision", "3")
        ).toBe(false);
        expect(
            isLargeAnnotation("note", "a".repeat(MAX_INLINE_ANNOTATION_LENGTH))
        ).toBe(false);
    });

    it("collapses kubectl last-applied-configuration regardless of length", () => {
        expect(
            isLargeAnnotation(
                "kubectl.kubernetes.io/last-applied-configuration",
                "{}"
            )
        ).toBe(true);
    });

    it("collapses values longer than the inline limit", () => {
        expect(
            isLargeAnnotation(
                "helm.sh/release",
                "x".repeat(MAX_INLINE_ANNOTATION_LENGTH + 1)
            )
        ).toBe(true);
    });

    it("collapses multi-line values", () => {
        expect(isLargeAnnotation("tls.crt", "line1\nline2")).toBe(true);
    });
});

describe("partitionAnnotations", () => {
    it("returns empty lists when annotations are absent", () => {
        expect(partitionAnnotations(undefined)).toEqual({
            inline: [],
            collapsed: [],
        });
        expect(partitionAnnotations({})).toEqual({
            inline: [],
            collapsed: [],
        });
    });

    it("separates short and oversized annotations while preserving order", () => {
        const big = JSON.stringify({
            apiVersion: "apps/v1",
            kind: "Deployment",
            data: "x".repeat(200),
        });
        const got = partitionAnnotations({
            "prometheus.io/scrape": "true",
            "kubectl.kubernetes.io/last-applied-configuration": big,
            "prometheus.io/port": "9090",
            "custom/blob": "y".repeat(500),
        });
        expect(got.inline).toEqual([
            ["prometheus.io/scrape", "true"],
            ["prometheus.io/port", "9090"],
        ]);
        expect(got.collapsed).toEqual([
            ["kubectl.kubernetes.io/last-applied-configuration", big],
            ["custom/blob", "y".repeat(500)],
        ]);
    });
});

describe("formatAnnotationSize", () => {
    it("formats small values in bytes and large values in kilobytes", () => {
        expect(formatAnnotationSize("hello")).toBe("5 B");
        expect(formatAnnotationSize("x".repeat(1023))).toBe("1023 B");
        expect(formatAnnotationSize("x".repeat(1024))).toBe("1.0 KB");
        expect(formatAnnotationSize("x".repeat(2560))).toBe("2.5 KB");
    });
});
