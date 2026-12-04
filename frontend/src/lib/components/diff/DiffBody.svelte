<script lang="ts">
  import { t } from "../../i18n";
  import type { DiffSegment } from "../../diff/blocks";
  import type { FileDiff, Side } from "../../diff/types";
  import DiffChange from "./DiffChange.svelte";
  import DiffContext from "./DiffContext.svelte";

  interface Props {
    diff: FileDiff;
    segments: DiffSegment[];
    changes: number;
    stacked: boolean;
    keptOf: (index: number) => Side;
    onpick?: (index: number, side: Side) => void;
    element?: HTMLElement;
  }

  let { diff, segments, changes, stacked, keptOf, onpick, element = $bindable() }: Props = $props();
</script>

<!-- A scroll area must be reachable by keyboard. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div
  class="diff-body"
  class:stacked
  role="region"
  aria-label={t("diff.body_label")}
  tabindex="0"
  bind:this={element}
>
  {#each segments as segment, index (segment.id)}
    {#if segment.kind === "context"}
      <DiffContext {segment} isFirst={index === 0} isLast={index === segments.length - 1} />
    {:else}
      <DiffChange
        {diff}
        {segment}
        total={changes}
        kept={keptOf(segment.index)}
        onpick={onpick && ((side) => onpick(segment.index, side))}
      />
    {/if}
  {/each}
</div>

<style>
  .diff-body {
    --diff-columns: minmax(0, 1fr) minmax(0, 1fr);
    --diff-twin: block;
    --diff-divider: 1px solid var(--border);

    flex: 1 1 auto;
    min-height: 160px;
    overflow: auto;
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    line-height: 20px;
  }

  .diff-body:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .diff-body.stacked {
    --diff-columns: minmax(0, 1fr);
    --diff-twin: none;
    --diff-divider: none;
  }

  @container diff (max-width: 599px) {
    .diff-body {
      --diff-columns: minmax(0, 1fr);
      --diff-twin: none;
      --diff-divider: none;
    }
  }
</style>
