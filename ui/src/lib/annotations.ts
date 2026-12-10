/** Maximum length of an annotation value rendered inline as a badge. */
export const MAX_INLINE_ANNOTATION_LENGTH = 120;

const ALWAYS_COLLAPSED = new Set([
    "kubectl.kubernetes.io/last-applied-configuration",
]);

/**
 * True when an annotation would overwhelm the top of a resource detail page
 * (known serialized-manifest keys, multi-line values, or long strings).
 */
export function isLargeAnnotation(key: string, value: string): boolean {
    return (
        ALWAYS_COLLAPSED.has(key) ||
        value.length > MAX_INLINE_ANNOTATION_LENGTH ||
        value.includes("\n")
    );
}

/** Splits annotations into inline badges and collapsed rows, keeping order. */
export function partitionAnnotations(annotations?: Record<string, string>): {
    inline: [string, string][];
    collapsed: [string, string][];
} {
    const inline: [string, string][] = [];
    const collapsed: [string, string][] = [];
    for (const entry of Object.entries(annotations ?? {})) {
        if (isLargeAnnotation(entry[0], entry[1])) {
            collapsed.push(entry);
        } else {
            inline.push(entry);
        }
    }
    return { inline, collapsed };
}

/** Compact byte-size label for a collapsed annotation summary row. */
export function formatAnnotationSize(value: string): string {
    const bytes = new TextEncoder().encode(value).length;
    if (bytes < 1024) return `${bytes} B`;
    return `${(bytes / 1024).toFixed(1)} KB`;
}
