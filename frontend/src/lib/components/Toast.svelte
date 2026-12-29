<script lang="ts">
  import { AlertCircle, Check, Info, X } from "@lucide/svelte";
  import { t } from "../i18n";

  export interface ToastItem {
    id: string;
    type: "success" | "error" | "info";
    message: string;
  }

  interface Props {
    toasts: ToastItem[];
    ondismiss: (id: string) => void;
  }

  let { toasts, ondismiss }: Props = $props();

  const ICONS = {
    success: Check,
    error: AlertCircle,
    info: Info,
  } as const;

  const visible = $derived(toasts.slice(-3));
</script>

<div class="toast-deck toast-container" aria-live="polite">
  {#each visible as toast, idx (toast.id)}
    {@const depth = visible.length - 1 - idx}
    {@const Icon = ICONS[toast.type]}
    <div class="toast" style="--depth: {depth};">
      <span class="toast-icon tone-{toast.type}" aria-hidden="true">
        <Icon size={15} />
      </span>
      <div class="message">{toast.message}</div>
      <button
        type="button"
        class="close-btn"
        onclick={() => ondismiss(toast.id)}
        aria-label={t("common.dismiss_toast")}
      >
        <X size={14} />
      </button>
    </div>
  {/each}
</div>

<style>
  .toast-deck {
    position: fixed;
    bottom: calc(var(--statusbar-height) + var(--space-4));
    right: var(--space-4);
    display: grid;
    justify-items: end;
    align-items: end;
    z-index: 200;
    pointer-events: none;
    width: min(380px, calc(100vw - var(--space-8)));
  }

  .toast {
    grid-area: 1 / 1;
    pointer-events: auto;
    width: 100%;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-lg);
    background-color: var(--surface);
    color: var(--ink);
    opacity: 1;
    box-shadow: var(--elev-3);
    font-size: var(--text-sm);
    z-index: calc(10 - var(--depth));
    transform-origin: bottom right;
    transform: translateY(calc(var(--depth) * -8px)) scale(calc(1 - var(--depth) * 0.04));
    transition: transform var(--motion-slide) var(--ease-out-expo);
    animation: toastEnter var(--motion-popover) var(--ease-out-expo);
  }

  .toast-deck:hover,
  .toast-deck:focus-within {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .toast-deck:hover .toast,
  .toast-deck:focus-within .toast {
    transform: translateY(0) scale(1);
  }

  @keyframes toastEnter {
    from {
      transform: translateY(10px) scale(0.97);
    }
    to {
      transform: translateY(calc(var(--depth) * -8px)) scale(calc(1 - var(--depth) * 0.04));
    }
  }

  .toast-icon {
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
  }

  .tone-success {
    color: var(--dot-ok);
  }

  .tone-error {
    color: var(--danger-text);
  }

  .tone-info {
    color: var(--dot-down);
  }

  .message {
    flex: 1;
    min-width: 0;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }

  .close-btn {
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
    padding: var(--space-1);
    display: flex;
    align-items: center;
    border-radius: var(--radius-xs);
    transition:
      color var(--duration-fast) var(--easing-out),
      background-color var(--duration-fast) var(--easing-out),
      transform var(--duration-fast) var(--easing-out);
  }

  .close-btn:hover {
    color: var(--ink);
    background-color: var(--surface-sunken);
  }

  .close-btn:active {
    transform: scale(0.97);
  }

  .close-btn:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  @media (prefers-reduced-motion: reduce) {
    .toast,
    .close-btn,
    .close-btn:active {
      animation: none;
      transition: none;
      transform: none;
    }
  }
</style>
