<script lang="ts">
  import { GitFork, Files, Rss, MapPin } from "@lucide/svelte";
  import { t } from "../i18n";
  import type { AppView } from "../stores/appState.svelte";

  interface Props {
    value: AppView;
    onchange: (view: AppView) => void;
  }

  let { value, onchange }: Props = $props();

  const tabs: { id: AppView; labelKey: string; icon: typeof GitFork }[] = $derived([
    { id: "rules", labelKey: "navigation.rules", icon: GitFork },
    { id: "files", labelKey: "navigation.files", icon: Files },
    { id: "subscriptions", labelKey: "navigation.subscriptions", icon: Rss },
    { id: "locations", labelKey: "navigation.locations", icon: MapPin },
  ]);

  const PANEL_HOST_SELECTOR = ".tabs-container";
  const tabId = (view: AppView) => `view-tab-${view}`;

  let track = $state<HTMLDivElement | undefined>();
  const buttons: HTMLButtonElement[] = $state([]);
  let thumb = $state({ left: 0, width: 0, ready: false, animated: false });
  let hasMeasured = false;
  let thumbAnimated = false;
  let snapFrame: number | null = null;

  /** Tabs have different widths, so the sliding thumb is measured from the active button. */
  function measure(silent = false) {
    const active = buttons[tabs.findIndex((tab) => tab.id === value)];
    if (!active) return;
    const left = active.offsetLeft;
    const width = active.offsetWidth;
    if (silent) {
      thumbAnimated = false;
      hasMeasured = true;
      thumb = { left, width, ready: true, animated: false };
      if (snapFrame !== null) cancelAnimationFrame(snapFrame);
      if (typeof requestAnimationFrame !== "undefined") {
        snapFrame = requestAnimationFrame(() => {
          snapFrame = null;
          thumbAnimated = true;
          thumb = { ...thumb, animated: true };
        });
      }
      return;
    }
    hasMeasured = true;
    thumb = { left, width, ready: true, animated: thumbAnimated };
  }

  $effect(() => {
    void value;
    measure(!hasMeasured);
  });

  $effect(() => {
    if (!track || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(() => measure(true));
    observer.observe(track);
    return () => {
      observer.disconnect();
      if (snapFrame !== null) {
        cancelAnimationFrame(snapFrame);
        snapFrame = null;
      }
    };
  });

  /** Moving focus never switches view: opening a view can ask to discard unsaved edits. */
  function handleKeyDown(e: KeyboardEvent, index: number) {
    let nextIndex: number;
    switch (e.key) {
      case "ArrowRight":
        nextIndex = (index + 1) % tabs.length;
        break;
      case "ArrowLeft":
        nextIndex = (index - 1 + tabs.length) % tabs.length;
        break;
      case "Home":
        nextIndex = 0;
        break;
      case "End":
        nextIndex = tabs.length - 1;
        break;
      default:
        return;
    }
    e.preventDefault();
    buttons[nextIndex]?.focus();
  }

  /** The app renders the active view right after the tab bar's wrapper; this makes it the tab panel. */
  $effect(() => {
    const panel = track?.closest(PANEL_HOST_SELECTOR)?.nextElementSibling;
    if (!panel) return;
    panel.setAttribute("role", "tabpanel");
    panel.setAttribute("aria-labelledby", tabId(value));
    return () => {
      panel.removeAttribute("role");
      panel.removeAttribute("aria-labelledby");
    };
  });
</script>

<div class="view-tabs" role="tablist" aria-label={t("navigation.aria_label")} bind:this={track}>
  <span
    class="tab-thumb"
    class:ready={thumb.ready}
    class:animated={thumb.animated}
    style="transform: translateX({thumb.left}px); width: {thumb.width}px;"
    aria-hidden="true"
  ></span>
  {#each tabs as tab, index (tab.id)}
    {@const Icon = tab.icon}
    <button
      bind:this={buttons[index]}
      id={tabId(tab.id)}
      type="button"
      role="tab"
      class="view-tab"
      class:active={value === tab.id}
      aria-selected={value === tab.id}
      tabindex={value === tab.id ? 0 : -1}
      onclick={() => onchange(tab.id)}
      onkeydown={(e) => handleKeyDown(e, index)}
    >
      <Icon size={14} />
      <span>{t(tab.labelKey)}</span>
    </button>
  {/each}
</div>

<style>
  .view-tabs {
    position: relative;
    display: flex;
    gap: var(--space-1);
    padding: var(--space-1);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    border-radius: var(--radius-md);
    align-self: flex-start;
    flex-shrink: 0;
    max-width: 100%;
    overflow-x: auto;
  }

  .tab-thumb {
    position: absolute;
    top: var(--space-1);
    bottom: var(--space-1);
    left: 0;
    border-radius: var(--radius-sm);
    background-color: var(--surface);
    box-shadow: var(--elev-1);
    pointer-events: none;
    opacity: 0;
  }

  .tab-thumb.ready {
    opacity: 1;
  }

  .tab-thumb.animated {
    transition:
      transform var(--duration-normal) var(--easing-out),
      width var(--duration-normal) var(--easing-out);
  }

  .view-tab {
    position: relative;
    z-index: 1;
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    cursor: pointer;
    white-space: nowrap;
    transition:
      background-color var(--duration-fast) var(--easing-out),
      color var(--duration-fast) var(--easing-out),
      transform var(--duration-fast) var(--easing-out);
  }

  .view-tab:active {
    transform: scale(0.97);
  }

  .view-tab:hover {
    color: var(--ink);
  }

  .view-tab.active {
    color: var(--ink);
  }

  .view-tab:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
  @media (prefers-reduced-motion: reduce) {
    .tab-thumb.animated,
    .view-tab,
    .view-tab:active {
      transition: none;
      transform: none;
    }
  }
</style>
