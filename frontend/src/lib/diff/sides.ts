import { t } from "../i18n";
import type { DiffSide, FileDiff, Side } from "./types";

const HOME_ALIAS = "home";
const THIS_PC = "this_pc";
const MAX_INLINE_NAME = 28;

export function otherSide(side: Side): Side {
  return side === "left" ? "right" : "left";
}

export function sideInfo(diff: FileDiff, side: Side): DiffSide {
  return side === "left" ? diff.leftSide : diff.rightSide;
}

function parentFolder(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean);
  return parts[parts.length - 2] ?? "";
}

/** The distinguishing part of a side's name: location, subscription, or folder when both are here. */
function detail(diff: FileDiff, side: Side): string {
  const info = sideInfo(diff, side);
  if (info.name === HOME_ALIAS && info.role === THIS_PC) return t("diff.home_folder");
  if (info.name) return info.name;
  const bothHere = info.role === THIS_PC && sideInfo(diff, otherSide(side)).role === THIS_PC;
  return bothHere ? parentFolder(info.path) : "";
}

/** Full name of a side, e.g. "This PC · Claude". */
export function sideName(diff: FileDiff, side: Side): string {
  const role = t(`diff.roles.${sideInfo(diff, side).role}`);
  const extra = detail(diff, side);
  return extra ? t("diff.role_with_name", { role, name: extra }) : role;
}

/** Short name of a side, for controls with little room. */
export function shortName(diff: FileDiff, side: Side): string {
  const info = sideInfo(diff, side);
  return (info.role === THIS_PC && detail(diff, side)) || t(`diff.roles.${info.role}`);
}

/** Name of a side inside a sentence. "of" and "to" carry the preposition the language needs. */
function inSentence(diff: FileDiff, side: Side, form: "of" | "to"): string {
  const info = sideInfo(diff, side);
  const extra = info.role === THIS_PC ? detail(diff, side) : "";
  if (!extra) return t(`diff.${form}.${info.role}`);
  const name = extra.length > MAX_INLINE_NAME ? `${extra.slice(0, MAX_INLINE_NAME - 1)}…` : extra;
  return t(`diff.${form}.named`, { name });
}

/** What keeping a side does, e.g. "Replace the file in Claude with the one from the repository". */
export function outcomeLabel(diff: FileDiff, keep: Side): string {
  const target = otherSide(keep);
  if (!sideInfo(diff, keep).exists) {
    return t("diff.outcome.delete", { target: inSentence(diff, target, "of") });
  }
  const source = inSentence(diff, keep, "of");
  if (!sideInfo(diff, target).exists) {
    return t("diff.outcome.create", { source, target: inSentence(diff, target, "to") });
  }
  return t("diff.outcome.replace", { source, target: inSentence(diff, target, "of") });
}

/** Where the merged text will be written. */
export function mergeLabel(diff: FileDiff, targets: Side[]): string {
  return targets.length > 1
    ? t("diff.outcome.merge_both")
    : t("diff.outcome.merge_one", { target: inSentence(diff, targets[0], "to") });
}

function plural(key: string, count: number): string {
  return t(`${key}_${count === 1 ? "one" : "other"}`, { count });
}

/** "2 lines will be removed and 2 added", for the file that will be written. */
export function lineChangeText(removed: number, added: number): string {
  if (removed && added) {
    return t("diff.preview.remove_and_add", {
      remove: plural("diff.preview.remove", removed),
      add: plural("diff.preview.and_add", added),
    });
  }
  if (removed) return plural("diff.preview.remove", removed);
  if (added) return plural("diff.preview.add", added);
  return t("diff.preview.same_text");
}

export interface SideBadge {
  id: "missing" | "deleted" | "empty" | "modified" | "newest" | "newer_date";
  tone: "ok" | "up" | "conflict" | "idle";
}

/** Gap under which two dates say nothing about which version is newer. */
const SAME_DATE_MS = 2000;

/**
 * The state badges of a side. Only the last sync can tell that a side is the newest; when it cannot
 * (both changed, or they were never synced) the later date is reported as just that: a later date.
 */
export function sideBadges(diff: FileDiff, side: Side): SideBadge[] {
  const info = sideInfo(diff, side);
  const other = sideInfo(diff, otherSide(side));
  const changedHere = diff.changed === side || diff.changed === "both";
  if (!info.exists) return [{ id: changedHere ? "deleted" : "missing", tone: "conflict" }];
  const badges: SideBadge[] = [];
  if (!diff.binary && diff[side] === "") badges.push({ id: "empty", tone: "idle" });
  if (changedHere) badges.push({ id: "modified", tone: "up" });
  if (diff.changed === side) badges.push({ id: "newest", tone: "ok" });
  else if (diff.changed === "both" || diff.changed === "unknown") {
    const gap = Date.parse(info.modTime) - Date.parse(other.modTime);
    if (other.exists && gap > SAME_DATE_MS) badges.push({ id: "newer_date", tone: "idle" });
  }
  return badges;
}

/** One sentence saying which side changed since the last sync. */
export function changeSummary(diff: FileDiff): string {
  switch (diff.changed) {
    case "left":
    case "right": {
      const key = sideInfo(diff, diff.changed).exists ? "one" : "deleted";
      return t(`diff.changed.${key}`, { name: sideName(diff, diff.changed) });
    }
    case "both":
    case "none":
      return t(`diff.changed.${diff.changed}`);
    default:
      return t("diff.changed.unknown");
  }
}

/** The side to preselect: the one that changed, when only one did. */
export function suggestedSide(diff: FileDiff, allowed: Side[]): Side {
  if (diff.changed === "right" && allowed.includes("right")) return "right";
  return allowed[0] ?? "right";
}
