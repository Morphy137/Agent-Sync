<script lang="ts">
  import { Check } from "@lucide/svelte";
  import { t } from "../../i18n";
  import { STEPS, stepIndex, type RuleStep } from "./ruleSteps";

  interface Props {
    current: RuleStep;
    /** Whether the user may jump to this step right now. */
    reachable: (step: RuleStep) => boolean;
    onselect: (step: RuleStep) => void;
  }

  let { current, reachable, onselect }: Props = $props();
</script>

<nav aria-label={t("rules.editor.steps_label")}>
  <ol class="steps">
    {#each STEPS as step, index (step)}
      {@const done = index < stepIndex(current)}
      <li class="step" class:active={step === current} class:done>
        <button
          type="button"
          class="step-button"
          aria-current={step === current ? "step" : undefined}
          disabled={!reachable(step)}
          onclick={() => onselect(step)}
        >
          <span class="badge" aria-hidden="true">
            {#if done}<Check size={12} />{:else}{index + 1}{/if}
          </span>
          <span class="label">{t(`rules.editor.steps.${step}.label`)}</span>
          {#if done}<span class="sr-only">{t("rules.editor.step_done")}</span>{/if}
        </button>
      </li>
    {/each}
  </ol>
</nav>

<style>
  .steps {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .step {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .step + .step::before {
    content: "";
    width: var(--space-6);
    height: 1px;
    flex-shrink: 0;
    background-color: var(--hairline);
  }

  .step-button {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-1) var(--space-2);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    color: var(--text-muted);
    font-family: var(--font-sans);
    font-size: var(--text-sm);
    font-weight: var(--weight-medium);
    cursor: pointer;
    transition:
      color var(--duration-fast) var(--easing-out),
      transform var(--duration-fast) var(--easing-out);
  }

  .step-button:not(:disabled):active {
    transform: scale(0.97);
  }

  .step-button:disabled {
    cursor: default;
  }

  .step-button:not(:disabled):hover {
    color: var(--ink);
  }

  .step-button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .active .step-button {
    color: var(--ink);
    font-weight: var(--weight-semibold);
  }

  .badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 22px;
    height: 22px;
    flex-shrink: 0;
    border-radius: 50%;
    background-color: var(--surface-sunken);
    box-shadow: var(--sunken);
    font-size: var(--text-xs);
    font-weight: var(--weight-semibold);
  }

  .active .badge {
    background-color: var(--accent);
    box-shadow: none;
    color: var(--accent-contrast);
  }

  .done .badge {
    color: var(--dot-ok);
  }

  .label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    margin: -1px;
    padding: 0;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
    border: 0;
  }

  @media (prefers-reduced-motion: reduce) {
    .step-button,
    .step-button:not(:disabled):active {
      transition: none;
      transform: none;
    }
  }
</style>
