import { describe, expect, it } from "vitest";
import { findMatches, stepMatch } from "../src/lib/fileFind";

describe("file find", () => {
  it("finds every occurrence regardless of case", () => {
    expect(findMatches("Foo foo FOO", "foo")).toEqual([0, 4, 8]);
    expect(findMatches("aaaa", "aa")).toEqual([0, 1, 2]);
    expect(findMatches("text", "")).toEqual([]);
    expect(findMatches("text", "zzz")).toEqual([]);
  });

  it("steps forward past the selected match and wraps around", () => {
    const matches = [0, 8, 16];
    expect(stepMatch(matches, 0, 0, 1)).toBe(0);
    expect(stepMatch(matches, 0, 3, 1)).toBe(1);
    expect(stepMatch(matches, 16, 19, 1)).toBe(0);
  });

  it("steps backward before the selected match and wraps around", () => {
    const matches = [0, 8, 16];
    expect(stepMatch(matches, 8, 11, -1)).toBe(0);
    expect(stepMatch(matches, 0, 3, -1)).toBe(2);
    expect(stepMatch(matches, 20, 20, -1)).toBe(2);
  });

  it("returns nothing when there are no matches", () => {
    expect(stepMatch([], 0, 0, 1)).toBe(-1);
  });
});
