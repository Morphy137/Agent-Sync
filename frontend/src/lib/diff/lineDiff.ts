import { diffLines, type ChangeObject } from "diff";

/** Very different big files give up matching lines after this long and show as fully replaced. */
const DIFF_TIMEOUT_MS = 2000;

export type DiffRowKind = "context" | "added" | "removed";

export interface DiffRow {
  kind: DiffRowKind;
  oldLine: number | null;
  newLine: number | null;
  text: string;
  noFinalNewline?: boolean;
}

export interface DiffSummary {
  rows: DiffRow[];
  added: number;
  removed: number;
  identical: boolean;
}

function splitLines(value: string): string[] {
  const lines = value.split("\n");
  if (lines.length > 0 && lines[lines.length - 1] === "") lines.pop();
  return lines;
}

function compareLines(left: string, right: string): ChangeObject<string>[] {
  const changes = diffLines(left, right, { stripTrailingCr: true, timeout: DIFF_TIMEOUT_MS });
  if (changes) return changes;
  return [
    { value: left.replaceAll("\r\n", "\n"), removed: true, added: false, count: 1 },
    { value: right.replaceAll("\r\n", "\n"), removed: false, added: true, count: 1 },
  ];
}

/** Builds unified rows, treating CRLF/LF as equivalent but retaining whitespace and EOF changes.
 * `identical` describes displayed text; callers must compare the inputs for byte equality.
 */
export function buildLineDiff(left: string, right: string): DiffSummary {
  const rows: DiffRow[] = [];
  let oldLine = 1;
  let newLine = 1;
  let added = 0;
  let removed = 0;

  // Normalize before matching, not after: otherwise CRLF/LF marks every line changed.
  for (const change of compareLines(left, right)) {
    for (const text of splitLines(change.value)) {
      if (change.added) {
        rows.push({ kind: "added", oldLine: null, newLine: newLine++, text });
        added++;
      } else if (change.removed) {
        rows.push({ kind: "removed", oldLine: oldLine++, newLine: null, text });
        removed++;
      } else {
        rows.push({ kind: "context", oldLine: oldLine++, newLine: newLine++, text });
      }
    }
    if (change.value && !change.value.endsWith("\n")) {
      rows[rows.length - 1].noFinalNewline = true;
    }
  }
  return { rows, added, removed, identical: added === 0 && removed === 0 };
}
