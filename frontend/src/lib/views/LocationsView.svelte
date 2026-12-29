<script lang="ts">
  import ViewHeader from "../components/ViewHeader.svelte";
  import HelpPopover, { type HelpCase } from "../components/HelpPopover.svelte";
  import { untrack } from "svelte";
  import { FolderOpen, Pencil, Trash2, FileCog, ScanSearch, TriangleAlert } from "@lucide/svelte";
  import type { service } from "../../../wailsjs/go/models";
  import { api } from "../api";
  import { appState } from "../stores/appState.svelte";
  import { formatPath } from "../formatPath";
  import { t } from "../i18n";
  import Button from "../components/Button.svelte";
  import IconButton from "../components/IconButton.svelte";
  import MiddleEllipsis from "../components/MiddleEllipsis.svelte";
  import Modal from "../components/Modal.svelte";
  import Spinner from "../components/Spinner.svelte";
  import LocationForm from "../components/rules/LocationForm.svelte";
  import "../components/cardZones.css";

  let locations = $state<service.LocationInfo[]>([]);
  let loading = $state(true);
  let editing = $state<{ alias: string; path: string; locked: boolean } | null>(null);
  let removing = $state<service.LocationInfo | null>(null);

  const mapped = $derived(locations.filter((l) => l.path));
  const unmapped = $derived(locations.filter((l) => !l.path));
  const homePath = $derived(
    locations.find((l) => l.alias === "home")?.path ??
      appState.config?.locations?.find((l) => l.alias === "home")?.path
  );
  const summary = $derived(
    unmapped.length > 0
      ? t(`locations.unmapped_count_${unmapped.length === 1 ? "one" : "other"}`, {
          count: unmapped.length,
        })
      : undefined
  );
  const helpItems = $derived<HelpCase[]>([
    { label: t("help.locations.builtin_label"), description: t("help.locations.builtin_desc") },
    { label: t("help.locations.detected_label"), description: t("help.locations.detected_desc") },
    { label: t("help.locations.custom_label"), description: t("help.locations.custom_desc") },
    { label: t("help.locations.unmapped_label"), description: t("help.locations.unmapped_desc") },
  ]);
  const agentHelpItems = $derived<HelpCase[]>([
    {
      label: t("help.locations.agents_scan_label"),
      description: t("help.locations.agents_scan_desc"),
    },
    {
      label: t("help.locations.agents_install_label"),
      description: t("help.locations.agents_install_desc"),
    },
  ]);

  $effect(() => {
    void appState.rulesVersion;
    untrack(() => void load());
  });

  async function load() {
    try {
      locations = await api.listLocations();
    } catch (err) {
      appState.showError(err);
    } finally {
      loading = false;
    }
  }

  function startAdd() {
    editing = { alias: "", path: "", locked: false };
  }

  function scanAgents() {
    appState.openAgentSetup();
  }

  function startEdit(loc: service.LocationInfo) {
    editing = { alias: loc.alias, path: loc.path, locked: true };
  }

  async function confirmRemove() {
    if (!removing) return;
    try {
      await api.removeLocation(removing.alias);
      appState.addToast("success", t("locations.toast.removed", { alias: removing.alias }));
      removing = null;
      appState.bumpRules();
    } catch (err) {
      appState.showError(err);
    }
  }

  async function openFolder(path: string) {
    try {
      await api.openPath(path);
    } catch (err) {
      appState.showError(err);
    }
  }

  function tagLabels(loc: service.LocationInfo): string[] {
    return [
      ...(loc.builtin ? [t("locations.builtin")] : []),
      ...(loc.profileLabel ? [t("locations.detected", { label: loc.profileLabel })] : []),
      ...(loc.exists ? [] : [t("locations.missing")]),
    ];
  }

  async function openRecognizers() {
    try {
      const path = await api.getRecognizersPath();
      await api.openPath(path);
    } catch (err) {
      appState.showError(err);
    }
  }
</script>

<section class="view">
  <ViewHeader
    title={t("locations.title")}
    {summary}
    helpTitle={t("help.locations.title")}
    {helpItems}
    primaryLabel={t("locations.add")}
    onprimary={startAdd}
  >
    {#snippet actions()}
      <IconButton label={t("locations.recognizers_open")} onclick={openRecognizers}>
        <FileCog size={16} />
      </IconButton>
    {/snippet}
  </ViewHeader>

  <section class="card integrations" aria-labelledby="agent-integrations-title">
    <div class="row-title">
      <ScanSearch size={16} aria-hidden="true" />
      <h3 id="agent-integrations-title" class="card-title">{t("locations.agents_title")}</h3>
      <HelpPopover title={t("help.locations.agents_title")} items={agentHelpItems} />
    </div>
    <div>
      <Button variant="secondary" size="sm" onclick={scanAgents}>
        <ScanSearch size={16} aria-hidden="true" />
        {t("locations.scan_agents")}
      </Button>
    </div>
  </section>

  {#if loading}
    <div class="loading"><Spinner size="sm" /></div>
  {:else}
    {#if unmapped.length > 0}
      <div class="unmapped">
        <div class="row-title warning-title">
          <TriangleAlert size={15} aria-hidden="true" />
          <h3 class="card-title">{t("locations.unmapped_title")}</h3>
        </div>
        <ul class="list">
          {#each unmapped as loc (loc.alias)}
            <li class="row row-unmapped">
              <span class="alias" title={loc.alias}>{loc.alias}</span>
              <span class="hint usage"
                >{t(`locations.used_by_${loc.ruleCount === 1 ? "one" : "other"}`, {
                  count: loc.ruleCount,
                })}</span
              >
              <div class="map-action">
                <Button
                  variant="secondary"
                  size="sm"
                  onclick={() => (editing = { alias: loc.alias, path: "", locked: true })}
                >
                  {t("locations.map_folder")}
                </Button>
              </div>
            </li>
          {/each}
        </ul>
      </div>
    {/if}

    <ul class="list card">
      {#each mapped as loc (loc.alias)}
        <li class="row">
          <span class="alias" title={loc.alias}>{loc.alias}</span>
          <span class="path"><MiddleEllipsis text={formatPath(loc.path, { home: homePath })} title={loc.path} /></span>
          <div class="tags" title={tagLabels(loc).join(" · ")}>
            {#if loc.builtin}
              <span class="status-text status-muted">{t("locations.builtin")}</span>
            {/if}
            {#if loc.profileLabel}
              <span class="status-text status-ok">
                {t("locations.detected", { label: loc.profileLabel })}
              </span>
            {/if}
            {#if !loc.exists}
              <span class="status-text status-danger">{t("locations.missing")}</span>
            {/if}
          </div>
          <span class="hint usage"
            >{t(`locations.used_by_${loc.ruleCount === 1 ? "one" : "other"}`, {
              count: loc.ruleCount,
            })}</span
          >
          <div class="row-actions">
            <IconButton label={t("locations.open")} onclick={() => openFolder(loc.path)}>
              <FolderOpen size={16} />
            </IconButton>
            {#if !loc.builtin}
              <IconButton label={t("locations.edit")} onclick={() => startEdit(loc)}>
                <Pencil size={16} />
              </IconButton>
            {:else}
              <span class="action-slot" aria-hidden="true"></span>
            {/if}
            <IconButton label={t("locations.remove")} onclick={() => (removing = loc)}>
              <Trash2 size={16} />
            </IconButton>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<Modal
  open={editing !== null}
  title={editing?.locked
    ? t("locations.edit_title", { alias: editing.alias })
    : t("locations.add_title")}
  onclose={() => (editing = null)}
>
  {#if editing}
    <LocationForm
      initialAlias={editing.alias}
      initialPath={editing.path}
      aliasLocked={editing.locked}
      oncancel={() => (editing = null)}
      onsaved={() => (editing = null)}
    />
  {/if}
</Modal>

<Modal
  open={removing !== null}
  title={t("locations.remove_title", { alias: removing?.alias ?? "" })}
  onclose={() => (removing = null)}
>
  <div class="confirm">
    <p class="hint">
      {removing && removing.ruleCount > 0
        ? t(`locations.remove_used_${removing.ruleCount === 1 ? "one" : "other"}`, {
            count: removing.ruleCount,
          })
        : t("locations.remove_desc")}
    </p>
    <div class="row-actions end">
      <Button variant="ghost" size="sm" onclick={() => (removing = null)}>
        {t("common.cancel")}
      </Button>
      <Button variant="danger" size="sm" onclick={confirmRemove}>{t("locations.remove")}</Button>
    </div>
  </div>
</Modal>

<style>
  .view {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .loading {
    display: flex;
    justify-content: center;
    padding: var(--space-6);
  }

  .card,
  .unmapped {
    background-color: var(--surface);
    border-radius: var(--radius-lg);
    box-shadow: var(--elev-1);
    padding: var(--space-3) var(--space-5);
  }

  .unmapped {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .warning-title {
    color: var(--warning);
  }

  .warning-title .card-title {
    color: var(--warning);
  }

  .list {
    list-style: none;
    margin: 0;
    display: flex;
    flex-direction: column;
  }

  .unmapped .list {
    padding: 0;
  }

  /*
   * One line per row on shared tracks, so alias, path, tags, usage and actions line up from row to row.
   * The path takes the flexible space and is cut in the middle when it does not fit.
   */
  .list {
    container-type: inline-size;
  }

  .row {
    display: grid;
    grid-template-columns:
      var(--card-zone-alias)
      minmax(0, 1fr)
      var(--card-zone-tags)
      var(--card-zone-usage)
      calc(3 * var(--card-zone-icon) + 2 * var(--space-1));
    grid-template-areas: "alias path tags usage actions";
    align-items: center;
    column-gap: var(--space-3);
    min-height: var(--card-zone-row);
  }

  .row-unmapped {
    grid-template-columns: var(--card-zone-alias) minmax(0, 1fr) var(--card-zone-usage) var(
        --card-zone-action
      );
    grid-template-areas: "alias . usage map";
  }

  @container (max-width: 900px) {
    .row {
      grid-template-columns:
        var(--card-zone-alias-compact)
        minmax(0, 1fr)
        var(--card-zone-tags-compact)
        var(--card-zone-usage-compact)
        calc(3 * var(--card-zone-icon) + 2 * var(--space-1));
    }
  }

  .row + .row {
    border-top: 1px solid var(--hairline);
  }

  .row-title {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
    color: var(--ink);
  }

  .alias {
    grid-area: alias;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: var(--weight-semibold);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .tags {
    grid-area: tags;
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    column-gap: var(--space-2);
    row-gap: 2px;
    min-width: 0;
    max-width: 100%;
    overflow: hidden;
  }

  .status-text {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    min-width: 0;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status-muted {
    color: var(--text-muted);
  }

  .status-ok {
    color: var(--success);
  }

  .status-danger {
    color: var(--danger);
  }

  .usage {
    grid-area: usage;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .path {
    display: block;
    grid-area: path;
    min-width: 0;
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .map-action {
    grid-area: map;
    display: flex;
    justify-content: flex-end;
  }

  .row-actions {
    grid-area: actions;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-1);
  }

  .row-actions.end {
    gap: var(--space-2);
  }

  .action-slot {
    width: var(--card-zone-icon);
    height: var(--card-zone-icon);
    flex-shrink: 0;
  }

  .card-title {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .hint {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }

  .integrations {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .confirm {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
</style>
