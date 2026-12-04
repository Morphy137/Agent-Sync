<script lang="ts">
  import { Plus } from "@lucide/svelte";
  import { t } from "../../i18n";
  import Button from "../Button.svelte";
  import DestinationEditor from "./DestinationEditor.svelte";
  import type { DestinationDraft, DestinationErrors, LocationOption } from "./ruleUi";

  interface Props {
    destinations: DestinationDraft[];
    locations: LocationOption[];
    byDestination: Record<string, DestinationErrors>;
    /** Translation key of the "no destinations" error, if any. */
    error?: string;
    sourceIsDir: boolean;
    suggestingKeys: string[];
    onadd: () => void;
    onremove: (key: string) => void;
    onchange: (key: string, patch: Partial<DestinationDraft>) => void;
    onlocation: (key: string, alias: string) => void;
    onlocationcreated: (key: string, alias: string) => void;
  }

  let {
    destinations,
    locations,
    byDestination,
    error,
    sourceIsDir,
    suggestingKeys,
    onadd,
    onremove,
    onchange,
    onlocation,
    onlocationcreated,
  }: Props = $props();

  const errorId = `destinations-error-${Math.random().toString(36).slice(2, 8)}`;
</script>

<div class="destination-step">
  <div class="destinations">
    {#each destinations as draft, index (draft.key)}
      <DestinationEditor
        {draft}
        {index}
        {locations}
        errors={byDestination[draft.key]}
        {sourceIsDir}
        suggesting={suggestingKeys.includes(draft.key)}
        onchange={(patch) => onchange(draft.key, patch)}
        onlocation={(alias) => onlocation(draft.key, alias)}
        onlocationcreated={(alias) => onlocationcreated(draft.key, alias)}
        onremove={() => onremove(draft.key)}
      />
    {/each}
  </div>
  {#if error}
    <p id={errorId} class="error" role="alert">{t(error)}</p>
  {/if}
  <div
    class="add"
    role="group"
    aria-label={t("rules.editor.destinations_title")}
    aria-describedby={error ? errorId : undefined}
    data-field-invalid={error ? "" : undefined}
  >
    <Button variant="secondary" size="sm" onclick={onadd}>
      <Plus size={14} />
      <span>{t("rules.editor.add_destination")}</span>
    </Button>
  </div>
</div>

<style>
  .destination-step {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .destinations {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .add {
    display: flex;
  }

  .error {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--dot-conflict);
  }
</style>
