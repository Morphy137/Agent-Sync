<script lang="ts">
  import type { Snippet } from "svelte";
  import { MOTION_SLIDE_MS, createPresence } from "../motion/presence.svelte";

  interface Props {
    open: boolean;
    children?: Snippet;
  }

  let { open, children }: Props = $props();

  const presence = createPresence(() => open, MOTION_SLIDE_MS);
  let expanded = $state(false);

  // Trigger the 0fr -> 1fr transition on the next frame so newly mounted content animates open.
  $effect(() => {
    if (presence.state === "open") {
      if (typeof requestAnimationFrame === "undefined") {
        expanded = true;
        return;
      }
      const frame = requestAnimationFrame(() => {
        expanded = true;
      });
      return () => cancelAnimationFrame(frame);
    }
    expanded = false;
  });
</script>

{#if presence.mounted}
  <div
    class="accordion"
    data-open={expanded ? "true" : "false"}
    data-state={presence.state}
    inert={!open || undefined}
    aria-hidden={!open || undefined}
  >
    <div class="accordion-inner">
      {@render children?.()}
    </div>
  </div>
{/if}

<style>
  .accordion {
    display: grid;
    grid-template-rows: 0fr;
    opacity: 0;
  }

  .accordion[data-open="true"] {
    grid-template-rows: 1fr;
    opacity: 1;
  }

  .accordion-inner {
    overflow: hidden;
    min-height: 0;
  }

  @media (prefers-reduced-motion: no-preference) {
    .accordion {
      transition:
        grid-template-rows var(--motion-slide) var(--ease-out-expo),
        opacity var(--motion-fast) var(--ease-out-expo);
    }
  }
</style>
