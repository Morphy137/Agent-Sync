<script lang="ts">
  import { t } from "../../i18n";
  import type { Choice, DiffMenuAction, FileDiff, Side } from "../../diff/types";
  import { mergeLabel, outcomeLabel, shortName } from "../../diff/sides";
  import Button from "../Button.svelte";
  import SegmentedControl from "../SegmentedControl.svelte";
  import DiffMenu from "./DiffMenu.svelte";

  interface Props {
    diff: FileDiff;
    /** Sides the user may keep; empty when there is nothing to decide. */
    choices: Side[];
    canMerge: boolean;
    /** False when the selected option writes nothing. */
    canApply: boolean;
    mergeTargets: Side[];
    choice: Choice;
    /** One line per file that will be written. */
    preview: string[];
    note?: string;
    menu: DiffMenuAction[];
    busy: boolean;
    onchoice: (choice: Choice) => void;
    onapply: () => void;
    onedit?: () => void;
    onclose: () => void;
  }

  let {
    diff,
    choices,
    canMerge,
    canApply,
    mergeTargets,
    choice,
    preview,
    note,
    menu,
    busy,
    onchoice,
    onapply,
    onedit,
    onclose,
  }: Props = $props();

  const options = $derived([
    ...choices.map((side) => ({ value: side as Choice, label: shortName(diff, side) })),
    ...(canMerge ? [{ value: "merge" as Choice, label: t("diff.choose_blocks") }] : []),
  ]);
  const applyLabel = $derived(
    choice === "merge" ? mergeLabel(diff, mergeTargets) : outcomeLabel(diff, choice)
  );
</script>

<footer class="decision">
  {#if options.length > 1}
    <div class="picker">
      <span class="question">{t("diff.keep_question")}</span>
      <div class="options">
        <SegmentedControl
          size="sm"
          ariaLabel={t("diff.keep_question")}
          {options}
          value={choice}
          onchange={(value) => onchoice(value as Choice)}
        />
      </div>
    </div>
  {/if}
  {#if preview.length > 0 || note}
    <div class="preview" aria-live="polite">
      {#each preview as line (line)}<p>{line}</p>{/each}
      {#if note}<p class="note">{note}</p>{/if}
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
      {#if canApply}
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

  .picker {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-3);
  }

  .question {
    font-size: var(--text-sm);
    font-weight: var(--weight-medium);
    color: var(--ink);
  }

  .options {
    flex: 1 1 320px;
    max-width: 460px;
  }

  .preview {
    font-size: var(--text-xs);
    line-height: 1.5;
    color: var(--ink);
  }

  .preview p {
    margin: 0;
  }

  .preview .note {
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
