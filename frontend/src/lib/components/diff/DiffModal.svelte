<script lang="ts">
  import { t } from "../../i18n";
  import { formatDisplayPath } from "../../formatPath";
  import { appState } from "../../stores/appState.svelte";
  import type { DiffFileNavigation, DiffMenuAction, FileDiff, Side } from "../../diff/types";
  import Modal from "../Modal.svelte";
  import Spinner from "../Spinner.svelte";
  import DiffFileNav from "./DiffFileNav.svelte";
  import DiffReview from "./DiffReview.svelte";

  interface Props {
    open: boolean;
    title?: string;
    subtitle?: string;
    diff: FileDiff | null;
    loading?: boolean;
    /** A decision is being applied. */
    busy?: boolean;
    /** Sides the user may keep. Keeping one replaces the other; leave empty to only look. */
    choices?: Side[];
    /** A side that is already in place: keeping it writes nothing. */
    inPlace?: Side;
    onkeep?: (side: Side) => void;
    /** Enables choosing block by block and editing the result. */
    onmerge?: (content: string) => void;
    /** Files the merged text is written to. */
    mergeTargets?: Side[];
    /** What happens when the user decides nothing. */
    note?: string;
    menu?: DiffMenuAction[];
    files?: DiffFileNavigation;
    onclose: () => void;
  }

  let {
    open,
    title,
    subtitle = "",
    diff,
    loading = false,
    busy = false,
    choices = [],
    inPlace,
    onkeep,
    onmerge,
    mergeTargets = ["left", "right"],
    note,
    menu = [],
    files,
    onclose,
  }: Props = $props();
</script>

<Modal {open} size="lg" title={title ?? t("diff.title")} {onclose}>
  <div class="diff-modal">
    {#if subtitle || (files && files.total > 1)}
      <div class="top">
        <p class="subtitle" title={subtitle}>
          {formatDisplayPath(subtitle, appState.config)}
        </p>
        {#if files && files.total > 1}<DiffFileNav {files} disabled={busy} />{/if}
      </div>
    {/if}
    {#if loading || !diff}
      <div class="loading" role="status">
        <Spinner size="sm" />
        <span>{t("diff.loading")}</span>
      </div>
    {:else}
      {#key diff}
        <DiffReview
          {diff}
          {choices}
          {inPlace}
          {mergeTargets}
          {note}
          {menu}
          {busy}
          {onkeep}
          {onmerge}
          {onclose}
        />
      {/key}
    {/if}
  </div>
</Modal>

<style>
  .diff-modal {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    height: 100%;
    min-height: 440px;
  }

  .top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
  }

  .subtitle {
    min-width: 0;
    margin: 0;
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--text-muted);
    overflow-wrap: anywhere;
  }

  .loading {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-4);
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
</style>
