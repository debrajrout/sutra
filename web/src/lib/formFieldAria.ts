import type { AriaAttributes } from "react";

// Pure aria helpers for controls inside a FormField. The types and the
// implementation live together in this file; node:test loads it directly
// with type stripping (Node 22.18+).

/** The ids of the hint and error elements that a FormField renders. */
export type FieldLinks = { hintId?: string; errorId?: string };

/** Joins aria-describedby id lists in order, dropping blanks and repeats. */
export function mergeDescribedBy(
  ...lists: Array<string | null | undefined | false>
): string | undefined {
  const ids = new Set<string>();
  for (const list of lists) {
    if (!list) continue;
    for (const id of list.split(/\s+/)) {
      if (id) ids.add(id);
    }
  }
  return ids.size ? [...ids].join(" ") : undefined;
}

/**
 * The hint and error ids a FormField renders for field `id`. An id is set only
 * when that element is shown, so a control never refers to a missing element.
 */
export function fieldLinks(id: string, hint?: unknown, error?: unknown): FieldLinks {
  return {
    hintId: hint ? `${id}-hint` : undefined,
    errorId: error ? `${id}-error` : undefined,
  };
}

/**
 * The aria attributes for a control inside a FormField. The field's hint and
 * error are added to the control's own aria-describedby, and an error marks the
 * control invalid. Without an error, the control's own aria-invalid is kept.
 */
export function fieldAriaProps(
  links: FieldLinks | null | undefined,
  own: { describedBy?: string | null; invalid?: AriaAttributes["aria-invalid"] } = {},
): { "aria-describedby": string | undefined; "aria-invalid": AriaAttributes["aria-invalid"] } {
  return {
    "aria-describedby": mergeDescribedBy(own.describedBy, links?.hintId, links?.errorId),
    "aria-invalid": links?.errorId ? true : own.invalid,
  };
}
