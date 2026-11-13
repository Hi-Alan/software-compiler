import { computed, ref } from "vue";
import { t } from "../i18n";
import { useEditorState } from "../composables/useEditorState";
import { entitiesOf, fieldsOf, patternsOf, viewsOf } from "../model/access";

export type ScenarioPage =
  | { kind: "overview" }
  | { kind: "app-settings" }
  | { kind: "currencies" }
  | { kind: "units" }
  | { kind: "capabilities" }
  | { kind: "actions" }
  | { kind: "entity-list" }
  | { kind: "entity"; index: number }
  | { kind: "view-list" }
  | { kind: "view"; index: number }
  | { kind: "diagnostics" }
  | { kind: "compile" };

export interface NavNode {
  id: string;
  label: string;
  sublabel?: string;
  icon?: string;
  children?: NavNode[];
  page: ScenarioPage;
}

export function pageForId(id: string): ScenarioPage {
  const [kind, rest] = id.split(":");
  switch (kind) {
    case "overview":
      return { kind: "overview" };
    case "app":
      switch (rest) {
        case "currencies":
          return { kind: "currencies" };
        case "units":
          return { kind: "units" };
        case "capabilities":
          return { kind: "capabilities" };
        case "actions":
          return { kind: "actions" };
        default:
          return { kind: "app-settings" };
      }
    case "entities":
      return { kind: "entity-list" };
    case "entity": {
      const index = Number(rest);
      return Number.isInteger(index) && index >= 0 ? { kind: "entity", index } : { kind: "entity-list" };
    }
    case "views":
      return { kind: "view-list" };
    case "view": {
      const index = Number(rest);
      return Number.isInteger(index) && index >= 0 ? { kind: "view", index } : { kind: "view-list" };
    }
    case "diagnostics":
      return { kind: "diagnostics" };
    default:
      return { kind: "compile" };
  }
}

export function pageId(page: ScenarioPage): string {
  switch (page.kind) {
    case "entity":
      return `entity:${page.index}`;
    case "view":
      return `view:${page.index}`;
    case "app-settings":
      return "app:settings";
    case "entity-list":
      return "entities";
    case "view-list":
      return "views";
    default:
      return page.kind;
  }
}

export function useScenarioNav() {
  const editor = useEditorState();
  const activeId = ref("overview");
  const query = ref("");

  const sections = computed<NavNode[]>(() => {
    const entities = entitiesOf(editor.documents.value.bir);
    const views = viewsOf(editor.documents.value.ps);
    const appChildren: NavNode[] = [
      { id: "app:settings", label: t("appSettings.title"), icon: "⚙", page: { kind: "app-settings" } },
      { id: "app:currencies", label: t("currencies.title"), icon: "¤", page: { kind: "currencies" } },
      { id: "app:units", label: t("units.title"), icon: "▤", page: { kind: "units" } },
      { id: "app:capabilities", label: t("capabilities.title"), icon: "◈", page: { kind: "capabilities" } },
      { id: "app:actions", label: t("actions.title"), icon: "▶", page: { kind: "actions" } },
    ];
    const entityChildren: NavNode[] = entities.map((entity, index) => ({
      id: `entity:${index}`,
      label: entity.label || entity.name || t("common.untitled"),
      sublabel: `${entity.name || "?"} · ${fieldsOf(entity).length}`,
      icon: "◇",
      page: { kind: "entity", index },
    }));
    const viewChildren: NavNode[] = views.map((view, index) => ({
      id: `view:${index}`,
      label: view.id || `#${index + 1}`,
      sublabel: `${view.entity || "?"} · ${view.kind || "?"}`,
      icon: "▤",
      page: { kind: "view", index },
    }));
    return [
      { id: "overview", label: t("workspace.overview"), icon: "⌂", page: { kind: "overview" } },
      {
        id: "app",
        label: t("workspace.application"),
        sublabel: t("appSettings.identity"),
        icon: "⚙",
        children: appChildren,
        page: { kind: "app-settings" },
      },
      {
        id: "entities",
        label: t("workspace.entities"),
        sublabel: `${entities.length}`,
        icon: "◇",
        children: entityChildren,
        page: { kind: "entity-list" },
      },
      {
        id: "views",
        label: t("workspace.presentation"),
        sublabel: `${views.length}`,
        icon: "▤",
        children: viewChildren,
        page: { kind: "view-list" },
      },
      { id: "diagnostics", label: t("workspace.diagnostics"), icon: "◈", page: { kind: "diagnostics" } },
      { id: "compile", label: t("workspace.compile"), icon: "▶", page: { kind: "compile" } },
    ];
  });

  const filtered = computed<NavNode[]>(() => {
    const needle = query.value.trim().toLowerCase();
    if (!needle) return sections.value;
    const out: NavNode[] = [];
    for (const section of sections.value) {
      const children = section.children?.filter((child) =>
        `${child.label} ${child.sublabel ?? ""}`.toLowerCase().includes(needle),
      );
      if (`${section.label} ${section.sublabel ?? ""}`.toLowerCase().includes(needle)) out.push({ ...section, children });
      else if (children && children.length) out.push({ ...section, children });
    }
    return out;
  });

  const activeNode = computed<NavNode | undefined>(() => {
    for (const section of sections.value) {
      if (section.id === activeId.value) return section;
      const child = section.children?.find((item) => item.id === activeId.value);
      if (child) return child;
    }
    return sections.value[0];
  });

  const page = computed<ScenarioPage>(() => activeNode.value?.page ?? { kind: "overview" });

  const breadcrumbs = computed<NavNode[]>(() => {
    for (const section of sections.value) {
      const child = section.children?.find((item) => item.id === activeId.value);
      if (child) return [section, child];
      if (section.id === activeId.value) return [section];
    }
    return [];
  });

  function select(id: string): void {
    activeId.value = id;
  }

  /** True when the id addresses a real nav node, so a deep link cannot select nothing. */
  function hasScene(id: string): boolean {
    return sections.value.some((section) => section.id === id || Boolean(section.children?.some((child) => child.id === id)));
  }

  const entityCount = computed(() => entitiesOf(editor.documents.value.bir).length);
  const viewCount = computed(() => viewsOf(editor.documents.value.ps).length);
  const patternCount = computed(() =>
    entitiesOf(editor.documents.value.bir).reduce((total, entity) => total + patternsOf(entity).length, 0),
  );

  return {
    query,
    activeId,
    sections,
    filtered,
    activeNode,
    breadcrumbs,
    page,
    select,
    hasScene,
    entityCount,
    viewCount,
    patternCount,
  };
}
