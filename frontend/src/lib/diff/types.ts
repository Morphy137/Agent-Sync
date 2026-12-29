/** Mirrors rulesync.DiffSide: where one version of the file lives and what is known about it. */
export interface DiffSide {
  /** "repository" | "this_pc" | "server" */
  role: string;
  /** Location or subscription name; empty when the role alone identifies the side. */
  name: string;
  path: string;
  exists: boolean;
  /** RFC 3339, or empty when unknown. */
  modTime: string;
  hash: string;
}

/** Mirrors rulesync.Diff from the Go backend. */
export interface FileDiff {
  leftLabel: string;
  rightLabel: string;
  left: string;
  right: string;
  binary: boolean;
  transform: boolean;
  leftSide: DiffSide;
  rightSide: DiffSide;
  /** Which side differs from the last sync: "left" | "right" | "both" | "none" | "unknown" */
  changed: string;
}

export type Side = "left" | "right";
/** What will be kept: one whole side, or a version chosen block by block. */
export type Choice = Side | "merge";

/** An uncommon action, kept in a secondary menu and confirmed before it runs. */
export interface DiffMenuAction {
  label: string;
  confirmText: string;
  confirmLabel: string;
  onconfirm: () => void;
}

/** Position of the open file in the list being reviewed. */
export interface DiffFileNavigation {
  position: number;
  total: number;
  onprevious: () => void;
  onnext: () => void;
}

/** Navigation through a list of files, or undefined when the open one is not in it. */
export function fileNavigation<T>(
  items: T[],
  index: number,
  onopen: (item: T) => void
): DiffFileNavigation | undefined {
  if (index < 0) return undefined;
  const go = (step: number) => {
    const next = items[index + step];
    if (next !== undefined) onopen(next);
  };
  return {
    position: index + 1,
    total: items.length,
    onprevious: () => go(-1),
    onnext: () => go(1),
  };
}
