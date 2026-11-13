<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import CommandPalette from "./CommandPalette.vue";
import DiagnosticPanel from "./DiagnosticPanel.vue";
import YamlMirror from "./YamlMirror.vue";
import OverviewPage from "./scenarios/OverviewPage.vue";
import AppSettingsPage from "./scenarios/AppSettingsPage.vue";
import CurrenciesPage from "./scenarios/CurrenciesPage.vue";
import UnitsPage from "./scenarios/UnitsPage.vue";
import CapabilitiesPage from "./scenarios/CapabilitiesPage.vue";
import ActionsPage from "./scenarios/ActionsPage.vue";
import EntityListPage from "./scenarios/EntityListPage.vue";
import EntityPage from "./scenarios/EntityPage.vue";
import ViewListPage from "./scenarios/ViewListPage.vue";
import ViewPage from "./scenarios/ViewPage.vue";
import DiagnosticsPage from "./scenarios/DiagnosticsPage.vue";
import CompilePage from "./scenarios/CompilePage.vue";
import SaveBar from "./ui/SaveBar.vue";
import type { Command } from "../types/command";
import type { ProjectSummary } from "../types/editor";
import type { ClientIssue } from "../model/validate";
import { t } from "../i18n";
import { useEditorState } from "../composables/useEditorState";
import { useScenarioNav } from "../scenarios/nav";
import { readRoute, writeRoute } from "../scenarios/route";
import { useToasts } from "../composables/useToasts";
import { useDialog } from "../composables/useDialog";
import { entitiesOf, viewsOf } from "../model/access";
import { compileStateHint, compileStateLabel, compileStateTone } from "../model/compile-state";

const props = defineProps<{ project: ProjectSummary }>();
const emit = defineEmits<{ (event: "back"): void }>();

const editor = useEditorState();
const nav = useScenarioNav();
const toasts = useToasts();
const { confirm } = useDialog();
const paletteOpen = ref(false);
const focusTab = ref("");

const currentProject = computed(() => editor.project.value ?? props.project);
const dirty = computed(() => editor.dirty.value);
const page = computed(() => nav.page.value);
const projectLabel = computed(() => currentProject.value.name || currentProject.value.title || currentProject.value.id || "");
const projectPath = computed(() => currentProject.value.path || currentProject.value.dir || "");
const routeKey = computed(() => currentProject.value.name || currentProject.value.id || "");

const commands = computed<Command[]>(() => [
  { id: "overview", label: t("command.overview"), group: t("palette.navigate"), run: () => select("overview") },
  { id: "app", label: t("command.app"), group: t("palette.navigate"), run: () => select("app:settings") },
  { id: "entities", label: t("command.entities"), group: t("palette.navigate"), run: () => select("entities") },
  { id: "views", label: t("command.views"), group: t("palette.navigate"), run: () => select("views") },
  { id: "diagnostics", label: t("command.diagnostics"), group: t("palette.navigate"), run: () => select("diagnostics") },
  { id: "compile", label: t("command.compile"), group: t("palette.actions"), shortcut: "⌘↵", run: () => void compile() },
  { id: "save", label: t("command.save"), group: t("palette.edit"), shortcut: "⌘S", run: () => void save() },
  { id: "reload", label: t("command.reload"), group: t("palette.actions"), run: () => void reload() },
  { id: "undo", label: t("command.undo"), group: t("palette.edit"), shortcut: "⌘Z", run: () => editor.undo() },
  { id: "redo", label: t("command.redo"), group: t("palette.edit"), shortcut: "⇧⌘Z", run: () => editor.redo() },
  { id: "back", label: t("command.back"), group: t("palette.workspace"), run: () => void goBack() },
]);

/**
 * A scene switch keeps the draft: the editor state is shared, so the unsaved
 * save bar follows the user into the next scene. Only leaving the project
 * discards, so only that asks (see goBack and App.closeProject).
 */
function select(id: string): void {
  focusTab.value = "";
  nav.select(id);
}

/** Drill-down inside the current scene (tab focus, entity open): never asks. */
function openAt(id: string, tab: string): void {
  focusTab.value = tab;
  nav.select(id);
}

async function save(): Promise<void> {
  await editor.save();
}

async function reload(): Promise<void> {
  if (dirty.value) {
    const accepted = await confirm({ title: t("workspace.reloadConfirm"), confirmLabel: t("common.reload"), tone: "danger" });
    if (!accepted) return;
  }
  try {
    await editor.refresh();
    await editor.refreshDiagnostics();
    toasts.success(t("workspace.reloaded"));
  } catch (caught) {
    toasts.fromError(caught, t("workspace.reloadFailed"));
  }
}

async function compile(): Promise<void> {
  const ok = await editor.save();
  if (!ok) return;
  select("compile");
  try {
    await editor.compile(true);
  } catch {
    // editorState surfaced the normalized error and left the diagnostics visible.
  }
}

async function goBack(): Promise<void> {
  if (dirty.value) {
    const accepted = await confirm({ title: t("workspace.leaveConfirm"), confirmLabel: t("common.discard"), tone: "danger" });
    if (!accepted) return;
  }
  emit("back");
}

async function refreshInspector(): Promise<void> {
  try {
    await editor.refreshDiagnostics();
  } catch (caught) {
    toasts.fromError(caught, t("workspace.reloadFailed"));
  }
}

function indexOfEntity(name: string | undefined): number {
  if (!name) return -1;
  return entitiesOf(editor.documents.value.bir).findIndex((entity) => entity.name === name);
}

function indexOfView(id: string | undefined): number {
  if (!id) return -1;
  return viewsOf(editor.documents.value.ps).findIndex((view) => view.id === id);
}

function selectIssue(issue: ClientIssue): void {
  if (issue.entityName) {
    const index = indexOfEntity(issue.entityName);
    if (index >= 0) {
      openAt(`entity:${index}`, issue.tab || "basic");
      return;
    }
  }
  if (issue.viewId) {
    const index = indexOfView(issue.viewId);
    if (index >= 0) {
      openAt(`view:${index}`, issue.tab || "basic");
      return;
    }
  }
  switch (issue.scope) {
    case "app":
      select("app:settings");
      break;
    case "currencies":
      select("app:currencies");
      break;
    case "units":
      select("app:units");
      break;
    case "capabilities":
      select("app:capabilities");
      break;
    case "actions":
      select("app:actions");
      break;
    case "entities":
      select("entities");
      break;
    case "views":
      select("views");
      break;
    default:
      select("diagnostics");
  }
}

function jump(location: string, doc?: string): void {
  if (!location) {
    select("diagnostics");
    return;
  }
  const entityMatch = location.match(/entities\[(\d+)\]/);
  if (entityMatch && doc !== "ps") {
    const index = Number(entityMatch[1]);
    const tab = location.includes(".fields")
      ? "fields"
      : location.includes(".relations")
        ? "relations"
        : location.includes(".patterns")
          ? "patterns"
          : location.includes(".constraints")
            ? "constraints"
            : location.includes("list_columns") || location.includes("form_fields")
              ? "hints"
              : "basic";
    openAt(`entity:${index}`, tab);
    return;
  }
  const viewMatch = location.match(/presentation\.yaml\.views\[([^\]]+)\]/);
  if (viewMatch) {
    const key = viewMatch[1] ?? "";
    const index = indexOfView(key) >= 0 ? indexOfView(key) : Number.isFinite(Number(key)) ? Number(key) : -1;
    if (index >= 0) {
      const tab = location.includes(".columns")
        ? "columns"
        : location.includes(".includes")
          ? "structure"
          : location.includes(".interact")
            ? "interact"
            : location.includes(".layout")
              ? "layout"
              : location.includes(".fields") || location.includes(".groups") || location.includes(".blocks")
                ? "fields"
                : "basic";
      openAt(`view:${index}`, tab);
      return;
    }
  }
  if (location.startsWith("actions")) select("app:actions");
  else if (location.startsWith("capabilities")) select("app:capabilities");
  else if (location.startsWith("currencies")) select("app:currencies");
  else if (location.startsWith("units")) select("app:units");
  else if (location.startsWith("locales") || location.startsWith("app.") || location === "version") select("app:settings");
  else select("diagnostics");
}

/** True when the keystroke belongs to a text field, which has its own undo stack. */
function inTextField(): boolean {
  const active = document.activeElement;
  if (!active) return false;
  if (active instanceof HTMLInputElement) {
    // Checkboxes and buttons take no text, so Cmd+Z stays a document undo there.
    return !["button", "checkbox", "radio", "submit", "reset", "file"].includes(active.type);
  }
  if (active instanceof HTMLTextAreaElement || active instanceof HTMLSelectElement) return true;
  return active instanceof HTMLElement && active.isContentEditable;
}

function onKeydown(event: KeyboardEvent): void {
  const meta = event.metaKey || event.ctrlKey;
  if (meta && event.key.toLowerCase() === "k") {
    event.preventDefault();
    paletteOpen.value = true;
  } else if (meta && event.key.toLowerCase() === "s") {
    event.preventDefault();
    if (editor.dirty.value) void save();
  } else if (meta && event.key === "Enter") {
    event.preventDefault();
    void compile();
  } else if (meta && !event.shiftKey && event.key.toLowerCase() === "z") {
    // Inside a text field the browser undo must win, or typing can never be undone.
    if (inTextField()) return;
    event.preventDefault();
    editor.undo();
  } else if (meta && event.shiftKey && event.key.toLowerCase() === "z") {
    if (inTextField()) return;
    event.preventDefault();
    editor.redo();
  }
}

function onBeforeUnload(event: BeforeUnloadEvent): void {
  if (!editor.dirty.value) return;
  event.preventDefault();
  event.returnValue = "";
}

/** The URL is the single source of truth for the open scene, so a refresh can rebuild it. */
watch(
  () => nav.activeId.value,
  (id) => writeRoute(routeKey.value, id),
);

onMounted(() => {
  window.addEventListener("keydown", onKeydown);
  window.addEventListener("beforeunload", onBeforeUnload);
  const route = readRoute();
  if (route && route.project === routeKey.value && nav.hasScene(route.scene) && route.scene !== nav.activeId.value) {
    nav.select(route.scene);
    return;
  }
  if (!route || route.project !== routeKey.value) nav.select("overview");
});
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKeydown);
  window.removeEventListener("beforeunload", onBeforeUnload);
});
</script>

<template>
  <div class="workspace">
    <div class="workspace-bar">
      <button class="button button-ghost button-compact" type="button" @click="goBack">← {{ t("workspace.projectBack") }}</button>
      <div class="workspace-title">
        <strong>{{ projectLabel }}</strong>
        <small>{{ projectPath }}</small>
      </div>
      <div class="workspace-actions">
        <span
          class="badge"
          :class="`badge-${compileStateTone(editor.compileState.value)}`"
          :title="compileStateHint(editor.compileState.value)"
          data-testid="compile-state"
        >{{ compileStateLabel(editor.compileState.value) }}</span>
        <span v-if="dirty" class="badge badge-warning">{{ t("common.unsaved") }}</span>
        <button
          class="button button-ghost button-compact"
          type="button"
          :aria-label="t('workspace.undo')"
          :disabled="!editor.canUndo.value"
          :title="editor.canUndo.value ? t('workspace.undo') : t('workspace.undoUnavailable')"
          @click="editor.undo()"
        >↶</button>
        <button
          class="button button-ghost button-compact"
          type="button"
          :aria-label="t('workspace.redo')"
          :disabled="!editor.canRedo.value"
          :title="editor.canRedo.value ? t('workspace.redo') : t('workspace.redoUnavailable')"
          @click="editor.redo()"
        >↷</button>
        <button class="button button-ghost button-compact" type="button" :disabled="editor.loading.value" @click="reload">↻ <span class="compact-hide">{{ t("common.reload") }}</span></button>
        <button class="button button-ghost button-compact" type="button" :disabled="!editor.dirty.value || editor.saving.value" data-testid="top-save" @click="save">{{ t("common.save") }}</button>
        <button
          class="button button-primary button-compact"
          type="button"
          :disabled="editor.compiling.value || editor.saving.value"
          :title="t('workspace.compileHint')"
          data-testid="top-compile"
          @click="compile"
        >
          {{ editor.compiling.value ? t("workspace.compiling") : `▶ ${t("common.compile")}` }}
        </button>
        <button class="button button-ghost button-compact" type="button" :aria-label="t('palette.search')" :title="t('palette.search')" @click="paletteOpen = true">⌘K</button>
      </div>
    </div>

    <div class="workspace-body">
      <aside class="sidebar" :aria-label="t('workspace.navigate')">
        <label class="search-field">
          <span aria-hidden="true">⌕</span>
          <input v-model="nav.query.value" type="search" :placeholder="t('workspace.search')" :aria-label="t('workspace.search')" />
        </label>
        <p v-if="!nav.filtered.value.length" class="nav-empty" role="status">{{ t("workspace.noMatch") }}</p>
        <nav class="nav-tree">
          <div v-for="section in nav.filtered.value" :key="section.id" class="nav-section">
            <button
              class="nav-item"
              :class="{ active: nav.activeId.value === section.id || section.children?.some((child) => child.id === nav.activeId.value) }"
              type="button"
              :data-testid="`nav-${section.id}`"
              @click="select(section.id)"
            >
              <span class="nav-icon" aria-hidden="true">{{ section.icon || "◇" }}</span>
              <span class="nav-copy"><strong>{{ section.label }}</strong><small v-if="section.sublabel">{{ section.sublabel }}</small></span>
            </button>
            <div v-if="section.children?.length" class="nav-children">
              <button
                v-for="child in section.children"
                :key="child.id"
                class="nav-item nav-child"
                :class="{ active: nav.activeId.value === child.id }"
                type="button"
                :data-testid="`nav-${child.id}`"
                @click="select(child.id)"
              >
                <span class="nav-icon" aria-hidden="true">·</span>
                <span class="nav-copy"><strong>{{ child.label }}</strong><small v-if="child.sublabel">{{ child.sublabel }}</small></span>
              </button>
            </div>
          </div>
        </nav>
        <footer class="sidebar-footer">
          <span class="muted small">{{ t("workspace.documentCount", { entities: nav.entityCount.value, views: nav.viewCount.value }) }}</span>
          <span class="muted small">⌘K</span>
        </footer>
      </aside>

      <main class="workspace-main">
        <SaveBar />
        <OverviewPage v-if="page.kind === 'overview'" @navigate="select" @compile="compile" />
        <AppSettingsPage v-else-if="page.kind === 'app-settings'" />
        <CurrenciesPage v-else-if="page.kind === 'currencies'" />
        <UnitsPage v-else-if="page.kind === 'units'" />
        <CapabilitiesPage v-else-if="page.kind === 'capabilities'" />
        <ActionsPage v-else-if="page.kind === 'actions'" />
        <EntityListPage v-else-if="page.kind === 'entity-list'" @navigate="select" />
        <EntityPage v-else-if="page.kind === 'entity'" :entity-index="page.index" :initial-tab="focusTab" @navigate="select" />
        <ViewListPage v-else-if="page.kind === 'view-list'" @navigate="select" />
        <ViewPage v-else-if="page.kind === 'view'" :view-index="page.index" :initial-tab="focusTab" @navigate="select" />
        <DiagnosticsPage v-else-if="page.kind === 'diagnostics'" @select-issue="selectIssue" @jump="jump" />
        <CompilePage v-else />

        <YamlMirror :documents="editor.documents.value" :saved-documents="editor.savedDocuments.value" :dirty="dirty" />
      </main>

      <aside class="inspector" :aria-label="t('workspace.inspector')">
        <DiagnosticPanel
          :diagnostics="editor.diagnostics.value"
          :completeness="editor.completeness.value"
          :issues="editor.issues.value"
          :loading="editor.loading.value"
          compact
          @refresh="refreshInspector"
          @select-client="selectIssue"
          @jump="jump"
        />
      </aside>
    </div>

    <CommandPalette :open="paletteOpen" :commands="commands" @close="paletteOpen = false" />
  </div>
</template>
