import type { JsonValue } from "../types/editor";
import { isRecord } from "./access";
import type {
  ActionDecl,
  BirDocument,
  Capability,
  Docs,
  EntitySpec,
  FieldSpec,
  LayoutBlock,
  LayoutDecl,
  PsDocument,
  PsView,
  RelationSpec,
} from "./types";

/* ------------------------------------------------------------------ */
/* Array guards: every mutator works on the editable copy, so missing   */
/* arrays are materialized once instead of guessed at every call site.  */
/* ------------------------------------------------------------------ */

export function ensureEntities(bir: BirDocument): EntitySpec[] {
  if (!Array.isArray(bir.entities)) bir.entities = [];
  return bir.entities;
}

export function ensureViews(ps: PsDocument): PsView[] {
  if (!Array.isArray(ps.views)) ps.views = [];
  return ps.views;
}

export function ensureFields(entity: EntitySpec): FieldSpec[] {
  if (!Array.isArray(entity.fields)) entity.fields = [];
  return entity.fields;
}

export function ensureRelations(entity: EntitySpec): RelationSpec[] {
  if (!Array.isArray(entity.relations)) entity.relations = [];
  return entity.relations;
}

export function ensureConstraints(entity: EntitySpec) {
  if (!Array.isArray(entity.constraints)) entity.constraints = [];
  return entity.constraints;
}

export function ensurePsIdentity(docs: Docs): void {
  if (!isRecord(docs.ps.app) && docs.ps.app === undefined) {
    docs.ps.app = isRecord(docs.bir.app) && typeof docs.bir.app.name === "string" ? docs.bir.app.name : "";
  }
  if (typeof docs.ps.version !== "string" || !docs.ps.version) docs.ps.version = "0.1";
  if (typeof docs.bir.version !== "string" || !docs.bir.version) docs.bir.version = "0.2";
}

function replaceName(list: string[] | undefined, from: string, to: string): string[] | undefined {
  if (!Array.isArray(list)) return list;
  return list.map((name) => (name === from ? to : name));
}

function replaceNameIn(list: string[] | undefined, from: string, to: string): string[] {
  return (Array.isArray(list) ? list : []).map((name) => (name === from ? to : name));
}

function filterName(list: string[] | undefined, name: string): string[] {
  return (Array.isArray(list) ? list : []).filter((item) => item !== name);
}

function replaceInBlocks(blocks: LayoutBlock[] | undefined, from: string, to: string): void {
  for (const block of Array.isArray(blocks) ? blocks : []) {
    replaceBlockFields(block, from, to);
  }
}

function replaceBlockFields(block: LayoutBlock, from: string, to: string): void {
  if (!isRecord(block.params)) return;
  const fields = block.params.fields;
  if (Array.isArray(fields)) {
    block.params.fields = fields.map((item) => (item === from ? to : item)) as JsonValue;
  }
}

function removeBlockField(block: LayoutBlock, name: string): void {
  if (!isRecord(block.params)) return;
  const fields = block.params.fields;
  if (Array.isArray(fields)) block.params.fields = fields.filter((item) => item !== name) as JsonValue;
}

/** Rewrite every reference a view makes to one host field. */
function replaceInView(view: PsView, from: string, to: string): void {
  for (const column of Array.isArray(view.columns) ? view.columns : []) {
    if (column.name === from) column.name = to;
    if (Array.isArray(column.parts)) column.parts = replaceNameIn(column.parts, from, to);
    if (typeof column.format === "string" && column.format.includes(`{${from}}`)) {
      column.format = column.format.split(`{${from}}`).join(`{${to}}`);
    }
  }
  if (Array.isArray(view.fields)) view.fields = replaceNameIn(view.fields, from, to);
  for (const group of Array.isArray(view.groups) ? view.groups : []) {
    group.fields = replaceNameIn(group.fields, from, to);
  }
  for (const block of Array.isArray(view.blocks) ? view.blocks : []) {
    block.fields = replaceNameIn(block.fields, from, to);
  }
  if (Array.isArray(view.interact)) {
    for (const entry of view.interact) {
      if (entry.source === from) entry.source = to;
      if (entry.target === from) entry.target = to;
      if (entry.when && entry.when.field === from) entry.when.field = to;
    }
  }
  if (view.layout && isRecord(view.layout)) {
    replaceInLayout(view.layout, from, to);
  }
}

function replaceInLayout(layout: LayoutDecl, from: string, to: string): void {
  replaceInBlocks(layout.blocks, from, to);
  if (isRecord(layout.slots)) {
    for (const slot of Object.values(layout.slots)) replaceInSlot(slot, from, to);
  }
}

function replaceInSlot(slot: unknown, from: string, to: string): void {
  if (Array.isArray(slot)) {
    replaceInBlocks(slot as LayoutBlock[], from, to);
    return;
  }
  if (!isRecord(slot)) return;
  if (isRecord(slot) && typeof slot.arrange === "string") {
    const items = slot.items;
    if (Array.isArray(items)) {
      for (const item of items) {
        if (isRecord(item) && typeof item.kind === "string") replaceBlockFields(item as LayoutBlock, from, to);
      }
    }
    return;
  }
  if (isRecord(slot) && ("mode" in slot || "slots" in slot)) {
    replaceInLayout(slot as LayoutDecl, from, to);
  }
}

/** Remove one host field from a view's columns/fields/groups/blocks/interact/layout. */
function removeFromView(view: PsView, name: string): void {
  if (Array.isArray(view.columns)) {
    view.columns = view.columns.filter(
      (column) => column.name !== name && !(Array.isArray(column.parts) && column.parts.includes(name)),
    );
  }
  view.fields = filterName(view.fields, name);
  if (Array.isArray(view.groups)) {
    view.groups = view.groups
      .map((group) => ({ ...group, fields: filterName(group.fields, name) }))
      .filter((group) => group.fields.length > 0);
  }
  if (Array.isArray(view.blocks)) {
    view.blocks = view.blocks
      .map((block) => ({ ...block, fields: filterName(block.fields, name) }))
      .filter((block) => block.fields.length > 0);
  }
  if (Array.isArray(view.interact)) {
    view.interact = view.interact.filter(
      (entry) => entry.source !== name && entry.target !== name && entry.when?.field !== name,
    );
  }
  if (view.layout && isRecord(view.layout)) removeFromLayout(view.layout, name);
}

function removeFromLayout(layout: LayoutDecl, name: string): void {
  for (const block of Array.isArray(layout.blocks) ? layout.blocks : []) removeBlockField(block, name);
  if (isRecord(layout.slots)) {
    for (const slot of Object.values(layout.slots)) removeFromSlot(slot, name);
  }
}

function removeFromSlot(slot: unknown, name: string): void {
  if (Array.isArray(slot)) {
    for (const block of slot as LayoutBlock[]) removeBlockField(block, name);
    return;
  }
  if (!isRecord(slot)) return;
  if (typeof slot.arrange === "string" && Array.isArray(slot.items)) {
    for (const item of slot.items) {
      if (isRecord(item) && typeof item.kind === "string") removeBlockField(item as LayoutBlock, name);
    }
    return;
  }
  if ("mode" in slot || "slots" in slot) removeFromLayout(slot as LayoutDecl, name);
}

/* ------------------------------------------------------------------ */
/* Cascades                                                            */
/* ------------------------------------------------------------------ */

export function renameEntity(docs: Docs, oldName: string, newName: string): void {
  if (!oldName || !newName || oldName === newName) return;
  const entity = ensureEntities(docs.bir).find((item) => item.name === oldName);
  if (!entity) return;
  entity.name = newName;
  for (const other of docs.bir.entities ?? []) {
    for (const field of Array.isArray(other.fields) ? other.fields : []) {
      if (field.type === "reference" && field.target === oldName) field.target = newName;
    }
    for (const relation of Array.isArray(other.relations) ? other.relations : []) {
      if (relation.target === oldName) relation.target = newName;
    }
  }
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    if (action.entity === oldName) action.entity = newName;
    for (const effect of Array.isArray(action.effects) ? action.effects : []) {
      if (effect.accumulate?.target?.entity === oldName) effect.accumulate.target.entity = newName;
    }
  }
  for (const capability of Array.isArray(docs.bir.capabilities) ? docs.bir.capabilities : []) {
    for (const param of [...(capability.inputs ?? []), ...(capability.outputs ?? [])]) {
      if (param.target === oldName) param.target = newName;
    }
  }
  for (const view of Array.isArray(docs.ps.views) ? docs.ps.views : []) {
    if (view.entity === oldName) view.entity = newName;
  }
}

/**
 * Renames a field and every reference to it. Both names may be empty: clearing a
 * name is a legitimate intermediate edit whose error the caller reports, and the
 * position lets the field still be found when `oldName` is empty. References follow
 * the same empty name, so a later rename repairs them.
 */
export function renameField(docs: Docs, entityName: string, oldName: string, newName: string, fieldIndex?: number): void {
  if (oldName === newName) return;
  if (!oldName && fieldIndex === undefined) return;
  const entity = ensureEntities(docs.bir).find((item) => item.name === entityName);
  if (!entity) return;
  const fields = Array.isArray(entity.fields) ? entity.fields : [];
  const field = fieldIndex === undefined ? fields.find((item) => item.name === oldName) : fields[fieldIndex];
  if (!field) return;
  field.name = newName;
  entity.list_columns = replaceName(entity.list_columns, oldName, newName);
  entity.form_fields = replaceName(entity.form_fields, oldName, newName);
  for (const constraint of Array.isArray(entity.constraints) ? entity.constraints : []) {
    if (constraint.target === oldName) constraint.target = newName;
    if (constraint.require && constraint.require.field === oldName) constraint.require.field = newName;
  }
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    if (action.entity === entityName) {
      for (const binding of Array.isArray(action.bindings) ? action.bindings : []) {
        if (binding.field === oldName) binding.field = newName;
      }
      for (const effect of Array.isArray(action.effects) ? action.effects : []) {
        if (effect.accumulate?.value?.field === oldName) effect.accumulate.value.field = newName;
      }
    }
    for (const effect of Array.isArray(action.effects) ? action.effects : []) {
      if (effect.accumulate?.target?.entity === entityName && effect.accumulate.target.field === oldName) {
        effect.accumulate.target.field = newName;
      }
    }
  }
  for (const view of Array.isArray(docs.ps.views) ? docs.ps.views : []) {
    if (view.entity === entityName) {
      replaceInView(view, oldName, newName);
      continue;
    }
    for (const include of Array.isArray(view.includes) ? view.includes : []) {
      if (includeTargets(docs, view, include.relation, entityName)) {
        include.fields = replaceNameIn(include.fields, oldName, newName);
      }
    }
  }
}

function includeTargets(docs: Docs, view: PsView, relationName: string, entityName: string): boolean {
  const host = findEntityByName(docs, view.entity);
  const relation = host ? (Array.isArray(host.relations) ? host.relations : []).find((item) => item.name === relationName) : undefined;
  return Boolean(relation && relation.target === entityName);
}

function findEntityByName(docs: Docs, name: string | undefined): EntitySpec | undefined {
  if (!name) return undefined;
  return (docs.bir.entities ?? []).find((entity) => entity.name === name);
}

export function removeField(docs: Docs, entityName: string, fieldName: string): void {
  const entity = findEntityByName(docs, entityName);
  if (!entity) return;
  entity.fields = (Array.isArray(entity.fields) ? entity.fields : []).filter((field) => field.name !== fieldName);
  entity.list_columns = filterName(entity.list_columns, fieldName);
  entity.form_fields = filterName(entity.form_fields, fieldName);
  entity.constraints = (Array.isArray(entity.constraints) ? entity.constraints : []).filter((constraint) => {
    if (constraint.target === fieldName) return false;
    if (constraint.require && constraint.require.field === fieldName) return false;
    return true;
  });
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    if (action.entity === entityName && Array.isArray(action.bindings)) {
      action.bindings = action.bindings.filter((binding) => binding.field !== fieldName);
    }
    for (const effect of Array.isArray(action.effects) ? action.effects : []) {
      if (effect.accumulate?.value?.field === fieldName && action.entity === entityName) effect.accumulate.value.field = "";
    }
  }
  for (const view of Array.isArray(docs.ps.views) ? docs.ps.views : []) {
    if (view.entity === entityName) {
      removeFromView(view, fieldName);
      continue;
    }
    if (Array.isArray(view.includes)) {
      view.includes = view.includes
        .map((include) =>
          includeTargets(docs, view, include.relation, entityName)
            ? { ...include, fields: filterName(include.fields, fieldName) }
            : include,
        )
        .filter((include) => include.fields.length > 0);
    }
  }
}

/** References that cannot be rewritten mechanically; the UI blocks deletion. */
export function fieldDeleteBlockers(docs: Docs, entityName: string, fieldName: string): string[] {
  const out: string[] = [];
  const entity = findEntityByName(docs, entityName);
  for (const constraint of Array.isArray(entity?.constraints) ? entity?.constraints : []) {
    if (typeof constraint.expression === "string" && new RegExp(`\\b${escapeRegExp(fieldName)}\\b`).test(constraint.expression)) {
      out.push(`constraint ${constraint.name || constraint.kind}`);
    }
  }
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    if (action.entity !== entityName) continue;
    for (const effect of Array.isArray(action.effects) ? action.effects : []) {
      if (effect.accumulate?.value?.field === fieldName) out.push(`action ${action.name}`);
    }
  }
  return out;
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

export function entityReferences(docs: Docs, entityName: string): string[] {
  const refs: string[] = [];
  for (const entity of docs.bir.entities ?? []) {
    if (entity.name === entityName) continue;
    for (const field of Array.isArray(entity.fields) ? entity.fields : []) {
      if (field.type === "reference" && field.target === entityName) refs.push(`${entity.name}.${field.name}`);
    }
    for (const relation of Array.isArray(entity.relations) ? entity.relations : []) {
      if (relation.target === entityName) refs.push(`${entity.name}.${relation.name}`);
    }
  }
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    if (action.entity === entityName) refs.push(`action ${action.name}`);
  }
  for (const capability of Array.isArray(docs.bir.capabilities) ? docs.bir.capabilities : []) {
    for (const param of [...(capability.inputs ?? []), ...(capability.outputs ?? [])]) {
      if (param.target === entityName) refs.push(`capability ${capability.name}`);
    }
  }
  for (const view of Array.isArray(docs.ps.views) ? docs.ps.views : []) {
    if (view.entity === entityName) refs.push(`view ${view.id ?? "?"}`);
  }
  return [...new Set(refs)];
}

export function removeEntity(docs: Docs, entityName: string): void {
  docs.bir.entities = (docs.bir.entities ?? []).filter((entity) => entity.name !== entityName);
  docs.ps.views = (docs.ps.views ?? []).filter((view) => view.entity !== entityName);
}


/** A collection relation and a reference field back from the target travel
 * together (KERN-011). Adding one half without the other is a compile error, so
 * the scenario UI creates/removes the pair in one mutation. */
export function ensureReciprocalReference(docs: Docs, hostName: string, targetName: string): void {
  const target = findEntityByName(docs, targetName);
  if (!target) return;
  const fields = ensureFields(target);
  if (fields.some((field) => field.type === "reference" && field.target === hostName)) return;
  const name = uniqueFieldName(`ref_${lowerSnakeName(hostName)}`, fields.map((field) => field.name));
  fields.push({ name, type: "reference", target: hostName, label: hostName });
}

export function removeReciprocalReferences(docs: Docs, hostName: string, targetName: string): void {
  const target = findEntityByName(docs, targetName);
  if (!target) return;
  for (const field of [...(target.fields ?? [])]) {
    if (field.type === "reference" && field.target === hostName) removeField(docs, targetName, field.name);
  }
}

function uniqueFieldName(base: string, existing: string[]): string {
  if (!existing.includes(base)) return base;
  let index = 2;
  while (existing.includes(`${base}_${index}`)) index += 1;
  return `${base}_${index}`;
}

function lowerSnakeName(value: string): string {
  return value
    .replace(/([a-z0-9])([A-Z])/g, "$1_$2")
    .replace(/[^A-Za-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .toLowerCase();
}

export function renameRelation(docs: Docs, entityName: string, oldName: string, newName: string): void {
  if (!oldName || !newName || oldName === newName) return;
  const entity = findEntityByName(docs, entityName);
  const relation = entity ? (Array.isArray(entity.relations) ? entity.relations : []).find((item) => item.name === oldName) : undefined;
  if (!entity || !relation) return;
  relation.name = newName;
  for (const view of Array.isArray(docs.ps.views) ? docs.ps.views : []) {
    if (view.entity !== entityName) continue;
    for (const include of Array.isArray(view.includes) ? view.includes : []) {
      if (include.relation === oldName) include.relation = newName;
    }
    if (view.layout && isRecord(view.layout)) {
      renameRelationInLayout(view.layout, oldName, newName);
    }
  }
}

function renameRelationInLayout(layout: LayoutDecl, oldName: string, newName: string): void {
  const visit = (blocks: LayoutBlock[] | undefined): void => {
    for (const block of Array.isArray(blocks) ? blocks : []) {
      if (isRecord(block.params) && block.params.relation === oldName) block.params.relation = newName;
    }
  };
  visit(layout.blocks);
  if (isRecord(layout.slots)) {
    for (const slot of Object.values(layout.slots)) {
      if (Array.isArray(slot)) visit(slot);
      else if (isRecord(slot) && typeof slot.arrange === "string" && Array.isArray(slot.items)) {
        visit(slot.items.filter((item): item is LayoutBlock => isRecord(item) && typeof item.kind === "string"));
      }
    }
  }
}

export function removeRelation(docs: Docs, entityName: string, relationName: string): void {
  const entity = findEntityByName(docs, entityName);
  if (!entity) return;
  entity.relations = (Array.isArray(entity.relations) ? entity.relations : []).filter(
    (relation) => relation.name !== relationName,
  );
  for (const view of Array.isArray(docs.ps.views) ? docs.ps.views : []) {
    if (view.entity === entityName) {
      if (Array.isArray(view.includes)) view.includes = view.includes.filter((include) => include.relation !== relationName);
      if (view.layout && isRecord(view.layout)) removeRelationFromLayout(view.layout, relationName);
    }
  }
}

function removeRelationFromLayout(layout: LayoutDecl, relationName: string): void {
  const filter = (blocks: LayoutBlock[] | undefined): LayoutBlock[] =>
    (Array.isArray(blocks) ? blocks : []).filter((block) => {
      if (!isRecord(block.params)) return true;
      return block.params.relation !== relationName;
    });
  layout.blocks = filter(layout.blocks);
  if (isRecord(layout.slots)) {
    for (const [slotName, slot] of Object.entries(layout.slots)) {
      if (Array.isArray(slot)) {
        layout.slots[slotName] = filter(slot);
      } else if (isRecord(slot) && typeof slot.arrange === "string" && Array.isArray(slot.items)) {
        slot.items = slot.items.filter((item) => !(isRecord(item) && isRecord(item.params) && item.params.relation === relationName));
      }
    }
  }
}

export function setFieldType(field: FieldSpec, type: string): void {
  field.type = type;
  if (type !== "enum") delete field.values;
  if (type !== "reference") {
    delete field.target;
    delete field.strength;
    delete field.on_delete;
    delete field.reveal_field;
  }
  if (!["decimal", "money", "quantity"].includes(type)) delete field.scale;
  if (type !== "money") delete field.currency;
  if (type !== "quantity") delete field.unit;
  if (type !== "localized_string") {
    delete field.locales;
    delete field.fallback;
  }
  if (!["string", "integer", "enum"].includes(type)) delete field.unique;
  if (type === "enum" && (!Array.isArray(field.values) || field.values.length === 0)) field.values = ["value"];
  if (field.sensitive && field.required) field.required = false;
}

export function setViewEntity(docs: Docs, view: PsView, entityName: string): void {
  view.entity = entityName;
  const entity = findEntityByName(docs, entityName);
  const names = new Set((entity?.fields ?? []).map((field) => field.name));
  const relations = new Set((entity?.relations ?? []).map((relation) => relation.name));
  if (Array.isArray(view.columns)) {
    view.columns = view.columns.filter(
      (column) => names.has(column.name) && (!column.parts || column.parts.every((part) => names.has(part))),
    );
  }
  if (Array.isArray(view.fields)) view.fields = view.fields.filter((name) => names.has(name));
  if (Array.isArray(view.groups)) {
    view.groups = view.groups
      .map((group) => ({ ...group, fields: group.fields.filter((name) => names.has(name)) }))
      .filter((group) => group.fields.length > 0);
  }
  if (Array.isArray(view.blocks)) {
    view.blocks = view.blocks
      .map((block) => ({ ...block, fields: block.fields.filter((name) => names.has(name)) }))
      .filter((block) => block.fields.length > 0);
  }
  if (Array.isArray(view.includes)) {
    view.includes = view.includes.filter((include) => relations.has(include.relation));
  }
  if (Array.isArray(view.interact)) {
    view.interact = view.interact.filter((entry) => {
      if (entry.source && !names.has(entry.source)) return false;
      if (entry.target && !names.has(entry.target)) return false;
      if (entry.when && entry.when.field && !names.has(entry.when.field)) return false;
      return true;
    });
  }
  if (view.layout && isRecord(view.layout)) {
    pruneLayoutFields(view.layout, names);
  }
}

function pruneLayoutFields(layout: LayoutDecl, names: Set<string>): void {
  const prune = (blocks: LayoutBlock[] | undefined): void => {
    for (const block of Array.isArray(blocks) ? blocks : []) {
      if (!isRecord(block.params) || !Array.isArray(block.params.fields)) continue;
      block.params.fields = (block.params.fields as string[]).filter((name) => names.has(name)) as JsonValue;
    }
  };
  prune(layout.blocks);
  if (isRecord(layout.slots)) {
    for (const slot of Object.values(layout.slots)) {
      if (Array.isArray(slot)) prune(slot);
      else if (isRecord(slot) && typeof slot.arrange === "string" && Array.isArray(slot.items)) {
        for (const item of slot.items) if (isRecord(item) && typeof item.kind === "string") prune([item as LayoutBlock]);
      }
    }
  }
}

export function syncAppName(docs: Docs, name: string): void {
  if (!isRecord(docs.bir.app)) docs.bir.app = { name: "", title: "" };
  docs.bir.app.name = name;
  if (Array.isArray(docs.ps.views) && docs.ps.views.length > 0) docs.ps.app = name;
  else if (typeof docs.ps.app === "string" && docs.ps.app) docs.ps.app = name;
}

export function capabilityReferences(docs: Docs, name: string): string[] {
  const out: string[] = [];
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    for (const effect of Array.isArray(action.effects) ? action.effects : []) {
      if (effect.service === name) out.push(action.name);
    }
  }
  return out;
}

export function renameCapability(docs: Docs, oldName: string, newName: string): void {
  for (const action of Array.isArray(docs.bir.actions) ? docs.bir.actions : []) {
    for (const effect of Array.isArray(action.effects) ? action.effects : []) {
      if (effect.service === oldName) effect.service = newName;
    }
  }
}

export function removeCapability(docs: Docs, name: string): void {
  docs.bir.capabilities = (docs.bir.capabilities ?? []).filter((capability: Capability) => capability.name !== name);
}

export function removeAction(docs: Docs, index: number): void {
  if (Array.isArray(docs.bir.actions)) docs.bir.actions.splice(index, 1);
}

export function ensureApp(docs: Docs): { name: string; title: string } {
  if (!isRecord(docs.bir.app)) docs.bir.app = { name: "", title: "" };
  if (typeof docs.bir.app.name !== "string") docs.bir.app.name = "";
  if (typeof docs.bir.app.title !== "string") docs.bir.app.title = "";
  return docs.bir.app;
}

export function actionsOf(docs: Docs): ActionDecl[] {
  return Array.isArray(docs.bir.actions) ? docs.bir.actions : [];
}
