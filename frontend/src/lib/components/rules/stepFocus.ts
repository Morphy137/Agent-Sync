const INVALID_FIELD = '[aria-invalid="true"], [data-field-invalid]';
const RADIO = '[role="radio"][tabindex="0"]';
const FOCUSABLE = 'button:not([disabled]), input:not([disabled]), textarea, [tabindex="0"]';

/** Focuses the first invalid field inside root; returns false when there is none. */
export function focusFirstInvalid(root: ParentNode | null | undefined): boolean {
  const field = root?.querySelector<HTMLElement>(INVALID_FIELD);
  if (!field) return false;
  // Groups are not focusable themselves: focus the checked radio or the first control inside.
  const inner =
    field.getAttribute("role") === "radiogroup"
      ? field.querySelector<HTMLElement>(RADIO)
      : field.matches(FOCUSABLE)
        ? null
        : field.querySelector<HTMLElement>(FOCUSABLE);
  (inner ?? field).focus();
  return true;
}

/** Moves focus to a step's heading so screen readers announce the new step. */
export function focusStepHeading(root: ParentNode | null | undefined, step: string): void {
  root?.querySelector<HTMLElement>(`[data-step="${step}"] [data-step-heading]`)?.focus();
}
