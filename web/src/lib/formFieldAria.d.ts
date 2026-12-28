import type { AriaAttributes } from "react";

/** The ids of the hint and error elements that a FormField renders. */
export type FieldLinks = { hintId?: string; errorId?: string };

/** Joins aria-describedby id lists in order, dropping blanks and repeats. */
export declare function mergeDescribedBy(
  ...lists: Array<string | null | undefined | false>
): string | undefined;

/** The hint and error ids for field `id`; each is set only when shown. */
export declare function fieldLinks(id: string, hint?: unknown, error?: unknown): FieldLinks;

/** The aria attributes for a control inside a FormField. */
export declare function fieldAriaProps(
  links: FieldLinks | null | undefined,
  own?: { describedBy?: string | null; invalid?: AriaAttributes["aria-invalid"] },
): { "aria-describedby": string | undefined; "aria-invalid": AriaAttributes["aria-invalid"] };
