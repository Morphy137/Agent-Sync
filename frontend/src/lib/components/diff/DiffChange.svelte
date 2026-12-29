<script lang="ts">
  import { t } from "../../i18n";
  import { chunkRows, type ChangeSegment } from "../../diff/blocks";
  import { splitRows, unifiedRows } from "../../diff/rows";
  import { blockPickLabel, inSentence, shortName } from "../../diff/sides";
  import type { FileDiff, Side } from "../../diff/types";
  import DiffLine from "./DiffLine.svelte";
  import DiffPickButton from "./DiffPickButton.svelte";
  import DiffSplitRow from "./DiffSplitRow.svelte";

  interface Props {
    diff: FileDiff;
    segment: ChangeSegment;
    total: number;
    unified: boolean;
    srLabels: Record<Side, string>;
    /** Kept side of this block, once the user decided. */
    kept?: Side;
    /** Set when the user may choose the version of each block. */
    onpick?: (side: Side) => void;
    disabled?: boolean;
  }

  const CHUNK_ROWS = 200;
  const SIDES: Side[] = ["left", "right"];

  let { diff, segment, total, unified, srLabels, kept, onpick, disabled = false }: Props = $props();

  const title = $derived(t("diff.change_position", { position: segment.index + 1, total }));
  const label = $derived(
    kept ? t("diff.block.keeps", { title, owner: inSentence(diff, kept, "poss") }) : title
  );

  function pickLabel(side: Side): string {
    return t("diff.block.label", {
      owner: inSentence(diff, side, "poss"),
      position: segment.index + 1,
    });
  }
</script>

{#snippet pick(side: Side, visible: string)}
  {#if onpick}
    <DiffPickButton
      {side}
      label={visible}
      ariaLabel={pickLabel(side)}
      pressed={kept === side}
      dimmed={kept !== undefined && kept !== side}
      {disabled}
      onclick={() => onpick(side)}
    />
  {/if}
{/snippet}

<div class="change" role="group" aria-label={label} tabindex="-1" data-change={segment.index}>
  {#if unified}
    <div class="bar">
      <span class="title">{title}</span>
      <span class="picks">
        {#each SIDES as side (side)}
          {@render pick(side, t("diff.block.use_named", { name: shortName(diff, side) }))}
        {/each}
      </span>
    </div>
    {#each chunkRows(unifiedRows(segment), CHUNK_ROWS) as chunk, chunkIndex (chunkIndex)}
      <div class="chunk" style="--rows: {chunk.length}">
        {#each chunk as entry (`${entry.side}-${entry.row.oldLine ?? entry.row.newLine}`)}
          <DiffLine
            row={entry.row}
            numbers={entry.side === "left" ? [entry.row.oldLine, null] : [null, entry.row.newLine]}
            kind={entry.side === "left" ? "removed" : "added"}
            words={entry.words}
            srLabel={srLabels[entry.side]}
            chosen={kept === entry.side}
            discarded={kept !== undefined && kept !== entry.side}
          />
        {/each}
      </div>
    {/each}
  {:else}
    <div class="bar split">
      <span class="cell" class:chosen={kept === "left"} class:discarded={kept === "right"}>
        <span class="title">{title}</span>
        {@render pick("left", blockPickLabel(diff, "left"))}
      </span>
      <span class="cell" class:chosen={kept === "right"} class:discarded={kept === "left"}>
        {@render pick("right", blockPickLabel(diff, "right"))}
      </span>
    </div>
    {#each chunkRows(splitRows(segment), CHUNK_ROWS) as chunk, chunkIndex (chunkIndex)}
      <div class="chunk" style="--rows: {chunk.length}">
        {#each chunk as pair, rowIndex (rowIndex)}
          <DiffSplitRow {pair} {srLabels} {kept} />
        {/each}
      </div>
    {/each}
  {/if}
</div>

<style>
  .change {
    scroll-margin-block: var(--space-8);
    border-block: 1px solid var(--border);
    outline: none;
  }

  .change:focus-visible {
    box-shadow: inset 3px 0 0 var(--accent);
  }

  .bar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    min-height: 38px;
    padding: var(--space-1) var(--space-3);
    background-color: var(--surface-hover);
    font-family: var(--font-sans);
  }

  .bar.split {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    padding: 0;
  }

  .cell {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-1) var(--space-3);
    transition:
      background-color var(--motion-fast) var(--ease-out-expo),
      opacity var(--motion-fast) var(--ease-out-expo);
  }

  .cell.chosen {
    background-color: color-mix(in oklab, var(--dot-ok) 8%, var(--surface));
  }

  .cell.discarded {
    opacity: 0.7;
  }

  .cell + .cell {
    border-left: 1px solid var(--border);
  }

  .title {
    margin-right: auto;
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    font-variant-numeric: tabular-nums;
    color: var(--ink);
    white-space: nowrap;
  }

  .picks {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .chunk {
    content-visibility: auto;
    contain-intrinsic-size: auto none auto calc(var(--rows) * var(--diff-row));
  }

  @media (prefers-reduced-motion: reduce) {
    .cell {
      transition: none;
    }
  }
</style>
