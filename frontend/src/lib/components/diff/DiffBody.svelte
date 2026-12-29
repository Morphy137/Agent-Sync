<script lang="ts">
  import { t } from "../../i18n";
  import type { DiffSegment } from "../../diff/blocks";
  import { changeMarks } from "../../diff/rows";
  import { sideName } from "../../diff/sides";
  import type { FileDiff, Side } from "../../diff/types";
  import DiffChange from "./DiffChange.svelte";
  import DiffContext from "./DiffContext.svelte";
  import DiffOverview from "./DiffOverview.svelte";

  interface Props {
    diff: FileDiff;
    segments: DiffSegment[];
    changes: number;
    unified: boolean;
    current: number;
    /** Kept side of each block, or undefined while nothing is decided. */
    keptOf: (index: number) => Side | undefined;
    onpick?: (index: number, side: Side) => void;
    onjump: (index: number) => void;
    busy: boolean;
    element?: HTMLElement;
  }

  let {
    diff,
    segments,
    changes,
    unified,
    current,
    keptOf,
    onpick,
    onjump,
    busy,
    element = $bindable(),
  }: Props = $props();

  const marks = $derived(changeMarks(segments));
  const srLabels = $derived({
    left: t("diff.line.changed", { name: sideName(diff, "left") }),
    right: t("diff.line.changed", { name: sideName(diff, "right") }),
  });
  /** Gutter wide enough for the longest line number. */
  const digits = $derived(
    String(Math.max(diff.left.split("\n").length, diff.right.split("\n").length)).length
  );
</script>

<div class="frame">
  <!-- A scroll area must be reachable by keyboard. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div
    class="diff-body"
    role="region"
    aria-label={t("diff.body_label")}
    tabindex="0"
    style="--digits: {digits}"
    bind:this={element}
  >
    {#each segments as segment, index (segment.id)}
      {#if segment.kind === "context"}
        <DiffContext
          {segment}
          {unified}
          isFirst={index === 0}
          isLast={index === segments.length - 1}
        />
      {:else}
        <DiffChange
          {diff}
          {segment}
          {unified}
          {srLabels}
          total={changes}
          kept={keptOf(segment.index)}
          disabled={busy}
          onpick={onpick && ((side) => onpick(segment.index, side))}
        />
      {/if}
    {/each}
  </div>
  {#if marks.length > 0}<DiffOverview {marks} {current} {onjump} />{/if}
</div>

<style>
  .frame {
    display: flex;
    flex: 1 1 auto;
    /* enough lines to read a change even in short windows, where the dialog scrolls instead */
    min-height: 260px;
    overflow: hidden;
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
  }

  .diff-body {
    --diff-row: 20px;
    --diff-gutter: calc((var(--digits) + 2) * 1ch);

    flex: 1 1 auto;
    min-width: 0;
    overflow: auto;
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
    line-height: var(--diff-row);
    scrollbar-gutter: stable;
  }

  .diff-body:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
</style>
