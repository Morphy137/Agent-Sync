import { parseError } from "../api";
import { getDictionary, t } from "./index";

const ERROR_NAMESPACES = ["errors", "remote.errors"] as const;

/** Turns a backend error ("[code] {params}") into a translated, user-facing sentence. */
export function describeError(err: unknown): string {
  const parsed = parseError(err);
  if (parsed.code === "unknown") return parsed.message || t("errors.unknown");
  if (parsed.code === "agent_setup_failed" && parsed.params?.reason) {
    const key = `agent_setup.errors.${parsed.params.reason}`;
    if (typeof getDictionary("en").agent_setup?.errors?.[parsed.params.reason] === "string") {
      return t(key, parsed.params);
    }
  }
  for (const namespace of ERROR_NAMESPACES) {
    const key = `${namespace}.${parsed.code}`;
    const translated = t(key, parsed.params);
    if (translated !== key) return translated;
  }
  return t("errors.unknown");
}
