<script lang="ts">
  import { t } from "../../i18n";
  import type { DiffRow } from "../../diff/lineDiff";
  import type { WordPart } from "../../diff/rows";

  interface Props {
    row: DiffRow;
    /** Line numbers shown in the gutter: one in the split view, old and new in the unified one. */
    numbers: (number | null)[];
    kind: "context" | "removed" | "added";
    words?: WordPart[];
    /** Read before a changed line, e.g. "Changed in this PC:". */
    srLabel?: string;
    /** The block keeps the other version of this line. */
    discarded?: boolean;
    /** The block keeps this version of the line. */
    chosen?: boolean;
  }

  const MARKERS = { context: "", removed: "−", added: "+" };

  let { row, numbers, kind, words, srLabel, discarded = false, chosen = false }: Props = $props();
</script>

<div class="line kind-{kind}" class:discarded class:chosen style="--gutters: {numbers.length}">
  {#each numbers as number, index (index)}
    <span class="line-no" aria-hidden="true">{number ?? ""}</span>
  {/each}
  <span class="marker" aria-hidden="true">{MARKERS[kind]}</span>
  <span class="line-text"
    >{#if srLabel}<span class="sr-only">{srLabel}</span>{/if}{#if words}{#each words as part, index (index)}{#if part.changed}<mark
            class="word"><span class="sr-only">{t("diff.word.changed")}</span>{part.text}</mark
          >{:else}{part.text}{/if}{/each}{:else}{row.text}{/if}{#if row.noFinalNewline}<span
        class="eof-notice">{t("diff.no_final_newline")}</span
      >{/if}</span
  >
</div>

<style>
  .line {
    display: grid;
    grid-template-columns: repeat(var(--gutters), var(--diff-gutter)) 16px minmax(0, 1fr);
    align-items: baseline;
    min-width: 0;
    min-height: var(--diff-row);
    border-left: 3px solid transparent;
  }

  .kind-removed {
    background-color: var(--diff-del-line);
  }

  .kind-added {
    background-color: var(--diff-add-line);
  }

  .kind-removed .word {
    background-color: var(--diff-del-word);
  }

  .kind-added .word {
    background-color: var(--diff-add-word);
  }

  .chosen.kind-removed {
    border-left-color: var(--dot-conflict);
  }

  .chosen.kind-added {
    border-left-color: var(--dot-ok);
  }

  /* the version this block drops: grey instead of colored, still readable */
  .discarded {
    background-color: var(--surface-hover);
    color: var(--text-muted);
  }

  .discarded .word {
    background-color: transparent;
    text-decoration: line-through;
  }

  .line-no {
    padding-right: var(--space-2);
    text-align: right;
    color: var(--text-muted);
    user-select: none;
  }

  .marker {
    text-align: center;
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

  .discarded .line-text,
  .discarded .marker {
    color: var(--text-muted);
  }

  .word {
    border-radius: 2px;
    color: inherit;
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

  /* backgrounds are dropped in forced colors: keep the changed words visible */
  @media (forced-colors: active) {
    .word {
      outline: 1px solid CanvasText;
    }

    .chosen {
      border-left-color: Highlight;
    }
  }
</style>
