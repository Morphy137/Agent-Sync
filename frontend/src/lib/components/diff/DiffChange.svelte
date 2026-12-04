<script lang="ts">
  import { t } from "../../i18n";
  import { chunkRows, type ChangeSegment } from "../../diff/blocks";
  import { shortName, sideName } from "../../diff/sides";
  import type { FileDiff, Side } from "../../diff/types";
  import SegmentedControl from "../SegmentedControl.svelte";
  import DiffLine from "./DiffLine.svelte";

  interface Props {
    diff: FileDiff;
    segment: ChangeSegment;
    total: number;
    /** The side of this block that the selected option keeps. */
    kept: Side;
    /** Set when the user may choose the version of each block. */
    onpick?: (side: Side) => void;
  }

  const CHUNK_ROWS = 200;
  const SIDES: Side[] = ["left", "right"];

  let { diff, segment, total, kept, onpick }: Props = $props();

  const title = $derived(t("diff.change_position", { position: segment.index + 1, total }));
</script>

<div class="change" role="group" aria-label={title} tabindex="-1" data-change={segment.index}>
  <div class="change-bar">
    <span class="change-title">{title}</span>
    {#if onpick}
      <div class="pick">
        <SegmentedControl
          size="sm"
          ariaLabel={t("diff.pick_label", { position: segment.index + 1 })}
          options={SIDES.map((side) => ({ value: side, label: shortName(diff, side) }))}
          value={kept}
          onchange={(value) => onpick(value as Side)}
        />
      </div>
    {/if}
  </div>
  <div class="columns">
    {#each SIDES as side (side)}
      <div class="column column-{side}" role="group" aria-label={sideName(diff, side)}>
        {#each chunkRows(segment[side], CHUNK_ROWS) as chunk, chunkIndex (chunkIndex)}
          <div class="chunk" style="--rows: {chunk.length}">
            {#each chunk as row (row.oldLine ?? row.newLine)}
              <DiffLine {row} {side} effect={side === kept ? "added" : "removed"} />
            {/each}
          </div>
        {:else}
          <p class="no-lines">{t("diff.no_lines_here")}</p>
        {/each}
      </div>
    {/each}
  </div>
</div>

<style>
  .change {
    scroll-margin-block: var(--space-8);
    border-block: 1px solid var(--border);
    outline: none;
  }

  .change:focus {
    box-shadow: inset 3px 0 0 var(--accent);
  }

  .change-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    min-height: 36px;
    padding: var(--space-1) var(--space-3);
    background-color: var(--surface-hover);
    font-family: var(--font-sans);
  }

  .change-title {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    color: var(--ink);
  }

  .pick {
    width: 240px;
    max-width: 100%;
  }

  .columns {
    display: grid;
    grid-template-columns: var(--diff-columns);
  }

  .column {
    min-width: 0;
  }

  .column-right {
    border-left: var(--diff-divider);
  }

  .chunk {
    content-visibility: auto;
    contain-intrinsic-size: auto none auto calc(var(--rows) * 20px);
  }

  .no-lines {
    margin: 0;
    padding: 2px var(--space-3);
    font-family: var(--font-sans);
    font-size: var(--text-xs);
    font-style: italic;
    color: var(--text-muted);
    user-select: none;
  }
</style>
