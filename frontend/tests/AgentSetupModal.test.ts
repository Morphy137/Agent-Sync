import { beforeEach, afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, waitFor } from "@testing-library/svelte";
import AgentSetupModal from "../src/lib/components/AgentSetupModal.svelte";
import { setLocale } from "../src/lib/i18n";

const mockApi = vi.hoisted(() => ({
  scanAgents: vi.fn(),
  installAgentIntegrations: vi.fn(),
  dismissAgentSetup: vi.fn(),
}));
vi.mock("../src/lib/api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/lib/api")>()),
  api: mockApi,
}));

const candidate = (id: string, canConnectMCP = true) => ({
  id,
  name: id === "codex" ? "Codex" : "Hermes",
  path: `C:/Users/test/.${id}`,
  skillPath: `C:/Users/test/.${id}/skills/agentsync/SKILL.md`,
  mcpPath: `C:/Users/test/.${id}/config.json`,
  canInstallSkill: true,
  canConnectMCP,
  configured: false,
});

beforeEach(() => {
  vi.clearAllMocks();
  setLocale("en");
  mockApi.scanAgents.mockResolvedValue({
    candidates: [candidate("codex"), candidate("hermes", false)],
    completed: false,
    cliPath: "C:/Tools/agentsync-cli.exe",
    cliFound: true,
  });
  mockApi.installAgentIntegrations.mockResolvedValue({ installed: ["codex"], warnings: [] });
  mockApi.dismissAgentSetup.mockResolvedValue({ agentSetupCompleted: true });
});
afterEach(cleanup);

describe("AgentSetupModal", () => {
  it("rescans and removes stale candidates without installing or retaining their selection", async () => {
    const view = render(AgentSetupModal, {
      open: true,
      onclose: vi.fn(),
      initialScan: {
        candidates: [{ ...candidate("arduinoIDE"), name: "Claude Code" }],
        completed: true,
        cliFound: true,
        cliPath: "C:/Tools/agentsync-cli.exe",
      } as any,
    });
    await fireEvent.click(view.getByRole("checkbox", { name: "Claude Code" }));
    await fireEvent.click(view.getByRole("button", { name: "Scan again" }));
    await waitFor(() => expect(view.queryByRole("checkbox", { name: "Claude Code" })).toBeNull());
    expect(view.getByRole("checkbox", { name: "Codex" })).toBeDefined();
    expect((view.getByRole("button", { name: "Install selected" }) as HTMLButtonElement).disabled).toBe(true);
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
  });

  it("explains managed rules before confirmation and links to them after installation", async () => {
    mockApi.installAgentIntegrations.mockResolvedValue({
      installed: ["codex"],
      warnings: [],
      ruleIds: ["agent-skill-codex", "agent-mcp-codex"],
    });
    const onreviewRules = vi.fn();
    const view = render(AgentSetupModal, {
      open: true,
      onclose: vi.fn(),
      onreviewRules,
    });
    await fireEvent.click(view.getByRole("button", { name: "Show details" }));
    expect(view.getByText(/creates local one-way sync rules/)).toBeDefined();
    await fireEvent.keyDown(window, { key: "Escape" });
    await fireEvent.click(await waitFor(() => view.getByRole("checkbox", { name: /Codex/ })));
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
    await fireEvent.click(view.getByRole("button", { name: "Install selected" }));
    expect(await view.findByText("Managed by 2 local sync rules.")).toBeDefined();
    await fireEvent.click(view.getByRole("button", { name: "View sync rules" }));
    expect(onreviewRules).toHaveBeenCalledTimes(1);
  });

  it("can reopen with a ready scan while ignoring an earlier pending response", async () => {
    let resolveOld: (value: unknown) => void = () => {};
    mockApi.scanAgents.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveOld = resolve;
        })
    );
    const onclose = vi.fn();
    const view = render(AgentSetupModal, { open: true, onclose });
    await waitFor(() => expect(mockApi.scanAgents).toHaveBeenCalledTimes(1));
    await view.rerender({ open: false, onclose });
    await view.rerender({
      open: true,
      onclose,
      initialScan: {
        candidates: [candidate("codex")],
        completed: false,
        cliPath: "C:/cli.exe",
        cliFound: true,
      } as any,
    });
    await waitFor(() => expect(view.getByRole("checkbox", { name: "Codex" })).toBeDefined());
    resolveOld({
      candidates: [candidate("hermes")],
      completed: false,
      cliPath: "",
      cliFound: false,
    });
    await Promise.resolve();
    expect(view.queryByRole("checkbox", { name: "Hermes" })).toBeNull();
    expect(view.queryByText("Scanning agent folders…")).toBeNull();
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
  });

  it("reports a partial installation and its exact paths without announcing success", async () => {
    mockApi.installAgentIntegrations.mockRejectedValue(
      '[agent_setup_failed] {"reason":"partial_installation","paths":"C:/test/skills/agentsync/SKILL.md"}'
    );
    const oncomplete = vi.fn();
    const view = render(AgentSetupModal, { open: true, onclose: vi.fn(), oncomplete });
    await fireEvent.click(await waitFor(() => view.getByRole("checkbox", { name: /Codex/ })));
    await fireEvent.click(view.getByRole("button", { name: "Install selected" }));
    await waitFor(() =>
      expect(view.getByRole("alert").textContent).toContain("C:/test/skills/agentsync/SKILL.md")
    );
    expect(view.queryByText(/Configuration installed/)).toBeNull();
    expect(oncomplete).not.toHaveBeenCalled();
  });

  it("scans read-only and never installs before explicit selection and confirmation", async () => {
    const { getByText, getByRole } = render(AgentSetupModal, { open: true, onclose: vi.fn() });
    await waitFor(() => expect(getByText("Codex")).toBeDefined());
    expect(mockApi.scanAgents).toHaveBeenCalledTimes(1);
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
    expect((getByRole("button", { name: "Install selected" }) as HTMLButtonElement).disabled).toBe(
      true
    );
    expect((getByRole("checkbox", { name: /Codex/ }) as HTMLInputElement).checked).toBe(false);
    await fireEvent.click(getByRole("button", { name: "Show details" }));
    expect(getByText(/Finding a folder does not verify/)).toBeDefined();
  });

  it("submits only the selected client and shows completion without claiming a live connection", async () => {
    const oncomplete = vi.fn();
    const { getByRole, getByText } = render(AgentSetupModal, {
      open: true,
      onclose: vi.fn(),
      oncomplete,
    });
    const checkbox = await waitFor(() => getByRole("checkbox", { name: /Codex/ }));
    await fireEvent.click(checkbox);
    await fireEvent.click(getByRole("button", { name: "Install selected" }));
    await waitFor(() =>
      expect(mockApi.installAgentIntegrations).toHaveBeenCalledWith({
        agentIds: ["codex"],
        installSkill: true,
        connectMCP: true,
        confirm: true,
      })
    );
    await waitFor(() => expect(getByText(/Configuration installed/)).toBeDefined());
    expect(oncomplete).toHaveBeenCalledTimes(1);
    expect(mockApi.dismissAgentSetup).not.toHaveBeenCalled();
  });

  it("requires turning off MCP when the CLI is missing and still allows skill-only setup", async () => {
    mockApi.scanAgents.mockResolvedValue({
      candidates: [candidate("codex")],
      cliFound: false,
      cliPath: "",
      completed: false,
    });
    const { getByRole, getByText } = render(AgentSetupModal, { open: true, onclose: vi.fn() });
    await waitFor(() => expect(getByText(/CLI was not found/)).toBeDefined());
    await fireEvent.click(getByRole("checkbox", { name: /Codex/ }));
    expect((getByRole("button", { name: "Install selected" }) as HTMLButtonElement).disabled).toBe(
      true
    );
    await fireEvent.click(getByRole("switch", { name: "Connect AgentSync MCP" }));
    await fireEvent.click(getByRole("button", { name: "Install selected" }));
    await waitFor(() =>
      expect(mockApi.installAgentIntegrations).toHaveBeenCalledWith(
        expect.objectContaining({ installSkill: true, connectMCP: false })
      )
    );
  });

  it("keeps failed setup open without marking onboarding complete", async () => {
    mockApi.installAgentIntegrations.mockRejectedValue(new Error("Cannot save configuration"));
    const oncomplete = vi.fn();
    const { getByRole, getByText } = render(AgentSetupModal, {
      open: true,
      onclose: vi.fn(),
      oncomplete,
    });
    await fireEvent.click(await waitFor(() => getByRole("checkbox", { name: /Codex/ })));
    await fireEvent.click(getByRole("button", { name: "Install selected" }));
    await waitFor(() => expect(getByText("Cannot save configuration")).toBeDefined());
    expect(oncomplete).not.toHaveBeenCalled();
    expect(mockApi.dismissAgentSetup).not.toHaveBeenCalled();
  });

  it("remembers only an explicit skip, not closing the dialog", async () => {
    const onclose = vi.fn();
    const { getByRole } = render(AgentSetupModal, { open: true, onclose });
    await waitFor(() => getByRole("button", { name: "Skip setup" }));
    await fireEvent.click(getByRole("button", { name: "Close" }));
    expect(onclose).toHaveBeenCalled();
    expect(mockApi.dismissAgentSetup).not.toHaveBeenCalled();
  });

  it("persists an explicit skip without installing anything", async () => {
    const onclose = vi.fn();
    const oncomplete = vi.fn();
    const { getByRole } = render(AgentSetupModal, { open: true, onclose, oncomplete });
    const skip = getByRole("button", { name: "Skip setup" }) as HTMLButtonElement;
    await waitFor(() => expect(skip.disabled).toBe(false));
    await fireEvent.click(skip);
    await waitFor(() => expect(mockApi.dismissAgentSetup).toHaveBeenCalledTimes(1));
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
    expect(oncomplete).toHaveBeenCalledTimes(1);
    expect(onclose).toHaveBeenCalledTimes(1);
  });
});
