<script lang="ts">
  import { ChevronLeft, ChevronRight } from "@lucide/svelte";
  import { t } from "../../i18n";
  import type { DiffFileNavigation } from "../../diff/types";
  import IconButton from "../IconButton.svelte";

  interface Props {
    files: DiffFileNavigation;
    disabled?: boolean;
  }

  let { files, disabled = false }: Props = $props();
</script>

<div class="nav" role="group" aria-label={t("diff.nav.files")}>
  <IconButton
    label={t("diff.nav.previous_file")}
    disabled={disabled || files.position <= 1}
    onclick={files.onprevious}
  >
    <ChevronLeft size={16} />
  </IconButton>
  <span class="count" aria-live="polite">
    {t("diff.nav.file_position", { position: files.position, total: files.total })}
  </span>
  <IconButton
    label={t("diff.nav.next_file")}
    disabled={disabled || files.position >= files.total}
    onclick={files.onnext}
  >
    <ChevronRight size={16} />
  </IconButton>
</div>

<style>
  .nav {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: var(--space-1);
  }

  .count {
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
    white-space: nowrap;
  }
</style>
