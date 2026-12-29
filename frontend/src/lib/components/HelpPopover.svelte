<script lang="ts">
  import { tick } from "svelte";
  import { CircleAlert } from "@lucide/svelte";
  import { portal } from "../actions/portal";
  import { t } from "../i18n";
  import { MOTION_POPOVER_MS, createPresence } from "../motion/presence.svelte";

  export interface HelpCase {
    label: string;
    description: string;
  }

  interface Props {
    label?: string;
    title?: string;
    summary?: string;
    items?: HelpCase[];
    align?: "start" | "end";
  }

  const ICON_SIZE = 15;
  const POPOVER_GAP_PX = 6;
  const VIEWPORT_MARGIN_PX = 12;

  let { label, title, summary, items = [], align = "start" }: Props = $props();

  const uid = Math.random().toString(36).slice(2, 8);
  const popoverId = `help-popover-${uid}`;
  const titleId = `${popoverId}-title`;

  let open = $state(false);
  let side = $state<"bottom" | "top">("bottom");
  let trigger = $state<HTMLButtonElement | undefined>();
  let popover = $state<HTMLDivElement | undefined>();
  let panelStyle = $state("");

  const presence = createPresence(() => open, MOTION_POPOVER_MS);
  const ariaLabel = $derived(label ?? t("help.button_label"));
  const hasContent = $derived(Boolean(title || summary || items.length > 0));

  function updatePosition() {
    if (!trigger) return;
    const rect = trigger.getBoundingClientRect();
    const popRect = popover?.getBoundingClientRect();
    const popWidth = popRect?.width || 300;
    const popHeight = popRect?.height || 160;
    const vw = window.innerWidth;
    const vh = window.innerHeight;

    const spaceBelow = vh - rect.bottom - VIEWPORT_MARGIN_PX;
    const spaceAbove = rect.top - VIEWPORT_MARGIN_PX;
    const openUp = spaceBelow < popHeight + POPOVER_GAP_PX && spaceAbove > spaceBelow;
    side = openUp ? "top" : "bottom";

    const maxHeight = Math.max(120, (openUp ? spaceAbove : spaceBelow) - POPOVER_GAP_PX);

    let left = align === "end" ? rect.right - popWidth : rect.left;
    left = Math.min(left, vw - popWidth - VIEWPORT_MARGIN_PX);
    left = Math.max(VIEWPORT_MARGIN_PX, left);

    const vertical = openUp
      ? `bottom: ${vh - rect.top + POPOVER_GAP_PX}px;`
      : `top: ${rect.bottom + POPOVER_GAP_PX}px;`;

    panelStyle = `${vertical} left: ${left}px; max-height: ${maxHeight}px;`;
  }

  async function toggle(event: MouseEvent) {
    event.stopPropagation();
    if (open) {
      close(true);
      return;
    }
    updatePosition();
    open = true;
    await tick();
    updatePosition();
  }

  function close(restoreFocus: boolean) {
    if (!open) return;
    open = false;
    if (restoreFocus) trigger?.focus();
  }

  function handleWindowPointer(event: PointerEvent) {
    if (!open) return;
    const target = event.target as Node | null;
    if (!target) return;
    if (trigger?.contains(target) || popover?.contains(target)) return;
    close(false);
  }

  function handleWindowKeydown(event: KeyboardEvent) {
    if (!open || event.key !== "Escape") return;
    // Capture before overlay.ts so Escape closes only this popover, not a parent modal/drawer.
    event.preventDefault();
    event.stopPropagation();
    close(true);
  }

  function handleWindowScroll(event: Event) {
    if (!open || popover?.contains(event.target as Node)) return;
    close(false);
  }

  function handleWindowResize() {
    if (open) close(false);
  }
</script>

<svelte:window
  onpointerdown={handleWindowPointer}
  onkeydowncapture={handleWindowKeydown}
  onscrollcapture={handleWindowScroll}
  onresize={handleWindowResize}
/>

{#if hasContent}
  <button
    bind:this={trigger}
    type="button"
    class="help-trigger"
    class:active={open}
    aria-label={ariaLabel}
    aria-expanded={open}
    aria-haspopup="dialog"
    aria-controls={open ? popoverId : undefined}
    onclick={toggle}
  >
    <CircleAlert size={ICON_SIZE} aria-hidden="true" />
  </button>

  {#if presence.mounted}
    <div
      bind:this={popover}
      id={popoverId}
      class="help-popover"
      class:with-items={items.length > 0}
      data-state={presence.state}
      data-side={side}
      inert={!open || undefined}
      role="dialog"
      aria-labelledby={title ? titleId : undefined}
      aria-label={title ? undefined : ariaLabel}
      style={panelStyle}
      use:portal
    >
      {#if title}
        <h4 id={titleId} class="help-title">{title}</h4>
      {/if}
      {#if summary}
        <p class="help-summary">{summary}</p>
      {/if}
      {#if items.length > 0}
        <dl class="help-list">
          {#each items as item (item.label)}
            <div class="help-item">
              <dt class="help-item-label">{item.label}</dt>
              <dd class="help-item-desc">{item.description}</dd>
            </div>
          {/each}
        </dl>
      {/if}
    </div>
  {/if}
{/if}

<style>
  .help-trigger {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 24px;
    height: 24px;
    padding: 0;
    border: none;
    border-radius: var(--radius-xs);
    background: transparent;
    color: var(--text-subtle);
    cursor: pointer;
    transition:
      color var(--motion-fast) var(--ease-out-expo),
      background-color var(--motion-fast) var(--ease-out-expo),
      transform var(--motion-fast) var(--ease-out-expo);
  }

  .help-trigger:hover,
  .help-trigger.active {
    color: var(--ink);
    background-color: var(--surface-hover);
  }

  .help-trigger:active {
    transform: scale(0.97);
  }

  .help-trigger:focus-visible {
    outline: none;
    color: var(--ink);
    box-shadow: var(--focus-ring);
  }

  .help-popover {
    position: fixed;
    z-index: 1200;
    box-sizing: border-box;
    width: max-content;
    max-width: min(340px, calc(100vw - 24px));
    padding: var(--space-3) var(--space-4);
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    background-color: var(--surface);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-md);
    box-shadow: var(--elev-3);
    color: var(--ink);
    transform-origin: top left;
    animation: helpEnter var(--motion-popover) var(--ease-out-expo) both;
  }

  .help-popover.with-items {
    min-width: 240px;
  }

  .help-popover[data-side="top"] {
    transform-origin: bottom left;
  }

  .help-popover[data-state="closing"] {
    pointer-events: none;
    animation: helpExit var(--motion-popover) var(--ease-exit) both;
  }

  @keyframes helpEnter {
    from {
      opacity: 0;
      transform: translateY(-4px) scale(0.97);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }

  @keyframes helpExit {
    from {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
    to {
      opacity: 0;
      transform: translateY(-4px) scale(0.97);
    }
  }

  .help-title {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
    line-height: 1.35;
  }

  .help-summary {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
    line-height: 1.5;
  }

  .help-list {
    margin: 0;
    display: flex;
    flex-direction: column;
  }

  .help-item {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: var(--space-2) 0;
  }

  .help-item:first-child {
    padding-top: var(--space-1);
  }

  .help-item:last-child {
    padding-bottom: 0;
  }

  .help-item + .help-item {
    border-top: 1px solid var(--hairline);
  }

  .help-item-label {
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
    color: var(--ink);
    line-height: 1.4;
  }

  .help-item-desc {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
    line-height: 1.5;
  }

  @media (prefers-reduced-motion: reduce) {
    .help-trigger,
    .help-trigger:active,
    .help-popover,
    .help-popover[data-state="closing"] {
      animation: none;
      transition: none;
      transform: none;
    }
  }
</style>
