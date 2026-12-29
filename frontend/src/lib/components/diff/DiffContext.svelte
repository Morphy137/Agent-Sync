<script lang="ts">
  import { UnfoldVertical } from "@lucide/svelte";
  import { t } from "../../i18n";
  import { chunkRows, foldContext, type ContextSegment } from "../../diff/blocks";
  import type { DiffRow } from "../../diff/lineDiff";
  import DiffLine from "./DiffLine.svelte";
  import DiffSplitRow from "./DiffSplitRow.svelte";

  interface Props {
    segment: ContextSegment;
    isFirst: boolean;
    isLast: boolean;
    unified: boolean;
  }

  const CHUNK_ROWS = 200;
  const ICON_SIZE = 14;

  let { segment, isFirst, isLast, unified }: Props = $props();
  let expanded = $state(false);

  const folded = $derived(foldContext(segment.rows, isFirst, isLast));
</script>

{#snippet lines(rows: DiffRow[])}
  {#each chunkRows(rows, CHUNK_ROWS) as chunk, chunkIndex (chunkIndex)}
    <div class="chunk" style="--rows: {chunk.length}">
      {#each chunk as row (row.oldLine)}
        {#if unified}
          <DiffLine {row} numbers={[row.oldLine, row.newLine]} kind="context" />
        {:else}
          <DiffSplitRow pair={{ left: row, right: row }} />
        {/if}
      {/each}
    </div>
  {/each}
{/snippet}

{@render lines(folded.before)}
{#if folded.hidden.length > 0}
  {#if expanded}
    {@render lines(folded.hidden)}
  {:else}
    <button type="button" class="expand" onclick={() => (expanded = true)}>
      <UnfoldVertical size={ICON_SIZE} aria-hidden="true" />
      {t("diff.show_unchanged", { count: folded.hidden.length })}
    </button>
  {/if}
{/if}
{@render lines(folded.after)}

<style>
  .chunk {
    content-visibility: auto;
    contain-intrinsic-size: auto none auto calc(var(--rows) * var(--diff-row));
  }

  .expand {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    width: 100%;
    min-height: 30px;
    border: none;
    border-block: 1px dashed var(--border);
    background-color: var(--surface-hover);
    color: var(--text-muted);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    cursor: pointer;
    transition:
      background-color var(--motion-fast) var(--ease-out-expo),
      color var(--motion-fast) var(--ease-out-expo),
      transform var(--motion-fast) var(--ease-out-expo);
  }

  .expand:hover {
    color: var(--ink);
    background-color: color-mix(in srgb, var(--ink) 8%, var(--surface));
  }

  .expand:active {
    transform: scale(0.99);
  }

  .expand:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }

  @media (prefers-reduced-motion: reduce) {
    .expand {
      transition: none;
    }

    .expand:active {
      transform: none;
    }
  }
</style>
