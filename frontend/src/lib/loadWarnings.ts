import type { service } from "../../wailsjs/go/models";
import { t } from "./i18n";
import { appState } from "./stores/appState.svelte";

/** Tells the user that a settings file was damaged and where its copy is. */
export function showLoadWarning(warning: service.LoadWarning) {
  const message = t(`load_warnings.${warning.code}`, { path: warning.path });
  const copy = warning.backup ? ` ${t("load_warnings.copy", { backup: warning.backup })}` : "";
  appState.addWarning(message + copy);
}
