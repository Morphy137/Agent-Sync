<script lang="ts">
  import { CircleCheck, GitCompareArrows, Info, Trash } from "@lucide/svelte";
  import { t } from "../../i18n";
  import type { DiffMenuAction } from "../../diff/types";
  import Button from "../Button.svelte";
  import DiffMenu from "./DiffMenu.svelte";

  interface Props {
    /** Short status headline when the user made a choice. */
    headline?: string | null;
    /** Tone of the status headline and icon. */
    tone?: "undecided" | "ok" | "danger" | "neutral";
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

  let {
    headline = null,
    tone = "neutral",
    summary,
    note,
    applyLabel,
    menu,
    busy,
    onapply,
    onedit,
    onclose,
  }: Props = $props();
</script>

<footer class="decision">
  {#if summary.length > 0 || note}
    <div class="summary" role="status" aria-label={t("diff.summary.label")}>
      <span class="summary-icon tone-{tone}" aria-hidden="true">
        {#if tone === "danger"}
          <Trash size={ICON_SIZE} />
        {:else if tone === "ok"}
          <CircleCheck size={ICON_SIZE} />
        {:else if tone === "undecided"}
          <GitCompareArrows size={ICON_SIZE} />
        {:else}
          <Info size={ICON_SIZE} />
        {/if}
      </span>
      <div class="summary-text">
        {#if headline}<p class="headline tone-{tone}">{headline}</p>{/if}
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
        <Button
          variant={tone === "danger" ? "danger" : "primary"}
          size="sm"
          loading={busy}
          onclick={onapply}
        >
          {applyLabel}
        </Button>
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
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    color: var(--ink);
  }

  .summary-icon {
    display: inline-flex;
    flex-shrink: 0;
    margin-top: 2px;
  }

  .tone-ok {
    color: var(--dot-ok);
  }

  .tone-danger {
    color: var(--danger);
  }

  .tone-undecided,
  .tone-neutral {
    color: var(--text-muted);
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

  .summary-text .headline {
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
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
