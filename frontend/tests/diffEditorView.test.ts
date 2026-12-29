import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render } from "@testing-library/svelte";
import DiffModal from "../src/lib/components/diff/DiffModal.svelte";
import { buildSegments, type ChangeSegment } from "../src/lib/diff/blocks";
import { initialPicks, pickBlock, pickWhole, resolveChoice } from "../src/lib/diff/decision";
import { buildLineDiff } from "../src/lib/diff/lineDiff";
import { hereSide, swapSides } from "../src/lib/diff/orient";
import { changeMarks, splitRows, unifiedRows, wordParts } from "../src/lib/diff/rows";
import type { FileDiff } from "../src/lib/diff/types";
import { setLocale } from "../src/lib/i18n";

const side = (role: string, exists = true) => ({
  role,
  name: "",
  path: `C:/${role}/AGENTS.md`,
  exists,
  modTime: "",
  hash: role,
});

/** This PC on the left, the repository's incoming version on the right. */
const conflictDiff: FileDiff = {
  changed: "both",
  leftLabel: "this_pc",
  rightLabel: "repository",
  leftSide: side("this_pc"),
  rightSide: side("repository"),
  left: "# Rules\nuse tabs\nkeep it short\nold line\nend\n",
  right: "# Rules\nuse spaces\nkeep it short\nend\nnew line\n",
  binary: false,
  transform: false,
};

function changesOf(left: string, right: string): ChangeSegment[] {
  return buildSegments(buildLineDiff(left, right).rows).filter(
    (segment): segment is ChangeSegment => segment.kind === "change"
  );
}

describe("row alignment", () => {
  it("pairs changed lines row by row and fills the shorter side", () => {
    const [change] = changesOf("a\nb\nc\nz\n", "a\nB\nz\n");
    const rows = splitRows(change);
    expect(rows.map((row) => [row.left?.text ?? null, row.right?.text ?? null])).toEqual([
      ["b", "B"],
      ["c", null],
    ]);
  });

  it("lists removed lines before added ones in the unified view", () => {
    const [change] = changesOf("x\n", "y\nz\n");
    expect(unifiedRows(change).map((row) => `${row.side}:${row.row.text}`)).toEqual([
      "left:x",
      "right:y",
      "right:z",
    ]);
  });

  it("renders a hatched filler where a side has no line", () => {
    const { baseElement } = render(DiffModal, {
      open: true,
      diff: { ...conflictDiff, left: "a\nb\nc\nz\n", right: "a\nB\nz\n" },
      onclose: vi.fn(),
    });
    const changeRows = baseElement.querySelectorAll("[data-change] .split-row");
    expect(changeRows).toHaveLength(2);
    expect(changeRows[1].querySelectorAll(".filler")).toHaveLength(1);
    cleanup();
  });

  it("places changes on the overview strip in file order", () => {
    const segments = buildSegments(buildLineDiff("a\nb\nc\nd\n", "a\nB\nc\nd\nE\n").rows);
    const marks = changeMarks(segments);
    expect(marks.map((mark) => mark.index)).toEqual([0, 1]);
    expect(marks[0].start).toBeCloseTo(1 / 5);
    expect(marks[1].start).toBeCloseTo(4 / 5);
  });
});

describe("word highlight", () => {
  it("marks only the words that differ", () => {
    const parts = wordParts("indent_style = tab", "indent_style = space")!;
    expect(parts.left.filter((part) => part.changed).map((part) => part.text)).toEqual(["tab"]);
    expect(parts.right.filter((part) => part.changed).map((part) => part.text)).toEqual(["space"]);
    expect(parts.left.map((part) => part.text).join("")).toBe("indent_style = tab");
  });

  it("leaves unrelated lines unmarked", () => {
    expect(wordParts("completely different", "nothing shared here")).toBeNull();
  });

  it("highlights words in both layouts with screen-reader text", async () => {
    setLocale("en");
    const { baseElement, getByRole } = render(DiffModal, {
      open: true,
      diff: conflictDiff,
      onclose: vi.fn(),
    });
    const marked = () =>
      [...baseElement.querySelectorAll("mark.word")].map((node) => node.textContent);
    expect(marked()).toEqual(["changed text:tabs", "changed text:spaces"]);
    await fireEvent.click(getByRole("radio", { name: "Unified" }));
    expect(baseElement.querySelectorAll(".split-row")).toHaveLength(0);
    expect(marked()).toEqual(["changed text:tabs", "changed text:spaces"]);
    cleanup();
  });
});

describe("orientation", () => {
  it("puts the version here on the left", () => {
    const repoFirst = swapSides(conflictDiff);
    expect(hereSide(repoFirst)).toBe("right");
    expect(hereSide(repoFirst, "left")).toBe("left");
    expect(swapSides(repoFirst)).toEqual(conflictDiff);
    expect(swapSides({ ...conflictDiff, changed: "left" }).changed).toBe("right");
  });
});

describe("block choice", () => {
  beforeEach(() => setLocale("en"));
  afterEach(() => cleanup());

  it("starts undecided and resolves to a side or a merge", () => {
    let picks = initialPicks(3);
    expect(resolveChoice(picks)).toBeNull();
    picks = pickBlock(picks, 1, "right");
    expect(resolveChoice(picks)).toBe("merge");
    picks = pickWhole(picks, "right");
    expect(resolveChoice(picks)).toBe("right");
    picks = pickBlock(pickBlock(picks, 0, "left"), 0, "right");
    expect(resolveChoice(picks)).toBe("right");
  });

  it("marks the chosen side, dims the other and explains the result", async () => {
    const onmerge = vi.fn();
    const { getByRole, getByText } = render(DiffModal, {
      open: true,
      diff: conflictDiff,
      choices: ["left", "right"],
      mergeTargets: ["left"],
      onmerge,
      onclose: vi.fn(),
    });
    const block = getByRole("group", { name: "Change 1 of 3" });
    await fireEvent.click(getByRole("button", { name: "Use the repository's version in change 1" }));
    expect(getByRole("group", { name: "Change 1 of 3, keeps the repository's version" })).toBe(block);
    expect(
      getByRole("button", { name: "Use the repository's version in change 1" }).getAttribute(
        "aria-pressed"
      )
    ).toBe("true");
    expect(block.querySelectorAll(".kind-added.chosen")).toHaveLength(1);
    expect(block.querySelectorAll(".kind-removed.discarded")).toHaveLength(1);
    expect(getByText("This PC's file will get 1 change from the repository.")).toBeDefined();

    await fireEvent.click(getByRole("button", { name: "Save the merged version to this PC" }));
    expect(onmerge).toHaveBeenCalledWith("# Rules\nuse spaces\nkeep it short\nold line\nend\n");
  });

  it("reaches every pick by keyboard", async () => {
    const { getAllByRole } = render(DiffModal, {
      open: true,
      diff: conflictDiff,
      choices: ["left", "right"],
      onmerge: vi.fn(),
      onclose: vi.fn(),
    });
    const picks = getAllByRole("button", { pressed: false });
    expect(picks.length).toBeGreaterThanOrEqual(6);
    for (const button of picks) expect(button.tabIndex).toBe(0);
  });
});
