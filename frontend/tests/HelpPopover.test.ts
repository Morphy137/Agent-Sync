import { describe, it, expect, beforeEach, afterEach } from "vitest";
import { render, fireEvent, waitFor, cleanup } from "@testing-library/svelte";
import HelpPopover from "../src/lib/components/HelpPopover.svelte";
import { setLocale } from "../src/lib/i18n";

const sampleItems = [
  { label: "One-way", description: "Source always overwrites destination." },
  { label: "Two-way", description: "Changes sync in both directions." },
];

describe("HelpPopover.svelte", () => {
  beforeEach(() => {
    setLocale("en");
  });

  afterEach(() => {
    cleanup();
  });

  it("renders an accessible trigger closed by default", () => {
    const { getByRole, queryByRole } = render(HelpPopover, {
      title: "Sync modes",
      items: sampleItems,
    });
    const trigger = getByRole("button", { name: "Show details" });
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(trigger.getAttribute("aria-haspopup")).toBe("dialog");
    expect(queryByRole("dialog")).toBeNull();
  });

  it("opens on click, renders title, summary, and case items in a portal", async () => {
    const { getByRole, getByText } = render(HelpPopover, {
      title: "Sync modes",
      summary: "Choose how edits flow.",
      items: sampleItems,
    });
    const trigger = getByRole("button", { name: "Show details" });
    await fireEvent.click(trigger);

    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    const dialog = getByRole("dialog", { name: "Sync modes" });
    expect(dialog.parentElement).toBe(document.body);
    expect(trigger.getAttribute("aria-controls")).toBe(dialog.id);
    expect(getByText("Choose how edits flow.")).toBeDefined();
    expect(getByText("One-way")).toBeDefined();
    expect(getByText("Source always overwrites destination.")).toBeDefined();
    expect(getByText("Two-way")).toBeDefined();
    expect(getByText("Changes sync in both directions.")).toBeDefined();
  });

  it("closes on second trigger click and restores focus", async () => {
    const { getByRole, queryByRole } = render(HelpPopover, {
      title: "Sync modes",
      items: sampleItems,
    });
    const trigger = getByRole("button", { name: "Show details" });
    await fireEvent.click(trigger);
    expect(getByRole("dialog")).toBeDefined();

    await fireEvent.click(trigger);
    await waitFor(() => expect(queryByRole("dialog")).toBeNull());
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(trigger);
  });

  it("closes on Escape and restores focus to trigger", async () => {
    const { getByRole, queryByRole } = render(HelpPopover, {
      title: "Sync modes",
      items: sampleItems,
    });
    const trigger = getByRole("button", { name: "Show details" });
    await fireEvent.click(trigger);
    expect(getByRole("dialog")).toBeDefined();

    await fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => expect(queryByRole("dialog")).toBeNull());
    expect(document.activeElement).toBe(trigger);
  });

  it("closes on outside pointerdown", async () => {
    const { getByRole, queryByRole } = render(HelpPopover, {
      title: "Sync modes",
      items: sampleItems,
    });
    const trigger = getByRole("button", { name: "Show details" });
    await fireEvent.click(trigger);
    expect(getByRole("dialog")).toBeDefined();

    await fireEvent.pointerDown(document.body);
    await waitFor(() => expect(queryByRole("dialog")).toBeNull());
  });

  it("does not close when clicking inside the popover", async () => {
    const { getByRole, getByText } = render(HelpPopover, {
      title: "Sync modes",
      items: sampleItems,
    });
    await fireEvent.click(getByRole("button", { name: "Show details" }));
    await fireEvent.pointerDown(getByText("One-way"));
    expect(getByRole("dialog")).toBeDefined();
  });

  it("renders nothing when no title, summary, or items are provided", () => {
    const { queryByRole } = render(HelpPopover, {});
    expect(queryByRole("button")).toBeNull();
  });

  it("clamps popover inside the viewport when triggered near the right edge", async () => {
    const originalInnerWidth = window.innerWidth;
    Object.defineProperty(window, "innerWidth", { value: 400, configurable: true });
    try {
      const { getByRole } = render(HelpPopover, {
        title: "Help",
        items: sampleItems,
        align: "end",
      });
      const trigger = getByRole("button", { name: "Show details" });
      trigger.getBoundingClientRect = () =>
        ({ left: 380, right: 400, top: 20, bottom: 44, width: 20, height: 24 }) as DOMRect;
      await fireEvent.click(trigger);
      const dialog = getByRole("dialog");
      const leftPx = parseFloat(dialog.style.left);
      expect(leftPx).toBeGreaterThanOrEqual(12);
    } finally {
      Object.defineProperty(window, "innerWidth", { value: originalInnerWidth, configurable: true });
    }
  });
});
