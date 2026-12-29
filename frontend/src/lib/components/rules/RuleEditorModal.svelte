<script lang="ts">
  import { tick, untrack } from "svelte";
  import { ChevronLeft, ChevronRight } from "@lucide/svelte";
  import { rules } from "../../../../wailsjs/go/models";
  import { api, type RuleScope } from "../../api";
  import { appState } from "../../stores/appState.svelte";
  import { t } from "../../i18n";
  import Modal from "../Modal.svelte";
  import Button from "../Button.svelte";
  import HelpPopover, { type HelpCase } from "../HelpPopover.svelte";
  import DestinationStep from "./DestinationStep.svelte";
  import DiscardChangesDialog from "./DiscardChangesDialog.svelte";
  import OptionsStep from "./OptionsStep.svelte";
  import SourceStep from "./SourceStep.svelte";
  import StepIndicator from "./StepIndicator.svelte";
  import { categoryLabel } from "./categories";
  import {
    FIRST_STEP,
    LAST_STEP,
    STEPS,
    errorsForSteps,
    invalidSteps,
    stepErrors,
    stepIndex,
    type RuleStep,
  } from "./ruleSteps";
  import { focusFirstInvalid, focusStepHeading } from "./stepFocus";
  import {
    AUTO_KIND,
    KINDS,
    applySuggestion,
    baseName,
    buildRulePayload,
    draftFromDestination,
    emptyDestinationDraft,
    hasErrors,
    toLocationOptions,
    validateRuleForm,
    type ContentKind,
    type DestinationDraft,
    type DestinationMode,
    type LocationOption,
    type RuleForm,
  } from "./ruleUi";

  const hasRoot = $derived(Boolean(appState.config?.rootPath));

  let form = $state<RuleForm>(blankForm("local"));
  let step = $state<RuleStep>(FIRST_STEP);
  /** Index of the furthest step the user has reached; a new rule can only jump back to those. */
  let furthestStep = $state(0);
  /** Steps whose Next/Save failed: their errors show and update live. */
  let attemptedSteps = $state<RuleStep[]>([]);
  /** True once the user changed something; automatic detection does not count. */
  let dirty = $state(false);
  let confirmingDiscard = $state(false);
  let editorEl = $state<HTMLElement>();
  let locations = $state<LocationOption[]>([]);
  let categories = $state<rules.Category[]>([]);
  let categoryTouched = false;
  let detectionVersion = 0;
  /** Pseudo kind shown for multi-file selections. */
  const SELECTION_KIND = "files";
  let detectedKind = $state("");
  let suggestingKeys = $state<string[]>([]);
  let saving = $state(false);

  const isEdit = $derived(Boolean(appState.ruleEditor.rule?.id));
  const title = $derived(isEdit ? t("rules.editor.title_edit") : t("rules.editor.title_new"));
  const errors = $derived(errorsForSteps(validateRuleForm(form, hasRoot), attemptedSteps));
  const stepPosition = $derived(stepIndex(step));
  const canSaveHere = $derived(isEdit || step === LAST_STEP);
  const stepHelp = $derived<Record<RuleStep, { title: string; items: HelpCase[] }>>({
    source: {
      title: t("help.rule_editor.source_title"),
      items: [
        {
          label: t("help.rule_editor.source_repo_label"),
          description: t("help.rule_editor.source_repo_desc"),
        },
        {
          label: t("help.rule_editor.source_local_label"),
          description: t("help.rule_editor.source_local_desc"),
        },
        {
          label: t("help.rule_editor.source_sub_label"),
          description: t("help.rule_editor.source_sub_desc"),
        },
      ],
    },
    destination: {
      title: t("help.rule_editor.destination_title"),
      items: [
        {
          label: t("help.rule_editor.destination_location_label"),
          description: t("help.rule_editor.destination_location_desc"),
        },
        {
          label: t("help.rule_editor.destination_overwrite_label"),
          description: t("help.rule_editor.destination_overwrite_desc"),
        },
        {
          label: t("help.rule_editor.destination_transform_label"),
          description: t("help.rule_editor.destination_transform_desc"),
        },
      ],
    },
    options: {
      title: t("help.rule_editor.direction_title"),
      items: [
        {
          label: t("help.rule_editor.two_way_label"),
          description: t("help.rule_editor.two_way_desc"),
        },
        {
          label: t("help.rule_editor.one_way_label"),
          description: t("help.rule_editor.one_way_desc"),
        },
        {
          label: t("help.rule_editor.create_only_label"),
          description: t("help.rule_editor.create_only_desc"),
        },
        {
          label: t("help.rule_editor.read_only_label"),
          description: t("help.rule_editor.read_only_desc"),
        },
      ],
    },
  });
  const categoryOptions = $derived([
    { value: "uncategorized", label: t("rules.categories.uncategorized") },
    ...categories
      .filter(
        (category) =>
          category.id !== "uncategorized" &&
          (form.scope === "local" ||
            category.scope !== "local" ||
            ["skill", "mcp", "instructions"].includes(category.id))
      )
      .map((category) => ({ value: category.id, label: categoryLabel(category) })),
    ...(!categories.some((category) => category.id === form.categoryId) &&
    form.categoryId !== "uncategorized"
      ? [{ value: form.categoryId, label: form.categoryId }]
      : []),
  ]);

  function blankForm(scope: RuleScope): RuleForm {
    return {
      id: "",
      name: "",
      categoryId: "uncategorized",
      enabled: true,
      scope,
      source: null,
      kind: AUTO_KIND,
      sourceIsDir: false,
      excludeText: "",
      destinations: [emptyDestinationDraft()],
    };
  }

  function formFromRule(rule: rules.Rule, scope: RuleScope): RuleForm {
    return {
      id: rule.id ?? "",
      name: rule.name ?? "",
      categoryId: rule.categoryId || "uncategorized",
      enabled: rule.enabled ?? true,
      scope,
      source: rule.source ? rules.Source.createFrom(rule.source) : null,
      kind: (KINDS as readonly string[]).includes(rule.kind)
        ? (rule.kind as ContentKind)
        : AUTO_KIND,
      sourceIsDir: false,
      excludeText: (rule.exclude ?? []).join("\n"),
      destinations: (rule.destinations ?? []).map(draftFromDestination),
    };
  }

  // Reset the form every time the editor opens.
  $effect(() => {
    const editor = appState.ruleEditor;
    if (!editor.open) return;
    untrack(() => {
      const initial = editor.rule
        ? formFromRule(editor.rule, editor.scope)
        : { ...blankForm(editor.scope), source: editor.presetSource };
      if (initial.source?.origin === "subscription" && !editor.rule) initial.scope = "local";
      form = initial;
      step = FIRST_STEP;
      furthestStep = 0;
      attemptedSteps = [];
      dirty = false;
      confirmingDiscard = false;
      detectedKind = "";
      categoryTouched = Boolean(editor.rule);
      detectionVersion++;
      categories = [];
      void loadCategories();
      void loadLocations();
      if (form.source) void detectSource(form.source, !editor.rule);
    });
  });

  async function loadCategories() {
    try {
      categories = (await api.getRuleCategories()) ?? [];
    } catch (err) {
      appState.showError(err);
    }
  }

  async function loadLocations() {
    try {
      locations = toLocationOptions(await api.listLocations());
    } catch (err) {
      appState.showError(err);
    }
  }

  async function suggestCategory(source: rules.Source, version: number) {
    try {
      const suggestion = await api.suggestRuleCategory(source, form.kind);
      if (version === detectionVersion && !categoryTouched)
        form.categoryId = suggestion || "uncategorized";
    } catch (err) {
      if (version === detectionVersion) appState.showError(err);
    }
  }

  async function detectSource(source: rules.Source, isNewSource: boolean) {
    const version = ++detectionVersion;
    if (!categoryTouched) void suggestCategory(source, version);
    if (source.include?.length) {
      // A selection of files always lands in a folder; there is nothing more to detect.
      detectedKind = SELECTION_KIND;
      form.sourceIsDir = true;
      if (isNewSource && !form.name.trim()) {
        form.name = t(
          `rules.editor.selection_name_${source.include.length === 1 ? "one" : "other"}`,
          { count: source.include.length }
        );
      }
      return;
    }
    try {
      const info = await api.detectSource(source);
      if (version !== detectionVersion) return;
      detectedKind = info.kind;
      form.sourceIsDir = info.isDir;
      if (isNewSource && !form.name.trim()) {
        form.name = info.baseName || info.name || baseName(source.path);
      }
    } catch (err) {
      if (version !== detectionVersion) return;
      detectedKind = "";
      appState.showError(err);
    }
  }

  async function handleSourceChange(source: rules.Source) {
    dirty = true;
    form.source = source;
    if (source.origin === "local" || source.origin === "subscription") form.scope = "local";
    await detectSource(source, true);
    // Re-suggest destinations the user has not customized yet.
    for (const draft of form.destinations) {
      if (draft.location && !draft.touched) void suggestFor(draft.key, draft.location);
    }
  }

  function updateDraft(key: string, patch: Partial<DestinationDraft>) {
    form.destinations = form.destinations.map((d) => (d.key === key ? { ...d, ...patch } : d));
  }

  async function suggestFor(key: string, alias: string) {
    if (!form.source) return;
    suggestingKeys = [...suggestingKeys, key];
    try {
      const suggestion = await api.suggestPlacement(form.source, alias);
      form.destinations = form.destinations.map((d) =>
        d.key === key && !d.touched ? applySuggestion(d, suggestion) : d
      );
    } catch (err) {
      appState.showError(err);
    } finally {
      suggestingKeys = suggestingKeys.filter((k) => k !== key);
    }
  }

  function handleLocation(key: string, alias: string) {
    dirty = true;
    updateDraft(key, { location: alias, touched: false });
    void suggestFor(key, alias);
  }

  async function handleLocationCreated(key: string, alias: string) {
    await loadLocations();
    handleLocation(key, alias);
  }

  function handleDraftChange(key: string, patch: Partial<DestinationDraft>) {
    dirty = true;
    const editsPlacement = "path" in patch || "mode" in patch || "transform" in patch;
    updateDraft(key, editsPlacement ? { ...patch, touched: true } : patch);
  }

  function addDestination() {
    dirty = true;
    form.destinations = [...form.destinations, emptyDestinationDraft()];
  }

  function removeDestination(key: string) {
    dirty = true;
    form.destinations = form.destinations.filter((d) => d.key !== key);
  }

  /** Applies a user edit and remembers that there is something to lose. */
  function edit(apply: () => void) {
    dirty = true;
    apply();
  }

  function handleScope(scope: RuleScope) {
    edit(() => {
      form.scope = scope;
      const localOnly = categories.some(
        (category) =>
          category.id === form.categoryId &&
          category.scope === "local" &&
          !["skill", "mcp", "instructions"].includes(category.id)
      );
      if (scope === "repo" && localOnly) form.categoryId = "uncategorized";
    });
  }

  function handleKind(kind: string) {
    edit(() => {
      form.kind = kind as ContentKind;
      if (form.source && !categoryTouched) void detectSource(form.source, false);
    });
  }

  function close() {
    confirmingDiscard = false;
    dirty = false;
    appState.closeRuleEditor();
  }

  /** Escape, the X and the backdrop all land here: ask first when there are unsaved changes. */
  function requestClose() {
    if (saving) return;
    if (dirty) confirmingDiscard = true;
    else close();
  }

  const panel = (target: RuleStep) => editorEl?.querySelector(`[data-step="${target}"]`);

  async function goTo(target: RuleStep, focus: "heading" | "invalid" = "heading") {
    step = target;
    furthestStep = Math.max(furthestStep, stepIndex(target));
    await tick();
    if (focus === "invalid" && focusFirstInvalid(panel(target))) return;
    focusStepHeading(editorEl, target);
  }

  function reachable(target: RuleStep): boolean {
    return isEdit || stepIndex(target) <= furthestStep;
  }

  function markAttempted(steps: RuleStep[]) {
    attemptedSteps = [...new Set([...attemptedSteps, ...steps])];
  }

  function back() {
    void goTo(STEPS[stepPosition - 1]);
  }

  /** Next validates only its own step and stops on the first invalid field. */
  async function next() {
    if (hasErrors(stepErrors(validateRuleForm(form, hasRoot), step))) {
      markAttempted([step]);
      await tick();
      focusFirstInvalid(panel(step));
      return;
    }
    await goTo(STEPS[stepPosition + 1]);
  }

  async function save() {
    if (saving) return;
    const invalid = invalidSteps(validateRuleForm(form, hasRoot));
    if (invalid.length > 0) {
      markAttempted(invalid);
      await goTo(invalid.includes(step) ? step : invalid[0], "invalid");
      return;
    }
    saving = true;
    try {
      await api.saveRule(buildRulePayload(form), form.scope);
      appState.afterRuleChange();
      appState.addToast("success", t("rules.editor.saved"));
      close();
    } catch (err) {
      appState.showError(err);
    } finally {
      saving = false;
    }
  }

  function submit() {
    if (step === LAST_STEP) void save();
    else void next();
  }
</script>

<Modal open={appState.ruleEditor.open} size="lg" {title} onclose={requestClose}>
  <form
    class="editor"
    bind:this={editorEl}
    onsubmit={(e) => {
      e.preventDefault();
      submit();
    }}
  >
    <StepIndicator current={step} {reachable} onselect={(target) => void goTo(target)} />

    <div class="panels">
      {#each STEPS as id (id)}
        <section class="step" data-step={id} hidden={id !== step}>
          <header class="step-head">
            <h3 class="step-title" tabindex="-1" data-step-heading>
              {t("rules.editor.step_heading", {
                current: stepIndex(id) + 1,
                total: STEPS.length,
                title: t(`rules.editor.steps.${id}.title`),
              })}
            </h3>
            <HelpPopover title={stepHelp[id].title} items={stepHelp[id].items} />
          </header>

          {#if id === "source"}
            <SourceStep
              source={form.source}
              {hasRoot}
              sourceIsDir={form.sourceIsDir}
              kind={form.kind}
              {detectedKind}
              excludeText={form.excludeText}
              error={errors.source}
              onsource={handleSourceChange}
              onkind={handleKind}
              onexclude={(text) => edit(() => (form.excludeText = text))}
            />
          {:else if id === "destination"}
            <DestinationStep
              destinations={form.destinations}
              {locations}
              byDestination={errors.byDestination}
              error={errors.destinations}
              sourceIsDir={form.sourceIsDir}
              {suggestingKeys}
              onadd={addDestination}
              onremove={removeDestination}
              onchange={handleDraftChange}
              onlocation={handleLocation}
              onlocationcreated={handleLocationCreated}
            />
          {:else}
            <OptionsStep
              name={form.name}
              enabled={form.enabled}
              scope={form.scope}
              categoryId={form.categoryId}
              {categoryOptions}
              source={form.source}
              sourceIsDir={form.sourceIsDir}
              destinations={form.destinations}
              nameError={errors.name}
              scopeError={errors.scope}
              onname={(name) => edit(() => (form.name = name))}
              onenabled={(enabled) => edit(() => (form.enabled = enabled))}
              onscope={handleScope}
              oncategory={(categoryId) => edit(() => (form.categoryId = categoryId))}
              oncategorychoose={() => (categoryTouched = true)}
              ondirection={(key, mode: DestinationMode) => handleDraftChange(key, { mode })}
            />
          {/if}
        </section>
      {/each}
    </div>

    <footer class="editor-footer">
      <Button variant="ghost" size="sm" onclick={requestClose}>{t("common.cancel")}</Button>
      <div class="footer-actions">
        {#if stepPosition > 0}
          <Button variant="secondary" size="sm" onclick={back}>
            <ChevronLeft size={14} />
            <span>{t("rules.editor.back")}</span>
          </Button>
        {/if}
        {#if step !== LAST_STEP}
          <Button
            variant={canSaveHere ? "secondary" : "primary"}
            size="sm"
            onclick={() => void next()}
          >
            <span>{t("rules.editor.next")}</span>
            <ChevronRight size={14} />
          </Button>
        {/if}
        {#if canSaveHere}
          <Button variant="primary" size="sm" onclick={() => void save()} loading={saving}>
            {t("rules.editor.save")}
          </Button>
        {/if}
      </div>
    </footer>
  </form>
</Modal>

<DiscardChangesDialog
  open={confirmingDiscard && appState.ruleEditor.open}
  onkeep={() => (confirmingDiscard = false)}
  onconfirm={close}
/>

<style>
  .editor {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    height: 100%;
    min-height: 0;
  }

  .panels {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    /* keeps focus rings and sunken shadows of the fields from being clipped */
    padding: var(--space-1);
  }

  .step {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .step[hidden] {
    display: none;
  }

  .step-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .step-title {
    margin: 0;
    font-size: var(--text-md);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .step-title:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
    border-radius: var(--radius-xs);
  }

  .editor-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    padding-top: var(--space-3);
    border-top: 1px solid var(--hairline);
  }

  .footer-actions {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
</style>
