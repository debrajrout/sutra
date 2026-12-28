// Pure aria helpers for controls inside a FormField. Plain JavaScript so that
// node:test can load this file without TypeScript type stripping; the types
// are in formFieldAria.d.ts.

/** Joins aria-describedby id lists in order, dropping blanks and repeats. */
export function mergeDescribedBy(...lists) {
  const ids = new Set();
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
export function fieldLinks(id, hint, error) {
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
export function fieldAriaProps(links, own = {}) {
  return {
    "aria-describedby": mergeDescribedBy(own.describedBy, links?.hintId, links?.errorId),
    "aria-invalid": links?.errorId ? true : own.invalid,
  };
}
