<script lang="ts">
  import type { Snippet } from "svelte";
  import { X } from "@lucide/svelte";
  import IconButton from "./IconButton.svelte";
  import { t } from "../i18n";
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

  function requestClose() {
    if (confirmDiscard(dirty)) onclose();
  }

  const backdrop = backdropDismiss(() => requestClose());
</script>

{#if open}
  <div class="backdrop" {...backdrop} role="presentation">
    <div
      class="dialog"
      class:dialog-lg={size === "lg"}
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
    animation: modalEnter var(--duration-normal) var(--easing-out);
  }

  .dialog.dialog-lg {
    max-width: 920px;
    height: 84vh;
  }

  .dialog-lg .modal-body {
    flex: 1;
    min-height: 0;
  }

  @keyframes modalEnter {
    from {
      opacity: 0;
      transform: scale(0.98);
    }
    to {
      opacity: 1;
      transform: scale(1);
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
    .dialog {
      animation: none;
    }
  }
</style>
