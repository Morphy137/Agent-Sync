import { diffWordsWithSpace } from "diff";
import type { ChangeSegment, DiffSegment } from "./blocks";
import type { DiffRow } from "./lineDiff";
import type { Side } from "./types";

/** Lines longer than this are marked as a whole: comparing them word by word would be slow. */
const MAX_WORD_DIFF_CHARS = 2000;
/** Below this share of shared text the lines are unrelated, and word marks would only add noise. */
const MIN_SHARED_SHARE = 0.4;

/** A piece of a changed line, marked when it is not in the other version. */
export interface WordPart {
  text: string;
  changed: boolean;
}

/** One visual row of the side-by-side view: a line on each side, or a filler where a side has none. */
export interface SplitRow {
  left: DiffRow | null;
  right: DiffRow | null;
  leftWords?: WordPart[];
  rightWords?: WordPart[];
}

/** One row of the single-column view, from one side. */
export interface UnifiedRow {
  side: Side;
  row: DiffRow;
  words?: WordPart[];
}

function visibleLength(text: string): number {
  return text.replace(/\s/g, "").length;
}

/** Marks the words that differ between two versions of a line, or null when the lines are unrelated. */
export function wordParts(left: string, right: string): { left: WordPart[]; right: WordPart[] } | null {
  if (left.length > MAX_WORD_DIFF_CHARS || right.length > MAX_WORD_DIFF_CHARS) return null;
  const parts = { left: [] as WordPart[], right: [] as WordPart[] };
  let shared = 0;
  for (const change of diffWordsWithSpace(left, right)) {
    if (!change.added) parts.left.push({ text: change.value, changed: Boolean(change.removed) });
    if (!change.removed) parts.right.push({ text: change.value, changed: Boolean(change.added) });
    if (!change.added && !change.removed) shared += visibleLength(change.value);
  }
  const shorter = Math.min(visibleLength(left), visibleLength(right));
  if (shorter === 0 || shared / shorter < MIN_SHARED_SHARE) return null;
  return parts;
}

/** Pairs the lines of a change block row by row; the shorter side gets fillers. */
export function splitRows(segment: ChangeSegment): SplitRow[] {
  const count = Math.max(segment.left.length, segment.right.length);
  return Array.from({ length: count }, (_, index) => {
    const left = segment.left[index] ?? null;
    const right = segment.right[index] ?? null;
    const words = left && right ? wordParts(left.text, right.text) : null;
    return words
      ? { left, right, leftWords: words.left, rightWords: words.right }
      : { left, right };
  });
}

/** The rows of a change block in one column: the left lines first, then the right ones. */
export function unifiedRows(segment: ChangeSegment): UnifiedRow[] {
  const pairs = splitRows(segment);
  const rows: UnifiedRow[] = [];
  for (const pair of pairs) {
    if (pair.left) rows.push({ side: "left", row: pair.left, words: pair.leftWords });
  }
  for (const pair of pairs) {
    if (pair.right) rows.push({ side: "right", row: pair.right, words: pair.rightWords });
  }
  return rows;
}

/** Where a change sits in the whole file, as shares of its rows, for the overview strip. */
export interface ChangeMark {
  index: number;
  start: number;
  size: number;
}

function rowCount(segment: DiffSegment): number {
  return segment.kind === "context"
    ? segment.rows.length
    : Math.max(segment.left.length, segment.right.length);
}

export function changeMarks(segments: DiffSegment[]): ChangeMark[] {
  const total = segments.reduce((sum, segment) => sum + rowCount(segment), 0) || 1;
  const marks: ChangeMark[] = [];
  let offset = 0;
  for (const segment of segments) {
    const size = rowCount(segment);
    if (segment.kind === "change") {
      marks.push({ index: segment.index, start: offset / total, size: size / total });
    }
    offset += size;
  }
  return marks;
}
