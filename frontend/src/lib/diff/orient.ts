import type { FileDiff, Side } from "./types";

const THIS_PC = "this_pc";

/**
 * The side holding the version that is here now. Like code editors, the viewer always shows it on the
 * left and the other (incoming) version on the right.
 */
export function hereSide(diff: FileDiff, inPlace?: Side): Side {
  if (inPlace) return inPlace;
  const rightHere = diff.rightSide.role === THIS_PC && diff.leftSide.role !== THIS_PC;
  return rightHere ? "right" : "left";
}

const SWAPPED_CHANGE: Record<string, string> = { left: "right", right: "left" };

/** The same comparison with the sides swapped. */
export function swapSides(diff: FileDiff): FileDiff {
  return {
    ...diff,
    left: diff.right,
    right: diff.left,
    leftLabel: diff.rightLabel,
    rightLabel: diff.leftLabel,
    leftSide: diff.rightSide,
    rightSide: diff.leftSide,
    changed: SWAPPED_CHANGE[diff.changed] ?? diff.changed,
  };
}

/** Maps a side between the comparison as given and as shown. Swapping twice is a no-op. */
export function mapSide(side: Side, swapped: boolean): Side {
  if (!swapped) return side;
  return side === "left" ? "right" : "left";
}
