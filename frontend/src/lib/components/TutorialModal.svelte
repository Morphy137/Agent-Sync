<script lang="ts">
  import { Compass, GitFork, MapPin, RefreshCw, Rss, CircleCheck } from "@lucide/svelte";
  import { t } from "../i18n";
  import { appState, type AppView } from "../stores/appState.svelte";
  import Button from "./Button.svelte";
  import { overlay } from "./overlay";
  import { createPresence, MOTION_OVERLAY_MS } from "../motion/presence.svelte";

  interface Props {
    open: boolean;
    onfinish: () => void;
  }

  let { open, onfinish }: Props = $props();

  interface Step {
    id: string;
    icon: typeof Compass;
    /** Tab shown behind the card so the user sees what the step talks about. */
    view?: AppView;
  }

  const STEPS: Step[] = [
    { id: "welcome", icon: Compass },
    { id: "rules", icon: GitFork, view: "rules" },
    { id: "locations", icon: MapPin, view: "locations" },
    { id: "sync", icon: RefreshCw },
    { id: "subscriptions", icon: Rss, view: "subscriptions" },
    { id: "done", icon: CircleCheck, view: "rules" },
  ];

  const presence = createPresence(() => open, MOTION_OVERLAY_MS);

  let index = $state(0);
  let wasOpen = false;

  const step = $derived(STEPS[index]);
  const isFirst = $derived(index === 0);
  const isLast = $derived(index === STEPS.length - 1);

  $effect(() => {
    if (open && !wasOpen) index = 0;
    wasOpen = open;
  });

  $effect(() => {
    if (open && step.view) appState.activeView = step.view;
  });

  function next() {
    if (isLast) onfinish();
    else index += 1;
  }

  function back() {
    if (!isFirst) index -= 1;
  }

  function handleKeydown(e: KeyboardEvent) {
    if (!open) return;
    // Escape is handled by the overlay focus trap.
    if (e.key === "ArrowRight") next();
    else if (e.key === "ArrowLeft") back();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if presence.mounted}
  <div class="tutorial-backdrop" data-state={presence.state} role="presentation">
    <div
      class="tutorial-card"
      data-state={presence.state}
      role={presence.open ? "dialog" : undefined}
      aria-modal={presence.open ? "true" : undefined}
      aria-label={presence.open ? t("tutorial.aria_label") : undefined}
      aria-describedby={presence.open ? "tutorial-body" : undefined}
      aria-hidden={!presence.open}
      tabindex="-1"
      use:overlay={() => onfinish()}
    >
      <div class="tutorial-icon" aria-hidden="true">
        <step.icon size={28} />
      </div>

      <h2 class="tutorial-title">{t(`tutorial.steps.${step.id}.title`)}</h2>
      <p id="tutorial-body" class="tutorial-body">{t(`tutorial.steps.${step.id}.body`)}</p>

      <div
        class="tutorial-dots"
        role="progressbar"
        aria-valuemin={1}
        aria-valuemax={STEPS.length}
        aria-valuenow={index + 1}
        aria-label={t("tutorial.progress", { current: index + 1, total: STEPS.length })}
      >
        {#each STEPS as s, i (s.id)}
          <span class="dot" class:active={i === index}></span>
        {/each}
      </div>

      <div class="tutorial-actions">
        {#if isLast}
          <span></span>
        {:else}
          <Button variant="ghost" size="sm" onclick={onfinish}>{t("tutorial.skip")}</Button>
        {/if}
        <div class="nav">
          {#if !isFirst}
            <Button variant="secondary" size="sm" onclick={back}>{t("tutorial.back")}</Button>
          {/if}
          <Button variant="primary" size="sm" onclick={next}>
            {isLast ? t("tutorial.finish") : t("tutorial.next")}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .tutorial-backdrop {
    position: fixed;
    inset: 0;
    z-index: 200;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-bottom: 12vh;
    background-color: var(--backdrop-overlay);
    transition: background-color var(--motion-overlay) var(--ease-out-expo);
  }

  .tutorial-backdrop[data-state="open"] {
    animation: backdropIn var(--motion-overlay) var(--ease-out-expo);
  }

  .tutorial-backdrop[data-state="closing"] {
    background-color: transparent;
    pointer-events: none;
  }

  .tutorial-card {
    width: min(420px, 90%);
    padding: var(--space-6);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-3);
    text-align: center;
    background-color: var(--surface);
    border-radius: var(--radius-xl);
    box-shadow: var(--elev-3);
    transition:
      opacity var(--motion-overlay) var(--ease-out-expo),
      transform var(--motion-overlay) var(--ease-out-expo);
  }

  .tutorial-card[data-state="open"] {
    animation: tutorialEnter var(--motion-overlay) var(--ease-out-expo);
  }

  .tutorial-card[data-state="closing"] {
    opacity: 0;
    transform: translate3d(0, 12px, 0) scale(0.98);
  }

  .tutorial-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 56px;
    height: 56px;
    border-radius: var(--radius-lg);
    background-color: color-mix(in srgb, var(--accent) 14%, transparent);
    color: var(--accent);
  }

  .tutorial-title {
    margin: 0;
    font-size: var(--text-lg);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .tutorial-body {
    margin: 0;
    min-height: 3em;
    font-size: var(--text-sm);
    line-height: 1.5;
    color: var(--text-muted);
  }

  .tutorial-dots {
    display: flex;
    gap: var(--space-2);
  }

  .dot {
    width: 6px;
    height: 6px;
    border-radius: var(--radius-full);
    background-color: var(--text-subtle);
    transition:
      width var(--duration-fast) var(--easing-out),
      background-color var(--duration-fast) var(--easing-out);
  }

  .dot.active {
    width: 18px;
    background-color: var(--accent);
  }

  .tutorial-actions {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: var(--space-2);
  }

  .nav {
    display: flex;
    gap: var(--space-2);
  }

  @keyframes backdropIn {
    from {
      background-color: transparent;
    }
    to {
      background-color: var(--backdrop-overlay);
    }
  }

  @keyframes tutorialEnter {
    from {
      opacity: 0;
      transform: translate3d(0, 12px, 0) scale(0.98);
    }
    to {
      opacity: 1;
      transform: translate3d(0, 0, 0) scale(1);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .tutorial-backdrop,
    .tutorial-card {
      animation: none;
      transition: none;
    }
  }
</style>
