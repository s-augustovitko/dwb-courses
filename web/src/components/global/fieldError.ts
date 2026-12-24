import type { JSX } from "@solidjs/web";

/** The props a shared input takes from a Formisch field (`{...field.props}`) or sets by hand. */
export type FieldElementProps<E extends HTMLElement> = {
  name: string;
  autofocus?: boolean;
  ref?: (element: E) => void;
  onFocus?: () => void;
  onInput?: JSX.EventHandler<E, InputEvent>;
  onChange?: JSX.EventHandler<E, Event>;
  onBlur?: () => void;
};

export type FieldErrorProps = {
  /** The field's first error (`field.errors?.[0]`). */
  error?: string;
  /** The field's `isEdited`. */
  edited?: boolean;
  /** The form's `isSubmitted`. */
  submitted?: boolean;
};

/** DOM id of an input: Formisch names are JSON paths (`["person","email"]`), ids are dotted. */
export function fieldId(name: string): string {
  if (!name.startsWith("[")) return name;
  return (JSON.parse(name) as (string | number)[]).join(".");
}

/**
 * Formisch validates the whole form at once, so a field can hold an error the user has not caused
 * yet. An input shows its error only after the user edited it, or once the form was submitted.
 */
export const shownError = (field: FieldErrorProps) =>
  field.edited || field.submitted ? field.error : undefined;

/**
 * ARIA tying a control to its shown error, or else its hint. The error is also a description,
 * for screen readers that ignore aria-errormessage.
 */
export function fieldAria(id: string, error?: string, hint?: string) {
  return {
    "aria-invalid": error ? ("true" as const) : ("false" as const),
    "aria-errormessage": error ? `${id}-error` : undefined,
    "aria-describedby": describedBy(id, error, hint),
  };
}

function describedBy(id: string, error?: string, hint?: string) {
  if (error) return `${id}-error`;
  if (hint) return `${id}-hint`;
  return undefined;
}
