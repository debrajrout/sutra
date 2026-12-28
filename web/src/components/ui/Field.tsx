import { createContext, useContext, type AriaAttributes, type ReactNode } from "react";
import { cn } from "@/lib/utils";
import { fieldAriaProps, fieldLinks, type FieldLinks } from "@/lib/formFieldAria";
import { Label } from "./label";

const FormFieldContext = createContext<FieldLinks | null>(null);

/**
 * Aria attributes for a control rendered inside a FormField, so its hint and
 * error are announced with it. Controls pass their own aria-describedby and
 * aria-invalid; the result keeps the caller's ids.
 */
export function useFormFieldAria(own: { describedBy?: string | null; invalid?: AriaAttributes["aria-invalid"] } = {}) {
  return fieldAriaProps(useContext(FormFieldContext), own);
}

/**
 * Shared form-field class strings. These mirror the shadcn `Input`/`Label`
 * styling so raw `<input>`/`<textarea>` elements inside the RHF forms match the
 * component look without every field needing to be swapped to <Input>.
 */
export const fieldInputClass =
  "flex min-h-9 w-full rounded-md border border-input bg-background px-3 py-1.5 text-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-not-allowed disabled:opacity-50";
export const fieldLabelClass = "mb-1 block text-sm font-medium text-foreground";
export const fieldErrorClass = "mt-1.5 text-xs font-medium text-destructive";
export const fieldSectionClass = "space-y-5 rounded-xl border bg-card p-5 sm:p-6";

export function FormField({
  id,
  label,
  hint,
  error,
  required,
  className,
  children,
}: {
  id: string;
  label: ReactNode;
  hint?: ReactNode;
  error?: ReactNode;
  required?: boolean;
  className?: string;
  children: ReactNode;
}) {
  const links = fieldLinks(id, hint, error);

  return (
    <div className={cn("space-y-1.5", className)}>
      <Label htmlFor={id}>
        {label}
        {required ? <span className="ml-1 text-destructive" aria-hidden="true">*</span> : null}
      </Label>
      <FormFieldContext.Provider value={links}>{children}</FormFieldContext.Provider>
      {hint ? <p id={links.hintId} className="text-meta">{hint}</p> : null}
      {error ? (
        <p id={links.errorId} role="alert" className={fieldErrorClass}>
          {error}
        </p>
      ) : null}
    </div>
  );
}
