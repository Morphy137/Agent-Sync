import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, fireEvent, cleanup } from "@testing-library/svelte";
import DiffModal from "../src/lib/components/diff/DiffModal.svelte";
import { buildLineDiff } from "../src/lib/diff/lineDiff";
import { buildSegments, foldContext, mergeBlocks } from "../src/lib/diff/blocks";
import {
  blockPickLabel,
  decisionHeadline,
  outcomeLabel,
  sideBadges,
  sideName,
  sideTemporalRole,
  versionLabel,
} from "../src/lib/diff/sides";
import type { FileDiff, Side } from "../src/lib/diff/types";
import { setLocale } from "../src/lib/i18n";

const side = (role: string, name: string, modTime: string) => ({
  role,
  name,
  path: `C:/${role}/a.md`,
  exists: true,
  modTime,
  hash: role,
});

const sampleDiff: FileDiff = {
  changed: "unknown",
  leftSide: side("repository", "", "2026-01-01T00:00:00Z"),
  rightSide: side("this_pc", "Claude", "2026-02-01T00:00:00Z"),
  leftLabel: "source",
  rightLabel: "destination",
  left: "a\nb\nc\n",
  right: "a\nB\nc\nd\n",
  binary: false,
  transform: false,
};

describe("buildLineDiff", () => {
  it("numbers both sides and counts changes", () => {
    const summary = buildLineDiff(sampleDiff.left, sampleDiff.right);
    expect(summary.added).toBe(2);
    expect(summary.removed).toBe(1);
    expect(summary.rows[0]).toEqual({ kind: "context", oldLine: 1, newLine: 1, text: "a" });
    expect(summary.rows.find((r) => r.kind === "removed")?.text).toBe("b");
  });

  it("reports identical content", () => {
    expect(buildLineDiff("x\n", "x\n").identical).toBe(true);
  });

  it("preserves a standalone carriage return as content", () => {
    const summary = buildLineDiff("value\r", "value");
    expect(summary.identical).toBe(false);
    expect(summary.rows.map((row) => row.text)).toEqual(["value\r", "value"]);
  });

  it("keeps a large config diff local instead of replacing the whole file", () => {
    const leftLines = Array.from({ length: 12_000 }, (_, i) => `setting_${i}=original`);
    const rightLines = [...leftLines];
    for (const index of [1, 5_000, 11_998]) rightLines[index] = `setting_${index}=edited`;
    const summary = buildLineDiff(leftLines.join("\r\n") + "\r\n", rightLines.join("\n") + "\n");
    expect(summary.added).toBe(3);
    expect(summary.removed).toBe(3);
    expect(summary.rows.filter((row) => row.kind === "context")).toHaveLength(11_997);
    expect(summary.rows.filter((row) => row.kind === "removed").map((row) => row.oldLine))
      .toEqual([2, 5_001, 11_999]);
    expect(summary.rows.filter((row) => row.kind === "added").map((row) => row.newLine))
      .toEqual([2, 5_001, 11_999]);
  });

  it("matches repeated lines without spreading a single edit", () => {
    const summary = buildLineDiff("start\nsame\nsame\nold\nsame\nend\n", "start\nsame\nsame\nnew\nsame\nend\n");
    expect(summary.added).toBe(1);
    expect(summary.removed).toBe(1);
    expect(summary.rows.find((row) => row.kind === "removed")).toMatchObject({ oldLine: 4, text: "old" });
    expect(summary.rows.find((row) => row.kind === "added")).toMatchObject({ newLine: 4, text: "new" });
  });

  it.each([
    ["", "", 0, 0],
    ["", "\n", 1, 0],
    ["\n", "", 0, 1],
    ["\n", "\n\n", 1, 0],
    ["a", "a\n", 1, 1],
    ["a\n", "a", 1, 1],
    ["a\n", "a\n\n", 1, 0],
    ["  a\t \n", " a\t\n", 1, 1],
    ["a\r\nb\n", "a\nb\r\n", 0, 0],
    ["a\r\nlast", "a\nchanged", 1, 1],
  ])("retains whitespace and EOF distinctions for %j → %j", (left, right, added, removed) => {
    const summary = buildLineDiff(left, right);
    expect(summary.added).toBe(added);
    expect(summary.removed).toBe(removed);
    const reconstruct = (side: "left" | "right") => summary.rows
      .filter((row) => row.kind !== (side === "left" ? "added" : "removed"))
      .map((row) => row.text + (row.noFinalNewline ? "" : "\n")).join("");
    expect(reconstruct("left")).toBe(left.replace(/\r\n/g, "\n"));
    expect(reconstruct("right")).toBe(right.replace(/\r\n/g, "\n"));
  });

  const crlfText = ["a", "b", "c", ""].join(String.fromCharCode(13, 10));
  it.each([
    [crlfText, "a\nb\nc\n"],
    ["a\nb\nc\n", crlfText],
  ])("treats CRLF and LF as the same displayed lines", (left, right) => {
    expect(buildLineDiff(left, right)).toEqual({
      identical: true,
      added: 0,
      removed: 0,
      rows: [
        { kind: "context", oldLine: 1, newLine: 1, text: "a" },
        { kind: "context", oldLine: 2, newLine: 2, text: "b" },
        { kind: "context", oldLine: 3, newLine: 3, text: "c" },
      ],
    });
  });

  it("isolates an edited line when the files also use different line endings", () => {
    expect(buildLineDiff(crlfText, "a\nB\nc\n")).toEqual({
      identical: false,
      added: 1,
      removed: 1,
      rows: [
        { kind: "context", oldLine: 1, newLine: 1, text: "a" },
        { kind: "removed", oldLine: 2, newLine: null, text: "b" },
        { kind: "added", oldLine: null, newLine: 2, text: "B" },
        { kind: "context", oldLine: 3, newLine: 3, text: "c" },
      ],
    });
  });
});

describe("DiffModal.svelte", () => {
  beforeEach(() => setLocale("en"));
  afterEach(() => cleanup());

  it("shows this PC on the left, waits for a choice and states the outcome", async () => {
    const onkeep = vi.fn();
    const { getAllByRole, getByText, getByRole, queryByRole } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      choices: ["left", "right"],
      onkeep,
      onclose: vi.fn(),
    });
    const headings = getAllByRole("heading", { level: 3 }).map((node) => node.textContent);
    expect(headings).toEqual(["This PC · Claude", "Repository"]);
    expect(getByText(/Nothing chosen yet/)).toBeDefined();
    expect(queryByRole("button", { name: /^Replace the file/ })).toBeNull();

    await fireEvent.click(getByRole("button", { name: "Use the repository's version" }));
    expect(getByText("Claude's file will get 2 changes from the repository.")).toBeDefined();
    await fireEvent.click(
      getByRole("button", { name: "Replace the file in Claude with the one from the repository" })
    );
    expect(onkeep).toHaveBeenCalledWith("left");

    await fireEvent.click(getByRole("button", { name: "Keep Claude's version" }));
    expect(getByText("The repository's file will get 2 changes from Claude.")).toBeDefined();
    await fireEvent.click(
      getByRole("button", { name: "Replace the file in the repository with the one from Claude" })
    );
    expect(onkeep).toHaveBeenLastCalledWith("right");
  });

  it("colors lines like an editor and tells screen readers", () => {
    const { baseElement } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      choices: ["left", "right"],
      onclose: vi.fn(),
    });
    const text = (kind: string) =>
      [...baseElement.querySelectorAll(`.kind-${kind} .line-text`)].map((node) =>
        node.textContent?.replace(/^Changed in [^:]+:/, "")
      );
    expect(text("removed")).toEqual(["B", "d"]);
    expect(text("added")).toEqual(["b"]);
    expect(baseElement.querySelector(".kind-removed")?.textContent).toContain(
      "Changed in This PC · Claude:"
    );
  });

  it("confirms menu actions before running them", async () => {
    const onconfirm = vi.fn();
    const { getByRole, getByText } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      choices: ["left"],
      menu: [{ label: "Stop syncing", confirmText: "Sure?", confirmLabel: "Stop", onconfirm }],
      onclose: vi.fn(),
    });
    await fireEvent.click(getByRole("button", { name: "More options" }));
    await fireEvent.click(getByRole("button", { name: "Stop syncing" }));
    expect(getByText("Sure?")).toBeDefined();
    expect(onconfirm).not.toHaveBeenCalled();
    await fireEvent.click(getByRole("button", { name: "Stop" }));
    expect(onconfirm).toHaveBeenCalledOnce();
  });

  it("closes the menu before the dialog on Escape", async () => {
    const onclose = vi.fn();
    const { getByRole, queryByRole } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      menu: [{ label: "Stop syncing", confirmText: "", confirmLabel: "", onconfirm: vi.fn() }],
      onclose,
    });
    await fireEvent.click(getByRole("button", { name: "More options" }));
    await fireEvent.keyDown(getByRole("button", { name: "Stop syncing" }), { key: "Escape" });
    expect(queryByRole("button", { name: "Stop syncing" })).toBeNull();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("walks through changes with Alt+arrows and through files", async () => {
    Element.prototype.scrollIntoView = vi.fn();
    const onnext = vi.fn();
    const { baseElement, getByRole } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      files: { position: 1, total: 2, onprevious: vi.fn(), onnext },
      onclose: vi.fn(),
    });
    await fireEvent.keyDown(baseElement.querySelector(".diff-body")!, {
      key: "ArrowDown",
      altKey: true,
    });
    expect(document.activeElement).toBe(baseElement.querySelector('[data-change="0"]'));
    await fireEvent.click(getByRole("button", { name: "Next file" }));
    expect(onnext).toHaveBeenCalledOnce();
  });

  it("collapses unchanged lines until asked", async () => {
    const lines = Array.from({ length: 30 }, (_, i) => `line ${i}`);
    const { baseElement, getByText } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: lines.join("\n") + "\nx\n", right: lines.join("\n") + "\ny\n" },
      onclose: vi.fn(),
    });
    const contextRows = () => baseElement.querySelectorAll(".split-row:has(.kind-context)").length;
    expect(contextRows()).toBe(3);
    await fireEvent.click(getByText("Show 27 unchanged lines"));
    expect(contextRows()).toBe(30);
  });

  it("shows no changes for identical text from differently labeled locations", () => {
    const { getByText, baseElement } = render(DiffModal, {
      open: true,
      subtitle: "folder-one/settings.json → folder-two/settings.json",
      diff: { ...sampleDiff, left: "same\ncontent\n", right: "same\ncontent\n" },
      onclose: vi.fn(),
    });
    expect(getByText("Both versions are identical.")).toBeDefined();
    expect(baseElement.querySelectorAll(".kind-added, .kind-removed")).toHaveLength(0);
  });

  it.each(["en", "es"] as const)("discloses line-ending-only changes in %s", (locale) => {
    setLocale(locale);
    const { getByText, queryByText, baseElement } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "same\r\ntext\r\n", right: "same\ntext\n" },
      onclose: vi.fn(),
    });
    expect(getByText(locale === "en"
      ? "Only CRLF/LF line endings differ; the text is unchanged."
      : "Solo cambian los finales de línea CRLF/LF; el texto no cambia.")).toBeDefined();
    expect(queryByText("Both versions are identical.")).toBeNull();
    expect(baseElement.querySelectorAll(".kind-added, .kind-removed")).toHaveLength(0);
  });

  it.each(["en", "es"] as const)("makes final-newline-only changes visible in %s", (locale) => {
    setLocale(locale);
    const { getByText, baseElement } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "value", right: "value\n" },
      choices: ["left"],
      onclose: vi.fn(),
    });
    expect(getByText(locale === "en"
      ? "No newline at end of file"
      : "Sin salto de línea al final del archivo")).toBeDefined();
    expect(baseElement.querySelector(".kind-added")?.textContent).toContain(
      locale === "en" ? "No newline at end of file" : "Sin salto de línea al final del archivo",
    );
    expect(baseElement.querySelector(".kind-removed")?.textContent).not.toContain(
      locale === "en" ? "No newline at end of file" : "Sin salto de línea al final del archivo",
    );
  });

  it("isolates a real edit and discloses normalized line endings", () => {
    const { getByText, baseElement } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "a\r\nb\r\nc\r\n", right: "a\nB\nc\n" },
      choices: ["left"],
      onclose: vi.fn(),
    });
    expect(getByText("CRLF/LF line endings are compared as equivalent.")).toBeDefined();
    expect(baseElement.querySelectorAll(".split-row:has(.kind-context)")).toHaveLength(2);
    expect(baseElement.querySelectorAll(".kind-removed")).toHaveLength(1);
    expect(baseElement.querySelectorAll(".kind-added")).toHaveLength(1);
    expect(baseElement.querySelector(".kind-removed .line-text")?.textContent).toMatch(/:B$/);
    expect(baseElement.querySelector(".kind-added .line-text")?.textContent).toMatch(/:b$/);
  });

  it("shows a notice for binary files", () => {
    const { getByText } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, binary: true },
      onclose: vi.fn(),
    });
    expect(getByText(/can't be shown line by line/)).toBeDefined();
  });

  it("edits the actual merge of the blocks the user chose", async () => {
    const onmerge = vi.fn();
    const { getByText, getByRole, getByLabelText } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      choices: ["left", "right"],
      onmerge,
      onclose: vi.fn(),
    });
    await fireEvent.click(
      getByRole("button", { name: "Use the repository's version in change 1" })
    );
    await fireEvent.click(getByText("Edit merged version"));
    const area = getByLabelText("Merged content") as HTMLTextAreaElement;
    expect(area.value).toBe("a\nb\nc\nd\n");
    await fireEvent.input(area, { target: { value: "merged\n" } });
    await fireEvent.click(getByText("Save the merged version in both files"));
    expect(onmerge).toHaveBeenCalledWith("merged\n");
  });

  it("offers no merge when a file is missing", async () => {
    const { queryByText, getByText } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "", leftSide: { ...sampleDiff.leftSide, exists: false } },
      choices: ["left"],
      onmerge: vi.fn(),
      onclose: vi.fn(),
    });
    expect(queryByText("Edit merged version")).toBeNull();
    await fireEvent.click(getByText("Use the repository's version"));
    expect(getByText("Delete the file from Claude")).toBeDefined();
    expect(getByText("Missing")).toBeDefined();
  });

  it("shows honest Previous vs New labels, highlights the chosen header, and updates decision headline", async () => {
    const leftChanged = { ...sampleDiff, changed: "right" };
    const { baseElement, getByRole, getByText } = render(DiffModal, {
      open: true,
      diff: leftChanged,
      choices: ["left", "right"],
      onclose: vi.fn(),
    });
    const leftHeader = baseElement.querySelector('[data-side="left"]')!;
    const rightHeader = baseElement.querySelector('[data-side="right"]')!;
    expect(leftHeader.textContent).toContain("New");
    expect(rightHeader.textContent).toContain("Previous");
    expect(leftHeader.querySelector(".badge-dot")).toBeNull();

    await fireEvent.click(getByRole("button", { name: "Use the repository's version" }));
    expect(rightHeader.classList.contains("selected")).toBe(true);
    expect(leftHeader.classList.contains("discarded")).toBe(true);
    expect(getByText("Using previous version")).toBeDefined();

    await fireEvent.click(getByRole("button", { name: "Keep Claude's version" }));
    expect(leftHeader.classList.contains("selected")).toBe(true);
    expect(rightHeader.classList.contains("discarded")).toBe(true);
    expect(getByText("Keeping new version")).toBeDefined();
  });
});

describe("diff blocks", () => {
  const merge = (left: string, right: string, pick: (index: number) => Side) =>
    mergeBlocks(left, right, buildSegments(buildLineDiff(left, right).rows), pick);

  it.each([
    ["a\nb\nc\n", "a\nB\nc\nd\n"],
    ["", "x"],
    ["a\r\nb", "a\r\nc\r\n"],
    ["\n\na", "a\n\n"],
    ["value\r", "value"],
  ])("rebuilds each side exactly from %j and %j", (left, right) => {
    expect(merge(left, right, () => "left")).toBe(left);
    expect(merge(left, right, () => "right")).toBe(right);
  });

  it("mixes blocks and keeps the left line endings when they differ", () => {
    expect(merge("a\r\nb\r\nc\r\n", "a\nB\nc\nd\n", (i) => (i === 0 ? "right" : "left"))).toBe(
      "a\r\nB\r\nc\r\n"
    );
  });

  it("keeps the context next to changes only", () => {
    const rows = buildLineDiff("x\n".repeat(20), "x\n".repeat(20)).rows;
    expect(foldContext(rows, false, false).hidden).toHaveLength(14);
    expect(foldContext(rows, true, true).hidden).toHaveLength(20);
    expect(foldContext(rows.slice(0, 9), false, false).hidden).toHaveLength(0);
  });
});

describe("diff sides", () => {
  beforeEach(() => setLocale("es"));
  afterEach(() => setLocale("en"));
  const ids = (diff: FileDiff, which: Side) => sideBadges(diff, which).map((badge) => badge.id);

  it("never calls a side newest from its date when the last sync says otherwise", () => {
    const leftChanged = { ...sampleDiff, changed: "left" };
    expect(ids(leftChanged, "left")).toEqual(["modified", "newest"]);
    expect(ids(leftChanged, "right")).toEqual([]);
    expect(ids({ ...sampleDiff, changed: "both" }, "right")).toEqual(["modified", "newer_date"]);
    expect(ids(sampleDiff, "right")).toEqual(["newer_date"]);
  });

  it("tells a missing file from an empty one", () => {
    expect(ids({ ...sampleDiff, right: "" }, "right")).toContain("empty");
    const missing = { ...sampleDiff, right: "", rightSide: { ...sampleDiff.rightSide, exists: false } };
    expect(ids(missing, "right")).toEqual(["missing"]);
    expect(ids({ ...missing, changed: "right" }, "right")).toEqual(["deleted"]);
  });

  it("writes natural Spanish", () => {
    expect(sideName(sampleDiff, "right")).toBe("Este PC · Claude");
    expect(outcomeLabel(sampleDiff, "left")).toBe(
      "Reemplazar el archivo de Claude con el del repositorio"
    );
    expect(versionLabel(sampleDiff, "right")).toBe("Usar la versión de Claude");
    expect(versionLabel(sampleDiff, "left")).toBe("Conservar la versión del repositorio");
  });

  it("derives honest temporal roles and pick labels from sync state and dates", () => {
    const onlyRightChanged = { ...sampleDiff, changed: "right" };
    expect(sideTemporalRole(onlyRightChanged, "right")).toBe("new");
    expect(sideTemporalRole(onlyRightChanged, "left")).toBe("previous");
    expect(blockPickLabel(onlyRightChanged, "right")).toBe("Usar nuevo");
    expect(blockPickLabel(onlyRightChanged, "left")).toBe("Usar anterior");
    expect(decisionHeadline(onlyRightChanged, "right")).toBe("Se aplicará la versión nueva");
    expect(decisionHeadline(onlyRightChanged, "left")).toBe("Se conservará la versión anterior");

    const bothChanged = { ...sampleDiff, changed: "both" };
    expect(sideTemporalRole(bothChanged, "right")).toBe("newer");
    expect(sideTemporalRole(bothChanged, "left")).toBe("older");

    const noDates = {
      ...sampleDiff,
      changed: "unknown",
      leftSide: { ...sampleDiff.leftSide, modTime: "" },
      rightSide: { ...sampleDiff.rightSide, modTime: "" },
    };
    expect(sideTemporalRole(noDates, "left")).toBe("current");
    expect(sideTemporalRole(noDates, "right")).toBe("other");
  });
});
