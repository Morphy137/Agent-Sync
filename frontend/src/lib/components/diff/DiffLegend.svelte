<script lang="ts">
  import { t } from "../../i18n";
  import { shortName } from "../../diff/sides";
  import type { FileDiff } from "../../diff/types";

  interface Props {
    diff: FileDiff;
  }

  let { diff }: Props = $props();
</script>

<div class="legend">
  <span class="item"
    ><span class="swatch removed" aria-hidden="true">−</span>{t("diff.legend.only_in", {
      name: shortName(diff, "left"),
    })}</span
  >
  <span class="item"
    ><span class="swatch added" aria-hidden="true">+</span>{t("diff.legend.only_in", {
      name: shortName(diff, "right"),
    })}</span
  >
</div>

<style>
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .item {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }

  .swatch {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    border-radius: 4px;
    font-family: var(--font-mono);
    line-height: 1;
    color: var(--ink);
  }

  .added {
    background-color: var(--diff-add-word);
  }

  .removed {
    background-color: var(--diff-del-word);
  }
</style>
