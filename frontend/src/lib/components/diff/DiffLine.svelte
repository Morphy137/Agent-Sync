<script lang="ts">
  import { t } from "../../i18n";
  import type { DiffRow } from "../../diff/lineDiff";
  import type { Side } from "../../diff/types";

  interface Props {
    row: DiffRow;
    side: Side;
    /** What happens to the line with the selected option; unset for unchanged lines. */
    effect?: "added" | "removed";
  }

  let { row, side, effect }: Props = $props();
</script>

<div class="line row-{effect ?? 'context'}">
  <span class="line-no" aria-hidden="true">{side === "left" ? row.oldLine : row.newLine}</span>
  <span class="marker" aria-hidden="true"
    >{effect === "added" ? "+" : effect === "removed" ? "−" : ""}</span
  >
  {#if effect}<span class="sr-only">{t(`diff.line.${effect}`)}</span>{/if}
  <span class="line-text"
    >{row.text}{#if row.noFinalNewline}<span class="eof-notice">{t("diff.no_final_newline")}</span
      >{/if}</span
  >
</div>

<style>
  .line {
    position: relative;
    display: grid;
    grid-template-columns: 40px 14px minmax(0, 1fr);
    align-items: baseline;
    min-height: 20px;
  }

  .row-added {
    background-color: color-mix(in srgb, var(--dot-ok) 16%, transparent);
  }

  .row-removed {
    background-color: color-mix(in srgb, var(--dot-conflict) 16%, transparent);
  }

  .line-no {
    padding-right: var(--space-2);
    text-align: right;
    color: color-mix(in srgb, var(--ink) 80%, transparent);
    user-select: none;
  }

  .marker {
    color: var(--ink);
    user-select: none;
  }

  .line-text {
    padding-right: var(--space-2);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    color: var(--ink);
    user-select: text;
  }

  .eof-notice {
    display: block;
    font-style: italic;
    color: var(--text-muted);
    user-select: none;
  }

  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
</style>
