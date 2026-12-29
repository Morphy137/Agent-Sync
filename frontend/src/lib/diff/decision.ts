import { t } from "../i18n";
import type { ChangeSegment } from "./blocks";
import { inSentence, otherSide, sideInfo } from "./sides";
import type { Choice, FileDiff, Side } from "./types";

/** What the user picked so far: a whole version, block by block, or nothing yet. */
export interface Picks {
  /** Set by the version buttons above each column. */
  whole: Side | null;
  /** Kept side of each change block, by index. */
  blocks: Side[];
  /** False until the user picks something: nothing is chosen for them. */
  decided: boolean;
}

export function initialPicks(changes: number): Picks {
  return { whole: null, blocks: Array.from({ length: changes }, () => "left"), decided: false };
}

export function pickWhole(picks: Picks, side: Side): Picks {
  return { whole: side, blocks: picks.blocks.map(() => side), decided: true };
}

export function pickBlock(picks: Picks, index: number, side: Side): Picks {
  const blocks = [...picks.blocks];
  blocks[index] = side;
  return { whole: null, blocks, decided: true };
}

/** The option the picks add up to: one whole side when every block agrees, otherwise a merge. */
export function resolveChoice(picks: Picks): Choice | null {
  if (!picks.decided) return null;
  if (picks.whole) return picks.whole;
  const [first] = picks.blocks;
  return picks.blocks.every((side) => side === first) ? first : "merge";
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function names(diff: FileDiff, target: Side, source: Side) {
  return {
    target: inSentence(diff, target, "poss"),
    target_of: inSentence(diff, target, "of"),
    source: inSentence(diff, source, "of"),
  };
}

/** "This PC's file will get 3 changes from the repository." */
function getsText(diff: FileDiff, target: Side, count: number): string {
  if (count === 0) return capitalize(t("diff.summary.stays", names(diff, target, target)));
  const key = `diff.summary.gets_${count === 1 ? "one" : "other"}`;
  return capitalize(t(key, { ...names(diff, target, otherSide(target)), count }));
}

export interface SummaryInput {
  diff: FileDiff;
  choice: Choice | null;
  changes: ChangeSegment[];
  keptOf: (index: number) => Side;
  inPlace?: Side;
  mergeTargets: Side[];
}

/** The result of the current picks in plain words, one sentence per file that changes. */
export function decisionSummary(input: SummaryInput): string[] {
  const { diff, choice, changes, keptOf, inPlace, mergeTargets } = input;
  if (choice === null) return [t("diff.summary.undecided")];
  if (choice === inPlace) return [capitalize(t("diff.summary.stays", names(diff, choice, choice)))];
  if (choice !== "merge") {
    const target = otherSide(choice);
    const words = names(diff, target, choice);
    if (!sideInfo(diff, choice).exists) return [capitalize(t("diff.summary.deleted", words))];
    if (!sideInfo(diff, target).exists) return [capitalize(t("diff.summary.created", words))];
    if (changes.length === 0) return [capitalize(t("diff.summary.replaced", words))];
    return [getsText(diff, target, changes.length)];
  }
  return mergeTargets.map((target) =>
    getsText(diff, target, changes.filter((change) => keptOf(change.index) !== target).length)
  );
}
