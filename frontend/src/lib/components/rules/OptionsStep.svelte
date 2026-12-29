<script lang="ts">
  import type { rules } from "../../../../wailsjs/go/models";
  import type { RuleScope } from "../../api";
  import { t } from "../../i18n";
  import Input from "../Input.svelte";
  import SegmentedControl from "../SegmentedControl.svelte";
  import Select from "../Select.svelte";
  import Switch from "../Switch.svelte";
  import HelpPopover, { type HelpCase } from "../HelpPopover.svelte";
  import DirectionPicker from "./DirectionPicker.svelte";
  import RuleSummary from "./RuleSummary.svelte";
  import { destinationLabel, type DestinationDraft, type DestinationMode } from "./ruleUi";

  interface Props {
    name: string;
    enabled: boolean;
    scope: RuleScope;
    categoryId: string;
    categoryOptions: { value: string; label: string }[];
    source: rules.Source | null;
    sourceIsDir: boolean;
    destinations: DestinationDraft[];
    /** Translation keys of the validation errors, if any. */
    nameError?: string;
    scopeError?: string;
    onname: (name: string) => void;
    onenabled: (enabled: boolean) => void;
    onscope: (scope: RuleScope) => void;
    oncategory: (categoryId: string) => void;
    oncategorychoose: () => void;
    ondirection: (key: string, mode: DestinationMode) => void;
  }

  let {
    name,
    enabled,
    scope,
    categoryId,
    categoryOptions,
    source,
    sourceIsDir,
    destinations,
    nameError,
    scopeError,
    onname,
    onenabled,
    onscope,
    oncategory,
    oncategorychoose,
    ondirection,
  }: Props = $props();

  const scopeOptions = $derived([
    { value: "repo", label: t("rules.scope.repo") },
    { value: "local", label: t("rules.scope.local") },
  ]);
  const categoryLabel = $derived(
    categoryOptions.find((option) => option.value === categoryId)?.label ?? categoryId
  );
  const directionTitleId = `direction-title-${Math.random().toString(36).slice(2, 8)}`;
  const directionHelpItems = $derived<HelpCase[]>([
    { label: t("help.rule_editor.two_way_label"), description: t("help.rule_editor.two_way_desc") },
    { label: t("help.rule_editor.one_way_label"), description: t("help.rule_editor.one_way_desc") },
    {
      label: t("help.rule_editor.create_only_label"),
      description: t("help.rule_editor.create_only_desc"),
    },
    {
      label: t("help.rule_editor.read_only_label"),
      description: t("help.rule_editor.read_only_desc"),
    },
  ]);
  const scopeHelpItems = $derived<HelpCase[]>([
    {
      label: t("help.rule_editor.scope_repo_label"),
      description: t("help.rule_editor.scope_repo_desc"),
    },
    {
      label: t("help.rule_editor.scope_local_label"),
      description: t("help.rule_editor.scope_local_desc"),
    },
  ]);
</script>

<div class="options-step">
  <section class="section" aria-labelledby={directionTitleId}>
    <div class="section-heading-row">
      <h4 id={directionTitleId} class="section-title">{t("rules.editor.direction_title")}</h4>
      <HelpPopover title={t("help.rule_editor.direction_title")} items={directionHelpItems} />
    </div>
    {#each destinations as draft, index (draft.key)}
      <DirectionPicker
        {draft}
        {index}
        sourceOrigin={source?.origin}
        {sourceIsDir}
        where={draft.location && draft.path.trim()
          ? destinationLabel({ location: draft.location, path: draft.path.trim() })
          : ""}
        onchange={(mode) => ondirection(draft.key, mode)}
      />
    {/each}
  </section>

  <section class="section">
    <div class="row">
      <div class="grow">
        <Input
          label={t("rules.editor.name_label")}
          value={name}
          placeholder={t("rules.editor.name_placeholder")}
          error={nameError ? t(nameError) : undefined}
          oninput={onname}
        />
      </div>
      <div class="enabled">
        <Switch checked={enabled} label={t("rules.editor.enabled_label")} onchange={onenabled} />
      </div>
    </div>

    <Select
      label={t("rules.editor.category_label")}
      value={categoryId}
      options={categoryOptions}
      onchoose={oncategorychoose}
      onchange={oncategory}
    />

    <div class="scope">
      <div class="scope-row">
        <SegmentedControl
          label={t("rules.editor.scope_label")}
          options={scopeOptions}
          value={scope}
          size="sm"
          error={scopeError ? t(scopeError) : undefined}
          onchange={(value) => onscope(value as RuleScope)}
        />
        <HelpPopover title={t("help.rule_editor.scope_title")} items={scopeHelpItems} align="end" />
      </div>
    </div>
  </section>

  <section class="section" aria-labelledby="rule-summary-title">
    <h4 id="rule-summary-title" class="section-title">{t("rules.editor.summary.title")}</h4>
    <RuleSummary {source} {sourceIsDir} {destinations} {scope} {enabled} {categoryLabel} />
  </section>
</div>

<style>
  .options-step {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .section-heading-row {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .section-title {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .row {
    display: flex;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: var(--space-4);
  }

  .grow {
    flex: 1 1 240px;
    min-width: 0;
  }

  .enabled {
    /* aligns the switch with the input box, below its label */
    padding-top: var(--space-6);
  }

  .scope {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .scope-row {
    display: flex;
    align-items: flex-end;
    gap: var(--space-2);
  }
</style>
