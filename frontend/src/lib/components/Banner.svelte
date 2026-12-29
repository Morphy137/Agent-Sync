<script lang="ts">
  import { AlertCircle, Check, Info, TriangleAlert } from "@lucide/svelte";
  import Button from "./Button.svelte";

  interface Props {
    variant?: "info" | "warning" | "danger" | "success";
    title: string;
    message: string;
    actionLabel?: string;
    onaction?: () => void;
  }

  let { variant = "info", title, message, actionLabel, onaction }: Props = $props();

  const ICONS = {
    info: Info,
    warning: TriangleAlert,
    danger: AlertCircle,
    success: Check,
  } as const;

  const VariantIcon = $derived(ICONS[variant]);
</script>

<div class="banner" role="alert">
  <span class="banner-icon tone-{variant}" aria-hidden="true">
    <VariantIcon size={15} />
  </span>

  <div class="content">
    <span class="title">{title}</span>
    <span class="message">{message}</span>
  </div>

  {#if actionLabel && onaction}
    <div class="action">
      <Button size="sm" variant="secondary" onclick={onaction}>
        {actionLabel}
      </Button>
    </div>
  {/if}
</div>

<style>
  .banner {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-lg);
    background-color: var(--surface);
    box-shadow: var(--elev-1);
    color: var(--ink);
    font-size: var(--text-xs);
  }

  .banner-icon {
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
  }

  .tone-info {
    color: var(--dot-down);
  }

  .tone-warning {
    color: var(--dot-up);
  }

  .tone-danger {
    color: var(--danger-text);
  }

  .tone-success {
    color: var(--dot-ok);
  }

  .content {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .title {
    font-weight: var(--weight-semibold);
    color: var(--ink);
  }

  .message {
    color: var(--text-muted);
  }

  .action {
    flex-shrink: 0;
  }
</style>
