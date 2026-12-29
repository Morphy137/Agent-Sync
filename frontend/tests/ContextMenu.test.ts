import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { tick } from "svelte";
import { cleanup, fireEvent, render, waitFor } from "@testing-library/svelte";
import { Pencil, Trash2 } from "@lucide/svelte";
import ContextMenu, { type ContextMenuItem } from "../src/lib/components/ContextMenu.svelte";

function makeItems(overrides: Partial<Record<string, () => void>> = {}): ContextMenuItem[] {
  return [
    {
      id: "edit",
      label: "Edit",
      icon: Pencil,
      onselect: overrides.edit ?? vi.fn(),
    },
    {
      id: "disabled",
      label: "Disabled",
      disabled: true,
      onselect: overrides.disabled ?? vi.fn(),
    },
    {
      id: "delete",
      label: "Delete",
      icon: Trash2,
      danger: true,
      separatorBefore: true,
      onselect: overrides.delete ?? vi.fn(),
    },
  ];
}

describe("ContextMenu.svelte", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 800 });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 600 });
  });

  afterEach(() => {
    cleanup();
  });

  it("renders into document.body with roles, separator, danger variant and disabled state", async () => {
    const { getByRole, queryByRole } = render(ContextMenu, {
      open: true,
      x: 120,
      y: 80,
      label: "Rule options",
      items: makeItems(),
      onclose: vi.fn(),
    });
    const menu = getByRole("menu", { name: "Rule options" });
    expect(menu.parentElement).toBe(document.body);
    expect(menu.querySelector('[role="separator"]')).not.toBeNull();
    expect(getByRole("menuitem", { name: "Delete" }).classList.contains("danger")).toBe(true);
    expect((getByRole("menuitem", { name: "Disabled" }) as HTMLButtonElement).disabled).toBe(true);
    await tick();
    expect(document.activeElement).toBe(getByRole("menuitem", { name: "Edit" }));
    expect(queryByRole("menu")).toBe(menu);
  });

  it("clamps position inside the viewport when near right, bottom or top-left edges", async () => {
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue({
      width: 200,
      height: 150,
      top: 0,
      left: 0,
      right: 200,
      bottom: 150,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    });

    const view = render(ContextMenu, {
      open: true,
      x: 780,
      y: 590,
      label: "Options",
      items: makeItems(),
      onclose: vi.fn(),
    });
    await tick();
    const menu = view.getByRole("menu", { name: "Options" });
    expect(menu.style.left).toBe("592px");
    expect(menu.style.top).toBe("442px");
    expect(menu.style.transformOrigin).toBe("bottom right");

    await view.rerender({ x: -20, y: -10 });
    await tick();
    expect(menu.style.left).toBe("8px");
    expect(menu.style.top).toBe("8px");
    expect(menu.style.transformOrigin).toBe("top left");
  });

  it("supports Arrow, Home and End navigation while skipping disabled items", async () => {
    const { getByRole } = render(ContextMenu, {
      open: true,
      x: 40,
      y: 40,
      label: "Options",
      items: makeItems(),
      onclose: vi.fn(),
    });
    await tick();
    const edit = getByRole("menuitem", { name: "Edit" });
    const del = getByRole("menuitem", { name: "Delete" });
    expect(document.activeElement).toBe(edit);

    await fireEvent.keyDown(edit, { key: "ArrowDown" });
    expect(document.activeElement).toBe(del);
    await fireEvent.keyDown(del, { key: "ArrowDown" });
    expect(document.activeElement).toBe(edit);
    await fireEvent.keyDown(edit, { key: "ArrowUp" });
    expect(document.activeElement).toBe(del);
    await fireEvent.keyDown(del, { key: "Home" });
    expect(document.activeElement).toBe(edit);
    await fireEvent.keyDown(edit, { key: "End" });
    expect(document.activeElement).toBe(del);
  });

  it("dismisses on Escape, Tab and outside pointerdown, and ignores inside pointerdown", async () => {
    const onclose = vi.fn();
    const { getByRole } = render(ContextMenu, {
      open: true,
      x: 40,
      y: 40,
      label: "Options",
      items: makeItems(),
      onclose,
    });
    const menu = getByRole("menu", { name: "Options" });
    await fireEvent.pointerDown(menu);
    expect(onclose).not.toHaveBeenCalled();

    await fireEvent.pointerDown(document.body);
    expect(onclose).toHaveBeenLastCalledWith(false);

    const esc = new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true });
    menu.dispatchEvent(esc);
    expect(esc.defaultPrevented).toBe(true);
    expect(onclose).toHaveBeenLastCalledWith(true);

    await fireEvent.keyDown(menu, { key: "Tab" });
    expect(onclose).toHaveBeenLastCalledWith(false);
  });

  it("closes before invoking the selected item action and holds unmount while closing", async () => {
    const order: string[] = [];
    const onclose = vi.fn(() => order.push("close"));
    const items = makeItems({ edit: () => order.push("select") });
    const view = render(ContextMenu, {
      open: true,
      x: 40,
      y: 40,
      label: "Options",
      items,
      onclose,
    });
    await fireEvent.click(view.getByRole("menuitem", { name: "Edit" }));
    expect(order).toEqual(["close", "select"]);

    await view.rerender({ open: false });
    const closing = view.queryByRole("menu", { name: "Options" });
    expect(closing?.getAttribute("data-state")).toBe("closing");
    await waitFor(() => expect(view.queryByRole("menu", { name: "Options" })).toBeNull());
  });
});
