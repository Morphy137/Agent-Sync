// @vitest-environment node
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { THEMES, type ThemeDefinition } from "../src/lib/theme/theme";

const tokensCss = readFileSync(new URL("../src/lib/theme/tokens.css", import.meta.url), "utf8");

const TEXT_MIN_CONTRAST = 4.5;
const GRAPHIC_MIN_CONTRAST = 3;
/** Mirrors --surface-hover in tokens.css: a 5% mix of ink into the surface. */
const HOVER_INK_SHARE = 0.05;

function channel(hex: string, index: number): number {
  return parseInt(hex.slice(1 + index * 2, 3 + index * 2), 16);
}

function luminance(hex: string): number {
  const [r, g, b] = [0, 1, 2].map((index) => {
    const value = channel(hex, index) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [lighter, darker] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (lighter + 0.05) / (darker + 0.05);
}

function mix(a: string, b: string, share: number): string {
  const parts = [0, 1, 2].map((index) =>
    Math.round(channel(a, index) * (1 - share) + channel(b, index) * share)
      .toString(16)
      .padStart(2, "0")
  );
  return `#${parts.join("")}`;
}

/** Every background that text can sit on in a theme. */
function backgrounds(theme: ThemeDefinition): string[] {
  const { canvas, surface, surfaceSunken, ink } = theme.colors;
  return [canvas, surface, surfaceSunken, mix(surface, ink, HOVER_INK_SHARE)];
}

function worstContrast(color: string, theme: ThemeDefinition): number {
  return Math.min(...backgrounds(theme).map((background) => contrast(color, background)));
}

function schemeToken(scheme: string, name: string): string {
  const block = tokensCss.match(new RegExp(`\\[data-scheme="${scheme}"\\]\\s*\\{([^}]*)\\}`))?.[1];
  const value = block?.match(new RegExp(`--${name}:\\s*(#[0-9a-fA-F]{6})`))?.[1];
  if (!value) throw new Error(`Missing --${name} for ${scheme}`);
  return value;
}

describe.each(THEMES)("theme $id", (theme) => {
  it("keeps ink, muted and subtle text readable", () => {
    expect(worstContrast(theme.colors.ink, theme)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
    expect(worstContrast(theme.colors.textMuted, theme)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
    expect(worstContrast(theme.colors.textSubtle, theme)).toBeGreaterThanOrEqual(
      TEXT_MIN_CONTRAST
    );
  });

  it("keeps the hierarchy ink > muted > subtle", () => {
    const { ink, textMuted, textSubtle } = theme.colors;
    expect(worstContrast(ink, theme)).toBeGreaterThan(worstContrast(textMuted, theme));
    expect(worstContrast(textMuted, theme)).toBeGreaterThan(worstContrast(textSubtle, theme));
  });

  it("keeps the accent text on its button readable", () => {
    expect(contrast(theme.colors.accentContrast, theme.colors.accent)).toBeGreaterThanOrEqual(
      TEXT_MIN_CONTRAST
    );
    expect(contrast(theme.colors.accentContrast, theme.colors.accentHover)).toBeGreaterThanOrEqual(
      TEXT_MIN_CONTRAST
    );
  });

  it("keeps danger text, the danger button and status dots visible", () => {
    const dangerText = schemeToken(theme.scheme, "danger-text");
    const solid = schemeToken(theme.scheme, "danger-solid");
    const solidHover = schemeToken(theme.scheme, "danger-solid-hover");
    const onSolid = schemeToken(theme.scheme, "danger-contrast");
    expect(worstContrast(dangerText, theme)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
    expect(contrast(onSolid, solid)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
    expect(contrast(onSolid, solidHover)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
    for (const dot of ["dot-ok", "dot-down", "dot-up", "dot-conflict", "dot-idle"]) {
      expect(worstContrast(schemeToken(theme.scheme, dot), theme)).toBeGreaterThanOrEqual(
        GRAPHIC_MIN_CONTRAST
      );
    }
  });
});
