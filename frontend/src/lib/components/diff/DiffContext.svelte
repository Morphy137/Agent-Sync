<script lang="ts">
  import { UnfoldVertical } from "@lucide/svelte";
  import { t } from "../../i18n";
  import { chunkRows, foldContext, type ContextSegment } from "../../diff/blocks";
  import type { DiffRow } from "../../diff/lineDiff";
  import DiffLine from "./DiffLine.svelte";

  interface Props {
    segment: ContextSegment;
    isFirst: boolean;
    isLast: boolean;
  }

  const CHUNK_ROWS = 200;

  let { segment, isFirst, isLast }: Props = $props();
  let expanded = $state(false);

  const folded = $derived(foldContext(segment.rows, isFirst, isLast));
</script>

{#snippet lines(rows: DiffRow[])}
  {#each chunkRows(rows, CHUNK_ROWS) as chunk, chunkIndex (chunkIndex)}
    <div class="chunk" style="--rows: {chunk.length}">
      {#each chunk as row (row.oldLine)}
        <div class="pair">
          <DiffLine {row} side="left" />
          <!-- the same text: hidden from screen readers so it is read once -->
          <div class="twin" aria-hidden="true"><DiffLine {row} side="right" /></div>
        </div>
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
      <UnfoldVertical size={14} aria-hidden="true" />
      {t("diff.show_unchanged", { count: folded.hidden.length })}
    </button>
  {/if}
{/if}
{@render lines(folded.after)}

<style>
  .chunk {
    content-visibility: auto;
    contain-intrinsic-size: auto none auto calc(var(--rows) * 20px);
  }

  .pair {
    display: grid;
    grid-template-columns: var(--diff-columns);
  }

  .twin {
    display: var(--diff-twin);
    min-width: 0;
    border-left: 1px solid var(--border);
  }

  .expand {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    width: 100%;
    min-height: 28px;
    border: none;
    background-color: var(--surface-hover);
    color: var(--ink);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    cursor: pointer;
  }

  .expand:hover {
    text-decoration: underline;
  }

  .expand:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
</style>
