<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    tone?: "neutral" | "info" | "warning" | "danger" | "success" | "accent";
    mono?: boolean;
    title?: string;
    /** Text-only badge that shrinks with its cell and ends in an ellipsis instead of overflowing. */
    truncate?: boolean;
    children?: Snippet;
  }

  let { tone = "neutral", mono = false, title, truncate = false, children }: Props = $props();
</script>

<span class="badge tone-{tone}" class:mono class:truncate {title}>
  {@render children?.()}
</span>

<style>
  .badge {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    line-height: 1.3;
    white-space: nowrap;
    color: var(--text-muted);
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .mono {
    font-family: var(--font-mono);
  }

  .truncate {
    display: block;
    min-width: 0;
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

  .tone-success {
    color: color-mix(in srgb, var(--dot-ok) 65%, var(--ink));
  }

  .tone-accent {
    color: var(--ink);
  }
</style>
