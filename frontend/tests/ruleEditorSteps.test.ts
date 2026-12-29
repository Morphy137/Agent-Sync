import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, fireEvent, waitFor, cleanup } from "@testing-library/svelte";
import { setLocale } from "../src/lib/i18n";
import { appState } from "../src/lib/stores/appState.svelte";
import {
  directionExplanation,
  errorsForSteps,
  invalidSteps,
  placeOfSource,
  stepErrors,
} from "../src/lib/components/rules/ruleSteps";
import { VALIDATION_KEYS } from "../src/lib/components/rules/ruleUi";

const mockApi = vi.hoisted(() => ({
  saveRule: vi.fn(),
  getStatus: vi.fn(),
  getRulesReport: vi.fn(),
  getRuleCategories: vi.fn(),
  listRepoTree: vi.fn(),
  listSubscriptions: vi.fn(),
  getSubscriptionTree: vi.fn(),
  detectSource: vi.fn(),
  suggestRuleCategory: vi.fn(),
  suggestPlacement: vi.fn(),
  listLocations: vi.fn(),
  selectFolder: vi.fn(),
}));

vi.mock("../src/lib/api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/lib/api")>()),
  api: mockApi,
}));

import RuleEditorModal from "../src/lib/components/rules/RuleEditorModal.svelte";

const existingRule = {
  id: "r_1",
  name: "Agent instructions",
  enabled: true,
  source: { origin: "repo", path: "shared/AGENTS.md" },
  kind: "auto",
  destinations: [
    { id: "d_1", location: "claude", path: "CLAUDE.md", mode: "two_way", enabled: true },
  ],
};

const locations = [
  { alias: "claude", path: "C:/home/.claude", builtin: false, exists: true, ruleCount: 1 },
];

type View = ReturnType<typeof render>;

const press = (view: View, name: string) => fireEvent.click(view.getByRole("button", { name }));
const stepHeading = (view: View) =>
  view
    .getAllByRole("heading", { level: 3 })
    .find((h) => h.hasAttribute("data-step-heading") && h.closest("section:not([hidden])"))!;

async function renderNew(presetSource: unknown = null) {
  appState.openRuleEditor({ scope: "local", presetSource: presetSource as any });
  const view = render(RuleEditorModal);
  if (presetSource) await waitFor(() => expect(mockApi.detectSource).toHaveBeenCalled());
  return view;
}

async function renderEdit(rule: unknown = existingRule) {
  appState.openRuleEditor({ rule: rule as any, scope: "repo" });
  const view = render(RuleEditorModal);
  await waitFor(() => expect(mockApi.listLocations).toHaveBeenCalled());
  return view;
}

describe("rule editor steps", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    setLocale("en");
    appState.config = { rootPath: "C:/repo" } as any;
    mockApi.getStatus.mockResolvedValue({ rulesPending: 0 });
    mockApi.getRulesReport.mockResolvedValue({ rules: [], collisions: [], unmapped: [] });
    mockApi.getRuleCategories.mockResolvedValue([]);
    mockApi.listLocations.mockResolvedValue(locations);
    mockApi.listRepoTree.mockResolvedValue([]);
    mockApi.listSubscriptions.mockResolvedValue([]);
    mockApi.suggestRuleCategory.mockResolvedValue("uncategorized");
    mockApi.suggestPlacement.mockResolvedValue({
      label: "Claude Code",
      location: "claude",
      path: "CLAUDE.md",
      mode: "two_way",
      detected: true,
    });
    mockApi.detectSource.mockResolvedValue({
      kind: "instructions",
      kindId: "instructions",
      name: "AGENTS",
      baseName: "AGENTS.md",
      isDir: false,
    });
    mockApi.saveRule.mockResolvedValue({ rule: existingRule, collisions: [] });
  });

  afterEach(() => {
    appState.closeRuleEditor();
    cleanup();
  });

  it("starts on the source step with a progress indicator and no Back button", async () => {
    const view = await renderNew();
    const current = view.getAllByRole("button", { current: "step" });
    expect(current).toHaveLength(1);
    expect(current[0].textContent).toContain("Source");
    expect(view.queryByRole("button", { name: "Back" })).toBeNull();
    expect(view.queryByRole("button", { name: "Save rule" })).toBeNull();
    // Later steps cannot be skipped on a new rule.
    expect((view.getByRole("button", { name: "Options" }) as HTMLButtonElement).disabled).toBe(
      true
    );
  });

  it("links the source error to its field and moves focus to it", async () => {
    const view = await renderNew();
    await press(view, "Next");
    const group = await view.findByRole("radiogroup", { name: "Source" });
    expect(group.getAttribute("aria-invalid")).toBe("true");
    const message = view.getByText("Choose a source file or folder.");
    expect(group.getAttribute("aria-describedby")).toBe(message.id);
    expect(message.getAttribute("role")).toBe("alert");
    await waitFor(() => expect(document.activeElement?.getAttribute("role")).toBe("radio"));
    expect(group.contains(document.activeElement)).toBe(true);
    expect(stepHeading(view).textContent).toContain("Step 1 of 3");
  });

  it("validates the destination step on Next and focuses the first invalid field", async () => {
    const view = await renderNew({ origin: "repo", path: "shared/AGENTS.md" });
    await press(view, "Next");
    expect(stepHeading(view).textContent).toContain("Step 2 of 3");

    await press(view, "Next");
    const location = await view.findByRole("combobox", { name: /^Location/ });
    expect(location.getAttribute("aria-invalid")).toBe("true");
    expect(location.getAttribute("aria-describedby")).toBeTruthy();
    await waitFor(() => expect(document.activeElement).toBe(location));
    expect(view.queryByRole("heading", { name: /Step 3/ })).toBeNull();

    const path = view.getByLabelText("Destination path and name");
    expect(path.getAttribute("aria-invalid")).toBe("true");
    const describedBy = path.getAttribute("aria-describedby")!.split(" ");
    const texts = describedBy.map((id) => document.getElementById(id)?.textContent);
    expect(texts).toContain("Enter the path or final name.");
  });

  it("keeps everything entered when going back and forward", async () => {
    const view = await renderNew({ origin: "repo", path: "shared/AGENTS.md" });
    await press(view, "Next");
    await fireEvent.click(await view.findByRole("combobox", { name: /^Location/ }));
    await fireEvent.click(await view.findByRole("option", { name: /claude/ }));
    await view.findByText("Detected: Claude Code");
    await fireEvent.input(view.getByLabelText("Destination path and name"), {
      target: { value: "docs/MY.md" },
    });
    await press(view, "Next");
    await fireEvent.input(view.getByLabelText("Name"), { target: { value: "My rule" } });

    await press(view, "Back");
    await press(view, "Back");
    const selectedBase = document.querySelector(".selection-base .middle-ellipsis");
    expect(selectedBase?.getAttribute("title")).toBe("shared/AGENTS.md");
    expect(selectedBase?.textContent).toBe("shared/AGENTS.md");
    await press(view, "Next");
    expect((view.getByLabelText("Destination path and name") as HTMLInputElement).value).toBe(
      "docs/MY.md"
    );
    await press(view, "Next");
    expect((view.getByLabelText("Name") as HTMLInputElement).value).toBe("My rule");
    expect(mockApi.suggestPlacement).toHaveBeenCalledTimes(1);
  });

  it("explains each direction in plain words with the uniform place names", async () => {
    const view = await renderEdit();
    await press(view, "Options");
    const openDirectionHelp = async () => {
      const btn = document.querySelector<HTMLButtonElement>(".direction-row .help-trigger")!;
      await fireEvent.click(btn);
    };
    await openDirectionHelp();
    expect(
      view.getByText(
        /Edits made in the destination \(This PC\) are copied back to the source \(Repository\)/
      )
    ).toBeDefined();
    await fireEvent.keyDown(window, { key: "Escape" });
    await fireEvent.click(view.getByRole("radio", { name: "One-way" }));
    await openDirectionHelp();
    expect(view.getByText(/The source \(Repository\) always wins/)).toBeDefined();
    await fireEvent.keyDown(window, { key: "Escape" });
    await fireEvent.click(view.getByRole("radio", { name: "Create only" }));
    await openDirectionHelp();
    expect(view.getByText(/written once, only if the file does not exist yet/)).toBeDefined();
    expect(view.getByText(/Copies AGENTS\.md from Repository to 1 destination:/)).toBeDefined();
  });

  it("names a subscription source Server and says it always wins", async () => {
    const view = await renderEdit({
      ...existingRule,
      source: { origin: "subscription", subscription: "s_1", path: "AGENTS.md" },
    });
    await press(view, "Options");
    const btn = document.querySelector<HTMLButtonElement>(".direction-row .help-trigger")!;
    await fireEvent.click(btn);
    expect(view.getByText(/The source \(Server\) is read-only, so it always wins/)).toBeDefined();
  });

  it("lets an existing rule jump to any step and save from the first one", async () => {
    const view = await renderEdit();
    expect((view.getByRole("button", { name: "Options" }) as HTMLButtonElement).disabled).toBe(
      false
    );
    await press(view, "Save rule");
    await waitFor(() => expect(mockApi.saveRule).toHaveBeenCalled());
    expect(mockApi.saveRule.mock.calls[0][0]).toMatchObject({
      id: "r_1",
      name: "Agent instructions",
    });
    await waitFor(() => expect(appState.ruleEditor.open).toBe(false));
  });

  it("jumps to the step with the error when saving an invalid rule", async () => {
    const view = await renderEdit();
    await press(view, "Options");
    await fireEvent.input(view.getByLabelText("Name"), { target: { value: " " } });
    await fireEvent.click(view.getByRole("button", { name: /^Source/ }));
    await press(view, "Save rule");
    const name = await view.findByLabelText("Name");
    expect(name.getAttribute("aria-invalid")).toBe("true");
    await waitFor(() => expect(document.activeElement).toBe(name));
    expect(mockApi.saveRule).not.toHaveBeenCalled();
  });

  describe("unsaved changes", () => {
    const escape = () => fireEvent.keyDown(document, { key: "Escape" });

    it("closes straight away when nothing changed", async () => {
      await renderEdit();
      await escape();
      await waitFor(() => expect(appState.ruleEditor.open).toBe(false));
    });

    it("asks before discarding edits and lets the user keep editing", async () => {
      const view = await renderEdit();
      await press(view, "Options");
      await fireEvent.input(view.getByLabelText("Name"), { target: { value: "Renamed" } });

      await escape();
      expect(await view.findByRole("dialog", { name: "Discard your changes?" })).toBeDefined();
      expect(appState.ruleEditor.open).toBe(true);
      await waitFor(() => expect(document.activeElement?.textContent).toContain("Keep editing"));

      await escape();
      await waitFor(() =>
        expect(view.queryByRole("dialog", { name: "Discard your changes?" })).toBeNull()
      );
      expect(appState.ruleEditor.open).toBe(true);
      expect((view.getByLabelText("Name") as HTMLInputElement).value).toBe("Renamed");
    });

    it("discards the edits from the X button after confirming", async () => {
      const view = await renderEdit();
      await press(view, "Options");
      await fireEvent.input(view.getByLabelText("Name"), { target: { value: "Renamed" } });
      await fireEvent.click(view.getByRole("button", { name: "Close" }));
      await fireEvent.click(await view.findByRole("button", { name: "Discard changes" }));
      await waitFor(() => expect(appState.ruleEditor.open).toBe(false));
      expect(mockApi.saveRule).not.toHaveBeenCalled();
    });

    it("does not count automatic detection as an edit", async () => {
      await renderNew({ origin: "repo", path: "shared/AGENTS.md" });
      await escape();
      await waitFor(() => expect(appState.ruleEditor.open).toBe(false));
    });
  });
});

describe("ruleSteps helpers", () => {
  const errors = {
    source: VALIDATION_KEYS.sourceRequired,
    name: VALIDATION_KEYS.nameRequired,
    byDestination: { d1: { path: VALIDATION_KEYS.pathRequired } },
  };

  it("splits errors per step", () => {
    expect(stepErrors(errors, "source")).toEqual({
      source: VALIDATION_KEYS.sourceRequired,
      byDestination: {},
    });
    expect(stepErrors(errors, "destination").byDestination).toEqual(errors.byDestination);
    expect(stepErrors(errors, "options").name).toBe(VALIDATION_KEYS.nameRequired);
    expect(invalidSteps(errors)).toEqual(["source", "destination", "options"]);
    expect(errorsForSteps(errors, ["options"])).toEqual({
      name: VALIDATION_KEYS.nameRequired,
      byDestination: {},
    });
  });

  it("maps origins to the uniform place names", () => {
    expect(placeOfSource("repo")).toBe("repo");
    expect(placeOfSource("local")).toBe("local");
    expect(placeOfSource("subscription")).toBe("server");
  });

  it("picks the explanation, forcing one-way for transforms and read-only sources", () => {
    const draft = { mode: "two_way", transform: "none" } as const;
    expect(directionExplanation(draft, false, "repo")).toBe("two_way");
    expect(directionExplanation(draft, false, "subscription")).toBe("read_only");
    expect(directionExplanation({ mode: "two_way", transform: "json_merge" }, false, "repo")).toBe(
      "one_way"
    );
    expect(directionExplanation({ mode: "create_only", transform: "none" }, true, "local")).toBe(
      "create_only"
    );
  });
});
