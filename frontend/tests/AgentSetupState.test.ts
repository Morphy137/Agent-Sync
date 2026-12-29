import { beforeEach, describe, expect, it, vi } from "vitest";
import { appState } from "../src/lib/stores/appState.svelte";

const mockApi = vi.hoisted(() => ({
  scanAgents: vi.fn(),
  installAgentIntegrations: vi.fn(),
  getConfig: vi.fn(),
  getGitInfo: vi.fn(),
  getStatus: vi.fn(),
  getRulesReport: vi.fn(),
}));
vi.mock("../src/lib/stores/updates.svelte", () => ({
  updateState: { loadInfo: vi.fn(), startAutoCheck: vi.fn() },
}));
vi.mock("../src/lib/api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/lib/api")>()),
  api: mockApi,
}));

beforeEach(() => {
  vi.clearAllMocks();
  appState.configLoaded = false;
  mockApi.getConfig.mockResolvedValue({ rootPath: "C:/repo", tutorialCompleted: true });
  mockApi.getGitInfo.mockResolvedValue(null);
  mockApi.getStatus.mockResolvedValue(null);
  mockApi.getRulesReport.mockResolvedValue(null);
  appState.agentSetupOpen = false;
  appState.agentScan = null;
  appState.alertNotifications = [];
  appState.config = { rootPath: "C:/repo", agentSetupCompleted: false } as any;
  mockApi.scanAgents.mockResolvedValue({
    candidates: [],
    completed: false,
    cliFound: false,
    cliPath: "",
  });
});

describe("agent setup startup", () => {
  it("does not reopen setup after manual dismissal while initial refresh is pending", async () => {
    let releaseRefresh: (value: null) => void = () => {};
    mockApi.getStatus.mockImplementationOnce(() => new Promise((resolve) => {
      releaseRefresh = resolve;
    }));
    const pending = appState.loadInitialData();
    await vi.waitFor(() => {
      expect(appState.configLoaded).toBe(true);
      expect(mockApi.getStatus).toHaveBeenCalledTimes(1);
    });
    expect(mockApi.scanAgents).not.toHaveBeenCalled();
    appState.openAgentSetup();
    appState.closeAgentSetup();
    releaseRefresh(null);
    await pending;
    await Promise.resolve();
    expect(appState.agentSetupOpen).toBe(false);
    expect(appState.agentScan).toBeNull();
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
    expect(appState.alertNotifications).toHaveLength(0);
  });

  it("offers startup setup after initial refresh when no manual interaction intervenes", async () => {
    await appState.loadInitialData();
    await vi.waitFor(() => expect(appState.agentSetupOpen).toBe(true));
    expect(mockApi.scanAgents).toHaveBeenCalledTimes(1);
    expect(appState.agentScan?.completed).toBe(false);
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
    expect(appState.alertNotifications).toHaveLength(0);
  });
  it("ignores a late startup scan after manual setup was opened and dismissed", async () => {
    let resolveStartup: (value: unknown) => void = () => {};
    mockApi.scanAgents.mockImplementationOnce(() => new Promise((resolve) => {
      resolveStartup = resolve;
    }));
    const pending = appState.scanAgentsAtStartup();
    appState.openAgentSetup();
    appState.closeAgentSetup();
    resolveStartup({ candidates: [], completed: false, cliFound: false, cliPath: "" });
    await pending;
    expect(appState.agentSetupOpen).toBe(false);
    expect(appState.agentScan).toBeNull();
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
  });

  it("scans at startup and offers first-time setup without installing anything", async () => {
    await appState.scanAgentsAtStartup();
    expect(mockApi.scanAgents).toHaveBeenCalledTimes(1);
    expect(appState.agentSetupOpen).toBe(true);
    expect(mockApi.installAgentIntegrations).not.toHaveBeenCalled();
  });

  it("ignores a late startup error once a manual scan supersedes it", async () => {
    let rejectStartup: (reason: Error) => void = () => {};
    mockApi.scanAgents.mockImplementationOnce(() => new Promise((_resolve, reject) => {
      rejectStartup = reject;
    }));
    const pending = appState.scanAgentsAtStartup();
    appState.openAgentSetup();
    rejectStartup(new Error("Outdated startup failure"));
    await pending;
    expect(appState.agentSetupOpen).toBe(true);
    expect(appState.agentScan).toBeNull();
    expect(appState.alertNotifications).toHaveLength(0);
  });

  it("still scans after setup was completed, without prompting again", async () => {
    mockApi.scanAgents.mockResolvedValue({
      candidates: [],
      completed: true,
      cliFound: true,
      cliPath: "C:/cli.exe",
    });
    await appState.scanAgentsAtStartup();
    expect(mockApi.scanAgents).toHaveBeenCalledTimes(1);
    expect(appState.agentSetupOpen).toBe(false);
    expect(appState.agentScan?.completed).toBe(true);
  });

  it("reports a failed scan without marking setup complete or opening a broken prompt", async () => {
    mockApi.scanAgents.mockRejectedValue(new Error("Folder scan failed"));
    await appState.scanAgentsAtStartup();
    expect(appState.agentSetupOpen).toBe(false);
    expect(appState.config?.agentSetupCompleted).toBe(false);
    expect(appState.alertNotifications).toHaveLength(1);
  });
});
