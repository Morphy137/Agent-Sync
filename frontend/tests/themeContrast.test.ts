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

/** Mirrors the --diff-* tints in tokens.css: a share of a status color mixed in oklab into the sunken surface. */
const DIFF_LINE_SHARE = 0.18;
const DIFF_WORD_SHARE = 0.4;
/** Mirrors the --text-muted override of the diff view: ink mixed in srgb into the surface. */
const DIFF_MUTED_INK_SHARE = 0.78;

function toLinear(value: number): number {
  return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
}

function fromLinear(value: number): number {
  const clamped = Math.min(1, Math.max(0, value));
  return clamped <= 0.0031308 ? clamped * 12.92 : 1.055 * clamped ** (1 / 2.4) - 0.055;
}

function toOklab(hex: string): number[] {
  const [r, g, b] = [0, 1, 2].map((index) => toLinear(channel(hex, index) / 255));
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return [
    0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
    1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
    0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s,
  ];
}

function fromOklab([L, A, B]: number[]): string {
  const l = (L + 0.3963377774 * A + 0.2158037573 * B) ** 3;
  const m = (L - 0.1055613458 * A - 0.0638541728 * B) ** 3;
  const s = (L - 0.0894841775 * A - 1.291485548 * B) ** 3;
  const rgb = [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ];
  return `#${rgb
    .map((value) => Math.round(fromLinear(value) * 255).toString(16).padStart(2, "0"))
    .join("")}`;
}

function mixOklab(base: string, tint: string, share: number): string {
  const [a, b] = [toOklab(base), toOklab(tint)];
  return fromOklab(a.map((value, index) => value * (1 - share) + b[index] * share));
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

  it("keeps diff text readable on the line and word tints", () => {
    const { ink, surface, surfaceSunken } = theme.colors;
    const muted = mix(surface, ink, DIFF_MUTED_INK_SHARE);
    const hover = mix(surface, ink, HOVER_INK_SHARE);
    for (const dot of ["dot-ok", "dot-conflict"]) {
      for (const share of [DIFF_LINE_SHARE, DIFF_WORD_SHARE]) {
        const tint = mixOklab(surfaceSunken, schemeToken(theme.scheme, dot), share);
        expect(contrast(ink, tint), `${dot} ${share}`).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
      }
    }
    expect(contrast(muted, hover)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
    expect(contrast(muted, surfaceSunken)).toBeGreaterThanOrEqual(TEXT_MIN_CONTRAST);
  });
});
