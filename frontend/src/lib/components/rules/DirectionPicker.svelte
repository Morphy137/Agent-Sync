<script lang="ts">
  import { t } from "../../i18n";
  import SegmentedControl from "../SegmentedControl.svelte";
  import { directionExplanation, placeOfSource } from "./ruleSteps";
  import {
    MODES,
    TRANSFORM_FORCED_MODE,
    TRANSFORM_NONE,
    type DestinationDraft,
    type DestinationMode,
  } from "./ruleUi";

  interface Props {
    draft: DestinationDraft;
    /** Position among the rule's destinations (0-based). */
    index: number;
    /** Origin of the rule source, used to name the source side. */
    sourceOrigin: string | undefined;
    sourceIsDir: boolean;
    /** Where the destination is written, e.g. "claude/CLAUDE.md". */
    where: string;
    onchange: (mode: DestinationMode) => void;
  }

  let { draft, index, sourceOrigin, sourceIsDir, where, onchange }: Props = $props();

  const modeOptions = $derived(MODES.map((m) => ({ value: m, label: t(`rules.mode.${m}`) })));
  const forced = $derived(!sourceIsDir && draft.transform !== TRANSFORM_NONE);
  const explanation = $derived(directionExplanation(draft, sourceIsDir, sourceOrigin));
  const text = $derived(
    t(`rules.editor.direction_text.${explanation}`, {
      source: t(`rules.place.${placeOfSource(sourceOrigin)}`),
      destination: t("rules.place.local"),
    })
  );
  const title = $derived(where || t("rules.editor.destination_legend", { index: index + 1 }));
</script>

<div class="direction">
  <SegmentedControl
    label={t("rules.editor.direction_for", { destination: title })}
    size="sm"
    options={forced
      ? [{ value: TRANSFORM_FORCED_MODE, label: t(`rules.mode.${TRANSFORM_FORCED_MODE}`) }]
      : modeOptions}
    value={forced ? TRANSFORM_FORCED_MODE : draft.mode}
    onchange={(mode) => onchange(mode as DestinationMode)}
  />
  {#if forced}
    <p class="note">{t("rules.editor.mode_forced")}</p>
  {/if}
  <p class="explain" aria-live="polite">{text}</p>
</div>

<style>
  .direction {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .note,
  .explain {
    margin: 0;
    font-size: var(--text-xs);
    line-height: 1.5;
    color: var(--text-muted);
  }
</style>
