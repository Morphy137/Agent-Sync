const ELLIPSIS = "…";
const HOME_ALIAS = "home";
const HOME_SYMBOL = "~";
const CURRENT_DIR = ".";
const DEFAULT_ROOT_MAX_SEGMENTS = 2;

const WINDOWS_PATH_RE = /^([A-Za-z]:\/|\/\/)/;
const WINDOWS_HOME_RE = /^[A-Za-z]:\/Users\/[^/]+/i;
const UNIX_HOME_RE = /^\/(?:Users|home)\/[^/]+/;
const WINDOWS_DRIVE_RE = /^[A-Za-z]:$/;
const UNC_PREFIX = "//";

export interface PathLocation {
  alias: string;
  path: string;
}

export interface PathConfigContext {
  rootPath?: string | null;
  locations?: ReadonlyArray<PathLocation> | null;
}

export interface FormatPathOptions {
  /** Sync root folder. Paths inside this folder are returned relative to it. */
  root?: string;
  /** Explicit user home directory to shorten to `~`. */
  home?: string;
  /** Known locations (e.g. from `appState.config.locations`). */
  locations?: ReadonlyArray<PathLocation>;
  /** When true, a path equal to `root` displays its folder name instead of `.`. */
  rootAsLeaf?: boolean;
  /** When true, prefer known non-`home` location aliases over `~/`. */
  useAlias?: boolean;
  /** Collapse deep paths by keeping the anchor (if any) and trailing segments with `…`. */
  maxSegments?: number;
}

function normalizeSlashes(raw: string): string {
  const isUnc = raw.startsWith("\\\\") || raw.startsWith(UNC_PREFIX);
  const replaced = raw.replace(/\\/g, "/");
  const collapsed = replaced.replace(/\/{2,}/g, "/");
  const withUnc = isUnc ? `/${collapsed}` : collapsed;

  if (withUnc === "/" || withUnc === HOME_SYMBOL || /^[A-Za-z]:\/$/.test(withUnc)) {
    return withUnc;
  }
  return withUnc.replace(/\/+$/, "");
}

function isWindowsStyle(path: string): boolean {
  return WINDOWS_PATH_RE.test(path);
}

function compareKey(path: string, caseInsensitive: boolean): string {
  return caseInsensitive ? path.toLowerCase() : path;
}

/**
 * Strips `prefix` from `path` only on a directory boundary (`/` or exact match).
 * Returns `""` on exact match, the relative remainder on child match, or `null` otherwise.
 */
function stripPrefix(path: string, prefix: string): string | null {
  const cleanPrefix = normalizeSlashes(prefix);
  if (!cleanPrefix || cleanPrefix === "/" || /^[A-Za-z]:\/$/.test(cleanPrefix)) {
    return null;
  }
  const caseInsensitive = isWindowsStyle(path) || isWindowsStyle(cleanPrefix);
  const pathKey = compareKey(path, caseInsensitive);
  const prefixKey = compareKey(cleanPrefix, caseInsensitive);

  if (pathKey === prefixKey) return "";
  if (pathKey.startsWith(`${prefixKey}/`)) {
    return path.slice(cleanPrefix.length + 1);
  }
  return null;
}

function leafName(path: string): string {
  const parts = path.split("/").filter(Boolean);
  return parts[parts.length - 1] ?? path;
}

function resolveHomePath(options: FormatPathOptions): string | undefined {
  if (options.home?.trim()) return options.home.trim();
  const homeLocation = options.locations?.find(
    (loc) => loc.alias.toLowerCase() === HOME_ALIAS && loc.path?.trim()
  );
  return homeLocation?.path.trim();
}

function replaceHomePrefix(path: string, explicitHome?: string): string {
  if (explicitHome) {
    const rest = stripPrefix(path, explicitHome);
    if (rest !== null) return rest ? `${HOME_SYMBOL}/${rest}` : HOME_SYMBOL;
  }

  const match = path.match(WINDOWS_HOME_RE) ?? path.match(UNIX_HOME_RE);
  if (match) {
    const rest = stripPrefix(path, match[0]);
    if (rest !== null) return rest ? `${HOME_SYMBOL}/${rest}` : HOME_SYMBOL;
  }

  return path;
}

function replaceAliasPrefix(
  path: string,
  locations: ReadonlyArray<PathLocation>
): string | null {
  let best: { alias: string; rest: string; length: number } | null = null;
  for (const loc of locations) {
    if (!loc.alias || !loc.path?.trim()) continue;
    if (loc.alias.toLowerCase() === HOME_ALIAS) continue;
    const rest = stripPrefix(path, loc.path);
    if (rest === null) continue;
    const length = normalizeSlashes(loc.path).length;
    if (!best || length > best.length) {
      best = { alias: loc.alias, rest, length };
    }
  }
  if (!best) return null;
  return best.rest ? `${best.alias}/${best.rest}` : best.alias;
}

function compactPath(path: string, maxSegments: number): string {
  if (maxSegments <= 0 || !path) return path;

  const isUnc = path.startsWith(UNC_PREFIX);
  if (isUnc) {
    const parts = path.slice(UNC_PREFIX.length).split("/").filter(Boolean);
    if (parts.length <= maxSegments) return path;
    if (maxSegments === 1) return parts[parts.length - 1];
    const anchor = `${UNC_PREFIX}${parts[0]}`;
    const rest = parts.slice(1);
    if (rest.length + 1 <= maxSegments) return path;
    const tailCount = Math.max(1, maxSegments - 1);
    return `${anchor}/${ELLIPSIS}/${rest.slice(-tailCount).join("/")}`;
  }

  const isAbsoluteUnix = path.startsWith("/");
  const parts = path.split("/").filter(Boolean);
  if (parts.length <= maxSegments) return path;
  if (maxSegments === 1) return parts[parts.length - 1];

  const first = parts[0];
  const isAnchored = first === HOME_SYMBOL || WINDOWS_DRIVE_RE.test(first);
  if (isAnchored) {
    const rest = parts.slice(1);
    const tailCount = Math.max(1, maxSegments - 1);
    if (rest.length <= tailCount) return path;
    return `${first}/${ELLIPSIS}/${rest.slice(-tailCount).join("/")}`;
  }

  if (isAbsoluteUnix) {
    const tailCount = Math.max(1, maxSegments - 1);
    return `/${ELLIPSIS}/${parts.slice(-tailCount).join("/")}`;
  }

  return `${ELLIPSIS}/${parts.slice(-maxSegments).join("/")}`;
}

/**
 * Formats a filesystem path concisely for display while preserving readability across
 * Windows and Unix. Always keep the original unformatted path in `title` for hover inspection.
 */
export function formatPath(rawPath: string, options: FormatPathOptions = {}): string {
  if (!rawPath) return "";
  const normalized = normalizeSlashes(rawPath);
  if (!normalized) return "";

  let result = normalized;
  const root = options.root?.trim();

  if (root) {
    const relative = stripPrefix(normalized, root);
    if (relative !== null) {
      if (relative === "") {
        result = options.rootAsLeaf ? leafName(normalized) : CURRENT_DIR;
      } else {
        result = relative;
      }
      return options.maxSegments ? compactPath(result, options.maxSegments) : result;
    }
  }

  if (options.useAlias && options.locations?.length) {
    const aliased = replaceAliasPrefix(normalized, options.locations);
    if (aliased !== null) {
      return options.maxSegments ? compactPath(aliased, options.maxSegments) : aliased;
    }
  }

  result = replaceHomePrefix(normalized, resolveHomePath(options));
  return options.maxSegments ? compactPath(result, options.maxSegments) : result;
}

/**
 * Convenience helper that applies `appState.config` (`rootPath` and `locations`) to `formatPath`.
 * Pass `root: ""` to avoid collapsing a path relative to the sync root.
 */
export function formatDisplayPath(
  rawPath: string,
  config?: PathConfigContext | null,
  options: FormatPathOptions = {}
): string {
  return formatPath(rawPath, {
    root: options.root !== undefined ? options.root : (config?.rootPath ?? undefined),
    locations: options.locations ?? (config?.locations ?? undefined),
    home: options.home,
    rootAsLeaf: options.rootAsLeaf,
    useAlias: options.useAlias,
    maxSegments: options.maxSegments,
  });
}

/**
 * Formats the sync root path itself for compact chips and headers (e.g. `~/…/Morphy-Sync`).
 */
export function formatRootPath(
  rootPath: string,
  config?: PathConfigContext | null,
  maxSegments: number = DEFAULT_ROOT_MAX_SEGMENTS
): string {
  return formatPath(rootPath, {
    locations: config?.locations ?? undefined,
    maxSegments,
  });
}
