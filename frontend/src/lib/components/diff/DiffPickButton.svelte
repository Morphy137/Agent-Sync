<script lang="ts">
  import { Check } from "@lucide/svelte";
  import type { Side } from "../../diff/types";

  interface Props {
    /** Column the button belongs to. */
    side: Side;
    label: string;
    /** Full name for screen readers when the visible label is short. */
    ariaLabel?: string;
    pressed: boolean;
    /** True when the opposite version was chosen instead of this one. */
    dimmed?: boolean;
    disabled?: boolean;
    onclick: () => void;
  }

  const ICON_SIZE = 14;

  let {
    side,
    label,
    ariaLabel,
    pressed,
    dimmed = false,
    disabled = false,
    onclick,
  }: Props = $props();
</script>

<button
  type="button"
  class="pick side-{side}"
  class:pressed
  class:dimmed={dimmed && !pressed}
  aria-pressed={pressed}
  aria-label={ariaLabel}
  title={ariaLabel ?? label}
  {disabled}
  {onclick}
>
  <!-- always laid out, so the button keeps its width when toggled -->
  <span class="check" class:shown={pressed} aria-hidden="true"><Check size={ICON_SIZE} /></span>
  <span class="pick-label">{label}</span>
</button>

<style>
  .pick {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    gap: var(--space-1);
    max-width: 100%;
    height: 30px;
    padding: 0 var(--space-3);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background-color: var(--surface);
    color: var(--ink);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    line-height: 1;
    cursor: pointer;
    transition:
      background-color var(--motion-fast) var(--ease-out-expo),
      border-color var(--motion-fast) var(--ease-out-expo),
      opacity var(--motion-fast) var(--ease-out-expo),
      transform var(--motion-fast) var(--ease-out-expo);
  }

  .pick:hover:not(:disabled) {
    background-color: var(--surface-hover);
    border-color: color-mix(in srgb, var(--ink) 28%, transparent);
    opacity: 1;
  }

  .pick:active:not(:disabled) {
    transform: scale(0.97);
  }

  .pick.pressed {
    border-color: var(--dot-ok);
    background-color: color-mix(in oklab, var(--dot-ok) 14%, var(--surface));
    color: var(--ink);
    font-weight: var(--weight-semibold);
  }

  .pick.dimmed {
    opacity: 0.7;
  }

  .check {
    display: inline-flex;
    visibility: hidden;
    color: var(--dot-ok);
  }

  .check.shown {
    visibility: visible;
  }

  .pick:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
    opacity: 1;
  }

  .pick:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .pick :global(svg) {
    flex-shrink: 0;
  }

  .pick-label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  @media (prefers-reduced-motion: reduce) {
    .pick {
      transition: none;
    }

    .pick:active:not(:disabled) {
      transform: none;
    }
  }

  @media (forced-colors: active) {
    .pick {
      border-color: ButtonText;
    }

    .pressed {
      border-color: Highlight;
    }
  }
</style>
