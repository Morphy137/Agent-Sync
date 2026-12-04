<script lang="ts">
  import { Info } from "@lucide/svelte";
  import { t } from "../../i18n";
  import type { DiffMenuAction } from "../../diff/types";
  import Button from "../Button.svelte";
  import DiffMenu from "./DiffMenu.svelte";

  interface Props {
    /** The result of the current picks, one sentence per file; empty when there is nothing to decide. */
    summary: string[];
    note?: string;
    /** Label of the button that applies the picks; unset when they write nothing. */
    applyLabel?: string;
    menu: DiffMenuAction[];
    busy: boolean;
    onapply: () => void;
    onedit?: () => void;
    onclose: () => void;
  }

  const ICON_SIZE = 15;

  let { summary, note, applyLabel, menu, busy, onapply, onedit, onclose }: Props = $props();
</script>

<footer class="decision">
  {#if summary.length > 0 || note}
    <div class="summary" role="status" aria-label={t("diff.summary.label")}>
      <Info size={ICON_SIZE} aria-hidden="true" />
      <div class="summary-text">
        {#each summary as line (line)}<p>{line}</p>{/each}
        {#if note}<p class="note">{note}</p>{/if}
      </div>
    </div>
  {/if}
  <div class="actions">
    {#if menu.length > 0}
      <DiffMenu actions={menu} disabled={busy} />
    {/if}
    <div class="buttons">
      {#if onedit}
        <Button variant="ghost" size="sm" disabled={busy} onclick={onedit}>
          {t("diff.edit_button")}
        </Button>
      {/if}
      <Button variant="secondary" size="sm" onclick={onclose}>{t("common.close")}</Button>
      {#if applyLabel}
        <Button variant="primary" size="sm" loading={busy} onclick={onapply}>{applyLabel}</Button>
      {/if}
    </div>
  </div>
</footer>

<style>
  /* stays in view in short windows, where the dialog body scrolls */
  .decision {
    position: sticky;
    bottom: calc(-1 * var(--space-6));
    z-index: 1;
    margin-bottom: calc(-1 * var(--space-6));
    padding-bottom: var(--space-4);
    background-color: var(--surface);
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .summary {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    color: var(--ink);
  }

  .summary :global(svg) {
    flex-shrink: 0;
    margin-top: 2px;
  }

  .summary-text {
    min-width: 0;
    font-size: var(--text-sm);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }

  .summary-text p {
    margin: 0;
  }

  .summary-text .note {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .actions {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .buttons {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-left: auto;
  }
</style>
