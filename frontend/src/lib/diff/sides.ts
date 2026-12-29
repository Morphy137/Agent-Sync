import { t } from "../i18n";
import type { Choice, DiffSide, FileDiff, Side } from "./types";

const HOME_ALIAS = "home";
const THIS_PC = "this_pc";
const MAX_INLINE_NAME = 28;
const REPO_ROLE = "repository";
const SERVER_ROLE = "server";

export type TemporalRole =
  | "new"
  | "previous"
  | "newer"
  | "older"
  | "current"
  | "incoming"
  | "other"
  | "deleted"
  | "missing";

export type TemporalTone = "ok" | "info" | "danger" | "muted";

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

/**
 * Name of a side inside a sentence. "of" and "to" carry the preposition the language needs; "poss"
 * is the owner of something ("this PC's" in English, "de este PC" in Spanish).
 */
export function inSentence(diff: FileDiff, side: Side, form: "of" | "to" | "poss"): string {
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

export interface SideBadge {
  id: "missing" | "deleted" | "empty" | "modified" | "newest" | "newer_date";
  tone: "ok" | "up" | "conflict" | "idle";
}

/** Gap under which two dates say nothing about which version is newer. */
const SAME_DATE_MS = 2000;

/**
 * Honest temporal role of a column derived strictly from sync state and real timestamps.
 * Never claims a side is "New" when both sides changed or sync history is unknown.
 */
export function sideTemporalRole(diff: FileDiff, side: Side): TemporalRole {
  const info = sideInfo(diff, side);
  const other = sideInfo(diff, otherSide(side));
  const changedHere = diff.changed === side || diff.changed === "both";
  if (!info.exists) return changedHere ? "deleted" : "missing";
  if (diff.changed === side) return "new";
  if (diff.changed === otherSide(side)) return "previous";
  if (other.exists) {
    const gap = Date.parse(info.modTime) - Date.parse(other.modTime);
    if (Number.isFinite(gap)) {
      if (gap > SAME_DATE_MS) return "newer";
      if (gap < -SAME_DATE_MS) return "older";
    }
  }
  if (side === "left") return "current";
  return info.role === REPO_ROLE || info.role === SERVER_ROLE ? "incoming" : "other";
}

export function temporalTone(role: TemporalRole): TemporalTone {
  switch (role) {
    case "new":
      return "ok";
    case "newer":
    case "incoming":
      return "info";
    case "deleted":
    case "missing":
      return "danger";
    default:
      return "muted";
  }
}

/** Concise block-level pick label tailored to whether the side is previous, new, current or incoming. */
export function blockPickLabel(diff: FileDiff, side: Side): string {
  switch (sideTemporalRole(diff, side)) {
    case "previous":
    case "older":
      return t("diff.block.use_previous");
    case "new":
    case "newer":
      return t("diff.block.use_new");
    case "current":
      return t("diff.block.use_current");
    case "incoming":
      return t("diff.block.use_incoming");
    default:
      return t("diff.block.use_this");
  }
}

/** Short plain-language decision headline shown above the summary sentence once a choice is made. */
export function decisionHeadline(
  diff: FileDiff,
  choice: Choice | null,
  inPlace?: Side
): string | null {
  if (choice === null) return null;
  if (choice === "merge") return t("diff.decision_state.merging");
  const role = sideTemporalRole(diff, choice);
  const keeping = choice === inPlace || choice === "left";
  if (role === "previous" || role === "older") {
    return t(keeping ? "diff.decision_state.keeping_previous" : "diff.decision_state.applying_previous");
  }
  if (role === "new" || role === "newer") {
    return t(keeping ? "diff.decision_state.keeping_new" : "diff.decision_state.applying_new");
  }
  return t(keeping ? "diff.decision_state.keeping_current" : "diff.decision_state.applying_other");
}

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

/** Label of the button above a column: keep the version here, or use the other one. */
export function versionLabel(diff: FileDiff, side: Side): string {
  const key = side === "left" ? "diff.version.keep" : "diff.version.use";
  return t(key, { owner: inSentence(diff, side, "poss") });
}
