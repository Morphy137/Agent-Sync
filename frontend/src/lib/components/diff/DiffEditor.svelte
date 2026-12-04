<script lang="ts">
  import { untrack } from "svelte";
  import { t } from "../../i18n";
  import Button from "../Button.svelte";

  interface Props {
    initial: string;
    saveLabel: string;
    busy: boolean;
    onsave: (content: string) => void;
    oncancel: () => void;
  }

  const CRLF = "\r\n";

  let { initial, saveLabel, busy, onsave, oncancel }: Props = $props();

  const uid = $props.id();
  // A textarea always reads back "\n", so the original line endings are restored on save.
  const usesCrlf = untrack(() => initial.includes(CRLF));
  let content = $state(untrack(() => initial.replaceAll(CRLF, "\n")));

  function save() {
    onsave(usesCrlf ? content.replaceAll("\n", CRLF) : content);
  }
</script>

<label class="edit-label" for="{uid}-edit">{t("diff.edit_label")}</label>
<textarea id="{uid}-edit" class="edit-area" bind:value={content} spellcheck="false"></textarea>
<footer class="actions">
  <Button variant="ghost" size="sm" disabled={busy} onclick={oncancel}>
    {t("diff.edit_cancel")}
  </Button>
  <Button variant="primary" size="sm" loading={busy} onclick={save}>{saveLabel}</Button>
</footer>

<style>
  .edit-label {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    color: var(--text-muted);
  }

  .edit-area {
    flex: 1 1 auto;
    min-height: 200px;
    resize: none;
    padding: var(--space-3);
    border: none;
    border-radius: var(--radius-md);
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    color: var(--ink);
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    line-height: 20px;
    outline: none;
  }

  .edit-area:focus-visible {
    box-shadow: var(--focus-ring);
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
</style>
