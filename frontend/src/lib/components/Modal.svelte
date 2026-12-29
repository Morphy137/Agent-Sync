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
    /** "lg" widens the dialog for editors and diffs. */
    size?: "md" | "lg";
    /** True while the dialog holds unsaved input: closing then asks for confirmation first. */
    dirty?: boolean;
    children?: Snippet;
  }

  let { open, title, onclose, size = "md", dirty = false, children }: Props = $props();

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
      class="dialog"
      class:dialog-lg={size === "lg"}
      data-state={presence.state}
      role="dialog"
      aria-modal="true"
      aria-label={title}
      tabindex="-1"
      use:overlay={() => requestClose()}
    >
      <header class="modal-header">
        <h2 class="modal-title">{title}</h2>
        <IconButton label={t("common.close")} onclick={requestClose}>
          <X size={18} />
        </IconButton>
      </header>

      <div class="modal-body">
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
    /* top-anchored: dialogs grow downward instead of re-centering on every content change */
    align-items: flex-start;
    justify-content: center;
    padding-top: 8vh;
    z-index: 100;
    animation: backdropEnter var(--motion-overlay) var(--ease-out-expo) both;
  }

  .backdrop[data-state="closing"] {
    pointer-events: none;
    animation: backdropExit var(--motion-overlay) var(--ease-exit) both;
  }

  .dialog {
    background-color: var(--surface);
    border-radius: var(--radius-xl);
    box-shadow: var(--elev-3);
    width: 90%;
    max-width: 600px;
    max-height: 84vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    animation: modalEnter var(--motion-overlay) var(--ease-out-expo) both;
  }

  .dialog[data-state="closing"] {
    animation: modalExit var(--motion-overlay) var(--ease-exit) both;
  }

  .dialog.dialog-lg {
    max-width: 920px;
    height: 84vh;
  }

  .dialog-lg .modal-body {
    flex: 1;
    min-height: 0;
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

  @keyframes modalEnter {
    from {
      transform: translateY(8px) scale(0.97);
    }
    to {
      transform: translateY(0) scale(1);
    }
  }

  @keyframes modalExit {
    from {
      transform: translateY(0) scale(1);
    }
    to {
      transform: translateY(6px) scale(0.97);
    }
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: var(--space-4) var(--space-6);
    border-bottom: 1px solid var(--hairline);
  }

  .modal-title {
    font-size: var(--text-lg);
    font-weight: var(--weight-semibold);
    color: var(--ink);
    margin: 0;
  }

  .modal-body {
    padding: var(--space-6);
    overflow-y: auto;
  }

  @media (prefers-reduced-motion: reduce) {
    .backdrop,
    .backdrop[data-state="closing"],
    .dialog,
    .dialog[data-state="closing"] {
      animation: none;
    }
  }
</style>
