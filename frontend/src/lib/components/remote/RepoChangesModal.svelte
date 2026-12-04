<script lang="ts">
  import { untrack } from "svelte";
  import {
    CloudDownload,
    Eye,
    GitCommitHorizontal,
    TriangleAlert,
  } from "@lucide/svelte";
  import { api, parseError, type RepoDiffMode } from "../../api";
  import { fileNavigation } from "../../diff/types";
  import { t } from "../../i18n";
  import { appState } from "../../stores/appState.svelte";
  import Modal from "../Modal.svelte";
  import Button from "../Button.svelte";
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

  let { open, onclose, onsync }: Props = $props();

  const viewer = new RepoDiffViewer();

  const REPO_ROOT_ID = "repo";
  const PLAN_CHANGED = "plan_changed";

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

  $effect(() => {
    if (!open) return;
    untrack(() => {
      pendingDiscard = null;
      viewer.close();
    });
  });

  const listOf = (path: string) => [localChanges, outsideChanges].find((l) => l.includes(path));
  /** Only the user's own edits can be decided here; incoming changes and conflicts are for Sync. */
  const decidable = $derived(viewer.mode === "working" && discardablePaths.has(viewer.path));
  const diffFiles = $derived.by(() => {
    const list = listOf(viewer.path) ?? [];
    return fileNavigation(list, list.indexOf(viewer.path), (path) =>
      viewer.show(path, viewer.mode)
    );
  });
  const diffNote = $derived.by(() => {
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
      <span class="file-path" title={path}>{path}</span>
      <div class="file-actions">
        <Button
          size="sm"
          variant="ghost"
          ariaLabel={t("remote.changes.view_diff_for", { path })}
          onclick={() => viewer.show(path, mode)}
        >
          <Eye size={14} />
          <span>{t("remote.changes.view_diff")}</span>
        </Button>
        {#if discardable}
          <Button
            size="sm"
            variant="secondary"
            ariaLabel={t("remote.changes.take_repo_for", { path })}
            onclick={() => (pendingDiscard = path)}
          >
            {t("remote.changes.take_repo")}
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
            variant="primary"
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
    <div class="legend">
      <p class="legend-title">{t("remote.changes.legend_title")}</p>
      <dl class="legend-list">
        <div>
          <dt>{t("diff.roles.repository")}</dt>
          <dd>{t("remote.changes.legend_repository")}</dd>
        </div>
        <div>
          <dt>{t("diff.roles.this_pc")}</dt>
          <dd>{t("remote.changes.legend_local")}</dd>
        </div>
        <div>
          <dt>{t("diff.roles.server")}</dt>
          <dd>{t("remote.changes.legend_remote")}</dd>
        </div>
      </dl>
    </div>

    {#if isEmpty}
      <p class="empty">{t("remote.changes.empty")}</p>
    {/if}

    {#if hasIncoming}
      <section class="group" aria-labelledby="review-incoming">
        <header class="group-header">
          <span class="group-icon dot-down"><CloudDownload size={15} /></span>
          <h3 id="review-incoming" class="group-title">{t("remote.changes.incoming_title")}</h3>
        </header>
        <p class="group-hint">
          {t(`remote.changes.incoming_behind_${behind === 1 ? "one" : "other"}`, { count: behind })}
        </p>
      </section>
    {/if}

    {#if conflicts.length > 0}
      <section class="group" aria-labelledby="review-conflicts">
        <header class="group-header">
          <span class="group-icon dot-conflict"><TriangleAlert size={15} /></span>
          <h3 id="review-conflicts" class="group-title">
            {t("remote.changes.conflicts_title", { count: conflicts.length })}
          </h3>
        </header>
        <p class="group-hint">{t("remote.changes.conflicts_hint")}</p>
        <ul class="file-list">
          {#each conflicts as conflict (conflict.path)}
            {@const path = conflict.path}
            <li class="file-row">
              <div class="file-line">
                <span class="file-path" title={path}>{path}</span>
                <div class="file-actions">
                  {#if behind > 0}
                    <Button
                      size="sm"
                      variant="ghost"
                      ariaLabel={t("remote.changes.view_remote_for", { path })}
                      onclick={() => viewer.show(path, "incoming")}
                    >
                      <Eye size={14} />
                      <span>{t("remote.changes.view_remote")}</span>
                    </Button>
                  {/if}
                  <Button
                    size="sm"
                    variant="ghost"
                    ariaLabel={t("remote.changes.view_mine_for", { path })}
                    onclick={() => viewer.show(path, "working")}
                  >
                    <Eye size={14} />
                    <span>{t("remote.changes.view_mine")}</span>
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
          <span class="group-icon dot-up"><GitCommitHorizontal size={15} /></span>
          <h3 id="review-local" class="group-title">
            {t("remote.changes.local_title", { count: localChanges.length })}
          </h3>
        </header>
        <p class="group-hint">{t("remote.changes.local_hint")}</p>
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
          <span class="group-icon dot-idle"><TriangleAlert size={15} /></span>
          <h3 id="review-outside" class="group-title">
            {t("remote.changes.outside_title", { count: outsideChanges.length })}
          </h3>
        </header>
        <p class="group-hint">{t("remote.changes.outside_hint")}</p>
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
  title={diffModeTitle(viewer.mode)}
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

  .legend {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-4);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    border-radius: var(--radius-md);
  }

  .legend-title {
    margin: 0;
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .legend-list {
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .legend-list div {
    display: flex;
    gap: var(--space-2);
    font-size: var(--text-xs);
    line-height: 1.5;
  }

  .legend-list dt {
    flex-shrink: 0;
    min-width: 84px;
    font-weight: var(--weight-medium);
    color: var(--ink);
  }

  .legend-list dd {
    margin: 0;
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
    gap: var(--space-2);
  }

  .group-icon {
    display: inline-flex;
  }

  .dot-down {
    color: var(--dot-down);
  }

  .dot-up {
    color: var(--dot-up);
  }

  .dot-conflict {
    color: var(--dot-conflict);
  }

  .dot-idle {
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
    padding: var(--space-1) var(--space-3);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    border-radius: var(--radius-md);
    max-height: 260px;
    overflow-y: auto;
  }

  .file-row {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-1) 0;
    border-bottom: 1px solid var(--hairline);
  }

  .file-row:last-child {
    border-bottom: none;
  }

  .file-line {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
    min-height: 32px;
  }

  .file-path {
    flex: 1 1 200px;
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
    margin-bottom: var(--space-1);
    border-radius: var(--radius-sm);
    background-color: var(--surface);
    box-shadow: var(--elev-1);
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
</style>
