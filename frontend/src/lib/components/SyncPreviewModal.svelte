<script lang="ts">
  import { untrack } from "svelte";
  import { ShieldCheck } from "@lucide/svelte";
  import type { orchestrator } from "../../../wailsjs/go/models";
  import { t } from "../i18n";
  import { fileNavigation, type Side } from "../diff/types";
  import Modal from "./Modal.svelte";
  import Button from "./Button.svelte";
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

<Modal {open} title={t("preview.title")} {onclose}>
  <div class="preview-container">
    {#if conflicts.length > 0}
      <section class="group-section">
        <div class="section-header">
          <div class="section-title">
            <span class="status-dot dot-conflict"></span>
            <span>{t("preview.conflicts_section", { count: conflicts.length })}</span>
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

        <ul class="sunken-panel conflicts-list">
          {#each conflicts as conflict (conflict.path)}
            {@const decision = decisions[conflict.path]}
            <li class="conflict-row">
              <div class="conflict-file">
                <span class="file-path"><MiddleEllipsis text={conflict.path} /></span>
                <span class="conflict-status" class:undecided={!decision}>
                  {t(`preview.status.${decision?.resolution ?? "undecided"}`)}
                </span>
              </div>
              <div class="conflict-control">
                <Button
                  size="sm"
                  variant="secondary"
                  ariaLabel={t("preview.view_diff_label", { path: conflict.path })}
                  onclick={() => showDiff(conflict.path)}
                >
                  {t("preview.view_diff")}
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
                    onclick={() => decide(conflict.path, { resolution: KEEP_LOCAL })}
                  />
                  <DiffPickButton
                    side="right"
                    label={t("conflicts.keep_repo")}
                    pressed={decision?.resolution === KEEP_REPO}
                    onclick={() => decide(conflict.path, { resolution: KEEP_REPO })}
                  />
                </div>
              </div>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    <div class="notice-bar">
      <ShieldCheck size={15} />
      <span>{t("preview.backups_notice")}</span>
    </div>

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

  .status-dot {
    width: 8px;
    height: 8px;
    border-radius: var(--radius-full);
    flex-shrink: 0;
  }

  .dot-conflict {
    background-color: var(--dot-conflict);
  }

  .quick-actions {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .sunken-panel {
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    border-radius: var(--radius-md);
    padding: var(--space-2) var(--space-3);
  }

  .conflicts-list {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: 0;
    list-style: none;
  }

  .conflict-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-3);
    padding: var(--space-1) 0;
  }

  .conflict-row + .conflict-row {
    border-top: 1px solid var(--border);
    padding-top: var(--space-2);
  }

  .conflict-file {
    display: flex;
    flex: 1 1 180px;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .conflict-status {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .conflict-status.undecided {
    font-weight: var(--weight-semibold);
    color: var(--danger);
  }

  .conflict-control {
    display: flex;
    align-items: center;
    flex-shrink: 0;
    gap: var(--space-2);
  }

  .choice {
    display: flex;
    gap: var(--space-1);
  }

  .file-path {
    min-width: 0;
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--ink);
  }

  .notice-bar {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-xs);
    color: var(--text-muted);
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
    color: var(--danger);
  }
</style>
