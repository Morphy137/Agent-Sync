import { describe, expect, it } from "vitest";
import { formatDisplayPath, formatPath, formatRootPath } from "../src/lib/formatPath";

describe("formatPath", () => {
  it("returns empty string for empty input", () => {
    expect(formatPath("")).toBe("");
    expect(formatDisplayPath("", null)).toBe("");
  });

  it("normalizes Windows backslashes and trailing slashes", () => {
    expect(formatPath("D:\\Projects\\notes\\")).toBe("D:/Projects/notes");
    expect(formatPath("/var/data/items/")).toBe("/var/data/items");
    expect(formatPath("C:\\")).toBe("C:/");
    expect(formatPath("/")).toBe("/");
  });

  it("keeps relative paths intact and normalized", () => {
    expect(formatPath("skills\\foo\\SKILL.md")).toBe("skills/foo/SKILL.md");
    expect(formatPath("CLAUDE.md")).toBe("CLAUDE.md");
  });

  it("formats paths inside the sync root as root-relative", () => {
    const root = "C:\\Users\\Morphy\\Desktop\\Morphy\\Personal Projects\\Morphy-Sync";
    expect(formatPath(`${root}\\skills\\foo\\SKILL.md`, { root })).toBe("skills/foo/SKILL.md");
    // Case-insensitive match on Windows paths.
    expect(formatPath(`${root.toLowerCase()}/rules/base.md`, { root })).toBe("rules/base.md");
    // Respects directory boundary (must not strip partial folder name).
    expect(formatPath(`${root}-backup\\notes.md`, { root })).toBe(
      "~/Desktop/Morphy/Personal Projects/Morphy-Sync-backup/notes.md"
    );
  });

  it("handles exact root path with default '.' or rootAsLeaf", () => {
    const root = "C:\\Users\\Morphy\\Desktop\\Morphy\\Personal Projects\\Morphy-Sync";
    expect(formatPath(root, { root })).toBe(".");
    expect(formatPath(root, { root, rootAsLeaf: true })).toBe("Morphy-Sync");
  });

  it("replaces Windows and Unix user home directories with ~", () => {
    expect(formatPath("C:\\Users\\Morphy\\.claude\\skills")).toBe("~/.claude/skills");
    expect(formatPath("C:\\Users\\Morphy\\.agents")).toBe("~/.agents");
    expect(formatPath("C:\\Users\\Morphy")).toBe("~");
    expect(formatPath("/Users/alice/.config/agents")).toBe("~/.config/agents");
    expect(formatPath("/home/me/.codex")).toBe("~/.codex");
    expect(formatPath("/home/me")).toBe("~");
  });

  it("does not misidentify C:/home/... as a Unix home directory", () => {
    expect(formatPath("C:/home/.claude")).toBe("C:/home/.claude");
  });

  it("uses explicit home or home location from config", () => {
    expect(formatPath("D:\\CustomHome\\.claude", { home: "D:\\CustomHome" })).toBe("~/.claude");
    expect(
      formatPath("D:\\CustomHome\\.claude\\SKILL.md", {
        locations: [{ alias: "home", path: "D:\\CustomHome" }],
      })
    ).toBe("~/.claude/SKILL.md");
  });

  it("supports optional location alias shortening without replacing home", () => {
    const locations = [
      { alias: "home", path: "C:\\Users\\Morphy" },
      { alias: "claude", path: "C:\\Users\\Morphy\\.claude" },
      { alias: "claude-skills", path: "C:\\Users\\Morphy\\.claude\\skills" },
    ];
    expect(
      formatPath("C:\\Users\\Morphy\\.claude\\skills\\foo", {
        locations,
        useAlias: true,
      })
    ).toBe("claude-skills/foo");
    expect(
      formatPath("C:\\Users\\Morphy\\.claude\\CLAUDE.md", {
        locations,
        useAlias: true,
      })
    ).toBe("claude/CLAUDE.md");
    expect(
      formatPath("C:\\Users\\Morphy\\.claude", {
        locations,
        useAlias: false,
      })
    ).toBe("~/.claude");
  });

  it("compacts deep paths while keeping short paths readable", () => {
    const deep = "C:\\Users\\Morphy\\Desktop\\Morphy\\Personal Projects\\Morphy-Sync";
    expect(formatPath(deep, { maxSegments: 2 })).toBe("~/…/Morphy-Sync");
    expect(formatPath(deep, { maxSegments: 3 })).toBe("~/…/Personal Projects/Morphy-Sync");
    expect(formatPath("C:\\Users\\Morphy\\.claude\\skills", { maxSegments: 3 })).toBe(
      "~/.claude/skills"
    );
    expect(formatPath("C:\\Users\\Morphy\\Morphy-Sync", { maxSegments: 2 })).toBe("~/Morphy-Sync");
    expect(formatPath("D:\\Work\\Team\\Projects\\Morphy-Sync", { maxSegments: 2 })).toBe(
      "D:/…/Morphy-Sync"
    );
    expect(formatPath("a/b/c/d/e.md", { maxSegments: 3 })).toBe("…/c/d/e.md");
    expect(formatPath("skills/foo/SKILL.md", { maxSegments: 3 })).toBe("skills/foo/SKILL.md");
    expect(formatPath(deep, { maxSegments: 1 })).toBe("Morphy-Sync");
  });

  it("formats config-backed display paths and root chips cleanly", () => {
    const config = {
      rootPath: "C:\\Users\\Morphy\\Desktop\\Morphy\\Personal Projects\\Morphy-Sync",
      locations: [{ alias: "home", path: "C:\\Users\\Morphy" }],
    };
    expect(formatRootPath(config.rootPath, config)).toBe("~/…/Morphy-Sync");
    expect(
      formatDisplayPath(`${config.rootPath}\\skills\\demo\\SKILL.md`, config)
    ).toBe("skills/demo/SKILL.md");
    expect(formatDisplayPath("C:\\Users\\Morphy\\.claude\\CLAUDE.md", config)).toBe(
      "~/.claude/CLAUDE.md"
    );
    expect(formatDisplayPath(config.rootPath, config, { root: "" })).toBe(
      "~/Desktop/Morphy/Personal Projects/Morphy-Sync"
    );
  });
});
