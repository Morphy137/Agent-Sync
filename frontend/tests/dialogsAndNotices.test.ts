import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render } from "@testing-library/svelte";
import { createRawSnippet } from "svelte";
import { setLocale } from "../src/lib/i18n";
import { appState } from "../src/lib/stores/appState.svelte";
import { summarizeSyncResult } from "../src/lib/stores/syncResult";
import Modal from "../src/lib/components/Modal.svelte";
import Drawer from "../src/lib/components/Drawer.svelte";
import TutorialModal from "../src/lib/components/TutorialModal.svelte";
import NotificationCenter from "../src/lib/components/notifications/NotificationCenter.svelte";

const body = createRawSnippet(() => ({ render: () => "<input aria-label='field' />" }));

beforeEach(() => {
  setLocale("en");
  appState.alertNotifications = [];
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  document.body.innerHTML = "";
});

describe.each([
  ["Modal", Modal],
  ["Drawer", Drawer],
])("%s backdrop and unsaved guard", (_name, Component) => {
  const props = (extra = {}) => ({
    open: true,
    title: "Dlg",
    onclose: vi.fn(),
    children: body,
    ...extra,
  });

  it("closes only when the press starts and ends on the backdrop", async () => {
    const p = props();
    const { baseElement } = render(Component as typeof Modal, p);
    const backdrop = baseElement.querySelector(".backdrop") as HTMLElement;
    const input = baseElement.querySelector("input") as HTMLElement;
    // Selection drag: press inside the dialog, release on the backdrop.
    await fireEvent.pointerDown(input);
    await fireEvent.click(backdrop);
    expect(p.onclose).not.toHaveBeenCalled();
    await fireEvent.pointerDown(backdrop);
    await fireEvent.click(backdrop);
    expect(p.onclose).toHaveBeenCalledOnce();
  });

  it("asks before closing a dirty dialog by backdrop, Escape or the X button", async () => {
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(false);
    const p = props({ dirty: true });
    const { baseElement, getByRole } = render(Component as typeof Modal, p);
    const backdrop = baseElement.querySelector(".backdrop") as HTMLElement;
    await fireEvent.pointerDown(backdrop);
    await fireEvent.click(backdrop);
    await fireEvent.click(getByRole("button", { name: "Close" }));
    document.activeElement?.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Escape", bubbles: true })
    );
    expect(confirm).toHaveBeenCalledTimes(3);
    expect(p.onclose).not.toHaveBeenCalled();
    confirm.mockReturnValue(true);
    await fireEvent.click(getByRole("button", { name: "Close" }));
    expect(p.onclose).toHaveBeenCalledOnce();
  });

  it("does not ask when clean", async () => {
    const confirm = vi.spyOn(window, "confirm");
    const p = props();
    const { getByRole } = render(Component as typeof Modal, p);
    await fireEvent.click(getByRole("button", { name: "Close" }));
    expect(confirm).not.toHaveBeenCalled();
    expect(p.onclose).toHaveBeenCalledOnce();
  });
});

describe("alerts in appState", () => {
  it("shows a repeated identical error again with a counter instead of dropping it", () => {
    appState.addToast("error", "Disk full");
    const first = appState.alertNotifications[0];
    appState.addToast("error", "Disk full");
    expect(appState.alertNotifications).toHaveLength(1);
    const again = appState.alertNotifications[0];
    expect(again.count).toBe(2);
    expect(again.id).not.toBe(first.id);
    expect(again.variant).toBe("error");
  });

  it("dismisses one alert and clears all", () => {
    appState.addToast("error", "A");
    appState.addToast("error", "B");
    appState.dismissAlert(appState.alertNotifications[0].id);
    expect(appState.alertNotifications.map((n) => n.message)).toEqual(["B"]);
    appState.clearAlerts();
    expect(appState.alertNotifications).toHaveLength(0);
  });

  it("reports skipped items as a review notification with an action", () => {
    appState.addSyncReview(3, 2);
    const item = appState.alertNotifications[0];
    expect(item.variant).toBe("warning");
    expect(item.message).toBe("3 files synced, 2 need review.");
    expect(item.actions).toHaveLength(1);
  });

  it("summarizes sync results", () => {
    expect(
      summarizeSyncResult({
        pulled: 1,
        pushed: 2,
        rulesWritten: 3,
        rulesCaptured: 1,
        rulesSkipped: 0,
      })
    ).toEqual({ synced: 7, skipped: 0 });
    expect(summarizeSyncResult({ rulesSkipped: 4 })).toEqual({ synced: 0, skipped: 4 });
    expect(summarizeSyncResult(undefined)).toEqual({ synced: 0, skipped: 0 });
  });
});

describe("NotificationCenter", () => {
  const error = {
    id: "e1",
    variant: "error" as const,
    title: "Error",
    message: "Boom",
    count: 2,
    dismissible: true,
  };
  const info = { id: "i1", variant: "info" as const, title: "Info", message: "FYI" };

  it("shows an error popup announced as an alert above an open dialog, but not info", async () => {
    const dialog = document.createElement("div");
    dialog.setAttribute("aria-modal", "true");
    document.body.append(dialog);
    render(NotificationCenter, { items: [info, error] });
    await vi.waitFor(() => {
      const popup = document.querySelector(".popup");
      expect(popup?.getAttribute("role")).toBe("alert");
      expect(popup?.textContent).toContain("Boom");
      expect(popup?.classList).toContain("over-dialog");
    });
    expect(document.querySelector(".popup")?.textContent).not.toContain("FYI");
  });

  it("lets the user dismiss one alert and clear all from the bell", async () => {
    const ondismiss = vi.fn();
    const onclear = vi.fn();
    const { getByRole } = render(NotificationCenter, { items: [error, info], ondismiss, onclear });
    await fireEvent.click(getByRole("button", { name: /^Notifications/ }));
    await fireEvent.click(getByRole("button", { name: "Dismiss alert" }));
    expect(ondismiss).toHaveBeenCalledWith("e1");
    await fireEvent.click(getByRole("button", { name: "Clear all" }));
    expect(onclear).toHaveBeenCalledOnce();
  });
});

describe("TutorialModal focus trap", () => {
  it("keeps focus inside, closes on Escape once, and restores focus", async () => {
    const trigger = document.createElement("button");
    document.body.append(trigger);
    trigger.focus();
    const onfinish = vi.fn();
    const { rerender } = render(TutorialModal, { open: true, onfinish });
    const card = document.querySelector(".tutorial-card") as HTMLElement;
    expect(document.activeElement).toBe(card);
    trigger.focus();
    expect(card.contains(document.activeElement)).toBe(true);
    card.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    expect(onfinish).toHaveBeenCalledOnce();
    await rerender({ open: false, onfinish });
    await vi.waitFor(() => {
      expect(document.activeElement).toBe(trigger);
    });
  });
});
