<script lang="ts">
  import { untrack } from "svelte";
  import { t } from "../../i18n";
  import { buildSegments, mergeBlocks, type ChangeSegment } from "../../diff/blocks";
  import {
    decisionSummary,
    initialPicks,
    pickBlock,
    pickWhole,
    resolveChoice,
  } from "../../diff/decision";
  import { buildLineDiff } from "../../diff/lineDiff";
  import { hereSide, mapSide, swapSides } from "../../diff/orient";
  import {
    changeSummary,
    decisionHeadline,
    mergeLabel,
    outcomeLabel,
    sideInfo,
    versionLabel,
  } from "../../diff/sides";
  import type { DiffMenuAction, FileDiff, Side } from "../../diff/types";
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
  /** Below this width two code columns are unreadable, so the view switches to one column. */
  const NARROW_WIDTH = 600;
  /** Below this width the two version headers no longer fit side by side. */
  const STACK_HEADERS_WIDTH = 420;

  let { diff, choices, inPlace, mergeTargets, note, menu, busy, onkeep, onmerge, onclose }: Props =
    $props();

  // Like code editors: the version here now on the left, the other one on the right. DiffModal
  // recreates this component for every comparison, so these never go stale.
  const swapped = untrack(() => hereSide(diff, inPlace) === "right");
  const view = untrack(() => (swapped ? swapSides(diff) : diff));
  const toView = (side: Side) => mapSide(side, swapped);
  const allowed = $derived(choices.map(toView));
  const viewInPlace = $derived(inPlace && toView(inPlace));
  const targets = $derived(mergeTargets.map(toView));

  const lineDiff = view.binary ? null : buildLineDiff(view.left, view.right);
  const segments = lineDiff ? buildSegments(lineDiff.rows) : [];
  const changes = segments.filter((segment): segment is ChangeSegment => segment.kind === "change");

  let picks = $state(initialPicks(changes.length));
  let editing = $state(false);
  let userUnified = $state(false);
  let width = $state(NARROW_WIDTH);
  let current = $state(-1);
  let body = $state<HTMLElement>();
  let root = $state<HTMLElement>();

  $effect(() => {
    if (!root || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(([entry]) => (width = entry.contentRect.width));
    observer.observe(root);
    return () => observer.disconnect();
  });

  const narrow = $derived(width < NARROW_WIDTH);
  const unified = $derived(narrow || userUnified);
  const choice = $derived(resolveChoice(picks));
  const decidable = $derived(choices.length > 0);
  const canMerge = $derived(
    decidable &&
      Boolean(onmerge) &&
      view.leftSide.exists &&
      view.rightSide.exists &&
      changes.length > 0
  );
  const keptOf = (index: number) => picks.blocks[index] ?? "left";
  const merged = $derived(
    choice === "merge"
      ? mergeBlocks(view.left, view.right, segments, keptOf)
      : view[choice ?? "left"]
  );
  const summary = $derived(
    decidable
      ? decisionSummary({
          diff: view,
          choice,
          changes,
          keptOf,
          inPlace: viewInPlace,
          mergeTargets: targets,
        })
      : []
  );
  const applyLabel = $derived.by(() => {
    if (choice === null || choice === viewInPlace) return undefined;
    if (choice === "merge") return mergeLabel(view, targets);
    return allowed.includes(choice) ? outcomeLabel(view, choice) : undefined;
  });
  const headline = $derived(decidable ? decisionHeadline(view, choice, viewInPlace) : null);
  const decisionTone = $derived.by<"undecided" | "ok" | "danger" | "neutral">(() => {
    if (!decidable) return "neutral";
    if (choice === null) return "undecided";
    if (choice !== "merge" && !sideInfo(view, choice).exists) return "danger";
    return "ok";
  });

  function canTake(side: Side): boolean {
    return allowed.includes(side) || side === viewInPlace;
  }

  function apply() {
    if (choice === "merge") onmerge?.(merged);
    else if (choice) onkeep?.(toView(choice));
  }

  function jumpTo(index: number) {
    if (index < 0 || index >= changes.length) return;
    current = index;
    const block = body?.querySelector<HTMLElement>(`[data-change="${index}"]`);
    block?.scrollIntoView({ block: "start" });
    block?.focus({ preventScroll: true });
  }

  function handleKeydown(event: KeyboardEvent) {
    if (!event.altKey || editing) return;
    const step = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
    if (!step) return;
    event.preventDefault();
    jumpTo(current + step);
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="review" bind:this={root}>
  {#if editing}
    <DiffEditor
      initial={merged}
      saveLabel={mergeLabel(view, targets)}
      {busy}
      onsave={(content) => onmerge?.(content)}
      oncancel={() => (editing = false)}
    />
  {:else}
    <p class="changed">{changeSummary(view)}</p>
    <div class="headers" class:stacked={width < STACK_HEADERS_WIDTH}>
      {#each SIDES as side (side)}
        <DiffSideHeader
          diff={view}
          {side}
          selected={choice === side}
          discarded={choice !== null && choice !== "merge" && choice !== side}
          pick={decidable && canTake(side)
            ? {
                label: versionLabel(view, side),
                pressed: choice === side,
                disabled: busy,
                onclick: () => (picks = pickWhole(picks, side)),
              }
            : undefined}
        />
      {/each}
    </div>
    {#if view.transform}<p class="notice">{t("diff.transform_notice")}</p>{/if}
    {#if !lineDiff}
      <p class="state">{t("diff.binary")}</p>
    {:else if lineDiff.identical && view.leftSide.exists === view.rightSide.exists}
      <p class="state">
        {t(view.left === view.right ? "diff.identical" : "diff.line_endings_only")}
      </p>
    {:else if lineDiff.identical}
      <p class="state">{t("diff.missing_vs_empty")}</p>
    {:else}
      <div class="tools">
        <DiffLegend diff={view} />
        <DiffToolbar
          changes={changes.length}
          {current}
          {unified}
          {narrow}
          onjump={(step) => jumpTo(current + step)}
          onlayout={(value) => (userUnified = value)}
        />
      </div>
      <DiffBody
        diff={view}
        {segments}
        changes={changes.length}
        {unified}
        {current}
        {busy}
        keptOf={(index) => (picks.decided ? keptOf(index) : undefined)}
        onpick={canMerge ? (index, side) => (picks = pickBlock(picks, index, side)) : undefined}
        onjump={jumpTo}
        bind:element={body}
      />
      {#if view.left.includes(CRLF) || view.right.includes(CRLF)}
        <p class="notice">{t("diff.line_endings_normalized")}</p>
      {/if}
    {/if}
    <DiffDecision
      {headline}
      tone={decisionTone}
      {summary}
      {note}
      {applyLabel}
      {menu}
      {busy}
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

    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    min-height: 0;
    gap: var(--space-2);
  }

  .changed {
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

  .headers.stacked {
    grid-template-columns: minmax(0, 1fr);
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
</style>
