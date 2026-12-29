export type FindDirection = 1 | -1;

/** Start offsets of every case-insensitive occurrence of `query` in `text`. */
export function findMatches(text: string, query: string): number[] {
  if (!query) return [];
  const haystack = text.toLowerCase();
  const needle = query.toLowerCase();
  const starts: number[] = [];
  for (let at = haystack.indexOf(needle); at !== -1; at = haystack.indexOf(needle, at + 1)) {
    starts.push(at);
  }
  return starts;
}

/**
 * Index (into `matches`) of the occurrence to jump to from the current selection, wrapping around
 * at either end. Moving forward skips the occurrence that is already selected.
 */
export function stepMatch(
  matches: number[],
  selectionStart: number,
  selectionEnd: number,
  direction: FindDirection
): number {
  if (matches.length === 0) return -1;
  if (direction === 1) {
    const next = matches.findIndex((start) => start >= selectionEnd);
    return next === -1 ? 0 : next;
  }
  for (let index = matches.length - 1; index >= 0; index--) {
    if (matches[index] < selectionStart) return index;
  }
  return matches.length - 1;
}
