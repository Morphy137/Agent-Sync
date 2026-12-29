<script lang="ts">
  import { onMount } from "svelte";
  import {
    Bold,
    Italic,
    Heading,
    FolderOpen,
    Folder,
    FileText,
    Eye,
    ArrowLeft,
    Home,
    RotateCw,
    Braces,
    ChevronDown,
    ChevronUp,
    X,
  } from "@lucide/svelte";
  import { api, parseError } from "../api";
  import { appState } from "../stores/appState.svelte";
  import { t } from "../i18n";
  import { supportsPreview } from "../fileKinds";
  import { findMatches, stepMatch, type FindDirection } from "../fileFind";
  import Button from "../components/Button.svelte";
  import IconButton from "../components/IconButton.svelte";
  import MarkdownPreview from "../components/MarkdownPreview.svelte";
  import Spinner from "../components/Spinner.svelte";
  import ViewHeader from "../components/ViewHeader.svelte";
  import type { HelpCase } from "../components/HelpPopover.svelte";

  const NEWLINE = "\n";

  type Root = { id: string; name: string };
  type Entry = { path: string; name: string; isDir: boolean };
  type SelectedFile = { rootId: string; path: string; name: string; absolutePath: string };
  let roots = $state<Root[]>([]);
  let rootId = $state("");
  let directory = $state(".");
  let entries = $state<Entry[]>([]);
  let selected = $state<SelectedFile | null>(null);
  let content = $state("");
  let original = $state("");
  let hash = $state("");
  let usesCrLf = false;
  let readOnly = $state(false);
  /** Markdown opens as a rendered preview; the eye toggle switches this file to the editor. */
  let editing = $state(false);
  let loading = $state(true);
  let busy = $state(false);
  let editor = $state<HTMLTextAreaElement>();
  let findOpen = $state(false);
  let findQuery = $state("");
  let findInput = $state<HTMLInputElement>();
  /** Position of the current match among all matches, or -1 when none is selected. */
  let findIndex = $state(-1);
  let request = 0;
  const isMarkdown = $derived(supportsPreview(selected?.name ?? ""));
  const isJson = $derived(/\.json$/i.test(selected?.name ?? ""));
  const rootName = $derived(roots.find((root) => root.id === rootId)?.name ?? rootId);
  const preview = $derived(isMarkdown && !editing);
  const matches = $derived(findMatches(content, findQuery));
  const helpItems = $derived<HelpCase[]>([
    { label: t("help.files.repo_label"), description: t("help.files.repo_desc") },
    { label: t("help.files.subscription_label"), description: t("help.files.subscription_desc") },
    { label: t("help.files.local_label"), description: t("help.files.local_desc") },
    { label: t("help.files.shortcuts_label"), description: t("help.files.shortcuts_desc") },
  ]);
  const findStatus = $derived(
    !findQuery
      ? ""
      : matches.length === 0
        ? t("files.find_none")
        : findIndex < 0
          ? String(matches.length)
          : t("files.find_position", { current: findIndex + 1, total: matches.length })
  );

  $effect(() => {
    appState.fileDirty = content !== original;
  });

  function allowLeaving() {
    return !appState.fileDirty || window.confirm(t("files.unsaved_confirm"));
  }

  function showFileError(err: unknown) {
    const reason = parseError(err).params?.reason;
    if (reason === "file_too_large" || reason === "file_not_text") {
      appState.addToast("error", t(`files.${reason}`));
    } else appState.showError(err);
  }

  onMount(() => {
    void initialise();
    const warn = (event: BeforeUnloadEvent) => {
      if (appState.fileDirty) {
        event.preventDefault();
        event.returnValue = "";
      }
    };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  });

  async function initialise() {
    try {
      roots = await api.listFileRoots();
      const id = appState.fileRuleId;
      appState.fileRuleId = "";
      if (id) {
        const report = await api.getRulesReport();
        const rule = report.rules.find((item) => item.rule.id === id)?.rule;
        if (!rule) return;
        const root =
          rule.source.origin === "repo"
            ? "repo"
            : rule.source.origin === "subscription"
              ? rule.source.subscription
              : `rule:${id}`;
        if (!root) return;
        if (rule.source.origin === "local") roots = [...roots, { id: root, name: rule.name }];
        const sourceFiles = await api.listRuleSourceFiles(id);
        const isFile = sourceFiles.length === 1 && sourceFiles[0].path === ".";
        const path =
          rule.source.origin === "local" ? "." : (rule.source.path || ".").replaceAll("\\", "/");
        const parent =
          isFile && path !== "."
            ? path.includes("/")
              ? path.slice(0, path.lastIndexOf("/"))
              : "."
            : path;
        await openDirectory(root, parent);
        if (isFile) await openFile(root, path, sourceFiles[0].name, true);
      }
    } catch (err) {
      appState.showError(err);
    } finally {
      loading = false;
    }
  }

  async function openDirectory(root: string, path = ".") {
    const current = ++request;
    busy = true;
    try {
      const result = await api.listFileDirectory(root, path);
      if (current !== request) return;
      rootId = root;
      directory = path;
      entries = result ?? [];
    } catch (err) {
      if (current === request) showFileError(err);
    } finally {
      if (current === request) busy = false;
    }
  }

  async function openFile(root: string, path: string, name: string, initial = false) {
    if (!initial && !allowLeaving()) return;
    const current = ++request;
    busy = true;
    try {
      const result = await api.readBrowserFile(root, path);
      if (current !== request) return;
      selected = { rootId: root, path, name, absolutePath: result.absolutePath };
      editing = false;
      usesCrLf =
        result.content.includes("\r\n") && !result.content.replaceAll("\r\n", "").includes("\n");
      content = original = result.content.replaceAll("\r\n", "\n");
      hash = result.hash;
      readOnly = result.readOnly;
    } catch (err) {
      if (current === request) showFileError(err);
    } finally {
      if (current === request) busy = false;
    }
  }

  async function save() {
    if (!selected || busy || readOnly) return;
    busy = true;
    try {
      const saved = content;
      hash = await api.saveBrowserFile(
        selected.rootId,
        selected.path,
        usesCrLf ? saved.replaceAll("\n", "\r\n") : saved,
        hash,
        selected.absolutePath
      );
      original = saved;
      appState.addToast("success", t("files.saved"));
      appState.bumpRules();
    } catch (err) {
      if (parseError(err).code === "plan_changed")
        appState.addToast("error", t("files.changed_externally"));
      else showFileError(err);
    } finally {
      busy = false;
    }
  }

  function goHome() {
    request++;
    rootId = "";
    directory = ".";
    entries = [];
    busy = false;
    void reloadRoots();
  }

  async function reloadRoots() {
    try {
      roots = await api.listFileRoots();
    } catch (err) {
      appState.showError(err);
    }
  }

  function goBack() {
    if (!rootId) return;
    if (directory === ".") {
      goHome();
      return;
    }
    const parent = directory.includes("/") ? directory.slice(0, directory.lastIndexOf("/")) : ".";
    void openDirectory(rootId, parent);
  }

  function refresh() {
    if (rootId) void openDirectory(rootId, directory);
    else void reloadRoots();
  }

  function formatJson() {
    try {
      const newline = content.endsWith("\n") ? "\n" : "";
      content = JSON.stringify(JSON.parse(content), null, 2) + newline;
    } catch {
      appState.addToast("error", t("files.invalid_json"));
    }
  }

  function format(prefix: string, suffix = prefix) {
    if (!editor) return;
    const start = editor.selectionStart;
    const end = editor.selectionEnd;
    content =
      content.slice(0, start) + prefix + content.slice(start, end) + suffix + content.slice(end);
    editor.focus();
    requestAnimationFrame(() =>
      editor?.setSelectionRange(start + prefix.length, end + prefix.length)
    );
  }

  async function openExplorer() {
    if (!selected) return;
    try {
      await api.openInExplorer(selected.absolutePath.replace(/[\\/][^\\/]+$/, ""));
    } catch (err) {
      appState.showError(err);
    }
  }

  function togglePreview() {
    editing = preview;
  }

  function openFind() {
    if (!selected || preview) return;
    const selection = editor ? editor.value.slice(editor.selectionStart, editor.selectionEnd) : "";
    if (selection && !selection.includes(NEWLINE)) findQuery = selection;
    findOpen = true;
    findIndex = -1;
    requestAnimationFrame(() => {
      findInput?.focus();
      findInput?.select();
    });
  }

  function closeFind() {
    findOpen = false;
    editor?.focus();
  }

  /** Selects the next or previous match in the editor, wrapping around at the ends. */
  function findStep(direction: FindDirection) {
    if (!editor || matches.length === 0) return;
    const index = stepMatch(matches, editor.selectionStart, editor.selectionEnd, direction);
    const start = matches[index];
    findIndex = index;
    editor.focus();
    editor.setSelectionRange(start, start + findQuery.length);
    scrollMatchIntoView(start);
  }

  /** A textarea does not scroll to a programmatic selection, so the caret line is scrolled to. */
  function scrollMatchIntoView(offset: number) {
    if (!editor) return;
    const line = content.slice(0, offset).split(NEWLINE).length - 1;
    const lineHeight = parseFloat(getComputedStyle(editor).lineHeight) || 0;
    const top = line * lineHeight;
    if (top < editor.scrollTop || top > editor.scrollTop + editor.clientHeight - lineHeight) {
      editor.scrollTop = Math.max(0, top - editor.clientHeight / 2);
    }
  }

  function handleFindKeyDown(e: KeyboardEvent) {
    if (e.key === "Enter") {
      e.preventDefault();
      findStep(e.shiftKey ? -1 : 1);
    } else if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      closeFind();
    }
  }

  function handleEditorKeyDown(e: KeyboardEvent) {
    if (e.key === "F3") {
      e.preventDefault();
      if (!findOpen) openFind();
      else findStep(e.shiftKey ? -1 : 1);
    } else if (e.key === "Escape" && findOpen) {
      findOpen = false;
    }
  }

  /** Ctrl+S saves and Ctrl+F searches, instead of the browser's own save and find. */
  function handleWindowKeyDown(e: KeyboardEvent) {
    if (!selected || !(e.ctrlKey || e.metaKey) || e.altKey) return;
    const key = e.key.toLowerCase();
    if (key === "s") {
      e.preventDefault();
      void save();
    } else if (key === "f") {
      e.preventDefault();
      openFind();
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeyDown} />

<section class="view">
  <div class="files-header">
    <ViewHeader title={t("files.title")} helpTitle={t("help.files.title")} {helpItems} />
  </div>
  {#if loading}<Spinner size="sm" />{:else}
    <div class="workspace">
      <nav aria-label={t("files.roots")} class="file-browser">
        <div class="browser-toolbar">
          <IconButton label={t("files.back")} disabled={!rootId} onclick={goBack}
            ><ArrowLeft size={16} /></IconButton
          >
          <IconButton label={t("files.home")} disabled={!rootId} onclick={goHome}
            ><Home size={16} /></IconButton
          >
          <IconButton label={t("files.refresh")} onclick={refresh}
            ><RotateCw size={16} /></IconButton
          >
        </div>
        <h3 title={rootId ? `${rootName}/${directory}` : t("files.roots")}>
          {rootId ? `${rootName}${directory === "." ? "" : ` / ${directory}`}` : t("files.roots")}
        </h3>
        {#if rootId}
          {#each entries as entry (entry.path)}
            <button
              type="button"
              class:active={selected?.rootId === rootId &&
                selected?.path === entry.path &&
                !entry.isDir}
              disabled={busy}
              title={entry.path}
              onclick={() =>
                entry.isDir
                  ? openDirectory(rootId, entry.path)
                  : openFile(rootId, entry.path, entry.name)}
            >
              {#if entry.isDir}<Folder size={16} />{:else}<FileText size={16} />{/if}
              <span>{entry.name}</span>
            </button>
          {/each}
          {#if entries.length === 0 && !busy}<p>{t("files.empty_folder")}</p>{/if}
        {:else}
          {#each roots as root (root.id)}
            <button
              type="button"
              disabled={busy}
              title={root.name}
              onclick={() => openDirectory(root.id)}
            >
              <Folder size={16} /><span>{root.name}</span>
            </button>
          {/each}
          {#if roots.length === 0 && !busy}<p>{t("files.select_repository")}</p>{/if}
        {/if}
      </nav>
      <div class="editor-panel">
        {#if selected}
          <div class="toolbar">
            <strong title={selected.absolutePath}>{selected.name}</strong>
            {#if readOnly}<span>{t("files.read_only")}</span>{/if}
            <div class="actions">
              {#if !preview}<span class="shortcut-hint">{t("files.shortcut_hint")}</span>{/if}
              {#if !readOnly && isMarkdown && !preview}
                <IconButton label={t("files.bold")} disabled={busy} onclick={() => format("**")}
                  ><Bold size={16} /></IconButton
                >
                <IconButton label={t("files.italic")} disabled={busy} onclick={() => format("*")}
                  ><Italic size={16} /></IconButton
                >
                <IconButton
                  label={t("files.heading")}
                  disabled={busy}
                  onclick={() => format("## ", "")}><Heading size={16} /></IconButton
                >
              {/if}
              {#if !readOnly && isJson}
                <IconButton label={t("files.format_json")} disabled={busy} onclick={formatJson}
                  ><Braces size={16} /></IconButton
                >
              {/if}
              <IconButton label={t("files.open_explorer")} onclick={openExplorer}
                ><FolderOpen size={16} /></IconButton
              >
              {#if isMarkdown}
                <IconButton label={t("files.preview")} ariaPressed={preview} onclick={togglePreview}
                  ><Eye size={16} /></IconButton
                >
              {/if}
              {#if !readOnly}<Button
                  size="sm"
                  variant="primary"
                  disabled={busy || !appState.fileDirty}
                  onclick={save}>{t("files.save")}</Button
                >{/if}
            </div>
          </div>
          {#if findOpen && !preview}
            <div class="find-bar" role="search">
              <input
                bind:this={findInput}
                bind:value={findQuery}
                class="find-input"
                type="search"
                aria-label={t("files.find")}
                placeholder={t("files.find_placeholder")}
                oninput={() => (findIndex = -1)}
                onkeydown={handleFindKeyDown}
              />
              <span class="find-status" aria-live="polite">{findStatus}</span>
              <IconButton
                label={t("files.find_previous")}
                disabled={matches.length === 0}
                onclick={() => findStep(-1)}><ChevronUp size={16} /></IconButton
              >
              <IconButton
                label={t("files.find_next")}
                disabled={matches.length === 0}
                onclick={() => findStep(1)}><ChevronDown size={16} /></IconButton
              >
              <IconButton label={t("files.find_close")} onclick={closeFind}
                ><X size={16} /></IconButton
              >
              <span class="find-hint">{t("files.find_hint")}</span>
            </div>
          {/if}
          {#if preview}
            <MarkdownPreview source={content} />
          {:else}<textarea
              bind:this={editor}
              bind:value={content}
              onkeydown={handleEditorKeyDown}
              readonly={readOnly || busy}
              aria-label={t("files.editor_label", { name: selected.name })}
              spellcheck="true"></textarea>{/if}
        {:else}<div class="empty-editor">
            <FolderOpen size={24} aria-hidden="true" />
            <p class="hint">
              {t(rootId ? "files.select_file" : "files.select_repository")}
            </p>
          </div>{/if}
      </div>
    </div>
  {/if}
</section>

<style>
  .view {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    flex: 1;
    min-width: 0;
    min-height: 0;
  }
  .files-header {
    width: 100%;
    max-width: calc(var(--content-max-width) - 2 * var(--space-8));
    margin-inline: auto;
  }
  p {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .workspace {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(180px, 280px) minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
    min-height: 480px;
    gap: var(--space-3);
  }
  nav,
  .editor-panel {
    background: var(--surface);
    border-radius: var(--radius-lg);
    box-shadow: var(--elev-1);
    padding: var(--space-3);
    min-width: 0;
  }
  nav {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    overflow: auto;
  }
  h3 {
    color: var(--ink);
    font-size: var(--text-sm);
    margin: 0 0 var(--space-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  nav button {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: var(--space-2);
    text-align: left;
    border: 0;
    border-radius: var(--radius-sm);
    padding: var(--space-2);
    color: var(--ink);
    background: transparent;
    cursor: pointer;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  nav button :global(svg) {
    flex-shrink: 0;
  }
  nav button span {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .browser-toolbar {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }
  .browser-toolbar :global(button) {
    flex-shrink: 0;
  }
  nav button:hover,
  nav button.active {
    background: var(--surface-sunken);
  }
  nav button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
  .editor-panel {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-height: 0;
    --markdown-preview-min-height: 360px;
  }
  .toolbar,
  .actions {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .toolbar {
    flex-wrap: wrap;
    min-height: var(--space-8);
  }
  .toolbar strong {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .toolbar span {
    color: var(--text-muted);
    font-size: var(--text-xs);
  }
  .shortcut-hint {
    white-space: nowrap;
  }
  .find-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .find-input {
    flex: 1 1 180px;
    min-width: 0;
    height: 32px;
    padding: 0 var(--space-3);
    border: 0;
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    box-shadow: var(--sunken);
    color: var(--ink);
    font-size: var(--text-sm);
  }
  .find-input:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
  .find-status,
  .find-hint {
    color: var(--text-muted);
    font-size: var(--text-xs);
  }
  .find-status {
    min-width: 64px;
    text-align: center;
    white-space: nowrap;
  }
  .find-hint {
    flex-basis: 100%;
  }
  .actions {
    margin-left: auto;
  }
  textarea {
    flex: 1 1 0;
    min-height: 360px;
    width: 100%;
    box-sizing: border-box;
    resize: vertical;
    padding: var(--space-3);
    background: var(--surface-sunken);
    color: var(--ink);
    border: 0;
    border-radius: var(--radius-md);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    line-height: 1.6;
  }
  textarea:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
  .empty-editor {
    margin: auto;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    color: var(--text-muted);
    text-align: center;
  }
  .hint {
    margin: 0;
    text-align: center;
  }
  @media (max-width: 850px) {
    .workspace {
      grid-template-columns: 1fr;
      grid-template-rows: auto minmax(0, 1fr);
    }
    .file-browser {
      max-height: 240px;
    }
  }
</style>
