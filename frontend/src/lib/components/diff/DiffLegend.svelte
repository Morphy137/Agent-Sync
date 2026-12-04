<script lang="ts">
  import { t } from "../../i18n";
</script>

<div class="legend">
  <span class="item"
    ><span class="swatch added" aria-hidden="true">+</span>{t("diff.legend.added")}</span
  >
  <span class="item"
    ><span class="swatch removed" aria-hidden="true">−</span>{t("diff.legend.removed")}</span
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
    background-color: color-mix(in srgb, var(--dot-ok) 24%, transparent);
  }

  .removed {
    background-color: color-mix(in srgb, var(--dot-conflict) 24%, transparent);
  }
</style>
