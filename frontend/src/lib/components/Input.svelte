<script lang="ts">
  interface Props {
    value?: string | number;
    label?: string;
    placeholder?: string;
    type?: string;
    disabled?: boolean;
    /** Persistent help text, linked to the field with aria-describedby. */
    hint?: string;
    /** Validation message: marks the field invalid and is announced. */
    error?: string;
    oninput?: (val: string) => void;
  }

  let {
    value = "",
    label,
    placeholder = "",
    type = "text",
    disabled = false,
    hint,
    error,
    oninput,
  }: Props = $props();

  const inputId = $derived(`input-${Math.random().toString(36).slice(2, 8)}`);
  const hintId = $derived(`${inputId}-hint`);
  const errorId = $derived(`${inputId}-error`);
  const describedBy = $derived(
    [hint ? hintId : "", error ? errorId : ""].filter(Boolean).join(" ") || undefined
  );
</script>

<div class="input-group">
  {#if label}
    <label class="input-label" for={inputId}>{label}</label>
  {/if}
  <input
    id={inputId}
    class="text-input"
    class:invalid={Boolean(error)}
    {type}
    {value}
    {placeholder}
    {disabled}
    aria-invalid={error ? true : undefined}
    aria-describedby={describedBy}
    oninput={(e) => oninput?.((e.target as HTMLInputElement).value)}
  />
  {#if hint}
    <p id={hintId} class="input-hint">{hint}</p>
  {/if}
  {#if error}
    <p id={errorId} class="input-error" role="alert">{error}</p>
  {/if}
</div>

<style>
  .input-group {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    width: 100%;
  }

  .input-label {
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    color: var(--text-muted);
  }

  .text-input {
    height: 36px;
    padding: 0 var(--space-3);
    border-radius: var(--radius-md);
    border: none;
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    color: var(--ink);
    font-family: var(--font-sans);
    font-size: var(--text-sm);
    outline: none;
    transition: box-shadow var(--duration-fast) var(--easing-out);
  }

  .text-input::placeholder {
    color: var(--text-subtle);
  }

  .text-input:focus {
    box-shadow: var(--focus-ring);
  }

  .text-input.invalid {
    box-shadow: 0 0 0 1px var(--dot-conflict);
  }

  .text-input.invalid:focus {
    box-shadow: var(--focus-ring);
  }

  .input-hint,
  .input-error {
    margin: 0;
    font-size: var(--text-xs);
  }

  .input-hint {
    color: var(--text-subtle);
  }

  .input-error {
    color: var(--dot-conflict);
  }

  .text-input:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
