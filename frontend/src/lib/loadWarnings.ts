import type { service } from "../../wailsjs/go/models";
import { formatDisplayPath } from "./formatPath";
import { t } from "./i18n";
import { appState } from "./stores/appState.svelte";

/** Tells the user that a settings file was damaged and where its copy is. */
export function showLoadWarning(warning: service.LoadWarning) {
  const message = t(`load_warnings.${warning.code}`, {
    path: formatDisplayPath(warning.path, appState.config),
  });
  const copy = warning.backup
    ? ` ${t("load_warnings.copy", { backup: formatDisplayPath(warning.backup, appState.config) })}`
    : "";
  appState.addWarning(message + copy);
}
