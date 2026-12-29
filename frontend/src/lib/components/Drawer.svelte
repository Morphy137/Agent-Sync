<script lang="ts">
  import type { Snippet } from "svelte";
  import { X } from "@lucide/svelte";
  import IconButton from "./IconButton.svelte";
  import { t } from "../i18n";
  import { portal } from "../actions/portal";
  import { MOTION_OVERLAY_MS, createPresence } from "../motion/presence.svelte";
  import { overlay } from "./overlay";
  import { backdropDismiss, confirmDiscard } from "./dismiss";

  interface Props {
    open: boolean;
    title: string;
    onclose: () => void;
    /** True while the dialog holds unsaved input: closing then asks for confirmation first. */
    dirty?: boolean;
    children?: Snippet;
  }

  let { open, title, onclose, dirty = false, children }: Props = $props();

  const presence = createPresence(() => open, MOTION_OVERLAY_MS);

  function requestClose() {
    if (confirmDiscard(dirty)) onclose();
  }

  const backdrop = backdropDismiss(() => requestClose());
</script>

{#if presence.mounted}
  <div
    class="backdrop"
    data-state={presence.state}
    inert={!open || undefined}
    use:portal
    {...backdrop}
    role="presentation"
  >
    <div
      class="drawer"
      data-state={presence.state}
      role="dialog"
      aria-modal="true"
      aria-label={title}
      tabindex="-1"
      use:overlay={() => requestClose()}
    >
      <header class="drawer-header">
        <h2 class="drawer-title">{title}</h2>
        <IconButton label={t("common.close")} onclick={requestClose}>
          <X size={18} />
        </IconButton>
      </header>

      <div class="drawer-body">
        {@render children?.()}
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background-color: var(--backdrop-overlay);
    display: flex;
    justify-content: flex-end;
    z-index: 90;
    animation: backdropEnter var(--motion-overlay) var(--ease-out-expo) both;
  }

  .backdrop[data-state="closing"] {
    pointer-events: none;
    animation: backdropExit var(--motion-overlay) var(--ease-exit) both;
  }

  .drawer {
    background-color: var(--surface);
    width: 100%;
    max-width: 420px;
    height: 100%;
    display: flex;
    flex-direction: column;
    box-shadow: var(--elev-3);
    border-top-left-radius: var(--radius-xl);
    border-bottom-left-radius: var(--radius-xl);
    animation: drawerEnter var(--motion-overlay) var(--ease-out-expo) both;
  }

  .drawer[data-state="closing"] {
    animation: drawerExit var(--motion-overlay) var(--ease-exit) both;
  }

  @keyframes backdropEnter {
    from {
      background-color: transparent;
    }
    to {
      background-color: var(--backdrop-overlay);
    }
  }

  @keyframes backdropExit {
    from {
      background-color: var(--backdrop-overlay);
    }
    to {
      background-color: transparent;
    }
  }

  @keyframes drawerEnter {
    from {
      transform: translateX(100%);
    }
    to {
      transform: translateX(0);
    }
  }

  @keyframes drawerExit {
    from {
      transform: translateX(0);
    }
    to {
      transform: translateX(100%);
    }
  }

  .drawer-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: var(--space-4) var(--space-6);
    border-bottom: 1px solid var(--hairline);
  }

  .drawer-title {
    font-size: var(--text-md);
    font-weight: var(--weight-semibold);
    color: var(--ink);
    margin: 0;
  }

  .drawer-body {
    padding: var(--space-5);
    overflow-y: auto;
    flex: 1;
  }

  @media (prefers-reduced-motion: reduce) {
    .backdrop,
    .backdrop[data-state="closing"],
    .drawer,
    .drawer[data-state="closing"] {
      animation: none;
    }
  }
</style>
