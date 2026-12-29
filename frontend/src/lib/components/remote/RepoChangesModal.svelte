<script lang="ts">
  import { untrack } from "svelte";
  import {
    CloudDownload,
    GitCompareArrows,
    RotateCcw,
    TriangleAlert,
    Upload,
  } from "@lucide/svelte";
  import { api, parseError, type RepoDiffMode } from "../../api";
  import { fileNavigation } from "../../diff/types";
  import { t } from "../../i18n";
  import { formatDisplayPath } from "../../formatPath";
  import { appState } from "../../stores/appState.svelte";
  import Modal from "../Modal.svelte";
  import Button from "../Button.svelte";
  import HelpPopover, { type HelpCase } from "../HelpPopover.svelte";
  import DiffModal from "../diff/DiffModal.svelte";
  import { reportError } from "./reportError";
  import { diffModeTitle } from "./repoChanges";
  import { RepoDiffViewer } from "./repoDiffViewer.svelte";

  interface Props {
    open: boolean;
    onclose: () => void;
    /** Starts the regular Sync flow (preview/confirm) after reviewing. */
    onsync?: () => void;
  }

  const GROUP_ICON_SIZE = 15;
  const ACTION_ICON_SIZE = 14;
  const REPO_ROOT_ID = "repo";
  const PLAN_CHANGED = "plan_changed";

  let { open, onclose, onsync }: Props = $props();

  const viewer = new RepoDiffViewer();

  let savingMerge = $state(false);
  let pendingDiscard = $state<string | null>(null);
  let discardingPath = $state<string | null>(null);

  const plan = $derived(appState.statusPlan);
  const behind = $derived(plan?.behind ?? 0);
  const conflicts = $derived(plan?.conflicts ?? []);
  const localChanges = $derived(plan?.commitPreview ?? []);
  const outsideChanges = $derived(plan?.dirtyOutside ?? []);
  const discardablePaths = $derived(new Set([...localChanges, ...outsideChanges]));
  const hasIncoming = $derived(behind > 0);
  const isEmpty = $derived(
    !hasIncoming &&
      conflicts.length === 0 &&
      localChanges.length === 0 &&
      outsideChanges.length === 0
  );
  const helpItems = $derived<HelpCase[]>([
    { label: t("help.repo_changes.sources_label"), description: t("help.repo_changes.sources_desc") },
    { label: t("help.repo_changes.incoming_label"), description: t("help.repo_changes.incoming_desc") },
    { label: t("help.repo_changes.local_label"), description: t("help.repo_changes.local_desc") },
    { label: t("help.repo_changes.conflicts_label"), description: t("help.repo_changes.conflicts_desc") },
    { label: t("help.repo_changes.outside_label"), description: t("help.repo_changes.outside_desc") },
  ]);

  $effect(() => {
    if (!open) return;
    untrack(() => {
      pendingDiscard = null;
      viewer.close();
    });
  });

  const listOf = (path: string) =>
    [conflicts.map((c) => c.path), localChanges, outsideChanges].find((l) => l.includes(path));
  /** Only the user's own edits can be decided here; incoming changes and conflicts are for Sync. */
  const decidable = $derived(viewer.mode === "working" && discardablePaths.has(viewer.path));
  const diffFiles = $derived.by(() => {
    const list = listOf(viewer.path) ?? [];
    return fileNavigation(list, list.indexOf(viewer.path), (path) =>
      viewer.show(path, viewer.mode)
    );
  });
  const diffTitle = $derived(
    viewer.mode === "conflict" ? t("remote.diff.conflict_title") : diffModeTitle(viewer.mode)
  );
  const diffNote = $derived.by(() => {
    if (viewer.mode === "conflict") return t("remote.diff.conflict_note");
    if (!decidable) return undefined;
    return localChanges.includes(viewer.path)
      ? t("remote.changes.note_upload")
      : t("remote.changes.note_outside");
  });

  async function takeRepoVersion() {
    if (discardingPath) return;
    discardingPath = viewer.path;
    try {
      await discard(viewer.path);
      viewer.close();
      await appState.refreshAll();
    } catch (err) {
      reportError(err);
    } finally {
      discardingPath = null;
    }
  }

  async function saveMerged(content: string) {
    const side = viewer.diff?.rightSide;
    if (!side || savingMerge) return;
    const { path, mode } = viewer;
    savingMerge = true;
    try {
      await api.saveBrowserFile(REPO_ROOT_ID, path, content, side.hash, side.path);
      appState.addToast("success", t("remote.changes.merged_toast", { path }));
      viewer.close();
      await appState.refreshAll();
    } catch (err) {
      if (parseError(err).code === PLAN_CHANGED) {
        appState.addToast("error", t("errors.file_changed", { path }));
        await viewer.show(path, mode);
      } else reportError(err);
    } finally {
      savingMerge = false;
    }
  }

  async function discard(path: string) {
    await api.discardRepoFile(path);
    appState.addToast("success", t("remote.changes.discarded_toast", { path }));
  }

  async function confirmDiscard(path: string) {
    if (discardingPath) return;
    discardingPath = path;
    try {
      await discard(path);
      pendingDiscard = null;
      await appState.refreshAll();
    } catch (err) {
      reportError(err);
    } finally {
      discardingPath = null;
    }
  }

  function handleSync() {
    onclose();
    onsync?.();
  }
</script>

{#snippet fileRow(path: string, mode: RepoDiffMode, discardable: boolean)}
  <li class="file-row">
    <div class="file-line">
      <button
        type="button"
        class="file-trigger"
        aria-label={t("remote.changes.view_diff_for", { path })}
        onclick={() => viewer.show(path, mode)}
      >
        <span class="file-path" title={path}>{formatDisplayPath(path, appState.config)}</span>
      </button>
      <div class="file-actions">
        <Button
          size="sm"
          variant="ghost"
          onclick={() => viewer.show(path, mode)}
        >
          <GitCompareArrows size={ACTION_ICON_SIZE} />
          <span>{t("remote.changes.view_diff")}</span>
        </Button>
        {#if discardable}
          <Button
            size="sm"
            variant="secondary"
            ariaLabel={t("remote.changes.take_repo_for", { path })}
            onclick={() => (pendingDiscard = path)}
          >
            <RotateCcw size={ACTION_ICON_SIZE} />
            <span>{t("remote.changes.take_repo")}</span>
          </Button>
        {/if}
      </div>
    </div>
    {#if pendingDiscard === path}
      <div
        class="confirm-strip"
        role="group"
        aria-label={t("remote.changes.discard_confirm_label")}
      >
        <p class="confirm-text">{t("remote.changes.discard_confirm", { path })}</p>
        <div class="confirm-actions">
          <Button size="sm" variant="ghost" onclick={() => (pendingDiscard = null)}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            variant="danger"
            loading={discardingPath === path}
            onclick={() => confirmDiscard(path)}
          >
            {t("remote.changes.discard_confirm_button")}
          </Button>
        </div>
      </div>
    {/if}
  </li>
{/snippet}

<Modal open={open && !viewer.open} title={t("remote.changes.title")} {onclose}>
  <div class="review">
    <div class="review-bar">
      <span class="review-label">{t("remote.changes.legend_title")}</span>
      <HelpPopover title={t("help.repo_changes.title")} items={helpItems} />
    </div>

    {#if isEmpty}
      <p class="empty">{t("remote.changes.empty")}</p>
    {/if}

    {#if hasIncoming}
      <section class="group" aria-labelledby="review-incoming">
        <header class="group-header">
          <span class="group-icon tone-down"><CloudDownload size={GROUP_ICON_SIZE} /></span>
          <h3 id="review-incoming" class="group-title">{t("remote.changes.incoming_title")}</h3>
          <span class="group-dir tone-down">{t("remote.changes.dir_incoming")}</span>
        </header>
        <p class="group-hint">
          {t(`remote.changes.incoming_behind_${behind === 1 ? "one" : "other"}`, { count: behind })}
        </p>
      </section>
    {/if}

    {#if conflicts.length > 0}
      <section class="group" aria-labelledby="review-conflicts">
        <header class="group-header">
          <span class="group-icon tone-danger"><GitCompareArrows size={GROUP_ICON_SIZE} /></span>
          <h3 id="review-conflicts" class="group-title">{t("remote.changes.conflicts_title")}</h3>
          <span class="group-dir tone-danger">{t("remote.changes.dir_conflict")}</span>
        </header>
        <ul class="file-list">
          {#each conflicts as conflict (conflict.path)}
            {@const path = conflict.path}
            {@const mode = behind > 0 ? "conflict" : "working"}
            <li class="file-row">
              <div class="file-line">
                <button
                  type="button"
                  class="file-trigger"
                  aria-label={t("remote.changes.compare_choose_for", { path })}
                  onclick={() => viewer.show(path, mode)}
                >
                  <span class="file-path" title={path}>{formatDisplayPath(path, appState.config)}</span>
                </button>
                <div class="file-actions">
                  <Button
                    size="sm"
                    variant="secondary"
                    onclick={() => viewer.show(path, mode)}
                  >
                    <GitCompareArrows size={ACTION_ICON_SIZE} />
                    <span>{t("remote.changes.compare_choose")}</span>
                  </Button>
                </div>
              </div>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    {#if localChanges.length > 0}
      <section class="group" aria-labelledby="review-local">
        <header class="group-header">
          <span class="group-icon tone-up"><Upload size={GROUP_ICON_SIZE} /></span>
          <h3 id="review-local" class="group-title">{t("remote.changes.local_title")}</h3>
          <span class="group-dir tone-up">{t("remote.changes.dir_local")}</span>
        </header>
        <ul class="file-list">
          {#each localChanges as path (path)}
            {@render fileRow(path, "working", true)}
          {/each}
        </ul>
      </section>
    {/if}

    {#if outsideChanges.length > 0}
      <section class="group" aria-labelledby="review-outside">
        <header class="group-header">
          <span class="group-icon tone-muted"><TriangleAlert size={GROUP_ICON_SIZE} /></span>
          <h3 id="review-outside" class="group-title">{t("remote.changes.outside_title")}</h3>
          <span class="group-dir tone-muted">{t("remote.changes.dir_outside")}</span>
        </header>
        <ul class="file-list">
          {#each outsideChanges as path (path)}
            {@render fileRow(path, "working", true)}
          {/each}
        </ul>
      </section>
    {/if}

    <footer class="footer">
      <Button variant="secondary" onclick={onclose}>{t("common.close")}</Button>
      {#if onsync && !isEmpty}
        <Button variant="primary" onclick={handleSync}>{t("remote.changes.sync_now")}</Button>
      {/if}
    </footer>
  </div>
</Modal>

<DiffModal
  open={open && viewer.open}
  title={diffTitle}
  subtitle={viewer.path}
  diff={viewer.diff}
  loading={viewer.loading}
  busy={discardingPath !== null || savingMerge}
  choices={decidable ? ["left", "right"] : []}
  inPlace="right"
  onkeep={takeRepoVersion}
  onmerge={decidable ? saveMerged : undefined}
  mergeTargets={["right"]}
  note={diffNote}
  files={diffFiles}
  onclose={() => viewer.close()}
/>

<style>
  .review {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
  }

  .review-bar {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding-bottom: var(--space-2);
    border-bottom: 1px solid var(--hairline);
  }

  .review-label {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    color: var(--text-muted);
  }

  .empty {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--text-muted);
    text-align: center;
    padding: var(--space-4) 0;
  }

  .group {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .group-header {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-2);
  }

  .group-icon {
    display: inline-flex;
    flex-shrink: 0;
  }

  .group-dir {
    margin-left: auto;
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    white-space: nowrap;
  }

  .tone-down {
    color: var(--dot-down);
  }

  .tone-up {
    color: var(--warning);
  }

  .tone-danger {
    color: var(--danger);
  }

  .tone-muted {
    color: var(--text-muted);
  }

  .group-title {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .group-hint {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
    line-height: 1.5;
  }

  .file-list {
    list-style: none;
    margin: 0;
    padding: var(--space-1);
    background-color: var(--surface-sunken);
    border-radius: var(--radius-md);
    max-height: 260px;
    overflow-y: auto;
    scrollbar-gutter: stable;
  }

  .file-row {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    border-radius: var(--radius-sm);
    transition: background-color var(--motion-fast) var(--ease-out-expo);
  }

  .file-row + .file-row {
    border-top: 1px solid var(--hairline);
  }

  .file-row:hover {
    background-color: var(--surface-hover);
  }

  .file-line {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
    min-height: 36px;
    padding: var(--space-1) var(--space-2);
  }

  .file-trigger {
    flex: 1 1 200px;
    min-width: 0;
    display: flex;
    align-items: center;
    padding: var(--space-1) 0;
    border: none;
    border-radius: var(--radius-xs);
    background: transparent;
    text-align: left;
    cursor: pointer;
    transition: transform var(--motion-fast) var(--ease-out-expo);
  }

  .file-trigger:active {
    transform: scale(0.99);
  }

  .file-trigger:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .file-path {
    min-width: 0;
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .file-actions {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin-left: auto;
  }

  .confirm-strip {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    margin: 0 var(--space-2) var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background-color: var(--surface);
  }

  .confirm-text {
    flex: 1 1 240px;
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink);
    line-height: 1.5;
  }

  .confirm-actions {
    display: flex;
    gap: var(--space-2);
    margin-left: auto;
  }

  .footer {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-3);
  }

  @media (prefers-reduced-motion: reduce) {
    .file-row,
    .file-trigger {
      transition: none;
    }

    .file-trigger:active {
      transform: none;
    }
  }
</style>
