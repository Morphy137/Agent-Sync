<script lang="ts">
  import type { Component } from "svelte";
  import { portal } from "../actions/portal";
  import { MOTION_POPOVER_MS, createPresence } from "../motion/presence.svelte";

  const VIEWPORT_MARGIN_PX = 8;

  export interface ContextMenuItem {
    id: string;
    label: string;
    icon?: Component<{ size?: number | string; class?: string }>;
    danger?: boolean;
    disabled?: boolean;
    separatorBefore?: boolean;
    onselect: () => void;
  }

  interface Props {
    open: boolean;
    x: number;
    y: number;
    label: string;
    items: ContextMenuItem[];
    onclose: (returnFocus?: boolean) => void;
  }

  let { open, x, y, label, items, onclose }: Props = $props();

  let menuElement = $state<HTMLDivElement | null>(null);
  let left = $state(0);
  let top = $state(0);
  let originX = $state("left");
  let originY = $state("top");
  let lastOpenKey = "";

  const presence = createPresence(() => open, MOTION_POPOVER_MS);

  function clampPosition(rawX: number, rawY: number, width: number, height: number) {
    const maxX = Math.max(VIEWPORT_MARGIN_PX, window.innerWidth - width - VIEWPORT_MARGIN_PX);
    const maxY = Math.max(VIEWPORT_MARGIN_PX, window.innerHeight - height - VIEWPORT_MARGIN_PX);
    const clampedX = Math.min(Math.max(VIEWPORT_MARGIN_PX, rawX), maxX);
    const clampedY = Math.min(Math.max(VIEWPORT_MARGIN_PX, rawY), maxY);
    originX = clampedX < rawX ? "right" : "left";
    originY = clampedY < rawY ? "bottom" : "top";
    left = clampedX;
    top = clampedY;
  }

  function menuButtons(): HTMLButtonElement[] {
    return Array.from(
      menuElement?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]:not(:disabled)') ?? []
    );
  }

  function focusItem(index: number) {
    const buttons = menuButtons();
    if (buttons.length === 0) return;
    buttons[(index + buttons.length) % buttons.length].focus();
  }

  $effect(() => {
    if (!open || !menuElement) {
      if (!open) lastOpenKey = "";
      return;
    }
    const rect = menuElement.getBoundingClientRect();
    clampPosition(x, y, rect.width, rect.height);

    const openKey = `${x}:${y}:${items.map((item) => item.id).join(",")}`;
    if (openKey !== lastOpenKey) {
      lastOpenKey = openKey;
      focusItem(0);
    }
  });

  function handleKeydown(event: KeyboardEvent) {
    const buttons = menuButtons();
    const current = buttons.indexOf(document.activeElement as HTMLButtonElement);
    switch (event.key) {
      case "ArrowDown":
        focusItem(current + 1);
        break;
      case "ArrowUp":
        focusItem(current < 0 ? -1 : current - 1);
        break;
      case "Home":
        focusItem(0);
        break;
      case "End":
        focusItem(-1);
        break;
      case "Escape":
        event.preventDefault();
        event.stopPropagation();
        onclose(true);
        return;
      case "Tab":
        onclose(false);
        return;
      default:
        return;
    }
    event.preventDefault();
  }

  function handleSelect(item: ContextMenuItem) {
    if (item.disabled) return;
    onclose(false);
    item.onselect();
  }

  function handleWindowPointerDown(event: PointerEvent) {
    if (!open || !menuElement) return;
    if (menuElement.contains(event.target as Node)) return;
    onclose(false);
  }

  function handleWindowScroll(event: Event) {
    if (!open || menuElement?.contains(event.target as Node)) return;
    onclose(false);
  }
</script>

<svelte:window
  onpointerdown={handleWindowPointerDown}
  onresize={() => open && onclose(false)}
  onscrollcapture={handleWindowScroll}
  onblur={() => open && onclose(false)}
/>

{#if presence.mounted}
  <div
    bind:this={menuElement}
    class="context-menu"
    data-state={presence.state}
    inert={!open || undefined}
    role="menu"
    aria-label={label}
    tabindex="-1"
    style:left="{left}px"
    style:top="{top}px"
    style:transform-origin="{originY} {originX}"
    onkeydown={handleKeydown}
    oncontextmenu={(event) => event.preventDefault()}
    use:portal
  >
    {#each items as item (item.id)}
      {@const Icon = item.icon}
      {#if item.separatorBefore}
        <div class="context-menu-sep" role="separator"></div>
      {/if}
      <button
        type="button"
        class="context-menu-item"
        class:danger={item.danger}
        role="menuitem"
        disabled={item.disabled}
        onclick={() => handleSelect(item)}
      >
        {#if Icon}
          <Icon size={14} class="context-menu-icon" />
        {/if}
        <span class="context-menu-label">{item.label}</span>
      </button>
    {/each}
  </div>
{/if}

<style>
  .context-menu {
    position: fixed;
    z-index: 200;
    min-width: 184px;
    max-width: 280px;
    padding: var(--space-1);
    display: flex;
    flex-direction: column;
    background-color: var(--surface);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-md);
    box-shadow: var(--elev-3);
    animation: contextMenuEnter var(--motion-popover) var(--ease-out-expo) both;
  }

  .context-menu[data-state="closing"] {
    pointer-events: none;
    animation: contextMenuExit var(--motion-popover) var(--ease-exit) both;
  }

  @keyframes contextMenuEnter {
    from {
      opacity: 0;
      transform: translateY(-4px) scale(0.97);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }

  @keyframes contextMenuExit {
    from {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
    to {
      opacity: 0;
      transform: translateY(-4px) scale(0.97);
    }
  }

  .context-menu-item {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-xs);
    background: transparent;
    color: var(--ink);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    font-weight: var(--weight-regular);
    line-height: 1.4;
    text-align: left;
    cursor: pointer;
    transition:
      background-color var(--motion-fast) var(--ease-out-expo),
      transform var(--motion-fast) var(--ease-out-expo);
  }

  .context-menu-item:hover:not(:disabled),
  .context-menu-item:focus-visible:not(:disabled) {
    outline: none;
    background-color: var(--surface-sunken);
  }

  .context-menu-item:active:not(:disabled) {
    transform: scale(0.97);
  }

  .context-menu-item:disabled {
    opacity: 0.45;
    cursor: default;
  }

  .context-menu-item.danger {
    color: var(--danger-text);
  }

  .context-menu-item :global(.context-menu-icon) {
    flex-shrink: 0;
    color: currentColor;
  }

  .context-menu-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .context-menu-sep {
    height: 1px;
    margin: var(--space-1) 0;
    background-color: var(--hairline);
  }

  @media (prefers-reduced-motion: reduce) {
    .context-menu,
    .context-menu[data-state="closing"],
    .context-menu-item,
    .context-menu-item:active:not(:disabled) {
      animation: none;
      transition: none;
      transform: none;
    }
  }
</style>
