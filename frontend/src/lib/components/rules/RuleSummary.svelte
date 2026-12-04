<script lang="ts">
  import type { rules } from "../../../../wailsjs/go/models";
  import type { RuleScope } from "../../api";
  import { t } from "../../i18n";
  import { directionExplanation, placeOfSource } from "./ruleSteps";
  import { baseName, destinationLabel, type DestinationDraft } from "./ruleUi";

  interface Props {
    source: rules.Source | null;
    sourceIsDir: boolean;
    destinations: DestinationDraft[];
    scope: RuleScope;
    enabled: boolean;
    categoryLabel: string;
  }

  let { source, sourceIsDir, destinations, scope, enabled, categoryLabel }: Props = $props();

  const sourcePlace = $derived(t(`rules.place.${placeOfSource(source?.origin)}`));
  const sourceName = $derived.by(() => {
    if (!source?.path) return "";
    const count = source.include?.length ?? 0;
    if (count === 0) return baseName(source.path) || source.path;
    return t(`rules.editor.selection_name_${count === 1 ? "one" : "other"}`, { count });
  });

  function destinationLine(draft: DestinationDraft): string {
    const where =
      draft.location && draft.path.trim()
        ? destinationLabel({ location: draft.location, path: draft.path.trim() })
        : t("rules.editor.summary.incomplete");
    const explanation = directionExplanation(draft, sourceIsDir, source?.origin);
    return t("rules.editor.summary.destination_line", {
      where,
      place: t("rules.place.local"),
      wins: t(`rules.editor.summary.wins.${explanation}`),
    });
  }
</script>

<div class="summary">
  <p class="lead">
    {#if !source?.path}
      {t("rules.editor.summary.no_source")}
    {:else if destinations.length === 0}
      {t("rules.editor.summary.no_destination", { what: sourceName, place: sourcePlace })}
    {:else}
      {t(`rules.editor.summary.intro_${destinations.length === 1 ? "one" : "other"}`, {
        what: sourceName,
        place: sourcePlace,
        count: destinations.length,
      })}
    {/if}
  </p>
  {#if destinations.length > 0}
    <ul class="lines">
      {#each destinations as draft (draft.key)}
        <li class:off={!draft.enabled}>
          {destinationLine(draft)}
          {#if !draft.enabled}
            <span class="off-note">{t("rules.editor.summary.destination_off")}</span>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  <p class="meta">
    {scope === "repo"
      ? t("rules.editor.summary.scope_repo")
      : t("rules.editor.summary.scope_local")}
    {t("rules.editor.summary.category", { category: categoryLabel })}
  </p>
  {#if !enabled}
    <p class="meta">{t("rules.editor.summary.rule_off")}</p>
  {/if}
</div>

<style>
  .summary {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-4);
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .summary p {
    margin: 0;
  }

  .lead {
    font-weight: var(--weight-medium);
  }

  .lines {
    margin: 0;
    padding-inline-start: var(--space-5);
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    overflow-wrap: anywhere;
  }

  .off {
    color: var(--text-muted);
  }

  .off-note,
  .meta {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
</style>
