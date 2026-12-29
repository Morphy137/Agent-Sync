<script lang="ts">
  import { warnSyncFailures } from "../syncFailures";
  import IconButton from "../components/IconButton.svelte";
  import ViewHeader from "../components/ViewHeader.svelte";
  import type { HelpCase } from "../components/HelpPopover.svelte";
  import { onDestroy, untrack } from "svelte";
  import {
    ArrowUpDown,
    Check,
    ChevronRight,
    Copy,
    GripVertical,
    Pencil,
    Play,
    Settings2,
    Trash2,
    X,
  } from "@lucide/svelte";
  import { rules, type rulesync } from "../../../wailsjs/go/models";
  import { api, parseError, type RuleScope } from "../api";
  import { appState } from "../stores/appState.svelte";
  import { t } from "../i18n";
  import { fileNavigation, type DiffMenuAction, type FileDiff, type Side } from "../diff/types";
  import Button from "../components/Button.svelte";
  import ContextMenu, { type ContextMenuItem } from "../components/ContextMenu.svelte";
  import Drawer from "../components/Drawer.svelte";
  import Input from "../components/Input.svelte";
  import EmptyState from "../components/EmptyState.svelte";
  import Modal from "../components/Modal.svelte";
  import Spinner from "../components/Spinner.svelte";
  import DiffModal from "../components/diff/DiffModal.svelte";
  import CategorySettings from "../components/rules/CategorySettings.svelte";
  import RuleCard from "../components/rules/RuleCard.svelte";
  import CollisionList from "../components/rules/CollisionList.svelte";
  import { categoryColor, categoryIcon, categoryLabel } from "../components/rules/categories";
  import RuleSourceViewer from "../components/rules/RuleSourceViewer.svelte";
  import {
    RESOLUTION,
    canWriteBack,
    destinationLabel,
    duplicateRule,
    matchesRuleQuery,
    needsReview,
    sourceAbsPath,
  } from "../components/rules/ruleUi";

  const SUMMARY_SEPARATOR = " · ";
  const SEARCH_ESCAPE_KEY = "Escape";
  const CATEGORY_STORAGE_PREFIX = "agentsync_collapsed_categories:";
  const UNCATEGORIZED = "uncategorized";
  const FILE_CHANGED = "file_changed";
  const CATEGORY_ORDER_PREFIX = "agentsync_category_order:";
  const RULE_ORDER_PREFIX = "agentsync_rule_order:";
  const DRAG_THRESHOLD_PX = 6;
  type DragItem = { type: "category" | "rule"; id: string; categoryId: string };
  type ContextMenuState =
    | {
        kind: "category";
        category: rules.Category;
        x: number;
        y: number;
        returnFocus: HTMLElement | null;
      }
    | {
        kind: "rule";
        status: rulesync.RuleStatus;
        x: number;
        y: number;
        returnFocus: HTMLElement | null;
      };

  interface ReviewState {
    status: rulesync.RuleStatus;
    destId: string;
    file: rulesync.FileStatus;
    diff: FileDiff | null;
    loading: boolean;
    busy: boolean;
  }

  const report = $derived(appState.ruleReport);
  let loading = $state(true);
  let syncing = $state(false);
  let deleteTarget = $state<rulesync.RuleStatus | null>(null);
  let deleting = $state(false);
  let review = $state<ReviewState | null>(null);
  let reviewRequest = 0;
  /** The viewer lives here, outside the cards: a card's containment would trap its fixed overlay. */
  let viewer = $state<{ rule: rules.Rule; path: string } | null>(null);

  const ruleStatuses = $derived(report?.rules ?? []);
  const collisions = $derived(report?.collisions ?? []);
  let query = $state("");
  let categories = $state<rules.Category[]>([]);
  let collapsed = $state<string[]>([]);
  let categoryOrder = $state<string[]>([]);
  let ruleOrder = $state<string[]>([]);
  let editOrderMode = $state(false);
  let categoriesOpen = $state(false);
  let contextMenu = $state<ContextMenuState | null>(null);
  let dragging = $state<DragItem | null>(null);
  let previewOrder = $state<string[]>([]);
  let lastDragTarget = "";
  let pointer: {
    id: number;
    item: DragItem;
    handle: HTMLElement;
    component: HTMLElement;
    x: number;
    y: number;
    offsetX: number;
    offsetY: number;
  } | null = null;
  let dragPreview: HTMLElement | null = null;
  const categoryStorageKey = $derived(CATEGORY_STORAGE_PREFIX + (appState.config?.rootPath ?? ""));
  const categoryOrderKey = $derived(CATEGORY_ORDER_PREFIX + (appState.config?.rootPath ?? ""));
  const ruleOrderKey = $derived(RULE_ORDER_PREFIX + (appState.config?.rootPath ?? ""));

  function readOrder(key: string): string[] {
    try {
      const value: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
      return Array.isArray(value) ? value.filter((id): id is string => typeof id === "string") : [];
    } catch {
      return [];
    }
  }
  function persistOrder(key: string, ids: string[]) {
    try {
      localStorage.setItem(key, JSON.stringify(ids));
    } catch {
      /* Storage is optional. */
    }
  }
  function orderedIds(ids: string[], saved: string[]): string[] {
    const available = new Set(ids);
    return [
      ...saved.filter((id, index) => available.has(id) && saved.indexOf(id) === index),
      ...ids.filter((id) => !saved.includes(id)),
    ];
  }
  function moveId(ids: string[], source: string, target: string): string[] {
    const from = ids.indexOf(source),
      to = ids.indexOf(target);
    if (from < 0 || to < 0 || from === to) return ids;
    const next = [...ids];
    next.splice(from, 1);
    next.splice(to, 0, source);
    return next;
  }
  function reorder(item: DragItem, target: string) {
    if (filtering) return;
    if (item.type === "category") {
      const ids = orderedIds(
        [...categories.map((category) => category.id), UNCATEGORIZED],
        categoryOrder
      );
      categoryOrder = [
        ...moveId(ids, item.id, target),
        ...categoryOrder.filter((id) => !ids.includes(id)),
      ];
      persistOrder(categoryOrderKey, categoryOrder);
    } else {
      const group = groups.find((entry) => entry.category.id === item.categoryId);
      if (!group || !group.statuses.some((status) => status.rule.id === target)) return;
      const ids = orderedIds(
        ruleStatuses.map((status) => status.rule.id),
        ruleOrder
      );
      ruleOrder = [...moveId(ids, item.id, target), ...ruleOrder.filter((id) => !ids.includes(id))];
      persistOrder(ruleOrderKey, ruleOrder);
    }
  }
  function enterEditOrderMode() {
    editOrderMode = true;
  }

  function exitEditOrderMode() {
    finishDrag();
    editOrderMode = false;
  }

  function openCategoryContextMenu(event: MouseEvent, category: rules.Category) {
    event.preventDefault();
    event.stopPropagation();
    const bar = event.currentTarget instanceof HTMLElement ? event.currentTarget : null;
    contextMenu = {
      kind: "category",
      category,
      x: event.clientX,
      y: event.clientY,
      returnFocus: bar?.querySelector<HTMLElement>(".category-heading") ?? null,
    };
  }

  function openRuleContextMenu(event: MouseEvent, status: rulesync.RuleStatus) {
    const target = event.target instanceof HTMLElement ? event.target : null;
    const article = target?.closest<HTMLElement>("article") ?? null;
    contextMenu = {
      kind: "rule",
      status,
      x: event.clientX,
      y: event.clientY,
      returnFocus: article?.querySelector<HTMLElement>(".zone-menu button") ?? null,
    };
  }

  function closeContextMenu(returnFocus = false) {
    const target = contextMenu?.returnFocus ?? null;
    contextMenu = null;
    if (returnFocus && target?.isConnected) target.focus();
  }

  const contextMenuLabel = $derived.by(() => {
    if (!contextMenu) return "";
    return contextMenu.kind === "category"
      ? t("rules.context_menu.category_label", { name: categoryLabel(contextMenu.category) })
      : t("rules.context_menu.rule_label", { name: contextMenu.status.rule.name });
  });

  const contextMenuItems = $derived.by((): ContextMenuItem[] => {
    if (!contextMenu) return [];
    const modeItem: ContextMenuItem = editOrderMode
      ? {
          id: "done",
          label: t("rules.context_menu.done"),
          icon: Check,
          onselect: exitEditOrderMode,
        }
      : {
          id: "edit-order",
          label: t("rules.context_menu.edit"),
          icon: ArrowUpDown,
          onselect: enterEditOrderMode,
        };
    if (contextMenu.kind === "category") {
      return [
        modeItem,
        {
          id: "manage-categories",
          label: t("rules.context_menu.manage_categories"),
          icon: Settings2,
          separatorBefore: true,
          onselect: () => (categoriesOpen = true),
        },
      ];
    }
    const target = contextMenu.status;
    return [
      modeItem,
      {
        id: "edit-rule",
        label: t("rules.context_menu.edit_rule"),
        icon: Pencil,
        onselect: () => handleEdit(target),
      },
      {
        id: "duplicate-rule",
        label: t("rules.card.duplicate"),
        icon: Copy,
        separatorBefore: true,
        onselect: () => handleDuplicate(target),
      },
      {
        id: "delete-rule",
        label: t("rules.card.delete"),
        icon: Trash2,
        danger: true,
        separatorBefore: true,
        onselect: () => (deleteTarget = target),
      },
    ];
  });

  function startPointerDrag(event: PointerEvent, item: DragItem) {
    if (!editOrderMode || filtering || event.button !== 0 || pointer) return;
    const handle = event.currentTarget as HTMLElement;
    const component = handle.closest<HTMLElement>(
      item.type === "category" ? ".category" : ".rule-order-row"
    );
    if (!component) return;
    const rect = component.getBoundingClientRect();
    pointer = {
      id: event.pointerId,
      item,
      handle,
      component,
      x: event.clientX,
      y: event.clientY,
      offsetX: event.clientX - rect.left,
      offsetY: event.clientY - rect.top,
    };
    handle.setPointerCapture?.(event.pointerId);
  }

  function dragTarget(x: number, y: number): HTMLElement | null {
    if (!pointer || x < 0 || y < 0 || x >= window.innerWidth || y >= window.innerHeight)
      return null;
    const target = document
      .elementFromPoint(x, y)
      ?.closest<HTMLElement>(pointer.item.type === "category" ? ".category" : ".rule-order-row");
    if (
      !target ||
      !target.isConnected ||
      (pointer.item.type === "rule" && target.dataset.categoryId !== pointer.item.categoryId)
    )
      return null;
    return target;
  }

  function isDropArea(x: number, y: number): boolean {
    if (!pointer || x < 0 || y < 0 || x >= window.innerWidth || y >= window.innerHeight)
      return false;
    const element = document.elementFromPoint(x, y);
    if (pointer.item.type === "category") return Boolean(element?.closest(".category-list"));
    const grid = element?.closest(".rules-grid");
    return grid?.closest<HTMLElement>(".category")?.dataset.dragId === pointer.item.categoryId;
  }

  function movePointerDrag(event: PointerEvent) {
    if (!pointer || event.pointerId !== pointer.id) return;
    if (!dragging) {
      if (Math.hypot(event.clientX - pointer.x, event.clientY - pointer.y) < DRAG_THRESHOLD_PX)
        return;
      const { item, component } = pointer;
      const ids =
        item.type === "category"
          ? [...categories.map((category) => category.id), UNCATEGORIZED]
          : ruleStatuses.map((status) => status.rule.id);
      const saved = item.type === "category" ? categoryOrder : ruleOrder;
      previewOrder = [...orderedIds(ids, saved), ...saved.filter((id) => !ids.includes(id))];
      const rect = component.getBoundingClientRect();
      dragPreview = document.createElement("div");
      dragPreview.className =
        item.type === "rule" ? "rule-drag-preview rule-drag-preview--rule" : "rule-drag-preview";
      dragPreview.setAttribute("aria-hidden", "true");
      dragPreview.setAttribute("inert", "");
      dragPreview.style.width = `${rect.width}px`;
      dragPreview.style.setProperty(
        "--category-color",
        getComputedStyle(component).getPropertyValue("--category-color")
      );
      const clone = component.cloneNode(true) as HTMLElement;
      clone.removeAttribute("id");
      clone.querySelectorAll("[id]").forEach((node) => node.removeAttribute("id"));
      dragPreview.appendChild(clone);
      document.body.appendChild(dragPreview);
      document.documentElement.classList.add("rules-dragging");
      dragging = item;
    }
    event.preventDefault();
    if (dragPreview) {
      dragPreview.style.left = `${event.clientX - pointer.offsetX}px`;
      dragPreview.style.top = `${event.clientY - pointer.offsetY}px`;
    }
    const target = dragTarget(event.clientX, event.clientY);
    const id = target?.dataset.dragId;
    if (id && id !== dragging.id && target) {
      const rect = target.getBoundingClientRect();
      const after = event.clientY >= rect.top + rect.height / 2;
      const marker = `${id}:${after}`;
      if (marker !== lastDragTarget) {
        lastDragTarget = marker;
        const remaining = previewOrder.filter((entry) => entry !== dragging?.id);
        const index = remaining.indexOf(id);
        if (index >= 0) {
          remaining.splice(index + (after ? 1 : 0), 0, dragging.id);
          previewOrder = remaining;
        }
      }
    }
  }

  function finishDrag(commit = false) {
    if (commit && dragging) {
      const order = [...previewOrder];
      if (dragging.type === "category") {
        categoryOrder = order;
        persistOrder(categoryOrderKey, order);
      } else {
        ruleOrder = order;
        persistOrder(ruleOrderKey, order);
      }
    }
    const current = pointer;
    pointer = null;
    if (current?.handle.hasPointerCapture?.(current.id))
      current.handle.releasePointerCapture(current.id);
    dragPreview?.remove();
    dragPreview = null;
    document.documentElement.classList.remove("rules-dragging");
    dragging = null;
    previewOrder = [];
    lastDragTarget = "";
  }

  function endPointerDrag(event: PointerEvent) {
    if (!pointer || event.pointerId !== pointer.id) return;
    finishDrag(Boolean(dragging && isDropArea(event.clientX, event.clientY)));
  }

  function cancelPointerDrag(event: PointerEvent) {
    if (pointer?.id === event.pointerId) finishDrag();
  }

  function handleDragKeydown(event: KeyboardEvent) {
    if (event.key !== "Escape") return;
    if (pointer) {
      event.preventDefault();
      event.stopPropagation();
      finishDrag();
      return;
    }
    if (
      editOrderMode &&
      !event.defaultPrevented &&
      !contextMenu &&
      !viewer &&
      !deleteTarget &&
      !review &&
      !appState.collisionDetailsOpen &&
      !categoriesOpen &&
      !appState.ruleEditor.open
    ) {
      event.preventDefault();
      exitEditOrderMode();
    }
  }

  onDestroy(() => finishDrag());

  function moveWithKeyboard(event: KeyboardEvent, item: DragItem, ids: string[]) {
    if (!editOrderMode || filtering || !["ArrowUp", "ArrowDown"].includes(event.key)) return;
    const index = ids.indexOf(item.id);
    const target = ids[index + (event.key === "ArrowUp" ? -1 : 1)];
    if (!target) return;
    event.preventDefault();
    reorder(item, target);
  }

  $effect(() => {
    const key = categoryStorageKey;
    categoryOrder = readOrder(categoryOrderKey);
    ruleOrder = readOrder(ruleOrderKey);
    try {
      const saved: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
      collapsed = Array.isArray(saved)
        ? saved.filter((id): id is string => typeof id === "string")
        : [];
    } catch {
      collapsed = [];
    }
  });

  function toggleCategory(id: string) {
    collapsed = collapsed.includes(id)
      ? collapsed.filter((item) => item !== id)
      : [...collapsed, id];
    try {
      localStorage.setItem(categoryStorageKey, JSON.stringify(collapsed));
    } catch {
      // The list remains usable when local storage is unavailable.
    }
  }

  function requiresAttention(status: rulesync.RuleStatus): boolean {
    if (!status.rule.enabled) return false;
    return status.destinations.some((dest) => {
      if (["blocked_collision", "location_unmapped", "source_missing"].includes(dest.state))
        return true;
      const ruleDest = status.rule.destinations.find((item) => item.id === dest.destId);
      return (dest.files ?? []).some((file) => needsReview(file.status, status.rule, ruleDest));
    });
  }
  const visibleStatuses = $derived(
    ruleStatuses.filter((status) =>
      matchesRuleQuery(status, query, {
        origin: t(`rules.origin.${status.rule.source.origin}`),
        subscription: subscriptionName(status.rule.source.subscription),
      })
    )
  );
  const filtering = $derived(query.trim() !== "");
  $effect(() => {
    if (filtering && pointer) finishDrag();
  });
  const groups = $derived.by(() => {
    const fallback = {
      id: UNCATEGORIZED,
      name: "",
      color: "gray",
      scope: "builtin",
    } as rules.Category;
    const definitions = [
      ...categories.filter((category) => category.id !== UNCATEGORIZED),
      fallback,
    ];
    const sorted = orderedIds(
      definitions.map((category) => category.id),
      categoryOrder
    ).map((id) => definitions.find((category) => category.id === id)!);
    return sorted
      .map((category) => {
        const statuses = visibleStatuses.filter((status) => {
          const id = status.rule.categoryId || UNCATEGORIZED;
          return category.id === UNCATEGORIZED
            ? id === UNCATEGORIZED || !categories.some((item) => item.id === id)
            : id === category.id;
        });
        const sorted = orderedIds(
          statuses.map((status) => status.rule.id),
          ruleOrder
        ).map((id) => statuses.find((status) => status.rule.id === id)!);
        return { category, statuses: sorted, attention: statuses.some(requiresAttention) };
      })
      .filter((group) => group.statuses.length > 0);
  });
  const summary = $derived.by(() => {
    const parts: string[] = [];
    if (report && report.pending > 0) {
      parts.push(
        t(`rules.pending_${report.pending === 1 ? "one" : "other"}`, {
          count: report.pending,
        })
      );
    }
    if (report && report.conflicts > 0) {
      parts.push(
        t(`rules.summary_conflicts_${report.conflicts === 1 ? "one" : "other"}`, {
          count: report.conflicts,
        })
      );
    }
    if (filtering) {
      parts.push(
        t("rules.search.count", { shown: visibleStatuses.length, total: ruleStatuses.length })
      );
    }
    return parts.length > 0 ? parts.join(SUMMARY_SEPARATOR) : undefined;
  });
  const knownRules = $derived(ruleStatuses.map((s) => s.rule));
  const rootPath = $derived(appState.config?.rootPath ?? "");
  const helpItems = $derived<HelpCase[]>([
    { label: t("help.rules.two_way_label"), description: t("help.rules.two_way_desc") },
    { label: t("help.rules.one_way_label"), description: t("help.rules.one_way_desc") },
    { label: t("help.rules.create_only_label"), description: t("help.rules.create_only_desc") },
    { label: t("help.rules.conflict_label"), description: t("help.rules.conflict_desc") },
  ]);

  $effect(() => {
    // Reload whenever the backend reports rule, location or subscription changes.
    void appState.rulesVersion;
    untrack(() => {
      void load();
    });
  });

  async function load() {
    try {
      await api.migrateRuleCategories();
      categories = await api.getRuleCategories();
      await appState.refreshRuleReport();
    } catch (err) {
      appState.showError(err);
    } finally {
      loading = false;
    }
  }

  function subscriptionName(id: string | undefined): string {
    if (!id) return "";
    return (
      appState.config?.subscriptions?.find((subscription) => subscription.id === id)?.name ?? id
    );
  }

  function clearSearch() {
    query = "";
  }

  function handleSearchKeydown(e: KeyboardEvent) {
    if (e.key !== SEARCH_ESCAPE_KEY || !query) return;
    e.stopPropagation();
    clearSearch();
  }

  function scopeOf(status: rulesync.RuleStatus): RuleScope {
    return status.scope === "local" ? "local" : "repo";
  }

  async function handleSync() {
    if (syncing) return;
    syncing = true;
    try {
      const result = await api.syncRules();
      const message = t("rules.toast.synced", {
        written: result.written,
        captured: result.captured,
        skipped: result.skipped,
      });
      warnSyncFailures(result.errors);
      if (result.skipped > 0) appState.addWarning(message);
      else appState.addToast("success", message);
      await load();
    } catch (err) {
      appState.showError(err);
    } finally {
      syncing = false;
    }
  }

  async function handleToggle(status: rulesync.RuleStatus, enabled: boolean) {
    try {
      await api.saveRule(rules.Rule.createFrom({ ...status.rule, enabled }), scopeOf(status));
      void appState.refreshLocalStatus();
      await load();
    } catch (err) {
      appState.showError(err);
    }
  }

  function handleEdit(status: rulesync.RuleStatus) {
    appState.openRuleEditor({ rule: status.rule, scope: scopeOf(status) });
  }

  function handleEditById(ruleId: string) {
    const status = ruleStatuses.find((s) => s.rule.id === ruleId);
    if (status) {
      appState.collisionDetailsOpen = false;
      handleEdit(status);
    }
  }

  function handleDuplicate(status: rulesync.RuleStatus) {
    const copy = duplicateRule(status.rule, t("rules.card.copy_name", { name: status.rule.name }));
    appState.openRuleEditor({ rule: copy, scope: scopeOf(status) });
  }

  async function handleConfirmDelete() {
    if (!deleteTarget || deleting) return;
    deleting = true;
    try {
      await api.deleteRule(deleteTarget.rule.id);
      appState.addToast("success", t("rules.toast.deleted", { name: deleteTarget.rule.name }));
      deleteTarget = null;
      appState.afterRuleChange();
    } catch (err) {
      appState.showError(err);
    } finally {
      deleting = false;
    }
  }

  async function handleOpen(path: string) {
    if (!path) return;
    try {
      await api.openPath(path);
    } catch (err) {
      appState.showError(err);
    }
  }

  function closeReview() {
    reviewRequest++;
    review = null;
  }

  async function openReview(
    status: rulesync.RuleStatus,
    destId: string,
    file: rulesync.FileStatus
  ) {
    const request = ++reviewRequest;
    review = { status, destId, file, diff: null, loading: true, busy: false };
    try {
      const diff = await api.getRuleDiff(status.rule.id, destId, file.relPath);
      if (request === reviewRequest) review = { ...review, diff, loading: false };
    } catch (err) {
      if (request !== reviewRequest) return;
      appState.showError(err);
      review = null;
    }
  }

  async function resolve(choice: string, content?: string) {
    if (!review || review.busy) return;
    const current = review;
    review = { ...current, busy: true };
    try {
      await api.resolveRuleFile({
        ruleId: current.status.rule.id,
        destId: current.destId,
        relPath: current.file.relPath,
        choice,
        expectedSourceHash: current.diff?.leftSide.hash,
        expectedTargetHash: current.diff?.rightSide.hash,
        ...(content !== undefined ? { content } : {}),
      });
      appState.addToast("success", t("rules.toast.resolved", { file: current.file.relPath }));
      closeReview();
      await load();
    } catch (err) {
      appState.showError(err);
      if (parseError(err).code === FILE_CHANGED) {
        await openReview(current.status, current.destId, current.file);
      } else if (review) review = { ...review, busy: false };
    }
  }

  const reviewDestination = $derived(
    review?.status.rule.destinations.find((d) => d.id === review?.destId)
  );
  const reviewWritable = $derived(
    review ? canWriteBack(review.status.rule, reviewDestination) : false
  );

  /** Every file waiting for a decision, in the order the cards show them. */
  const reviewQueue = $derived(
    groups.flatMap((group) =>
      group.statuses.flatMap((status) =>
        status.destinations.flatMap((dest) =>
          (dest.files ?? [])
            .filter((file) =>
              needsReview(
                file.status,
                status.rule,
                status.rule.destinations.find((item) => item.id === dest.destId)
              )
            )
            .map((file) => ({ status, destId: dest.destId, file }))
        )
      )
    )
  );
  const reviewFiles = $derived(
    review
      ? fileNavigation(
          reviewQueue,
          reviewQueue.findIndex(
            (item) =>
              item.status.rule.id === review?.status.rule.id &&
              item.destId === review?.destId &&
              item.file.relPath === review?.file.relPath
          ),
          (item) => openReview(item.status, item.destId, item.file)
        )
      : undefined
  );
  const reviewChoices = $derived.by((): Side[] => {
    if (!review?.diff) return [];
    return reviewWritable && review.diff.rightSide.exists ? ["left", "right"] : ["left"];
  });
  const reviewMenu = $derived.by((): DiffMenuAction[] =>
    review && reviewDestination
      ? [
          {
            label: t("rules.review.stop_sync"),
            confirmText: t("rules.review.stop_sync_confirm", {
              file: review.file.relPath,
              destination: destinationLabel(reviewDestination),
            }),
            confirmLabel: t("rules.review.stop_sync_button"),
            onconfirm: () => resolve(RESOLUTION.keepLocal),
          },
        ]
      : []
  );

  const reviewSubtitle = $derived(
    review && reviewDestination
      ? t("rules.review.subtitle", {
          rule: review.status.rule.name,
          destination: destinationLabel(reviewDestination),
          file: review.file.relPath,
          status: t(`rules.file_status.${review.file.status}`),
        })
      : ""
  );
</script>

<svelte:window
  onpointermove={movePointerDrag}
  onpointerup={endPointerDrag}
  onpointercancel={cancelPointerDrag}
  onkeydown={handleDragKeydown}
  onblur={() => finishDrag()}
/>

<section class="rules-view" aria-labelledby="rules-view-title">
  <ViewHeader
    title={t("rules.title")}
    titleId="rules-view-title"
    {summary}
    helpTitle={t("help.rules.title")}
    helpSummary={t("help.rules.summary")}
    {helpItems}
    primaryLabel={t("rules.new_button")}
    onprimary={() => appState.openRuleEditor()}
  >
    {#snippet actions()}
      {#if editOrderMode}
        <Button variant="secondary" size="sm" onclick={exitEditOrderMode}>
          <Check size={14} />
          <span>{t("rules.context_menu.done")}</span>
        </Button>
      {/if}
      {#if ruleStatuses.length > 0}
        <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
        <div
          class="search"
          role="search"
          aria-label={t("rules.search.aria")}
          onkeydown={handleSearchKeydown}
        >
          <Input
            value={query}
            placeholder={t("rules.search.placeholder")}
            oninput={(value) => (query = value)}
          />
          {#if query}
            <span class="search-clear">
              <IconButton label={t("rules.search.clear")} onclick={clearSearch}>
                <X size={14} />
              </IconButton>
            </span>
          {/if}
        </div>
      {/if}
      <IconButton
        label={t("rules.sync_button")}
        disabled={syncing || ruleStatuses.length === 0}
        onclick={handleSync}
      >
        <Play size={16} class={syncing ? "spin" : ""} />
      </IconButton>
    {/snippet}
  </ViewHeader>

  {#if loading && !report}
    <div class="loading-row">
      <Spinner size="sm" />
      <span>{t("rules.loading")}</span>
    </div>
  {:else if ruleStatuses.length === 0}
    <EmptyState
      title={t("rules.empty.title")}
      description={t("rules.empty.description")}
      actionLabel={t("rules.empty.action")}
      onaction={() => appState.openRuleEditor()}
    />
  {:else if visibleStatuses.length === 0}
    <EmptyState
      title={t("rules.search.empty.title")}
      description={t("rules.search.empty.description", { query: query.trim() })}
      actionLabel={t("rules.search.empty.action")}
      onaction={clearSearch}
    />
  {:else}
    <div class="category-list">
      {#each groups as group (group.category.id)}
        {@const expanded = filtering || !collapsed.includes(group.category.id)}
        {@const Icon = categoryIcon(group.category.icon, group.category.id)}
        <section
          class="category"
          class:drag-source={dragging?.type === "category" && dragging.id === group.category.id}
          aria-label={categoryLabel(group.category)}
          style:--category-color={categoryColor(group.category.color)}
          style:order={dragging?.type === "category"
            ? previewOrder.indexOf(group.category.id)
            : undefined}
          data-drag-id={group.category.id}
        >
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="category-bar"
            draggable={false}
            oncontextmenu={(event) => openCategoryContextMenu(event, group.category)}
          >
            {#if editOrderMode}
              <button
                class="drag-handle"
                type="button"
                disabled={filtering}
                aria-label={t("rules.categories.reorder", { name: categoryLabel(group.category) })}
                title={t(
                  filtering ? "rules.categories.reorder_search_disabled" : "rules.categories.reorder",
                  { name: categoryLabel(group.category) }
                )}
                onlostpointercapture={cancelPointerDrag}
                onpointerdown={(event) =>
                  startPointerDrag(event, {
                    type: "category",
                    id: group.category.id,
                    categoryId: group.category.id,
                  })}
                onkeydown={(event) =>
                  moveWithKeyboard(
                    event,
                    { type: "category", id: group.category.id, categoryId: group.category.id },
                    groups.map((item) => item.category.id)
                  )}
              >
                <GripVertical size={16} aria-hidden="true" />
              </button>
            {/if}
            <button
              class="category-heading"
              type="button"
              aria-expanded={expanded}
              onclick={() => toggleCategory(group.category.id)}
            >
              <span class="category-chevron" class:category-expanded={expanded}
                ><ChevronRight size={16} aria-hidden="true" /></span
              >
              <Icon size={16} class="category-icon" aria-hidden="true" />
              <span class="category-name">{categoryLabel(group.category)}</span>
              {#if group.attention}<span class="category-attention"
                  >{t("rules.categories.attention")}</span
                >{/if}
            </button>
          </div>
          {#if expanded}
            <div class="rules-grid">
              {#each group.statuses as status (status.rule.id)}
                <div
                  class="rule-order-row"
                  class:drag-source={dragging?.type === "rule" && dragging.id === status.rule.id}
                  style:order={dragging?.type === "rule"
                    ? previewOrder.indexOf(status.rule.id)
                    : undefined}
                  draggable={false}
                  data-drag-id={status.rule.id}
                  data-category-id={group.category.id}
                >
                  {#if editOrderMode}
                    <button
                      class="drag-handle rule-drag-handle"
                      type="button"
                      disabled={filtering}
                      aria-label={t("rules.categories.reorder_rule", { name: status.rule.name })}
                      title={t(
                        filtering
                          ? "rules.categories.reorder_search_disabled"
                          : "rules.categories.reorder_rule",
                        { name: status.rule.name }
                      )}
                      onlostpointercapture={cancelPointerDrag}
                      onpointerdown={(event) =>
                        startPointerDrag(event, {
                          type: "rule",
                          id: status.rule.id,
                          categoryId: group.category.id,
                        })}
                      onkeydown={(event) =>
                        moveWithKeyboard(
                          event,
                          { type: "rule", id: status.rule.id, categoryId: group.category.id },
                          group.statuses.map((item) => item.rule.id)
                        )}
                    >
                      <GripVertical size={16} aria-hidden="true" />
                    </button>
                  {/if}
                  <RuleCard
                    {status}
                    compact={true}
                    sourcePath={sourceAbsPath(status, rootPath)}
                    onsource={() => {
                      appState.fileRuleId = status.rule.id;
                      appState.activeView = "files";
                    }}
                    ontoggle={(enabled) => handleToggle(status, enabled)}
                    onedit={() => handleEdit(status)}
                    onduplicate={() => handleDuplicate(status)}
                    ondelete={() => (deleteTarget = status)}
                    onopen={handleOpen}
                    onview={(path) => (viewer = { rule: status.rule, path: path ?? "" })}
                    onreview={(destId, file) => openReview(status, destId, file)}
                    oncontextmenu={(event) => openRuleContextMenu(event, status)}
                  />
                </div>
              {/each}
            </div>
          {/if}
        </section>
      {/each}
    </div>
  {/if}
</section>

<ContextMenu
  open={Boolean(contextMenu)}
  x={contextMenu?.x ?? 0}
  y={contextMenu?.y ?? 0}
  label={contextMenuLabel}
  items={contextMenuItems}
  onclose={closeContextMenu}
/>

<Drawer
  open={categoriesOpen}
  title={t("rules.categories.title")}
  onclose={() => (categoriesOpen = false)}
>
  <CategorySettings open={categoriesOpen} />
</Drawer>

<RuleSourceViewer
  open={Boolean(viewer)}
  ruleId={viewer?.rule.id ?? ""}
  ruleName={viewer?.rule.name ?? ""}
  initialPath={viewer?.path ?? ""}
  onclose={() => (viewer = null)}
/>

<Modal
  open={appState.collisionDetailsOpen}
  title={t(`rules.collisions.banner_title_${collisions.length === 1 ? "one" : "other"}`, {
    count: collisions.length,
  })}
  onclose={() => (appState.collisionDetailsOpen = false)}
>
  <CollisionList {collisions} {knownRules} onedit={handleEditById} />
</Modal>

<Modal
  open={Boolean(deleteTarget)}
  title={t("rules.delete.title", { name: deleteTarget?.rule.name ?? "" })}
  onclose={() => (deleteTarget = null)}
>
  <div class="confirm-body">
    <p class="confirm-msg">{t("rules.delete.message")}</p>
    <div class="confirm-actions">
      <Button variant="secondary" onclick={() => (deleteTarget = null)}>
        {t("common.cancel")}
      </Button>
      <Button
        variant="primary"
        loading={deleting}
        disabled={deleting}
        onclick={handleConfirmDelete}
      >
        {t("rules.delete.confirm")}
      </Button>
    </div>
  </div>
</Modal>

<DiffModal
  open={Boolean(review)}
  title={t("rules.review.title")}
  subtitle={reviewSubtitle}
  diff={review?.diff ?? null}
  loading={review?.loading ?? false}
  busy={review?.busy ?? false}
  choices={reviewChoices}
  onkeep={(side) => resolve(side === "left" ? RESOLUTION.useSource : RESOLUTION.useTarget)}
  onmerge={reviewWritable ? (content) => resolve(RESOLUTION.custom, content) : undefined}
  note={t("rules.review.backup_note")}
  menu={reviewMenu}
  files={reviewFiles}
  onclose={closeReview}
/>

<style>
  .rules-view {
    --rules-search-width: 220px;
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .search {
    position: relative;
    width: var(--rules-search-width);
  }

  /* Room for the clear button inside the field. */
  .search :global(.text-input) {
    padding-right: var(--card-zone-icon);
  }

  .search-clear {
    position: absolute;
    top: 50%;
    right: var(--space-1);
    transform: translateY(-50%);
    display: flex;
  }

  .loading-row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    color: var(--text-muted);
    padding: var(--space-6) 0;
  }

  .category-list {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
  }

  .category {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
    padding-top: var(--space-3);
    border-top: 1px solid var(--hairline);
  }

  .category:first-child {
    padding-top: 0;
    border-top: none;
  }

  .drag-source {
    visibility: hidden;
  }
  :global(html.rules-dragging),
  :global(html.rules-dragging *) {
    cursor: none !important;
  }
  :global(.rule-drag-preview) {
    position: fixed;
    z-index: 9999;
    pointer-events: none;
    opacity: 1;
    background-color: var(--canvas);
    border-radius: var(--radius-lg);
    box-shadow: var(--elev-2);
  }
  :global(.rule-drag-preview > *) {
    box-sizing: border-box;
    width: 100%;
  }

  .category-bar {
    display: flex;
    align-items: center;
    min-width: 0;
    min-height: 36px;
    border-radius: var(--radius-sm);
    background: transparent;
  }
  .category-heading {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 36px;
    padding: 0 var(--space-2);
    border: none;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--ink);
    cursor: pointer;
    text-align: left;
    transition: background-color var(--motion-fast) var(--ease-out-expo);
  }
  .category-heading:hover {
    background: var(--surface-hover);
  }
  .category-heading:focus-visible,
  .drag-handle:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
  .category-chevron {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--text-muted);
    transition: transform var(--motion-fast) var(--ease-out-expo);
  }
  .category-chevron.category-expanded {
    transform: rotate(90deg);
  }
  .category-heading :global(.category-icon) {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .drag-handle {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: 0 0 var(--card-zone-icon);
    width: var(--card-zone-icon);
    min-height: var(--card-zone-icon);
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    cursor: grab;
    touch-action: none;
    animation: handleEnter var(--motion-fast) var(--ease-out-expo) both;
    transition: background-color var(--motion-fast) var(--ease-out-expo);
  }
  .drag-handle:hover:not(:disabled) {
    background: var(--surface-hover);
    color: var(--ink);
  }
  .drag-handle:active {
    cursor: grabbing;
  }
  .drag-handle:disabled {
    opacity: 0.4;
    cursor: default;
  }
  @keyframes handleEnter {
    from {
      opacity: 0;
      transform: translateX(-4px);
    }
    to {
      opacity: 1;
      transform: translateX(0);
    }
  }
  .rule-order-row {
    display: flex;
    align-items: flex-start;
    min-width: 0;
  }
  .rule-order-row > :global(article) {
    flex: 1;
    min-width: 0;
  }
  .rule-drag-handle {
    align-self: center;
  }
  .category-name {
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .category-attention {
    margin-left: auto;
    color: var(--dot-conflict);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
  }

  .rules-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: var(--space-3);
    align-items: stretch;
  }

  .confirm-body {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .confirm-msg {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }

  .confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }

  @media (prefers-reduced-motion: reduce) {
    .drag-handle,
    .category-chevron,
    .category-heading {
      animation: none;
      transition: none;
    }
  }
</style>
