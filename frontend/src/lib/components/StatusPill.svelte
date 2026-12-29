<script lang="ts">
  interface Props {
    status: string;
    text: string;
  }

  let { status, text }: Props = $props();

  const toneClass = $derived.by(() => {
    switch (status) {
      case "in_sync":
      case "ok":
        return "tone-nominal";
      case "source_changed":
      case "new_in_source":
      case "target_missing":
      case "down":
        return "tone-info";
      case "target_changed":
      case "untracked_diff":
      case "up":
        return "tone-warning";
      case "conflict":
      case "unreadable":
        return "tone-danger";
      default:
        return "tone-nominal";
    }
  });
</script>

<span class="status-pill {toneClass}">{text}</span>

<style>
  .status-pill {
    display: inline-flex;
    align-items: center;
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    user-select: none;
    line-height: 1.3;
    white-space: nowrap;
  }

  .tone-nominal {
    color: var(--text-muted);
  }

  .tone-info {
    color: color-mix(in srgb, var(--dot-down) 65%, var(--ink));
  }

  .tone-warning {
    color: color-mix(in srgb, var(--dot-up) 65%, var(--ink));
  }

  .tone-danger {
    color: var(--danger-text);
  }
</style>
