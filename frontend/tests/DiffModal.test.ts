import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, fireEvent, cleanup } from "@testing-library/svelte";
import DiffModal from "../src/lib/components/DiffModal.svelte";
import { buildLineDiff } from "../src/lib/diff/lineDiff";
import { setLocale } from "../src/lib/i18n";

const sampleDiff = {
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

  it("renders translated labels and runs actions", async () => {
    const onUse = vi.fn();
    const { getByText } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      actions: [{ label: "Use source", onclick: onUse }],
      onclose: vi.fn(),
    });
    expect(getByText("Left: Source · Right: Destination")).toBeDefined();
    expect(getByText("2 added · 1 removed")).toBeDefined();
    await fireEvent.click(getByText("Use source"));
    expect(onUse).toHaveBeenCalled();
  });

  it("shows no changes for identical text from differently labeled locations", () => {
    const { getByText, container } = render(DiffModal, {
      open: true,
      subtitle: "folder-one/settings.json → folder-two/settings.json",
      diff: { ...sampleDiff, left: "same\ncontent\n", right: "same\ncontent\n" },
      onclose: vi.fn(),
    });
    expect(getByText("Both versions are identical.")).toBeDefined();
    expect(container.querySelectorAll(".row-added, .row-removed")).toHaveLength(0);
  });

  it.each(["en", "es"] as const)("discloses line-ending-only changes in %s", (locale) => {
    setLocale(locale);
    const { getByText, queryByText, container } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "same\r\ntext\r\n", right: "same\ntext\n" },
      onclose: vi.fn(),
    });
    expect(getByText(locale === "en"
      ? "Only CRLF/LF line endings differ; the text is unchanged."
      : "Solo cambian los finales de línea CRLF/LF; el texto no cambia.")).toBeDefined();
    expect(queryByText("Both versions are identical.")).toBeNull();
    expect(container.querySelectorAll(".row-added, .row-removed")).toHaveLength(0);
  });

  it.each(["en", "es"] as const)("makes final-newline-only changes visible in %s", (locale) => {
    setLocale(locale);
    const { getByText, container } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "value", right: "value\n" },
      onclose: vi.fn(),
    });
    expect(getByText(locale === "en"
      ? "No newline at end of file"
      : "Sin salto de línea al final del archivo")).toBeDefined();
    expect(container.querySelector(".row-removed")?.textContent).toContain(
      locale === "en" ? "No newline at end of file" : "Sin salto de línea al final del archivo",
    );
    expect(container.querySelector(".row-added")?.textContent).not.toContain(
      locale === "en" ? "No newline at end of file" : "Sin salto de línea al final del archivo",
    );
  });

  it("isolates a real edit and discloses normalized line endings", () => {
    const { getByText, container } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, left: "a\r\nb\r\nc\r\n", right: "a\nB\nc\n" },
      onclose: vi.fn(),
    });
    expect(getByText("CRLF/LF line endings are compared as equivalent.")).toBeDefined();
    expect(getByText("1 added · 1 removed")).toBeDefined();
    expect(container.querySelectorAll(".row-context")).toHaveLength(2);
    expect(container.querySelectorAll(".row-removed")).toHaveLength(1);
    expect(container.querySelectorAll(".row-added")).toHaveLength(1);
    expect(container.querySelector(".row-removed .line-text")?.textContent).toBe("b");
    expect(container.querySelector(".row-added .line-text")?.textContent).toBe("B");
  });

  it("shows a notice for binary files", () => {
    const { getByText } = render(DiffModal, {
      open: true,
      diff: { ...sampleDiff, binary: true },
      onclose: vi.fn(),
    });
    expect(getByText(/can't be compared/)).toBeDefined();
  });

  it("lets the user edit and save a merged version", async () => {
    const onSave = vi.fn();
    const { getByText, getByLabelText } = render(DiffModal, {
      open: true,
      diff: sampleDiff,
      onsaveEdited: onSave,
      onclose: vi.fn(),
    });
    await fireEvent.click(getByText("Edit merged version"));
    const area = getByLabelText("Merged content") as HTMLTextAreaElement;
    await fireEvent.input(area, { target: { value: "merged\n" } });
    await fireEvent.click(getByText("Save edited version"));
    expect(onSave).toHaveBeenCalledWith("merged\n");
  });
});
