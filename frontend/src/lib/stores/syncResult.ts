import type { orchestrator } from "../../../wailsjs/go/models";

export interface SyncOutcome {
  /** Files copied in any direction (repository, rules and captured changes). */
  synced: number;
  /** Items left untouched that need the user's review. */
  skipped: number;
}

export function summarizeSyncResult(
  result: Partial<orchestrator.SyncResult> | null | undefined
): SyncOutcome {
  const synced =
    (result?.pulled ?? 0) +
    (result?.pushed ?? 0) +
    (result?.rulesWritten ?? 0) +
    (result?.rulesCaptured ?? 0);
  return { synced, skipped: result?.rulesSkipped ?? 0 };
}
