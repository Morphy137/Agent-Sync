<script lang="ts">
  import { ArrowDown, ArrowUp } from "@lucide/svelte";
  import { t } from "../../i18n";
  import IconButton from "../IconButton.svelte";
  import SegmentedControl from "../SegmentedControl.svelte";

  interface Props {
    changes: number;
    /** Open change, from 0; -1 before the first jump. */
    current: number;
    stacked: boolean;
    onjump: (step: number) => void;
    onlayout: (stacked: boolean) => void;
  }

  const SPLIT = "split";
  const STACKED = "stacked";

  let { changes, current, stacked, onjump, onlayout }: Props = $props();
</script>

{#if changes > 0}
  <div class="toolbar">
    <div class="nav" role="group" aria-label={t("diff.nav.changes")}>
      <IconButton
        label={t("diff.nav.previous_change")}
        disabled={current <= 0}
        onclick={() => onjump(-1)}
      >
        <ArrowUp size={16} />
      </IconButton>
      <span class="count" aria-live="polite">
        {current < 0
          ? t(`diff.nav.change_count_${changes === 1 ? "one" : "other"}`, { count: changes })
          : t("diff.change_position", { position: current + 1, total: changes })}
      </span>
      <IconButton
        label={t("diff.nav.next_change")}
        disabled={current >= changes - 1}
        onclick={() => onjump(1)}
      >
        <ArrowDown size={16} />
      </IconButton>
    </div>
    <div class="layout">
      <SegmentedControl
        size="sm"
        ariaLabel={t("diff.layout.label")}
        options={[
          { value: SPLIT, label: t("diff.layout.split") },
          { value: STACKED, label: t("diff.layout.stacked") },
        ]}
        value={stacked ? STACKED : SPLIT}
        onchange={(value) => onlayout(value === STACKED)}
      />
    </div>
  </div>
{/if}

<style>
  .toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-4);
  }

  .nav {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .count {
    font-size: var(--text-xs);
    color: var(--text-muted);
    white-space: nowrap;
  }

  .layout {
    width: 220px;
    margin-left: auto;
  }

  /* too narrow for two columns: the choice would have no effect */
  @container diff (max-width: 599px) {
    .layout {
      display: none;
    }
  }
</style>
