<script lang="ts">
  import { onMount, type Snippet } from "svelte";
  import {
    Check,
    ArrowDown,
    ArrowUp,
    ArrowUpDown,
    TriangleAlert,
    CloudOff,
    CloudDownload,
    Download,
    Upload,
    GitBranch,
    FolderOpen,
    RefreshCw,
    Settings,
    Minus,
    Square,
    Copy,
    X,
  } from "@lucide/svelte";
  import {
    WindowMinimise,
    WindowToggleMaximise,
    WindowIsMaximised,
    Quit,
  } from "../../../wailsjs/runtime/runtime";
  import { appState } from "../stores/appState.svelte";
  import { t } from "../i18n";
  import Button from "./Button.svelte";
  import IconButton from "./IconButton.svelte";
  import Tooltip from "./Tooltip.svelte";
  import appIcon from "../../assets/app-icon-rounded.png";

  interface Props {
    onsync: () => void;
    oncheckRemote: () => void;
    onconnectRemote?: () => void;
    onreviewChanges?: () => void;
    onopenSettings: () => void;
    onchangeRoot: () => void;
    /** Notification bell rendered next to the settings button. */
    notifications?: Snippet;
  }

  let {
    onsync,
    oncheckRemote,
    onconnectRemote,
    onreviewChanges,
    onopenSettings,
    onchangeRoot,
    notifications,
  }: Props = $props();

  let isMaximised = $state(false);
  let isFocused = $state(true);

  async function updateMaximisedState() {
    try {
      isMaximised = await WindowIsMaximised();
    } catch {
      // ignore outside Wails runtime
    }
  }

  onMount(() => {
    updateMaximisedState();
  });

  function handleWindowResize() {
    updateMaximisedState();
  }

  function handleDoubleClick(e: MouseEvent) {
    const target = e.target as HTMLElement;
    if (target.closest("[data-no-drag]")) return;
    WindowToggleMaximise();
    setTimeout(updateMaximisedState, 60);
  }

  function handleMinimise() {
    WindowMinimise();
  }

  function handleToggleMaximise() {
    WindowToggleMaximise();
    setTimeout(updateMaximisedState, 60);
  }

  function handleClose() {
    Quit();
  }

  const direction = $derived(appState.statusPlan?.direction || "idle");
  const hasRuleWork = $derived((appState.statusPlan?.rulesPending ?? 0) > 0);
  const gitInfo = $derived(appState.gitInfo);
  const isRepo = $derived(gitInfo ? gitInfo.isRepo : true);
  const hasUpstream = $derived(Boolean(gitInfo?.isRepo && gitInfo?.hasUpstream));
  const incomingCount = $derived(appState.statusPlan?.behind ?? 0);
  /** Repository files with local edits that Sync will commit (conflicts are among them). */
  const localCount = $derived(appState.statusPlan?.commitPreview?.length ?? 0);
  const syncCanRun = $derived(direction !== "idle" || hasRuleWork);
  const syncTooltip = $derived(
    !syncCanRun
      ? t("titlebar.sync_tooltip_idle")
      : hasUpstream
        ? t("titlebar.sync_tooltip_remote")
        : t("titlebar.sync_tooltip_local")
  );

  // Middle truncation for root path chip
  const rootTruncated = $derived.by(() => {
    const p = appState.config?.rootPath || "";
    if (p.length <= 36) return p;
    const head = p.slice(0, 16);
    const tail = p.slice(-17);
    return `${head}…${tail}`;
  });
</script>

<svelte:window
  onresize={handleWindowResize}
  onfocus={() => (isFocused = true)}
  onblur={() => (isFocused = false)}
/>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<header
  class="titlebar"
  class:unfocused={!isFocused}
  style="--wails-draggable:drag"
  ondblclick={handleDoubleClick}
>
  <div class="titlebar-left">
    <div class="brand">
      <img class="brand-logo" src={appIcon} width="18" height="18" alt="" />
      <span class="brand-name">{t("app.title")}</span>
    </div>

    {#if appState.config?.rootPath}
      <div class="no-drag root-chip-wrap" data-no-drag style="--wails-draggable:no-drag">
        <Tooltip text={t("titlebar.change_root") + ": " + appState.config.rootPath}>
          <button type="button" class="root-chip" onclick={onchangeRoot}>
            <FolderOpen size={13} />
            <span class="chip-label">{rootTruncated}</span>
          </button>
        </Tooltip>
      </div>
    {/if}
  </div>

  <div class="titlebar-right no-drag" data-no-drag style="--wails-draggable:no-drag">
    {#if appState.config?.rootPath}
      {#if gitInfo && !isRepo && onconnectRemote}
        <Tooltip text={t("titlebar.git_setup_tooltip")}>
          <button type="button" class="status-action" onclick={onconnectRemote}>
            <GitBranch size={14} />
            <span>{t("titlebar.git_setup")}</span>
          </button>
        </Tooltip>
      {:else if gitInfo && !hasUpstream && onconnectRemote}
        <Tooltip text={t("titlebar.no_remote_tooltip")}>
          <button type="button" class="status-action" onclick={onconnectRemote}>
            <CloudOff size={14} />
            <span>{t("titlebar.no_remote")}</span>
          </button>
        </Tooltip>
      {:else}
        {#if incomingCount > 0 && onreviewChanges}
          <Tooltip text={t("titlebar.review_changes_tooltip")}>
            <button type="button" class="status-action status-down" onclick={onreviewChanges}>
              <Download size={14} />
              <span>{t(`titlebar.remote_incoming_${incomingCount === 1 ? "one" : "other"}`, { count: incomingCount })}</span>
            </button>
          </Tooltip>
        {/if}
        {#if localCount > 0 && onreviewChanges}
          <Tooltip text={t("titlebar.review_changes_tooltip")}>
            <button type="button" class="status-action status-up" onclick={onreviewChanges}>
              <Upload size={14} />
              <span>{t(`titlebar.local_outgoing_${localCount === 1 ? "one" : "other"}`, { count: localCount })}</span>
            </button>
          </Tooltip>
        {/if}
        <IconButton
          label={t("titlebar.check_remote")}
          disabled={appState.isChecking || appState.isSyncing}
          onclick={oncheckRemote}
        >
          <span class="check-icon" class:spinning={appState.isChecking}>
            <CloudDownload size={16} />
          </span>
        </IconButton>
      {/if}

      <Tooltip text={syncTooltip}>
        <Button
          variant="primary"
          size="sm"
          disabled={!syncCanRun || appState.isSyncing}
          loading={appState.isSyncing}
          onclick={onsync}
        >
          <span class="sync-icon" class:conflict-icon={direction === "conflict"}>
            {#if direction === "down"}
              <ArrowDown size={14} />
            {:else if direction === "up"}
              <ArrowUp size={14} />
            {:else if direction === "both"}
              <ArrowUpDown size={14} />
            {:else if direction === "conflict"}
              <TriangleAlert size={14} />
            {:else if direction === "offline" || direction === "no_remote"}
              <CloudOff size={14} />
            {:else if hasRuleWork}
              <RefreshCw size={14} />
            {:else}
              <Check size={14} />
            {/if}
          </span>
          <span>{t("titlebar.sync_button")}</span>
        </Button>
      </Tooltip>
    {/if}

    {@render notifications?.()}

    <IconButton label={t("titlebar.settings_button")} onclick={onopenSettings}>
      <Settings size={16} />
    </IconButton>

    <div class="window-separator" aria-hidden="true"></div>

    <div class="window-controls">
      <button
        type="button"
        class="win-btn"
        aria-label={t("titlebar.window_minimize")}
        title={t("titlebar.window_minimize")}
        onclick={handleMinimise}
      >
        <Minus size={16} strokeWidth={1.5} />
      </button>

      <button
        type="button"
        class="win-btn"
        aria-label={isMaximised ? t("titlebar.window_restore") : t("titlebar.window_maximize")}
        title={isMaximised ? t("titlebar.window_restore") : t("titlebar.window_maximize")}
        onclick={handleToggleMaximise}
      >
        {#if isMaximised}
          <Copy size={15} strokeWidth={1.5} />
        {:else}
          <Square size={15} strokeWidth={1.5} />
        {/if}
      </button>

      <button
        type="button"
        class="win-btn win-close"
        aria-label={t("titlebar.window_close")}
        title={t("titlebar.window_close")}
        onclick={handleClose}
      >
        <X size={16} strokeWidth={1.5} />
      </button>
    </div>
  </div>
</header>

<style>
  .titlebar {
    height: var(--titlebar-height);
    padding-left: var(--space-4);
    padding-right: 0;
    background-color: var(--canvas);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    min-width: 0;
    overflow: hidden;
    user-select: none;
    z-index: 20;
    transition: opacity var(--duration-fast) var(--easing-out);
  }

  .titlebar.unfocused .brand,
  .titlebar.unfocused .root-chip {
    opacity: 0.6;
  }

  .titlebar-left {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
  }

  .titlebar-right {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: 100%;
    flex-shrink: 0;
    min-width: 0;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--ink);
    flex-shrink: 0;
  }

  .root-chip-wrap {
    flex: 0 1 auto;
    min-width: 0;
    max-width: 320px;
    display: flex;
  }

  .brand-logo {
    color: var(--ink);
    flex-shrink: 0;
  }

  .brand-name {
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
    letter-spacing: -0.01em;
    white-space: nowrap;
  }

  .root-chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    border: none;
    border-radius: var(--radius-sm);
    padding: 3px var(--space-3);
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color var(--duration-fast) var(--easing-out),
      box-shadow var(--duration-fast) var(--easing-out);
    max-width: 100%;
    min-width: 0;
  }

  .root-chip :global(svg) {
    flex-shrink: 0;
  }

  .root-chip:hover {
    color: var(--ink);
  }

  .root-chip:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .chip-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .check-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .check-icon.spinning {
    animation: check-pulse 0.9s ease-in-out infinite;
  }

  @keyframes check-pulse {
    50% {
      opacity: 0.35;
    }
  }

  .status-action {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    height: 28px;
    padding: 0 var(--space-2);
    border: none;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    cursor: pointer;
    transition:
      background-color var(--motion-fast) var(--ease-out-expo),
      color var(--motion-fast) var(--ease-out-expo),
      transform var(--motion-fast) var(--ease-out-expo);
  }

  .status-action:hover {
    background-color: var(--surface-hover);
    color: var(--ink);
  }

  .status-action:active {
    transform: scale(0.97);
  }

  .status-action:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .status-action.status-down {
    color: var(--dot-down);
  }

  .status-action.status-up {
    color: var(--dot-up);
  }

  .sync-icon {
    display: inline-flex;
    align-items: center;
  }

  .sync-icon.conflict-icon {
    color: var(--dot-conflict);
  }

  .window-separator {
    width: 1px;
    height: 18px;
    background-color: var(--hairline);
    margin: 0 var(--space-1);
  }

  .window-controls {
    display: flex;
    align-items: center;
    height: 100%;
  }

  .win-btn {
    width: 46px;
    height: 44px;
    border: none;
    border-radius: 0;
    box-shadow: none;
    background-color: transparent;
    color: var(--ink);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    padding: 0;
    transition:
      background-color var(--duration-fast) var(--easing-out),
      color var(--duration-fast) var(--easing-out);
  }

  .win-btn:hover {
    background-color: var(--surface-sunken);
  }

  .win-btn:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .win-close:hover {
    background-color: var(--win-close-hover-bg);
    color: var(--win-close-hover-fg);
  }

  @media (max-width: 900px) {
    .titlebar {
      padding-left: var(--space-3);
    }

    .titlebar-left {
      gap: var(--space-2);
    }

    .titlebar-right {
      gap: var(--space-1);
    }

    .root-chip {
      padding: 3px var(--space-2);
    }

    .win-btn {
      width: 40px;
    }
  }

  @media (max-width: 720px) {
    .chip-label {
      display: none;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .check-icon.spinning {
      animation: none;
    }
  }
</style>
