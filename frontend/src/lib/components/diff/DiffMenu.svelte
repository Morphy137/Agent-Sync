<script lang="ts">
  import { Ellipsis } from "@lucide/svelte";
  import { tick } from "svelte";
  import { t } from "../../i18n";
  import type { DiffMenuAction } from "../../diff/types";
  import Button from "../Button.svelte";
  import IconButton from "../IconButton.svelte";

  interface Props {
    actions: DiffMenuAction[];
    disabled?: boolean;
  }

  let { actions, disabled = false }: Props = $props();

  let open = $state(false);
  let confirming = $state<DiffMenuAction | null>(null);
  let root: HTMLElement;
  let panel = $state<HTMLElement>();

  async function focusPanel() {
    await tick();
    panel?.querySelector("button")?.focus();
  }

  function toggle() {
    if (open) return close();
    open = true;
    void focusPanel();
  }

  function ask(action: DiffMenuAction) {
    confirming = action;
    void focusPanel();
  }

  function close() {
    open = false;
    confirming = null;
    root.querySelector("button")?.focus();
  }

  function confirm() {
    const action = confirming;
    close();
    action?.onconfirm();
  }

  /** Escape closes the menu first; marking it handled keeps the dialog open. */
  function handleKeydown(event: KeyboardEvent) {
    if (event.key !== "Escape" || !open) return;
    event.preventDefault();
    close();
  }

  function handleFocusout(event: FocusEvent) {
    const next = event.relatedTarget;
    if (next instanceof Node && !root.contains(next)) {
      open = false;
      confirming = null;
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="menu" bind:this={root} onkeydown={handleKeydown} onfocusout={handleFocusout}>
  <IconButton label={t("diff.more_options")} ariaExpanded={open} {disabled} onclick={toggle}>
    <Ellipsis size={16} />
  </IconButton>
  {#if open}
    <div class="panel" role="group" aria-label={t("diff.more_options")} bind:this={panel}>
      {#if confirming}
        <p class="text" role="alert">{confirming.confirmText}</p>
        <div class="buttons">
          <Button size="sm" variant="ghost" onclick={close}>{t("common.cancel")}</Button>
          <Button size="sm" variant="primary" onclick={confirm}>{confirming.confirmLabel}</Button>
        </div>
      {:else}
        {#each actions as action (action.label)}
          <Button size="sm" variant="ghost" onclick={() => ask(action)}>{action.label}</Button>
        {/each}
      {/if}
    </div>
  {/if}
</div>

<style>
  .menu {
    position: relative;
    display: inline-flex;
  }

  .panel {
    position: absolute;
    left: 0;
    bottom: calc(100% + var(--space-1));
    z-index: 2;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    width: max-content;
    max-width: 340px;
    padding: var(--space-2);
    border-radius: var(--radius-md);
    background-color: var(--surface);
    box-shadow: var(--elev-3);
  }

  .text {
    margin: 0;
    padding: var(--space-1) var(--space-2);
    font-size: var(--text-xs);
    line-height: 1.5;
    color: var(--ink);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
