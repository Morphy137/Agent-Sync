<script lang="ts">
  import { CheckCheck, CircleHelp } from "@lucide/svelte";
  import type { rules } from "../../../../wailsjs/go/models";
  import { t } from "../../i18n";
  import Select from "../Select.svelte";
  import HelpPopover, { type HelpCase } from "../HelpPopover.svelte";
  import SourcePicker from "./SourcePicker.svelte";
  import { KINDS, isFolderKind } from "./ruleUi";

  interface Props {
    source: rules.Source | null;
    hasRoot: boolean;
    sourceIsDir: boolean;
    kind: string;
    /** Kind found by detection, or "" when unknown. */
    detectedKind: string;
    excludeText: string;
    /** Translation key of the source error, if any. */
    error?: string;
    onsource: (source: rules.Source) => void;
    onkind: (kind: string) => void;
    onexclude: (text: string) => void;
  }

  let {
    source,
    hasRoot,
    sourceIsDir,
    kind,
    detectedKind,
    excludeText,
    error,
    onsource,
    onkind,
    onexclude,
  }: Props = $props();

  const kindOptions = $derived(KINDS.map((k) => ({ value: k, label: t(`rules.kind.${k}`) })));
  const detectedLabel = $derived(
    detectedKind
      ? t("rules.editor.detected_kind", { kind: t(`rules.kind.${detectedKind}`) })
      : t("rules.editor.not_detected")
  );
  const excludeId = `rule-exclude-${Math.random().toString(36).slice(2, 8)}`;
  const excludeHelpItems = $derived<HelpCase[]>([
    {
      label: t("help.rule_editor.exclude_label"),
      description: t("help.rule_editor.exclude_desc"),
    },
  ]);
</script>

<div class="source-step">
  <SourcePicker
    value={source}
    {hasRoot}
    sourceIsFolder={sourceIsDir}
    error={error ? t(error) : undefined}
    onchange={onsource}
  />

  {#if source}
    <div class="detected">
      <div class="kind-select">
        <Select
          label={t("rules.editor.kind_label")}
          value={kind}
          options={kindOptions}
          onchange={onkind}
        />
      </div>
      <span
        class="detect-icon"
        class:ok={Boolean(detectedKind)}
        title={detectedLabel}
        role="img"
        aria-label={detectedLabel}
      >
        {#if detectedKind}
          <CheckCheck size={18} />
        {:else}
          <CircleHelp size={18} />
        {/if}
      </span>
    </div>
  {/if}

  {#if sourceIsDir || isFolderKind(kind)}
    <div class="exclude-field">
      <div class="label-row">
        <label class="field-label" for={excludeId}>{t("rules.editor.exclude_label")}</label>
        <HelpPopover items={excludeHelpItems} />
      </div>
      <textarea
        id={excludeId}
        class="exclude"
        rows="3"
        placeholder={t("rules.editor.exclude_placeholder")}
        value={excludeText}
        oninput={(e) => onexclude((e.target as HTMLTextAreaElement).value)}></textarea>
    </div>
  {/if}
</div>

<style>
  .source-step {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .detected {
    display: flex;
    align-items: flex-end;
    flex-wrap: wrap;
    gap: var(--space-3);
  }

  .kind-select {
    width: 240px;
  }

  .detect-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    color: var(--dot-up);
    cursor: help;
  }

  .detect-icon.ok {
    color: var(--dot-ok);
  }

  .exclude-field {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .label-row {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .field-label {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    color: var(--text-muted);
  }

  .exclude {
    resize: vertical;
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    color: var(--ink);
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    outline: none;
  }

  .exclude:focus-visible {
    box-shadow: var(--focus-ring);
  }
</style>
