<script lang="ts">
  import { t } from "../../i18n";
  import type { ChangeMark } from "../../diff/rows";

  interface Props {
    marks: ChangeMark[];
    current: number;
    onjump: (index: number) => void;
  }

  /** Shortest mark, so a one-line change in a long file stays visible and clickable. */
  const MIN_MARK_PERCENT = 1.5;
  const PERCENT = 100;

  let { marks, current, onjump }: Props = $props();
</script>

<!-- Mouse shortcut only: the change buttons and Alt+arrows reach the same places by keyboard. -->
<div class="overview" aria-hidden="true" title={t("diff.overview.label")}>
  {#each marks as mark (mark.index)}
    <button
      type="button"
      tabindex="-1"
      class="mark"
      class:current={mark.index === current}
      style="top: {mark.start * PERCENT}%; height: max({MIN_MARK_PERCENT}%, {mark.size * PERCENT}%)"
      title={t("diff.overview.mark", { position: mark.index + 1 })}
      onclick={() => onjump(mark.index)}
    >
      <span class="half left"></span>
      <span class="half right"></span>
    </button>
  {/each}
</div>

<style>
  .overview {
    position: relative;
    flex-shrink: 0;
    width: 14px;
    border-left: 1px solid var(--border);
    background-color: var(--surface-sunken);
  }

  .mark {
    position: absolute;
    left: 2px;
    right: 2px;
    display: grid;
    grid-template-columns: 1fr 1fr;
    padding: 0;
    border: none;
    border-radius: 2px;
    overflow: hidden;
    background: transparent;
    cursor: pointer;
  }

  .half {
    display: block;
    height: 100%;
  }

  .half.left {
    background-color: var(--dot-conflict);
  }

  .half.right {
    background-color: var(--dot-ok);
  }

  .mark:hover,
  .current {
    outline: 2px solid var(--ink);
    outline-offset: 1px;
  }

  @media (forced-colors: active) {
    .half.left,
    .half.right {
      background-color: CanvasText;
    }
  }
</style>
