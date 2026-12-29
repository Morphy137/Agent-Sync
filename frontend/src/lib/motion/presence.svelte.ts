export type PresenceState = "open" | "closing" | "closed";

export const MOTION_FAST_MS = 120;
export const MOTION_POPOVER_MS = 160;
export const MOTION_SLIDE_MS = 220;
export const MOTION_OVERLAY_MS = 280;

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

/**
 * Delays unmounting until an exit CSS animation finishes so overlays and accordions
 * animate out cleanly instead of snapping away. Cleans up timers on reopen or destroy.
 */
export function createPresence(isOpen: () => boolean, exitMs = MOTION_POPOVER_MS) {
  let state = $state<PresenceState>(isOpen() ? "open" : "closed");
  let timer: ReturnType<typeof setTimeout> | null = null;

  function clearTimer() {
    if (timer !== null) {
      clearTimeout(timer);
      timer = null;
    }
  }

  $effect(() => {
    const open = isOpen();
    clearTimer();

    if (open) {
      state = "open";
      return;
    }

    if (state === "closed") return;

    if (prefersReducedMotion()) {
      state = "closed";
      return;
    }

    state = "closing";
    timer = setTimeout(() => {
      timer = null;
      state = "closed";
    }, exitMs);

    return clearTimer;
  });

  return {
    get state(): PresenceState {
      return state;
    },
    get mounted(): boolean {
      return state !== "closed";
    },
    get open(): boolean {
      return state === "open";
    },
  };
}
