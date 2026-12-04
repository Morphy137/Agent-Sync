import type { DiffRow } from "./lineDiff";
import type { Side } from "./types";

/** Unchanged lines kept visible around each change. */
const CONTEXT_LINES = 3;
/** Hiding fewer lines than this would not save any room. */
const MIN_HIDDEN_LINES = 4;

export interface ContextSegment {
  kind: "context";
  id: number;
  rows: DiffRow[];
}

export interface ChangeSegment {
  kind: "change";
  id: number;
  /** Position among the changes, from 0. */
  index: number;
  left: DiffRow[];
  right: DiffRow[];
}

export type DiffSegment = ContextSegment | ChangeSegment;

/** Groups rows into unchanged stretches and change blocks. */
export function buildSegments(rows: DiffRow[]): DiffSegment[] {
  const segments: DiffSegment[] = [];
  let changes = 0;
  for (const row of rows) {
    const kind = row.kind === "context" ? "context" : "change";
    let last = segments[segments.length - 1];
    if (last?.kind !== kind) {
      const id = segments.length;
      last =
        kind === "context"
          ? { kind, id, rows: [] }
          : { kind, id, index: changes++, left: [], right: [] };
      segments.push(last);
    }
    if (last.kind === "context") last.rows.push(row);
    else if (row.kind === "removed") last.left.push(row);
    else last.right.push(row);
  }
  return segments;
}

export interface FoldedContext {
  before: DiffRow[];
  hidden: DiffRow[];
  after: DiffRow[];
}

/** Splits an unchanged stretch into the lines next to a change and the ones that can be hidden. */
export function foldContext(rows: DiffRow[], isFirst: boolean, isLast: boolean): FoldedContext {
  const head = isFirst ? 0 : CONTEXT_LINES;
  const tail = isLast ? 0 : CONTEXT_LINES;
  if (rows.length - head - tail < MIN_HIDDEN_LINES) return { before: rows, hidden: [], after: [] };
  return {
    before: rows.slice(0, head),
    hidden: rows.slice(head, rows.length - tail),
    after: rows.slice(rows.length - tail),
  };
}

/** Splits rows into chunks the browser can skip while they are off screen. */
export function chunkRows<T>(rows: T[], size: number): T[][] {
  const chunks: T[][] = [];
  for (let start = 0; start < rows.length; start += size) {
    chunks.push(rows.slice(start, start + size));
  }
  return chunks;
}

const CRLF = "\r\n";

function rawLines(text: string): string[] {
  return text.match(/[^\n]*\n|[^\n]+$/g) ?? [];
}

function pick(lines: string[], rows: DiffRow[], side: Side): string {
  return rows
    .map((row) => lines[((side === "left" ? row.oldLine : row.newLine) ?? 0) - 1] ?? "")
    .join("");
}

/**
 * Builds the text that results from keeping one side of every change block. The original line
 * endings are kept; when the sides use different ones, the result uses those of the left side.
 */
export function mergeBlocks(
  left: string,
  right: string,
  segments: DiffSegment[],
  sideOf: (index: number) => Side
): string {
  const lines = { left: rawLines(left), right: rawLines(right) };
  const merged = segments
    .map((segment) => {
      if (segment.kind === "context") return pick(lines.left, segment.rows, "left");
      const side = sideOf(segment.index);
      return pick(lines[side], segment[side], side);
    })
    .join("");
  if (left.includes(CRLF) === right.includes(CRLF)) return merged;
  const unix = merged.replaceAll(CRLF, "\n");
  return left.includes(CRLF) ? unix.replaceAll("\n", CRLF) : unix;
}
