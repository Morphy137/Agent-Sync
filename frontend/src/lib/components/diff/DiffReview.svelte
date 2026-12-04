<script lang="ts">
  import { untrack } from "svelte";
  import { t } from "../../i18n";
  import { buildSegments, mergeBlocks } from "../../diff/blocks";
  import { buildLineDiff } from "../../diff/lineDiff";
  import {
    changeSummary,
    lineChangeText,
    mergeLabel,
    otherSide,
    sideInfo,
    sideName,
    suggestedSide,
  } from "../../diff/sides";
  import type { Choice, DiffMenuAction, FileDiff, Side } from "../../diff/types";
  import DiffBody from "./DiffBody.svelte";
  import DiffDecision from "./DiffDecision.svelte";
  import DiffEditor from "./DiffEditor.svelte";
  import DiffLegend from "./DiffLegend.svelte";
  import DiffSideHeader from "./DiffSideHeader.svelte";
  import DiffToolbar from "./DiffToolbar.svelte";

  interface Props {
    diff: FileDiff;
    choices: Side[];
    inPlace?: Side;
    mergeTargets: Side[];
    note?: string;
    menu: DiffMenuAction[];
    busy: boolean;
    onkeep?: (side: Side) => void;
    onmerge?: (content: string) => void;
    onclose: () => void;
  }

  const CRLF = "\r\n";
  const SIDES: Side[] = ["left", "right"];

  let { diff, choices, inPlace, mergeTargets, note, menu, busy, onkeep, onmerge, onclose }: Props =
    $props();

  // DiffModal recreates this component for every comparison, so the starting choice never goes stale.
  let choice = $state<Choice>(untrack(() => suggestedSide(diff, choices)));
  let picks = $state<Side[]>([]);
  let editing = $state(false);
  let stacked = $state(false);
  let current = $state(-1);
  let body = $state<HTMLElement>();

  const summary = $derived(diff.binary ? null : buildLineDiff(diff.left, diff.right));
  const segments = $derived(summary ? buildSegments(summary.rows) : []);
  const changes = $derived(segments.filter((segment) => segment.kind === "change"));
  const canMerge = $derived(
    Boolean(onmerge) && diff.leftSide.exists && diff.rightSide.exists && changes.length > 0
  );
  const merged = $derived(
    choice === "merge" ? mergeBlocks(diff.left, diff.right, segments, keptOf) : diff[choice]
  );
  const preview = $derived.by(() => {
    if (choices.length === 0 || !summary) return [];
    if (choice === inPlace) {
      return [
        t("diff.preview.in_file", { name: sideName(diff, choice), text: t("diff.preview.kept") }),
      ];
    }
    return targetsOf(choice).map((side) =>
      t("diff.preview.in_file", { name: sideName(diff, side), text: previewText(side) })
    );
  });

  function keptOf(index: number): Side {
    return choice === "merge" ? (picks[index] ?? "left") : choice;
  }

  function targetsOf(kind: Choice): Side[] {
    return kind === "merge" ? mergeTargets : [otherSide(kind)];
  }

  function previewText(target: Side): string {
    if (choice !== "merge") {
      if (!sideInfo(diff, choice).exists) return t("diff.preview.deleted");
      if (!sideInfo(diff, target).exists) return t("diff.preview.created");
    }
    let removed = 0;
    let added = 0;
    for (const change of changes) {
      const kept = keptOf(change.index);
      if (kept === target) continue;
      removed += change[target].length;
      added += change[kept].length;
    }
    return lineChangeText(removed, added);
  }

  function selectChoice(next: Choice) {
    if (next === "merge" && choice !== "merge") {
      const start = choice;
      picks = changes.map(() => start);
    }
    choice = next;
  }

  function pickBlock(index: number, side: Side) {
    selectChoice("merge");
    picks[index] = side;
  }

  function apply() {
    if (choice === "merge") onmerge?.(merged);
    else onkeep?.(choice);
  }

  function jump(step: number) {
    const next = current + step;
    if (next < 0 || next >= changes.length) return;
    current = next;
    const block = body?.querySelector<HTMLElement>(`[data-change="${next}"]`);
    block?.scrollIntoView({ block: "start" });
    block?.focus({ preventScroll: true });
  }

  function handleKeydown(event: KeyboardEvent) {
    if (!event.altKey || editing) return;
    const step = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
    if (!step) return;
    event.preventDefault();
    jump(step);
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="review">
  {#if editing}
    <DiffEditor
      initial={merged}
      saveLabel={mergeLabel(diff, mergeTargets)}
      {busy}
      onsave={(content) => onmerge?.(content)}
      oncancel={() => (editing = false)}
    />
  {:else}
    <p class="summary">{changeSummary(diff)}</p>
    <div class="headers">
      {#each SIDES as side (side)}<DiffSideHeader {diff} {side} />{/each}
    </div>
    {#if diff.transform}<p class="notice">{t("diff.transform_notice")}</p>{/if}
    {#if !summary}
      <p class="state">{t("diff.binary")}</p>
    {:else if summary.identical && diff.leftSide.exists === diff.rightSide.exists}
      <p class="state">
        {t(diff.left === diff.right ? "diff.identical" : "diff.line_endings_only")}
      </p>
    {:else if summary.identical}
      <p class="state">{t("diff.missing_vs_empty")}</p>
    {:else}
      <div class="tools">
        <DiffLegend />
        <DiffToolbar
          changes={changes.length}
          {current}
          {stacked}
          onjump={jump}
          onlayout={(value) => (stacked = value)}
        />
      </div>
      <DiffBody
        {diff}
        {segments}
        changes={changes.length}
        {stacked}
        {keptOf}
        onpick={canMerge ? pickBlock : undefined}
        bind:element={body}
      />
      {#if diff.left.includes(CRLF) || diff.right.includes(CRLF)}
        <p class="notice">{t("diff.line_endings_normalized")}</p>
      {/if}
    {/if}
    <DiffDecision
      {diff}
      {choices}
      {canMerge}
      canApply={choices.length > 0 && choice !== inPlace}
      {mergeTargets}
      {choice}
      {preview}
      {note}
      {menu}
      {busy}
      onchoice={selectChoice}
      onapply={apply}
      onedit={canMerge ? () => (editing = true) : undefined}
      {onclose}
    />
  {/if}
</div>

<style>
  .review {
    /* some light themes leave the muted color just under 4.5:1 on sunken surfaces */
    --text-muted: color-mix(in srgb, var(--ink) 78%, var(--surface));

    container: diff / inline-size;
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    min-height: 0;
    gap: var(--space-2);
  }

  .summary {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: var(--weight-medium);
    color: var(--ink);
  }

  .headers {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-2);
  }

  .notice {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .state {
    flex: 1 1 auto;
    margin: 0;
    padding: var(--space-4);
    font-size: var(--text-sm);
    color: var(--text-muted);
  }

  .tools {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-4);
  }

  @container diff (max-width: 599px) {
    .headers {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
