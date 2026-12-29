import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, fireEvent, cleanup, waitFor } from "@testing-library/svelte";
import { setLocale } from "../src/lib/i18n";

const mockApi = vi.hoisted(() => ({ getRepoFileDiff: vi.fn() }));

vi.mock("../src/lib/api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/lib/api")>()),
  api: mockApi,
}));

import SyncPreviewModal from "../src/lib/components/SyncPreviewModal.svelte";

function planWithConflicts(paths: string[]) {
  return {
    fingerprint: "fp",
    direction: "conflict",
    conflicts: paths.map((path) => ({ path, reason: "remote_and_local_overlap" })),
    commitPreview: paths,
    ahead: 0,
    behind: 1,
  } as any;
}

function conflictDiff(left: string, right: string) {
  const side = (role: string, hash: string) => ({
    role,
    name: "",
    path: "shared/AGENTS.md",
    exists: true,
    modTime: "",
    hash,
  });
  return {
    leftLabel: "this_pc",
    rightLabel: "repository",
    left,
    right,
    binary: false,
    transform: false,
    leftSide: side("this_pc", "local-hash"),
    rightSide: side("repository", "repo-hash"),
    changed: "both",
  };
}

describe("SyncPreviewModal.svelte", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    setLocale("en");
  });
  afterEach(() => cleanup());

  it("shows every conflict undecided and blocks the sync until each one is decided", async () => {
    const onconfirm = vi.fn();
    const { getByText, getAllByText, getByRole, container } = render(SyncPreviewModal, {
      open: true,
      plan: planWithConflicts(["shared/AGENTS.md", "skills/review/SKILL.md"]),
      onclose: vi.fn(),
      onconfirm,
    });

    expect(container.querySelector(".status-dot")).toBeNull();
    expect(getByText("Local (this PC)")).toBeDefined();
    expect(getByText("Incoming (repository)")).toBeDefined();
    expect(getAllByText("Not decided")).toHaveLength(2);
    expect(getByText("Decide 2 conflicts before syncing.")).toBeDefined();
    const sync = getByRole("button", { name: "Start Sync" }) as HTMLButtonElement;
    expect(sync.disabled).toBe(true);

    const first = getByRole("group", { name: "Version for shared/AGENTS.md" });
    await fireEvent.click(first.querySelector("button")!);
    expect(getByText("Decide 1 conflict before syncing.")).toBeDefined();
    const second = getByRole("group", { name: "Version for skills/review/SKILL.md" });
    await fireEvent.click(second.querySelectorAll("button")[1]);
    expect(sync.disabled).toBe(false);

    await fireEvent.click(sync);
    expect(onconfirm).toHaveBeenCalledWith([
      { path: "shared/AGENTS.md", resolution: "keep_local" },
      { path: "skills/review/SKILL.md", resolution: "keep_repo" },
    ]);
  });

  it("applies one version to all files only when asked", async () => {
    const onconfirm = vi.fn();
    const { getByRole } = render(SyncPreviewModal, {
      open: true,
      plan: planWithConflicts(["shared/AGENTS.md", "notes/todo.md"]),
      onclose: vi.fn(),
      onconfirm,
    });

    await fireEvent.click(getByRole("button", { name: "Apply This PC to all" }));
    await fireEvent.click(getByRole("button", { name: "Start Sync" }));
    expect(onconfirm).toHaveBeenCalledWith([
      { path: "shared/AGENTS.md", resolution: "keep_local" },
      { path: "notes/todo.md", resolution: "keep_local" },
    ]);
  });

  it("brings the decision made in the comparison back, with the versions it was made on", async () => {
    mockApi.getRepoFileDiff.mockResolvedValue(
      conflictDiff("# Rules\nuse tabs\nend\n", "# Rules\nuse spaces\nend\nnew\n")
    );
    const onconfirm = vi.fn();
    const { getByRole, findByRole, getByText, queryByRole } = render(SyncPreviewModal, {
      open: true,
      plan: planWithConflicts(["shared/AGENTS.md"]),
      onclose: vi.fn(),
      onconfirm,
    });

    await fireEvent.click(getByRole("button", { name: "View differences in shared/AGENTS.md" }));
    expect(mockApi.getRepoFileDiff).toHaveBeenCalledWith("shared/AGENTS.md", "conflict");
    await fireEvent.click(
      await findByRole("button", { name: "Use the repository's version in change 1" })
    );
    await fireEvent.click(getByRole("button", { name: "Save the merged version in both files" }));
    await waitFor(() => expect(queryByRole("button", { name: /in change 1/ })).toBeNull());
    expect(getByText("Uses a combined version")).toBeDefined();

    await fireEvent.click(getByRole("button", { name: "Start Sync" }));
    expect(onconfirm).toHaveBeenCalledWith([
      {
        path: "shared/AGENTS.md",
        resolution: "merge",
        content: "# Rules\nuse spaces\nend\n",
        expectedLocalHash: "local-hash",
        expectedRepoHash: "repo-hash",
      },
    ]);
  });

  it("keeps a whole version picked in the comparison", async () => {
    mockApi.getRepoFileDiff.mockResolvedValue(conflictDiff("mine\n", "theirs\n"));
    const onconfirm = vi.fn();
    const { getByRole, findByRole } = render(SyncPreviewModal, {
      open: true,
      plan: planWithConflicts(["shared/AGENTS.md"]),
      onclose: vi.fn(),
      onconfirm,
    });

    await fireEvent.click(getByRole("button", { name: "View differences in shared/AGENTS.md" }));
    await fireEvent.click(await findByRole("button", { name: "Use the repository's version" }));
    await fireEvent.click(
      getByRole("button", { name: "Replace the file in this PC with the one from the repository" })
    );
    await fireEvent.click(getByRole("button", { name: "Start Sync" }));
    expect(onconfirm).toHaveBeenCalledWith([
      {
        path: "shared/AGENTS.md",
        resolution: "keep_repo",
        expectedLocalHash: "local-hash",
        expectedRepoHash: "repo-hash",
      },
    ]);
  });

  it("confirms without resolutions when nothing conflicts", async () => {
    const onconfirm = vi.fn();
    const { getByRole, queryByText } = render(SyncPreviewModal, {
      open: true,
      plan: { ...planWithConflicts([]), direction: "up" },
      onclose: vi.fn(),
      onconfirm,
    });

    expect(queryByText(/Conflicts \(/)).toBeNull();
    await fireEvent.click(getByRole("button", { name: "Start Sync" }));
    expect(onconfirm).toHaveBeenCalledWith([]);
  });
});
