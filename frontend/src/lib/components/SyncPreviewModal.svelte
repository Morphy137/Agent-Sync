<script lang="ts">
  import { untrack } from "svelte";
  import { Check, CloudDownload, GitCompareArrows, Monitor } from "@lucide/svelte";
  import type { orchestrator } from "../../../wailsjs/go/models";
  import { t } from "../i18n";
  import { formatDisplayPath } from "../formatPath";
  import { appState } from "../stores/appState.svelte";
  import { fileNavigation, type Side } from "../diff/types";
  import Modal from "./Modal.svelte";
  import Button from "./Button.svelte";
  import HelpPopover, { type HelpCase } from "./HelpPopover.svelte";
  import MiddleEllipsis from "./MiddleEllipsis.svelte";
  import DiffModal from "./diff/DiffModal.svelte";
  import DiffPickButton from "./diff/DiffPickButton.svelte";
  import { RepoDiffViewer } from "./remote/repoDiffViewer.svelte";

  interface Props {
    open: boolean;
    plan: orchestrator.SyncPlan | null;
    syncing?: boolean;
    onclose: () => void;
    onconfirm: (resolutions: orchestrator.ConflictResolution[]) => void;
  }

  type Decision = Omit<orchestrator.ConflictResolution, "path">;
  type Whole = "keep_local" | "keep_repo";

  const ICON_SIZE = 15;
  const SMALL_ICON_SIZE = 13;
  const KEEP_LOCAL: Whole = "keep_local";
  const KEEP_REPO: Whole = "keep_repo";
  const MERGE = "merge";
  /** The conflict comparison shows this PC on the left and the incoming repository version on the right. */
  const RESOLUTION_OF: Record<Side, Whole> = { left: KEEP_LOCAL, right: KEEP_REPO };
  const CONFLICT_MODE = "conflict";

  let { open, plan, syncing = false, onclose, onconfirm }: Props = $props();

  // Nothing is chosen for the user: every conflict starts undecided.
  let decisions = $state<Record<string, Decision>>({});
  const viewer = new RepoDiffViewer();

  const conflicts = $derived(plan?.conflicts ?? []);
  const paths = $derived(conflicts.map((conflict) => conflict.path));
  const undecided = $derived(paths.filter((path) => !decisions[path]).length);
  const viewerFiles = $derived(
    fileNavigation(paths, paths.indexOf(viewer.path), (path) => showDiff(path))
  );
  const helpItems = $derived<HelpCase[]>([
    { label: t("help.sync_preview.local_label"), description: t("help.sync_preview.local_desc") },
    { label: t("help.sync_preview.repo_label"), description: t("help.sync_preview.repo_desc") },
    { label: t("help.sync_preview.merge_label"), description: t("help.sync_preview.merge_desc") },
    { label: t("help.sync_preview.backup_label"), description: t("help.sync_preview.backup_desc") },
  ]);

  /** Forgets decisions about files that are no longer in conflict. */
  $effect(() => {
    const current = paths;
    untrack(() => {
      const kept: Record<string, Decision> = {};
      for (const path of current) if (decisions[path]) kept[path] = decisions[path];
      decisions = kept;
    });
  });

  function decide(path: string, decision: Decision) {
    decisions = { ...decisions, [path]: decision };
  }

  function setAll(resolution: Whole) {
    decisions = Object.fromEntries(paths.map((path) => [path, { resolution }]));
  }

  function showDiff(path: string) {
    void viewer.show(path, CONFLICT_MODE);
  }

  /** The hashes of the versions on screen: the sync stops if either changes before it runs. */
  function seen(): Pick<Decision, "expectedLocalHash" | "expectedRepoHash"> {
    const diff = viewer.diff;
    if (!diff) return {};
    return { expectedLocalHash: diff.leftSide.hash, expectedRepoHash: diff.rightSide.hash };
  }

  function keepFromViewer(side: Side) {
    decide(viewer.path, { resolution: RESOLUTION_OF[side], ...seen() });
    viewer.close();
  }

  function mergeFromViewer(content: string) {
    decide(viewer.path, { resolution: MERGE, content, ...seen() });
    viewer.close();
  }

  function handleConfirm() {
    if (syncing || undecided > 0) return;
    onconfirm(paths.map((path) => ({ path, ...decisions[path] })));
  }
</script>

<Modal open={open && !viewer.open} title={t("preview.title")} {onclose}>
  <div class="preview-container">
    {#if conflicts.length > 0}
      <section class="group-section">
        <div class="section-header">
          <div class="section-title">
            <span class="section-icon" aria-hidden="true">
              <GitCompareArrows size={ICON_SIZE} />
            </span>
            <span>{t("remote.sync_preview.conflicts_title")}</span>
            <HelpPopover title={t("help.sync_preview.title")} items={helpItems} />
          </div>
          <div class="quick-actions">
            <Button size="sm" variant="ghost" onclick={() => setAll(KEEP_REPO)}>
              {t("conflicts.apply_all_repo")}
            </Button>
            <Button size="sm" variant="ghost" onclick={() => setAll(KEEP_LOCAL)}>
              {t("conflicts.apply_all_local")}
            </Button>
          </div>
        </div>

        <div class="direction-hint">
          <span class="hint-item">
            <Monitor size={SMALL_ICON_SIZE} aria-hidden="true" />
            <span>{t("remote.sync_preview.columns_hint_local")}</span>
          </span>
          <span class="hint-item">
            <CloudDownload size={SMALL_ICON_SIZE} aria-hidden="true" />
            <span>{t("remote.sync_preview.columns_hint_repo")}</span>
          </span>
        </div>

        <ul class="sunken-panel conflicts-list">
          {#each conflicts as conflict (conflict.path)}
            {@const decision = decisions[conflict.path]}
            <li class="conflict-row">
              <button
                type="button"
                class="conflict-file"
                aria-label={t("remote.changes.compare_choose_for", { path: conflict.path })}
                onclick={() => showDiff(conflict.path)}
              >
                <span class="file-path"
                  ><MiddleEllipsis
                    text={formatDisplayPath(conflict.path, appState.config)}
                    title={conflict.path}
                  /></span
                >
                <span class="conflict-status" class:undecided={!decision} class:decided={Boolean(decision)}>
                  {#if decision}
                    <Check size={SMALL_ICON_SIZE} aria-hidden="true" />
                  {/if}
                  <span>{t(`preview.status.${decision?.resolution ?? "undecided"}`)}</span>
                </span>
              </button>
              <div class="conflict-control">
                <Button
                  size="sm"
                  variant="secondary"
                  ariaLabel={t("preview.view_diff_label", { path: conflict.path })}
                  onclick={() => showDiff(conflict.path)}
                >
                  <GitCompareArrows size={SMALL_ICON_SIZE} />
                  <span>{t("remote.sync_preview.compare_and_choose")}</span>
                </Button>
                <div
                  class="choice"
                  role="group"
                  aria-label={t("preview.choice_label", { path: conflict.path })}
                >
                  <DiffPickButton
                    side="left"
                    label={t("conflicts.keep_local")}
                    pressed={decision?.resolution === KEEP_LOCAL}
                    dimmed={Boolean(decision) && decision?.resolution !== KEEP_LOCAL}
                    onclick={() => decide(conflict.path, { resolution: KEEP_LOCAL })}
                  />
                  <DiffPickButton
                    side="right"
                    label={t("conflicts.keep_repo")}
                    pressed={decision?.resolution === KEEP_REPO}
                    dimmed={Boolean(decision) && decision?.resolution !== KEEP_REPO}
                    onclick={() => decide(conflict.path, { resolution: KEEP_REPO })}
                  />
                </div>
              </div>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    <div class="footer-actions">
      {#if undecided > 0}
        <p class="pending" role="status">
          {t(`preview.undecided_${undecided === 1 ? "one" : "other"}`, { count: undecided })}
        </p>
      {/if}
      <Button variant="secondary" onclick={onclose}>
        {t("preview.button_cancel")}
      </Button>
      <Button
        variant="primary"
        loading={syncing}
        disabled={undecided > 0}
        onclick={handleConfirm}
      >
        {t("preview.button_sync")}
      </Button>
    </div>
  </div>
</Modal>

<DiffModal
  open={open && viewer.open}
  title={t("preview.diff_title")}
  subtitle={viewer.path}
  diff={viewer.diff}
  loading={viewer.loading}
  choices={["left", "right"]}
  onkeep={keepFromViewer}
  onmerge={mergeFromViewer}
  note={t("preview.diff_note")}
  files={viewerFiles}
  onclose={() => viewer.close()}
/>

<style>
  .preview-container {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
  }

  .group-section {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .section-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .section-title {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .section-icon {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--danger);
  }

  .quick-actions {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .direction-hint {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-4);
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .hint-item {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }

  .sunken-panel {
    background-color: var(--surface-sunken);
    border-radius: var(--radius-md);
    padding: var(--space-1);
  }

  .conflicts-list {
    display: flex;
    flex-direction: column;
    margin: 0;
    list-style: none;
  }

  .conflict-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-3);
    padding: var(--space-2);
    border-radius: var(--radius-sm);
    transition: background-color var(--motion-fast) var(--ease-out-expo);
  }

  .conflict-row + .conflict-row {
    border-top: 1px solid var(--hairline);
  }

  .conflict-row:hover {
    background-color: var(--surface-hover);
  }

  .conflict-file {
    display: flex;
    flex: 1 1 180px;
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
    min-width: 0;
    padding: var(--space-1);
    border: none;
    border-radius: var(--radius-xs);
    background: transparent;
    text-align: left;
    cursor: pointer;
    transition: transform var(--motion-fast) var(--ease-out-expo);
  }

  .conflict-file:active {
    transform: scale(0.99);
  }

  .conflict-file:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .conflict-status {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .conflict-status.undecided {
    font-weight: var(--weight-semibold);
    color: var(--danger);
  }

  .conflict-status.decided {
    font-weight: var(--weight-medium);
    color: var(--dot-ok);
  }

  .conflict-control {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    flex-shrink: 0;
    gap: var(--space-2);
  }

  .choice {
    display: flex;
    gap: var(--space-1);
  }

  .file-path {
    max-width: 100%;
    min-width: 0;
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--ink);
  }

  .footer-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: var(--space-3);
  }

  .pending {
    margin: 0 auto 0 0;
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    font-variant-numeric: tabular-nums;
    color: var(--danger);
  }

  @media (prefers-reduced-motion: reduce) {
    .conflict-row,
    .conflict-file {
      transition: none;
    }

    .conflict-file:active {
      transform: none;
    }
  }
</style>
