<script lang="ts">
  import type { SplitRow } from "../../diff/rows";
  import type { Side } from "../../diff/types";
  import DiffLine from "./DiffLine.svelte";

  interface Props {
    pair: SplitRow;
    /** Read before changed lines of each side. */
    srLabels?: Record<Side, string>;
    /** Kept side of the block, once the user decided. */
    kept?: Side;
  }

  let { pair, srLabels, kept }: Props = $props();

  const context = $derived(pair.left?.kind === "context");
</script>

<div class="split-row">
  {#if pair.left}
    <DiffLine
      row={pair.left}
      numbers={[pair.left.oldLine]}
      kind={context ? "context" : "removed"}
      words={pair.leftWords}
      srLabel={context ? undefined : srLabels?.left}
      chosen={kept === "left"}
      discarded={kept === "right"}
    />
  {:else}
    <div class="filler" aria-hidden="true"></div>
  {/if}
  {#if context}
    <!-- the same text: hidden from screen readers so it is read once -->
    <div class="twin" aria-hidden="true">
      <DiffLine row={pair.left!} numbers={[pair.left!.newLine]} kind="context" />
    </div>
  {:else if pair.right}
    <div class="twin">
      <DiffLine
        row={pair.right}
        numbers={[pair.right.newLine]}
        kind="added"
        words={pair.rightWords}
        srLabel={srLabels?.right}
        chosen={kept === "right"}
        discarded={kept === "left"}
      />
    </div>
  {:else}
    <div class="twin filler" aria-hidden="true"></div>
  {/if}
</div>

<style>
  .split-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }

  .twin {
    min-width: 0;
    border-left: 1px solid var(--border);
  }

  /* where the other version has a line and this one has none */
  .filler {
    min-height: var(--diff-row);
    background: repeating-linear-gradient(
      -45deg,
      transparent 0 4px,
      color-mix(in oklab, var(--border) 70%, transparent) 4px 5px
    );
  }
</style>
