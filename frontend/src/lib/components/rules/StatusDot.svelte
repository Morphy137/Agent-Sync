<script lang="ts">
  import { ArrowDown, ArrowUp, Check, Minus, TriangleAlert } from "@lucide/svelte";
  import type { DotTone } from "./ruleUi";

  interface Props {
    tone: DotTone;
  }

  let { tone }: Props = $props();

  /** Each tone has its own shape, so the status never depends on color alone. */
  const GLYPHS = {
    ok: Check,
    down: ArrowDown,
    up: ArrowUp,
    conflict: TriangleAlert,
    idle: Minus,
  } as const;
  const GLYPH_SIZE = 14;
  const GLYPH_STROKE = 2.5;

  const Glyph = $derived(GLYPHS[tone]);
</script>

<span class="status-glyph dot-{tone}" aria-hidden="true">
  <Glyph size={GLYPH_SIZE} strokeWidth={GLYPH_STROKE} />
</span>

<style>
  .status-glyph {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: var(--card-zone-dot);
    height: var(--card-zone-dot);
  }

  .dot-ok {
    color: var(--dot-ok);
  }

  .dot-down {
    color: var(--dot-down);
  }

  .dot-up {
    color: var(--dot-up);
  }

  .dot-conflict {
    color: var(--dot-conflict);
  }

  .dot-idle {
    color: var(--dot-idle);
  }
</style>
