<script lang="ts">
  import { formatDate, t } from "../../i18n";
  import { sideBadges, sideInfo, sideName } from "../../diff/sides";
  import type { FileDiff, Side } from "../../diff/types";
  import Badge from "../rules/Badge.svelte";
  import MiddleEllipsis from "../MiddleEllipsis.svelte";

  interface Props {
    diff: FileDiff;
    side: Side;
  }

  let { diff, side }: Props = $props();

  const info = $derived(sideInfo(diff, side));
  const badges = $derived(sideBadges(diff, side));
</script>

<div class="side-header">
  <div class="side-top">
    <h3 class="side-name" title={sideName(diff, side)}>{sideName(diff, side)}</h3>
    {#each badges as badge (badge.id)}
      <Badge title={t(`diff.badge_hint.${badge.id}`)}>
        <span class="badge-dot tone-{badge.tone}" aria-hidden="true"></span>
        {t(`diff.badge.${badge.id}`)}
      </Badge>
    {/each}
  </div>
  <span class="side-path"><MiddleEllipsis text={info.path} /></span>
  <span class="side-date">
    {#if !info.exists}
      {t("diff.no_file")}
    {:else if info.modTime}
      {t("diff.modified_at", { date: formatDate(info.modTime) })}
    {:else}
      {t("diff.date_unknown")}
    {/if}
  </span>
</div>

<style>
  .side-header {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
  }

  .side-top {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-2);
    min-height: 22px;
  }

  .side-name {
    margin: 0;
    min-width: 0;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .side-path,
  .side-date {
    min-width: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .side-path {
    font-family: var(--font-mono);
  }

  .badge-dot {
    flex-shrink: 0;
    width: 6px;
    height: 6px;
    border-radius: var(--radius-full);
    background-color: var(--dot-idle);
  }

  .tone-ok {
    background-color: var(--dot-ok);
  }

  .tone-up {
    background-color: var(--dot-up);
  }

  .tone-conflict {
    background-color: var(--dot-conflict);
  }
</style>
