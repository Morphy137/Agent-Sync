<script lang="ts">
  import { onDestroy, untrack } from "svelte";
  import type { service } from "../../../wailsjs/go/models";
  import { api } from "../api";
  import { formatDisplayPath } from "../formatPath";
  import { appState } from "../stores/appState.svelte";
  import { describeError } from "../i18n/errors";
  import Modal from "./Modal.svelte";
  import Button from "./Button.svelte";
  import Switch from "./Switch.svelte";
  import Spinner from "./Spinner.svelte";
  import HelpPopover, { type HelpCase } from "./HelpPopover.svelte";
  import { t } from "../i18n";

  interface Props {
    open: boolean;
    onclose: () => void;
    oncomplete?: () => void;
    onreviewRules?: () => void;
    initialScan?: service.AgentScanResult | null;
  }
  let { open, onclose, oncomplete, onreviewRules, initialScan = null }: Props = $props();
  let scan = $state<service.AgentScanResult | null>(null);
  let selected = $state<string[]>([]);
  let installSkill = $state(true);
  let connectMCP = $state(true);
  let loading = $state(false);
  let applying = $state(false);
  let error = $state("");
  let result = $state<service.AgentSetupResult | null>(null);
  let wasOpen = false;
  let scanRequest = 0;

  onDestroy(() => {
    scanRequest++;
  });

  const candidates = $derived(scan?.candidates ?? []);
  const picked = $derived(candidates.filter((candidate) => selected.includes(candidate.id)));
  const canApply = $derived(
    !loading &&
      !applying &&
      picked.length > 0 &&
      (installSkill || connectMCP) &&
      (!installSkill || picked.every((candidate) => candidate.canInstallSkill)) &&
      (!connectMCP || (scan?.cliFound && picked.every((candidate) => candidate.canConnectMCP)))
  );
  const helpItems = $derived<HelpCase[]>([
    { label: t("help.agent_setup.detected_label"), description: t("help.agent_setup.detected_desc") },
    { label: t("help.agent_setup.skill_mcp_label"), description: t("help.agent_setup.skill_mcp_desc") },
    { label: t("help.agent_setup.rules_label"), description: t("help.agent_setup.rules_desc") },
    { label: t("help.agent_setup.safety_label"), description: t("help.agent_setup.safety_desc") },
    ...(scan && !scan.cliFound
      ? [{ label: t("help.agent_setup.cli_missing_label"), description: t("help.agent_setup.cli_missing_desc") }]
      : []),
  ]);

  $effect(() => {
    if (open && !wasOpen) {
      wasOpen = true;
      untrack(() => {
        scanRequest++;
        loading = false;
        selected = [];
        result = null;
        error = "";
        installSkill = true;
        connectMCP = true;
        scan = initialScan;
        if (!initialScan) void refresh();
      });
    } else if (!open) {
      wasOpen = false;
      scanRequest++;
    }
  });

  async function refresh() {
    const request = ++scanRequest;
    loading = true;
    error = "";
    try {
      const fresh = await api.scanAgents();
      if (request !== scanRequest) return;
      scan = fresh;
      selected = selected.filter((id) => fresh.candidates.some((candidate) => candidate.id === id));
    } catch (err) {
      if (request === scanRequest) error = describeError(err);
    } finally {
      if (request === scanRequest) loading = false;
    }
  }

  function toggle(id: string, checked: boolean) {
    selected = checked ? [...selected, id] : selected.filter((value) => value !== id);
  }

  async function apply() {
    if (!canApply) return;
    applying = true;
    error = "";
    try {
      result = await api.installAgentIntegrations({
        agentIds: selected,
        installSkill,
        connectMCP,
        confirm: true,
      });
      oncomplete?.();
    } catch (err) {
      error = describeError(err);
    } finally {
      applying = false;
    }
  }

  async function skip() {
    if (applying || loading) return;
    applying = true;
    error = "";
    try {
      await api.dismissAgentSetup();
      oncomplete?.();
      onclose();
    } catch (err) {
      error = describeError(err);
    } finally {
      applying = false;
    }
  }
</script>

<Modal
  {open}
  title={t("agent_setup.title")}
  onclose={() => {
    if (!applying) onclose();
  }}
>
  <div class="setup">
    <div class="setup-head">
      <p class="hint">{t("agent_setup.open_hint")}</p>
      <HelpPopover title={t("help.agent_setup.title")} items={helpItems} align="end" />
    </div>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    {#if result}
      <p role="status">{t("agent_setup.success", { count: result.installed?.length ?? 0 })}</p>
      {#if result.ruleIds?.length}
        <p>{t(`agent_setup.managed_rules_${result.ruleIds.length === 1 ? "one" : "other"}`, { count: result.ruleIds.length })}</p>
        {#if onreviewRules}
          <Button variant="primary" onclick={onreviewRules}>{t("agent_setup.view_rules")}</Button>
        {/if}
      {/if}
      {#each result.warnings ?? [] as warning, index (index)}<p class="hint">{warning}</p>{/each}
      <Button onclick={onclose}>{t("common.close")}</Button>
    {:else}
      {#if loading}
        <div class="busy"><Spinner size="sm" /><span>{t("agent_setup.scanning")}</span></div>
      {:else if !candidates.length}
        <p>{t("agent_setup.empty")}</p>
      {:else}
        <div class="candidates">
          {#each candidates as candidate (candidate.id)}
            <div class="candidate">
              <label class="candidate-label">
                <input
                  type="checkbox"
                  checked={selected.includes(candidate.id)}
                  disabled={applying}
                  onchange={(event) => toggle(candidate.id, event.currentTarget.checked)}
                />
                <span>{candidate.name}</span>
              </label>
              <p class="path" title={candidate.path}>
                {formatDisplayPath(candidate.path, appState.config)}
              </p>
              {#if candidate.configured}<p class="hint">{t("agent_setup.configured")}</p>{/if}
              {#if candidate.canInstallSkill}
                <p class="path" title={candidate.skillPath}>
                  {t("agent_setup.skill_target", {
                    path: formatDisplayPath(candidate.skillPath, appState.config),
                  })}
                </p>
              {:else}<p class="hint">{t("agent_setup.unsupported_skill")}</p>{/if}
              {#if candidate.canConnectMCP}
                <p class="path" title={candidate.mcpPath}>
                  {t("agent_setup.mcp_target", {
                    path: formatDisplayPath(candidate.mcpPath, appState.config),
                  })}
                </p>
              {:else}<p class="hint">{t("agent_setup.unsupported_mcp")}</p>{/if}
            </div>
          {/each}
        </div>
      {/if}
      <Switch
        checked={installSkill}
        label={t("agent_setup.install_skill")}
        disabled={applying}
        onchange={(checked) => (installSkill = checked)}
      />
      <Switch
        checked={connectMCP}
        label={t("agent_setup.connect_mcp")}
        disabled={applying}
        onchange={(checked) => (connectMCP = checked)}
      />
      {#if scan && !scan.cliFound}<p class="hint">{t("agent_setup.cli_missing")}</p>
      {:else if scan?.cliPath}<p class="path" title={scan.cliPath}>
          {t("agent_setup.cli_path", {
            path: formatDisplayPath(scan.cliPath, appState.config),
          })}
        </p>{/if}
      <footer>
        <Button variant="ghost" disabled={loading || applying} onclick={skip}
          >{t("agent_setup.skip")}</Button
        >
        <Button variant="secondary" disabled={loading || applying} onclick={refresh}
          >{t("agent_setup.rescan")}</Button
        >
        <Button variant="primary" disabled={!canApply} onclick={apply}>
          {applying ? t("agent_setup.applying") : t("agent_setup.apply")}
        </Button>
      </footer>
    {/if}
  </div>
</Modal>

<style>
  .setup {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  .setup-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }
  p {
    margin: 0;
    font-size: var(--text-sm);
  }
  .hint {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .error {
    color: var(--dot-conflict);
  }
  .busy {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .candidates {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }
  .candidate {
    padding: var(--space-3);
    border-radius: var(--radius-md);
    background: var(--surface-sunken);
  }
  .candidate-label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-weight: var(--weight-medium);
  }
  input {
    accent-color: var(--accent);
  }
  .path {
    margin-top: var(--space-1);
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    overflow-wrap: anywhere;
    color: var(--text-muted);
  }
  footer {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
