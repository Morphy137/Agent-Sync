import { t } from "../i18n";

/** Asks before discarding unsaved input; always allows closing a clean dialog. */
export function confirmDiscard(dirty: boolean): boolean {
  return !dirty || window.confirm(t("common.discard_confirm"));
}

/**
 * Pointer handlers for a dialog backdrop. A click only dismisses when the press both started and
 * ended on the backdrop, so dragging a text selection out of the dialog does not close it.
 */
export function backdropDismiss(request: () => void) {
  let pressStartedOnBackdrop = false;
  return {
    onpointerdown(event: PointerEvent) {
      pressStartedOnBackdrop = event.target === event.currentTarget;
    },
    onclick(event: MouseEvent) {
      const dismiss = pressStartedOnBackdrop && event.target === event.currentTarget;
      pressStartedOnBackdrop = false;
      if (dismiss) request();
    },
  };
}
