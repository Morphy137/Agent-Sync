<script lang="ts">
  import { Check } from "@lucide/svelte";
  import type { Side } from "../../diff/types";

  interface Props {
    /** Column the button belongs to: it takes that column's color. */
    side: Side;
    label: string;
    /** Full name for screen readers when the visible label is short. */
    ariaLabel?: string;
    pressed: boolean;
    disabled?: boolean;
    onclick: () => void;
  }

  const ICON_SIZE = 14;

  let { side, label, ariaLabel, pressed, disabled = false, onclick }: Props = $props();
</script>

<button
  type="button"
  class="pick side-{side}"
  class:pressed
  aria-pressed={pressed}
  aria-label={ariaLabel}
  title={ariaLabel ?? label}
  {disabled}
  {onclick}
>
  <!-- always laid out, so the button keeps its width when it is pressed -->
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
    border: 1px solid var(--pick-edge);
    border-radius: var(--radius-sm);
    background-color: var(--pick-rest);
    color: var(--ink);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    line-height: 1;
    cursor: pointer;
    transition: background-color var(--duration-fast) var(--easing-out);
  }

  .side-left {
    --pick-edge: var(--dot-conflict);
    --pick-rest: var(--diff-del-line);
    --pick-strong: var(--diff-del-word);
  }

  .side-right {
    --pick-edge: var(--dot-ok);
    --pick-rest: var(--diff-add-line);
    --pick-strong: var(--diff-add-word);
  }

  .pick:hover:not(:disabled),
  .pressed {
    background-color: var(--pick-strong);
  }

  .pressed {
    border-color: var(--ink);
  }

  .check {
    display: inline-flex;
    visibility: hidden;
  }

  .check.shown {
    visibility: visible;
  }

  .pick:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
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

  @media (forced-colors: active) {
    .pick {
      border-color: ButtonText;
    }

    .pressed {
      border-color: Highlight;
    }
  }
</style>
