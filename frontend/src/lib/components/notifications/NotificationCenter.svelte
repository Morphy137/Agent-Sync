<script lang="ts" module>
  export interface NotificationAction {
    label: string;
    primary?: boolean;
    onclick: () => void;
  }

  export interface AppNotification {
    /** Stable id per situation, so a closed popup stays closed while the situation lasts. */
    id: string;
    variant: "info" | "warning" | "error";
    title: string;
    message: string;
    actions?: NotificationAction[];
    /** How many times this same message was raised; shown when above one. */
    count?: number;
    /** Epoch milliseconds of the latest occurrence. */
    at?: number;
    /** The user can remove it from the bell (derived notifications go away by themselves). */
    dismissible?: boolean;
  }
</script>

<script lang="ts">
  import { untrack } from "svelte";
  import { Bell, Trash2, X } from "@lucide/svelte";
  import { t } from "../../i18n";
  import Button from "../Button.svelte";
  import IconButton from "../IconButton.svelte";
  import { portal } from "../../actions/portal";

  interface Props {
    items: AppNotification[];
    ondismiss?: (id: string) => void;
    onclear?: () => void;
  }

  let { items, ondismiss, onclear }: Props = $props();

  /** How long a popup stays before it tucks itself under the bell. */
  const POPUP_DURATION_MS = 6000;
  const MODAL_SELECTOR = '[aria-modal="true"]';

  let panelOpen = $state(false);
  let hovered = $state(false);
  /** True while any dialog or drawer is open; only error popups show meanwhile. */
  let dialogOpen = $state(false);
  let container = $state<HTMLDivElement | undefined>();
  /** Popups the user closed; they stay listed under the bell. */
  let closedPopups = $state<string[]>([]);

  const popup = $derived.by(() => {
    const open = items.filter((item) => !closedPopups.includes(item.id));
    // Over a dialog only the newest error is worth interrupting for.
    return dialogOpen ? open.findLast((item) => item.variant === "error") : open[0];
  });
  const canClear = $derived(items.some((item) => item.dismissible));

  // Hide the popup after a few seconds (paused while the pointer is over it).
  $effect(() => {
    const id = popup?.id;
    if (!id || hovered) return;
    const timer = setTimeout(() => closePopup(id), POPUP_DURATION_MS);
    return () => clearTimeout(timer);
  });

  // Opening any window (settings, editors, dialogs) dismisses the current popup.
  $effect(() => {
    if (typeof MutationObserver === "undefined") return;
    const update = () => {
      const open = document.querySelector(MODAL_SELECTOR) !== null;
      if (open && !dialogOpen) {
        const visible = items.find((item) => !closedPopups.includes(item.id));
        if (visible && visible.variant !== "error") closePopup(visible.id);
      }
      dialogOpen = open;
    };
    const observer = new MutationObserver(update);
    observer.observe(document.body, { childList: true, subtree: true });
    untrack(update);
    return () => observer.disconnect();
  });

  $effect(() => {
    // Forget closed popups whose situation is gone, so they show again if it comes back.
    const activeIds = items.map((item) => item.id);
    const stillActive = closedPopups.filter((id) => activeIds.includes(id));
    if (stillActive.length !== closedPopups.length) closedPopups = stillActive;
  });

  function closePopup(id: string) {
    if (closedPopups.includes(id)) return;
    closedPopups = [...closedPopups, id];
    hovered = false;
  }

  function formatTime(at: number) {
    return new Date(at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  }

  function runAction(item: AppNotification, action: NotificationAction) {
    closePopup(item.id);
    panelOpen = false;
    action.onclick();
  }

  function handleWindowPointer(e: PointerEvent) {
    if (panelOpen && container && !container.contains(e.target as Node)) panelOpen = false;
  }

  function handleWindowKey(e: KeyboardEvent) {
    if (panelOpen && e.key === "Escape") panelOpen = false;
  }
</script>

<svelte:window onpointerdown={handleWindowPointer} onkeydown={handleWindowKey} />

{#snippet notificationBody(item: AppNotification, inPopup: boolean)}
  <div class="item-head">
    <span class="dot dot-{item.variant}" aria-hidden="true"></span>
    <span class="item-title">{item.title}</span>
    {#if (item.count ?? 0) > 1}
      <span class="item-count">{t("notifications.repeated", { count: item.count ?? 0 })}</span>
    {/if}
    {#if item.at && !inPopup}
      <time class="item-time" datetime={new Date(item.at).toISOString()}>
        {formatTime(item.at)}
      </time>
    {/if}
    {#if inPopup}
      <IconButton label={t("notifications.close")} onclick={() => closePopup(item.id)}>
        <X size={14} />
      </IconButton>
    {:else if item.dismissible && ondismiss}
      <IconButton label={t("notifications.dismiss")} onclick={() => ondismiss(item.id)}>
        <X size={14} />
      </IconButton>
    {/if}
  </div>
  <p class="item-message">{item.message}</p>
  {#if item.actions?.length}
    <div class="item-actions">
      {#each item.actions as action (action.label)}
        <Button
          size="sm"
          variant={action.primary ? "primary" : "secondary"}
          onclick={() => runAction(item, action)}
        >
          {action.label}
        </Button>
      {/each}
    </div>
  {/if}
{/snippet}

<div class="notification-center" bind:this={container}>
  <IconButton
    label={items.length > 0
      ? t("notifications.bell_count", { count: items.length })
      : t("notifications.bell")}
    ariaExpanded={panelOpen}
    onclick={() => (panelOpen = !panelOpen)}
  >
    <Bell size={16} />
  </IconButton>
  {#if items.length > 0}
    <span class="count" aria-hidden="true">{items.length}</span>
  {/if}

  {#if panelOpen}
    <div class="panel" role="dialog" aria-label={t("notifications.title")}>
      <div class="panel-head">
        <div class="panel-title">{t("notifications.title")}</div>
        {#if canClear && onclear}
          <Button size="sm" variant="ghost" onclick={onclear}>
            <Trash2 size={13} />
            {t("notifications.clear_all")}
          </Button>
        {/if}
      </div>
      {#if items.length === 0}
        <p class="panel-empty">{t("notifications.empty")}</p>
      {:else}
        <ul class="panel-list">
          {#each items as item (item.id)}
            <li class="panel-item">{@render notificationBody(item, false)}</li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</div>

{#if popup && !panelOpen}
  <div
    class="popup"
    class:over-dialog={dialogOpen}
    role={popup.variant === "error" ? "alert" : "status"}
    use:portal
    onpointerenter={() => (hovered = true)}
    onpointerleave={() => (hovered = false)}
  >
    {@render notificationBody(popup, true)}
  </div>
{/if}

<style>
  .notification-center {
    position: relative;
    display: flex;
    align-items: center;
  }

  .count {
    position: absolute;
    top: 2px;
    right: 2px;
    min-width: 15px;
    height: 15px;
    padding: 0 4px;
    border-radius: var(--radius-xs);
    background-color: var(--accent);
    color: var(--accent-contrast);
    font-size: 10px;
    font-weight: var(--weight-semibold);
    line-height: 15px;
    text-align: center;
    pointer-events: none;
  }

  .panel,
  .popup {
    width: 340px;
    background-color: var(--surface);
    border-radius: var(--radius-lg);
    box-shadow: var(--elev-3);
    z-index: 150;
  }

  .panel {
    position: absolute;
    top: calc(100% + var(--space-2));
    right: 0;
    padding: var(--space-3);
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .panel-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }

  .panel-title {
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .panel-empty {
    margin: 0;
    padding: var(--space-4) 0;
    text-align: center;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }

  .panel-list {
    margin: 0;
    padding: 0;
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    max-height: 360px;
    overflow-y: auto;
  }

  .panel-item {
    padding: var(--space-3);
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
  }

  .popup {
    position: fixed;
    top: calc(var(--titlebar-height) + var(--space-3));
    right: var(--space-4);
    padding: var(--space-3) var(--space-4);
    animation: popupEnter var(--duration-normal) var(--easing-out);
  }

  /* Above every dialog (tutorial is 200), in the gap over a dialog so its buttons stay free. */
  .popup.over-dialog {
    top: var(--space-1);
    left: 50%;
    right: auto;
    transform: translateX(-50%);
    width: min(560px, calc(100% - 2 * var(--space-4)));
    padding: var(--space-2) var(--space-3);
    z-index: 300;
    animation: none;
  }

  .popup.over-dialog .item-head {
    min-height: 24px;
  }

  .popup.over-dialog .item-message {
    margin-top: 0;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .popup.over-dialog .item-actions {
    margin-top: var(--space-2);
  }

  .item-count,
  .item-time {
    font-size: var(--text-xs);
    color: var(--text-muted);
    white-space: nowrap;
  }

  .item-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 28px;
  }

  .item-title {
    flex: 1;
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .item-message {
    margin: var(--space-1) 0 0;
    font-size: var(--text-xs);
    line-height: 1.5;
    color: var(--text-muted);
  }

  .item-actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-3);
  }

  .dot {
    width: 8px;
    height: 8px;
    flex-shrink: 0;
    border-radius: var(--radius-full);
  }

  .dot-info {
    background-color: var(--dot-down);
  }

  .dot-error {
    background-color: var(--dot-conflict);
  }

  .dot-warning {
    background-color: var(--dot-up);
  }

  @keyframes popupEnter {
    from {
      opacity: 0;
      transform: translateY(-6px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .popup {
      animation: none;
    }
  }
</style>
