import { tick } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render } from "@testing-library/svelte";
import ViewTabs from "../src/lib/components/ViewTabs.svelte";
import SegmentedControl from "../src/lib/components/SegmentedControl.svelte";
import SyncPreviewModal from "../src/lib/components/SyncPreviewModal.svelte";
import { isValidRemoteUrl, repoNameFromUrl } from "../src/lib/components/remote/remoteUrl";
import { setLocale } from "../src/lib/i18n";

afterEach(() => cleanup());

describe("keyboard navigation", () => {
  it("moves focus between tabs with arrows, Home and End without switching view", async () => {
    setLocale("en");
    const onchange = vi.fn();
    const { getByRole } = render(ViewTabs, { value: "rules", onchange });
    const first = getByRole("tab", { name: "Sync rules" });
    first.focus();
    await fireEvent.keyDown(first, { key: "ArrowRight" });
    expect(document.activeElement).toBe(getByRole("tab", { name: "Files" }));
    await fireEvent.keyDown(document.activeElement!, { key: "End" });
    expect(document.activeElement).toBe(getByRole("tab", { name: "Locations" }));
    await fireEvent.keyDown(document.activeElement!, { key: "ArrowRight" });
    expect(document.activeElement).toBe(first);
    await fireEvent.keyDown(first, { key: "ArrowLeft" });
    expect(document.activeElement).toBe(getByRole("tab", { name: "Locations" }));
    await fireEvent.keyDown(document.activeElement!, { key: "Home" });
    expect(document.activeElement).toBe(first);
    expect(onchange).not.toHaveBeenCalled();
  });

  it("switches view only when a tab is activated", async () => {
    setLocale("en");
    const onchange = vi.fn();
    const { getByRole } = render(ViewTabs, { value: "rules", onchange });
    await fireEvent.click(getByRole("tab", { name: "Files" }));
    expect(onchange).toHaveBeenCalledWith("files");
  });

  it("links the active tab to the view panel that follows it", async () => {
    setLocale("en");
    const host = document.createElement("div");
    host.className = "tabs-container";
    const panel = document.createElement("div");
    document.body.append(host, panel);
    const { getByRole, rerender } = render(ViewTabs, {
      target: host,
      props: { value: "files", onchange: vi.fn() },
    });
    await tick();
    expect(panel.getAttribute("role")).toBe("tabpanel");
    expect(panel.getAttribute("aria-labelledby")).toBe(getByRole("tab", { name: "Files" }).id);
    await rerender({ value: "locations", onchange: vi.fn() });
    expect(panel.getAttribute("aria-labelledby")).toBe(getByRole("tab", { name: "Locations" }).id);
    host.remove();
    panel.remove();
  });

  it("moves focus and selects an adjacent segment", async () => {
    const onchange = vi.fn();
    const { getByRole } = render(SegmentedControl, {
      label: "Choice",
      options: [
        { value: "a", label: "First" },
        { value: "b", label: "Second" },
      ],
      value: "a",
      onchange,
    });
    const first = getByRole("radio", { name: "First" });
    const second = getByRole("radio", { name: "Second" });
    first.focus();
    await fireEvent.keyDown(first, { key: "ArrowRight" });
    expect(onchange).toHaveBeenCalledWith("b");
    expect(document.activeElement).toBe(second);
  });
});

describe("local repository paths", () => {
  it("accepts absolute Windows paths with spaces and derives the folder name", () => {
    const path = String.raw`C:\My Repos\example.git`;
    expect(isValidRemoteUrl(path)).toBe(true);
    expect(repoNameFromUrl(path)).toBe("example");
    expect(isValidRemoteUrl(String.raw`C:\repos\ext::bad`)).toBe(false);
    expect(isValidRemoteUrl("-danger")).toBe(false);
    expect(isValidRemoteUrl(String.raw`\\server`)).toBe(false);
  });
});

describe("sync preview", () => {
  it("prevents another confirmation while syncing", async () => {
    setLocale("en");
    const onconfirm = vi.fn();
    const { getByRole } = render(SyncPreviewModal, {
      open: true,
      plan: null,
      syncing: true,
      onclose: vi.fn(),
      onconfirm,
    });
    const button = getByRole("button", { name: /sync/i }) as HTMLButtonElement;
    expect(button.disabled).toBe(true);
    await fireEvent.click(button);
    expect(onconfirm).not.toHaveBeenCalled();
  });
});
