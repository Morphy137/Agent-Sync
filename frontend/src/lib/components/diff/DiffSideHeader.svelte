<script lang="ts">
  import { Check, Cloud, GitBranch, Monitor } from "@lucide/svelte";
  import { formatDate, t } from "../../i18n";
  import { formatDisplayPath } from "../../formatPath";
  import { appState } from "../../stores/appState.svelte";
  import {
    sideBadges,
    sideInfo,
    sideName,
    sideTemporalRole,
    temporalTone,
  } from "../../diff/sides";
  import type { FileDiff, Side } from "../../diff/types";
  import MiddleEllipsis from "../MiddleEllipsis.svelte";
  import DiffPickButton from "./DiffPickButton.svelte";

  interface Props {
    diff: FileDiff;
    side: Side;
    selected?: boolean;
    discarded?: boolean;
    /** The button that takes this whole version; unset when it can't be chosen. */
    pick?: { label: string; pressed: boolean; disabled: boolean; onclick: () => void };
  }

  const ROLE_ICON_SIZE = 14;
  const CHECK_ICON_SIZE = 13;

  let { diff, side, selected = false, discarded = false, pick }: Props = $props();

  const info = $derived(sideInfo(diff, side));
  const temporal = $derived(sideTemporalRole(diff, side));
  const tone = $derived(temporalTone(temporal));
  const badges = $derived(
    sideBadges(diff, side).filter((b) => b.id === "empty" || b.id === "modified")
  );
  const fullName = $derived(sideName(diff, side));
</script>

<div class="side-header" class:selected class:discarded data-side={side}>
  <div class="side-top">
    <span class="role-icon" aria-hidden="true">
      {#if info.role === "server"}
        <Cloud size={ROLE_ICON_SIZE} />
      {:else if info.role === "repository"}
        <GitBranch size={ROLE_ICON_SIZE} />
      {:else}
        <Monitor size={ROLE_ICON_SIZE} />
      {/if}
    </span>
    <h3 class="side-name" title={fullName}>{fullName}</h3>
    <span class="temporal tone-{tone}" title={t(`diff.temporal_hint.${temporal}`)}>
      {t(`diff.temporal.${temporal}`)}
    </span>
    {#if selected}
      <span class="choice-state chosen">
        <Check size={CHECK_ICON_SIZE} aria-hidden="true" />
        {t("diff.temporal.chosen")}
      </span>
    {:else if discarded}
      <span class="choice-state dropped">{t("diff.temporal.discarded")}</span>
    {/if}
  </div>

  <span class="side-path"
    ><MiddleEllipsis text={formatDisplayPath(info.path, appState.config)} title={info.path} /></span
  >

  <div class="side-meta">
    <span class="side-date">
      {#if !info.exists}
        {t("diff.no_file")}
      {:else if info.modTime}
        {t("diff.modified_at", { date: formatDate(info.modTime) })}
      {:else}
        {t("diff.date_unknown")}
      {/if}
    </span>
    {#each badges as badge (badge.id)}
      <span class="meta-flag tone-{badge.tone}" title={t(`diff.badge_hint.${badge.id}`)}>
        {t(`diff.badge.${badge.id}`)}
      </span>
    {/each}
  </div>

  {#if pick}
    <div class="side-pick">
      <DiffPickButton
        {side}
        label={pick.label}
        pressed={pick.pressed}
        dimmed={discarded}
        disabled={pick.disabled}
        onclick={pick.onclick}
      />
    </div>
  {/if}
</div>

<style>
  .side-header {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
    padding: var(--space-2) var(--space-3);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    transition:
      border-color var(--motion-fast) var(--ease-out-expo),
      background-color var(--motion-fast) var(--ease-out-expo),
      opacity var(--motion-fast) var(--ease-out-expo);
  }

  .side-header.selected {
    border-color: var(--dot-ok);
    background-color: color-mix(in oklab, var(--dot-ok) 8%, var(--surface));
  }

  .side-header.discarded {
    opacity: 0.62;
  }

  .side-header.discarded:hover,
  .side-header.discarded:focus-within {
    opacity: 0.94;
  }

  .side-pick {
    display: flex;
    margin-top: var(--space-1);
  }

  .side-top {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-2);
    min-height: 22px;
  }

  .role-icon {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--text-muted);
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

  .temporal {
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
    white-space: nowrap;
  }

  .tone-ok {
    color: var(--dot-ok);
  }

  .tone-info {
    color: var(--dot-down);
  }

  .tone-up {
    color: var(--warning);
  }

  .tone-danger {
    color: var(--danger);
  }

  .tone-muted,
  .tone-idle {
    color: var(--text-muted);
  }

  .choice-state {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    margin-left: auto;
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
    white-space: nowrap;
  }

  .choice-state.chosen {
    color: var(--dot-ok);
  }

  .choice-state.dropped {
    color: var(--text-muted);
    font-weight: var(--weight-medium);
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

  .side-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-2);
    font-variant-numeric: tabular-nums;
  }

  .meta-flag {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
  }

  @media (prefers-reduced-motion: reduce) {
    .side-header {
      transition: none;
    }
  }
</style>
