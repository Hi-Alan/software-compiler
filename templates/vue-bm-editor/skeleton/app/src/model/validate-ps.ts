import { t } from "../i18n";
import {
  isArrange,
  isNestedLayout,
  isRecord,
  layoutModeOf,
  plainColumnNames,
  viewFieldNames,
} from "./access";
import type { Constraint, EntitySpec, InteractionEntry, LayoutBlock, LayoutDecl, PsView } from "./types";
import { CLOSED_OPERATOR_SET } from "./validation-shared";
import type { ValidationContext } from "./validation-shared";

const VIEW_KINDS = new Set(["list", "form", "api"]);
const EMPHASIS = new Set(["", "primary", "secondary", "muted", "status"]);

export function validatePs(ctx: ValidationContext): void {
  const { docs } = ctx;
  const ps = docs.ps;
  const hasContent = Boolean(ps.app) || Boolean(ps.version) || (Array.isArray(ps.views) && ps.views.length > 0);
  if (!hasContent) return;
  const app: Record<string, unknown> = isRecord(docs.bir.app) ? docs.bir.app : {};
  if (!ps.version) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("common.version") }), scope: "views", doc: "ps", path: "presentation.yaml.version" });
  }
  if (ps.app !== String(app.name ?? "")) {
    ctx.push({
      severity: "error",
      message: t("validation.appMissing"),
      scope: "app",
      doc: "ps",
      path: "presentation.yaml.app",
    });
  }
  const views = Array.isArray(ps.views) ? ps.views : [];
  if (views.length === 0) {
    ctx.push({ severity: "error", message: t("validation.emptyViews"), scope: "views", doc: "ps", path: "presentation.yaml.views" });
  }
  const entityNames = new Set((docs.bir.entities ?? []).map((entity) => entity.name).filter(Boolean));
  const ids = new Set<string>();
  const paths = new Set<string>();
  const pathless = new Set<string>();
  views.forEach((view, index) => {
    const viewId = view.id || `#${index + 1}`;
    const path = `presentation.yaml.views[${viewId}]`;
    const base = { scope: "view" as const, doc: "ps" as const, viewId: view.id, tab: "basic" as const };
    if (!view.id) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("view.id") }), ...base, path: `${path}.id` });
    } else if (ids.has(view.id)) {
      ctx.push({ severity: "error", message: t("validation.viewIdDuplicate", { name: view.id }), ...base, path: `${path}.id` });
    }
    if (view.id) ids.add(view.id);
    if (!view.entity) {
      ctx.push({ severity: "error", message: t("views.entityRequired"), ...base, path: `${path}.entity` });
    } else if (!entityNames.has(view.entity)) {
      ctx.push({ severity: "error", message: t("validation.viewEntity", { name: view.entity }), ...base, path: `${path}.entity` });
    }
    if (!VIEW_KINDS.has(String(view.kind ?? ""))) {
      ctx.push({ severity: "error", message: t("validation.viewKind"), ...base, path: `${path}.kind` });
      return;
    }
    const kind = view.kind as string;
    const hasPath = Boolean(view.path);
    const hasApi = Boolean(view.api);
    if (hasPath !== hasApi) {
      ctx.push({ severity: "error", message: t("validation.pathPair"), ...base, path: `${path}.path` });
    }
    if (hasPath || hasApi) {
      if (kind !== "form") {
        ctx.push({ severity: "error", message: t("validation.pathPair"), ...base, path: `${path}.path` });
      }
      if (hasPath) {
        if (!String(view.path ?? "").startsWith("/")) {
          ctx.push({ severity: "error", message: t("view.pathHint"), ...base, path: `${path}.path` });
        }
        if (paths.has(view.path ?? "")) {
          ctx.push({ severity: "error", message: t("validation.pathUnique", { name: view.path ?? "" }), ...base, path: `${path}.path` });
        }
        paths.add(view.path ?? "");
      }
    } else if (view.entity) {
      const key = `${view.entity}\u0000${kind}`;
      if (pathless.has(key)) {
        ctx.push({ severity: "error", message: t("validation.pathlessDuplicate", { name: view.entity, kind }), ...base, path: `${path}.id` });
      }
      pathless.add(key);
    }

    const host = (docs.bir.entities ?? []).find((entity) => entity.name === view.entity);
    const hostFields = new Set((host?.fields ?? []).map((field) => field.name));

    if (kind === "list") {
      for (const key of ["fields", "groups", "blocks"] as const) {
        if (Array.isArray(view[key]) && (view[key] as unknown[]).length > 0) {
          ctx.push({ severity: "error", message: t("validation.listForbidden", { name: key }), ...base, path });
        }
      }
      if (view.mode) {
        ctx.push({ severity: "error", message: t("validation.listForbidden", { name: t("view.mode") }), ...base, path: `${path}.mode` });
      }
      validateLayout(ctx, view, host, { scope: "view", doc: "ps", viewId: view.id, tab: "layout" }, path);
    }
    if (kind === "form") {
      if (Array.isArray(view.columns) && view.columns.length > 0) {
        ctx.push({ severity: "error", message: t("validation.formForbidden", { name: t("common.columns") }), ...base, path: `${path}.columns` });
      }
      if (!view.mode) {
        ctx.push({ severity: "error", message: t("validation.formMode"), ...base, tab: "fields", path: `${path}.mode` });
      } else if (view.mode !== "create" && view.mode !== "edit") {
        ctx.push({ severity: "error", message: t("validation.formMode"), ...base, tab: "fields", path: `${path}.mode` });
      }
      const hasFields = Array.isArray(view.fields) && view.fields.length > 0;
      const hasGroups = Array.isArray(view.groups) && view.groups.length > 0;
      const hasBlocks = Array.isArray(view.blocks) && view.blocks.length > 0;
      if (!hasFields && !hasGroups && !hasBlocks) {
        ctx.push({ severity: "error", message: t("validation.formLayout"), ...base, tab: "fields", path });
      }
      (view.fields ?? []).forEach((name, fieldIndex) => {
        if (!hostFields.has(name)) {
          ctx.push({ severity: "error", message: t("validation.fieldMissing", { name }), ...base, tab: "fields", path: `${path}.fields[${fieldIndex}]` });
        }
      });
      const groupIds = new Set<string>();
      for (const group of view.groups ?? []) {
        if (!group.id) {
          ctx.push({ severity: "error", message: t("validation.required", { field: t("formFields.groupId") }), ...base, tab: "fields", path: `${path}.groups` });
        } else if (groupIds.has(group.id)) {
          ctx.push({ severity: "error", message: t("validation.groupIdDuplicate", { name: group.id }), ...base, tab: "fields", path: `${path}.groups` });
        }
        groupIds.add(group.id);
        if (!Array.isArray(group.fields) || group.fields.length === 0) {
          ctx.push({ severity: "error", message: t("validation.groupFields", { name: group.id || "?" }), ...base, tab: "fields", path: `${path}.groups` });
        }
        for (const name of group.fields ?? []) {
          if (!hostFields.has(name)) {
            ctx.push({ severity: "error", message: t("validation.fieldMissing", { name }), ...base, tab: "fields", path: `${path}.groups` });
          }
        }
      }
      const blockIds = new Set<string>();
      for (const block of view.blocks ?? []) {
        if (!block.id) {
          ctx.push({ severity: "error", message: t("validation.required", { field: t("formFields.blockId") }), ...base, tab: "structure", path: `${path}.blocks` });
        } else if (blockIds.has(block.id)) {
          ctx.push({ severity: "error", message: t("validation.groupIdDuplicate", { name: block.id }), ...base, tab: "structure", path: `${path}.blocks` });
        }
        blockIds.add(block.id);
        if (block.type !== "field-group") {
          ctx.push({ severity: "error", message: t("validation.unknownType", { name: block.type || "" }), ...base, tab: "structure", path: `${path}.blocks` });
        }
        if (!Array.isArray(block.fields) || block.fields.length === 0) {
          ctx.push({ severity: "error", message: t("validation.groupFields", { name: block.id || "?" }), ...base, tab: "structure", path: `${path}.blocks` });
        }
        for (const name of block.fields ?? []) {
          if (!hostFields.has(name)) {
            ctx.push({ severity: "error", message: t("validation.fieldMissing", { name }), ...base, tab: "structure", path: `${path}.blocks` });
          }
        }
      }
      validateIncludes(ctx, view, host, base, path);
      validateInteractions(ctx, view, host, base, path);
    }
    if (kind === "api") {
      for (const key of ["fields", "groups", "blocks"] as const) {
        if (Array.isArray(view[key]) && (view[key] as unknown[]).length > 0) {
          ctx.push({ severity: "error", message: t("validation.listForbidden", { name: key }), ...base, path: `${path}.${key}` });
        }
      }
      if (view.mode) {
        ctx.push({ severity: "error", message: t("validation.listForbidden", { name: t("view.mode") }), ...base, path: `${path}.mode` });
      }
      if (!Array.isArray(view.columns) || view.columns.length === 0) {
        ctx.push({ severity: "error", message: t("column.empty"), ...base, tab: "columns", path: `${path}.columns` });
      }
    }
    if (kind === "list" || kind === "api") {
      validateColumns(ctx, view, host, base, path);
      if (kind === "list") validateIncludes(ctx, view, host, base, path);
      if (kind === "list") validateInteractions(ctx, view, host, base, path);
    }
  });
}

function validateColumns(
  ctx: ValidationContext,
  view: PsView,
  host: EntitySpec | undefined,
  base: { scope: "view"; doc: "ps"; viewId?: string; tab?: string },
  path: string,
): void {
  const hostFields = new Set((host?.fields ?? []).map((field) => field.name));
  const seen = new Set<string>();
  (view.columns ?? []).forEach((column, index) => {
    const columnPath = `${path}.columns[${index}]`;
    if (!column.name) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("column.name") }), ...base, path: `${columnPath}.name` });
    } else if (seen.has(column.name)) {
      ctx.push({ severity: "error", message: t("column.duplicate"), ...base, path: `${columnPath}.name` });
    } else if (column.kind !== "compose" && !hostFields.has(column.name)) {
      // A compose column's name is the synthesized column label; its parts are
      // the host fields. Only a plain column must name a field.
      ctx.push({ severity: "error", message: t("validation.columnName", { name: column.name }), ...base, path: `${columnPath}.name` });
    }
    seen.add(column.name);
    if (!EMPHASIS.has(column.emphasis ?? "")) {
      ctx.push({ severity: "error", message: t("validation.unknownType", { name: column.emphasis ?? "" }), ...base, path: `${columnPath}.emphasis` });
    }
    if (column.kind && column.kind !== "compose") {
      ctx.push({ severity: "error", message: t("validation.unknownType", { name: column.kind }), ...base, path: `${columnPath}.kind` });
    }
    if (column.kind === "compose") {
      const parts = Array.isArray(column.parts) ? column.parts : [];
      const placeholders = String(column.format ?? "").match(/\{([^}]+)\}/g)?.map((item) => item.slice(1, -1)) ?? [];
      if (parts.length === 0 || !column.format || placeholders.join("|") !== parts.join("|")) {
        ctx.push({ severity: "error", message: t("validation.compose"), ...base, path: columnPath });
      }
      for (const part of parts) {
        if (!hostFields.has(part)) {
          ctx.push({ severity: "error", message: t("validation.fieldMissing", { name: part }), ...base, path: columnPath });
        }
      }
    } else if ((Array.isArray(column.parts) && column.parts.length > 0) || column.format) {
      ctx.push({ severity: "error", message: t("validation.compose"), ...base, path: columnPath });
    }
  });
}

function validateIncludes(
  ctx: ValidationContext,
  view: PsView,
  host: EntitySpec | undefined,
  base: { scope: "view"; doc: "ps"; viewId?: string; tab?: string },
  path: string,
): void {
  const relations = new Map((host?.relations ?? []).map((relation) => [relation.name, relation.target]));
  (view.includes ?? []).forEach((include, index) => {
    const includePath = `${path}.includes[${index}]`;
    const target = relations.get(include.relation);
    if (!target) {
      ctx.push({ severity: "error", message: t("validation.includeRelation", { name: include.relation || "" }), ...base, path: `${includePath}.relation` });
      return;
    }
    if (!Array.isArray(include.fields) || include.fields.length === 0) {
      ctx.push({ severity: "error", message: t("validation.includeFields"), ...base, path: `${includePath}.fields` });
    }
    const targetEntity = (ctx.docs.bir.entities ?? []).find((entity) => entity.name === target);
    const targetFields = new Set((targetEntity?.fields ?? []).map((field) => field.name));
    for (const name of include.fields ?? []) {
      if (!targetFields.has(name)) {
        ctx.push({ severity: "error", message: t("validation.fieldMissing", { name }), ...base, path: `${includePath}.fields` });
      }
    }
    if (include.depth !== undefined && (include.depth < 1 || include.depth > 5)) {
      ctx.push({ severity: "error", message: t("include.depth"), ...base, path: `${includePath}.depth` });
    }
  });
}

function validateInteractions(
  ctx: ValidationContext,
  view: PsView,
  host: EntitySpec | undefined,
  base: { scope: "view"; doc: "ps"; viewId?: string; tab?: string },
  path: string,
): void {
  const relations = ctx.metamodel?.interaction_relations;
  const ruleBound = new Set(relations?.rule_bound_kinds ?? []);
  const pure = new Set(relations?.pure_presentation_kinds ?? []);
  const business = new Set(relations?.business_layer_kinds ?? []);
  const effects = new Set(relations?.rule_bound_effects ?? []);
  const hostFields = new Set((host?.fields ?? []).map((field) => field.name));
  const validations = new Set(
    (host?.constraints ?? [])
      .filter((constraint: Constraint) => constraint.kind === "validation")
      .map((constraint) => constraint.name ?? ""),
  );
  const plain = new Set(plainColumnNames(view));
  const declared = new Set(viewFieldNames(view));
  (view.interact ?? []).forEach((entry: InteractionEntry, index) => {
    const entryPath = `${path}.interact[${index}]`;
    const kind = entry.kind || "";
    if (!ruleBound.has(kind) && !pure.has(kind) && !business.has(kind)) {
      ctx.push({ severity: "error", message: t("validation.interactKind", { name: kind }), ...base, path: `${entryPath}.kind` });
      return;
    }
    if (business.has(kind)) {
      const hint = relations?.business_layer_correction?.[kind] ?? "";
      ctx.push({ severity: "error", message: t("interact.businessCorrection", { hint }), ...base, path: `${entryPath}.kind` });
      return;
    }
    if (entry.advisory) {
      if (!entry.when) {
        ctx.push({ severity: "error", message: t("validation.interactWhen"), ...base, path: `${entryPath}.when` });
      }
      if (!entry.effect || !effects.has(entry.effect)) {
        ctx.push({ severity: "error", message: t("validation.interactEffect", { name: entry.effect ?? "" }), ...base, path: `${entryPath}.effect` });
      }
      checkInteractionField(ctx, base, `${entryPath}.target`, entry.target, hostFields);
      return;
    }
    if (ruleBound.has(kind)) {
      if (view.kind !== "form") {
        ctx.push({ severity: "error", message: t("interact.ruleBoundHint"), ...base, path: entryPath });
      }
      if (entry.when) {
        ctx.push({ severity: "error", message: t("validation.interactWhen"), ...base, path: `${entryPath}.when` });
      }
      if (!entry.effect || !effects.has(entry.effect)) {
        ctx.push({ severity: "error", message: t("validation.interactEffect", { name: entry.effect ?? "" }), ...base, path: `${entryPath}.effect` });
      }
      if (!entry.binding) {
        ctx.push({ severity: "error", message: t("interact.noConstraints"), ...base, path: `${entryPath}.binding` });
      } else if (!validations.has(entry.binding)) {
        ctx.push({ severity: "error", message: t("validation.interactBinding"), ...base, path: `${entryPath}.binding` });
      }
      if (!entry.target) {
        ctx.push({ severity: "error", message: t("validation.required", { field: t("interact.target") }), ...base, path: `${entryPath}.target` });
      } else if (!declared.has(entry.target)) {
        ctx.push({ severity: "error", message: t("validation.interactTarget", { name: entry.target }), ...base, path: `${entryPath}.target` });
      }
      checkInteractionField(ctx, base, `${entryPath}.source`, entry.source, declared);
      return;
    }
    // Pure presentation.
    if (view.kind !== "list") {
      ctx.push({ severity: "error", message: t("interact.pureHint"), ...base, path: entryPath });
    }
    if (entry.binding || entry.effect) {
      ctx.push({ severity: "error", message: t("validation.interactEffect", { name: entry.effect ?? "" }), ...base, path: entryPath });
    }
    if (!entry.when) {
      ctx.push({ severity: "error", message: t("validation.interactWhen"), ...base, path: `${entryPath}.when` });
      return;
    }
    if (!plain.has(entry.when.field)) {
      ctx.push({ severity: "error", message: t("validation.interactTarget", { name: entry.when.field }), ...base, path: `${entryPath}.when.field` });
    }
    if (!CLOSED_OPERATOR_SET.has(entry.when.op)) {
      ctx.push({ severity: "error", message: t("validation.interactKind", { name: entry.when.op }), ...base, path: `${entryPath}.when.op` });
    }
    checkInteractionField(ctx, base, `${entryPath}.target`, entry.target, plain);
    checkInteractionField(ctx, base, `${entryPath}.source`, entry.source, plain);
  });
}

function checkInteractionField(
  ctx: ValidationContext,
  base: { scope: "view"; doc: "ps"; viewId?: string; tab?: string },
  path: string,
  value: string | undefined,
  allowed: Set<string>,
): void {
  if (!value) return;
  if (!allowed.has(value)) {
    ctx.push({ severity: "error", message: t("validation.interactTarget", { name: value }), ...base, path });
  }
}

/* ------------------------------------------------------------------ */
/* Layout                                                              */
/* ------------------------------------------------------------------ */

function validateLayout(
  ctx: ValidationContext,
  view: PsView,
  host: EntitySpec | undefined,
  base: { scope: "view"; doc: "ps"; viewId?: string; tab?: string },
  path: string,
): void {
  const layout = view.layout;
  if (!isRecord(layout)) return;
  const meta = ctx.metamodel?.layout;
  const modes = meta?.layout_modes ?? {};
  const blockKinds = new Set(meta?.block_kinds ?? ["stat-bar", "breakdown-table", "filter-bar", "related-list"]);
  const positions = new Set(meta?.legacy_positions ?? ["top", "bottom", "sidebar"]);
  const maxDepth = meta?.max_depth ?? 3;
  const relations = new Set((host?.relations ?? []).map((relation) => relation.name));
  const fields = new Set(viewFieldNames(view));
  const ids = new Set<string>();

  const checkBlocks = (blocks: LayoutBlock[] | undefined, where: string, requirePosition: boolean): void => {
    for (const [index, block] of (Array.isArray(blocks) ? blocks : []).entries()) {
      const blockPath = `${where}[${index}]`;
      if (!blockKinds.has(block.kind ?? "")) {
        ctx.push({ severity: "error", message: t("validation.layoutBlock", { name: block.kind ?? "" }), ...base, path: blockPath });
      }
      if (requirePosition && !positions.has(block.position ?? "")) {
        ctx.push({ severity: "error", message: t("validation.layoutSlot", { name: block.position ?? "" }), ...base, path: `${blockPath}.position` });
      }
      if (block.id) {
        if (ids.has(block.id)) {
          ctx.push({ severity: "error", message: t("layout.duplicateBlockId"), ...base, path: `${blockPath}.id` });
        }
        ids.add(block.id);
      }
      if (block.kind === "related-list") {
        const relation = isRecord(block.params) ? block.params.relation : undefined;
        if (typeof relation !== "string" || !relations.has(relation)) {
          ctx.push({ severity: "error", message: t("validation.relatedRelation", { name: String(relation ?? "") }), ...base, path: `${blockPath}.params.relation` });
        }
      }
      if (block.kind === "filter-bar" && isRecord(block.params) && Array.isArray(block.params.fields)) {
        for (const field of block.params.fields) {
          if (typeof field !== "string" || !fields.has(field)) {
            ctx.push({ severity: "error", message: t("validation.filterFields", { name: String(field) }), ...base, path: `${blockPath}.params.fields` });
          }
        }
      }
    }
  };

  const hasMode = typeof layout.mode === "string" && layout.mode.trim() !== "";
  const hasBlocks = Array.isArray(layout.blocks) && layout.blocks.length > 0;
  if (hasMode && hasBlocks) {
    ctx.push({ severity: "error", message: t("validation.layoutMode", { name: `${layout.mode}+blocks` }), ...base, path });
    return;
  }
  if (!hasMode && !hasBlocks) {
    ctx.push({ severity: "error", message: t("validation.layoutMain"), ...base, path });
    return;
  }
  if (hasBlocks) {
    checkBlocks(layout.blocks, `${path}.blocks`, true);
    return;
  }

  // Count main markers, including the mode's implicit default main slot.
  const countMain = (declaration: LayoutDecl, depth: number): number => {
    if (depth > maxDepth + 2) return 0;
    const mode = typeof declaration.mode === "string" ? declaration.mode : "";
    const definition = modes[mode];
    let count = 0;
    const slots = isRecord(declaration.slots) ? declaration.slots : {};
    for (const slot of Object.values(slots)) {
      count += countMainInSlot(slot, depth);
    }
    // The compiler inserts the mode's default main slot only when the author
    // stated no $main anywhere in this template's children. Adding it
    // unconditionally made a declaration with an explicit $main elsewhere
    // look like two.
    if (count === 0 && definition?.main_slot && slots[definition.main_slot] === undefined) count = 1;
    return count;
  };

  const countMainInSlot = (slot: unknown, depth: number): number => {
    if (typeof slot === "string") return slot.trim() === "$main" ? 1 : 0;
    if (Array.isArray(slot)) return 0;
    if (!isRecord(slot)) return 0;
    if (isArrange(slot)) {
      return (Array.isArray(slot.items) ? slot.items : []).filter((item) => typeof item === "string" && item.trim() === "$main").length;
    }
    if (isNestedLayout(slot)) return countMain(slot, depth + 1);
    return 0;
  };

  const visit = (declaration: LayoutDecl, depth: number, where: string): void => {
    if (depth > maxDepth) {
      ctx.push({ severity: "error", message: t("validation.layoutDepth", { depth: maxDepth }), ...base, path: where });
      return;
    }
    const mode = layoutModeOf(declaration);
    const definition = modes[mode];
    if (!definition) {
      ctx.push({ severity: "error", message: t("validation.layoutMode", { name: mode || "" }), ...base, path: `${where}.mode` });
      return;
    }
    if (declaration.side && mode === "side-main" && !["start", "end"].includes(declaration.side)) {
      ctx.push({ severity: "error", message: t("validation.layoutSlot", { name: declaration.side }), ...base, path: `${where}.side` });
    }
    const slots = isRecord(declaration.slots) ? declaration.slots : {};
    const allowedSlots = new Set(definition.slots ?? []);
    for (const [slotName, slot] of Object.entries(slots)) {
      if (!allowedSlots.has(slotName)) {
        ctx.push({ severity: "error", message: t("validation.layoutSlot", { name: slotName }), ...base, path: `${where}.slots` });
        continue;
      }
      const slotPath = `${where}.slots.${slotName}`;
      if (Array.isArray(slot)) {
        checkBlocks(slot as LayoutBlock[], slotPath, false);
      } else if (isArrange(slot)) {
        const items = Array.isArray(slot.items) ? slot.items : [];
        checkBlocks(
          items.filter((item): item is LayoutBlock => isRecord(item) && typeof item.kind === "string"),
          `${slotPath}.items`,
          false,
        );
      } else if (isNestedLayout(slot)) {
        if (definition.nestable === false) {
          ctx.push({ severity: "error", message: t("validation.layoutNestable", { name: mode }), ...base, path: slotPath });
        }
        visit(slot, depth + 1, slotPath);
      }
    }
  };

  visit(layout, 1, path);
  if (countMain(layout, 1) !== 1) {
    ctx.push({ severity: "error", message: t("validation.layoutMain"), ...base, path });
  }
}

