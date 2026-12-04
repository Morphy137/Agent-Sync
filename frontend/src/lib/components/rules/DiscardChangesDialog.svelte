<script lang="ts">
  import { tick } from "svelte";
  import { t } from "../../i18n";
  import Button from "../Button.svelte";
  import Modal from "../Modal.svelte";

  interface Props {
    open: boolean;
    /** Keep editing: dismisses the question (Escape, X and the backdrop do the same). */
    onkeep: () => void;
    onconfirm: () => void;
  }

  let { open, onkeep, onconfirm }: Props = $props();

  let keepWrapper = $state<HTMLElement | undefined>();

  // Land on the safe choice so Enter never discards by accident.
  $effect(() => {
    if (open) void tick().then(() => keepWrapper?.querySelector("button")?.focus());
  });
</script>

<Modal {open} title={t("rules.editor.discard_title")} onclose={onkeep}>
  <p class="message">{t("rules.editor.discard_message")}</p>
  <div class="actions">
    <span bind:this={keepWrapper}>
      <Button variant="primary" size="sm" onclick={onkeep}>{t("rules.editor.discard_keep")}</Button>
    </span>
    <Button variant="secondary" size="sm" onclick={onconfirm}>
      {t("rules.editor.discard_confirm")}
    </Button>
  </div>
</Modal>

<style>
  .message {
    margin: 0 0 var(--space-5);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
