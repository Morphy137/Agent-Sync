import type { rulesync } from "../../wailsjs/go/models";
import { formatDisplayPath } from "./formatPath";
import { describeError } from "./i18n/errors";
import { t } from "./i18n";
import { appState } from "./stores/appState.svelte";

/** Warns about the destinations a sync could not write; the others were still synced. */
export function warnSyncFailures(failures: rulesync.DestinationError[] | null | undefined) {
  if (!failures?.length) return;
  const details = failures
    .map((failure) =>
      t("sync_failures.item", {
        name: failure.ruleName,
        path: formatDisplayPath(failure.path, appState.config),
        reason: describeError(`[${failure.code}] {}`),
      })
    )
    .join("; ");
  appState.addWarning(t("sync_failures.summary", { details }));
}
