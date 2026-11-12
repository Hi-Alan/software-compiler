import type { JsonValue } from "../types/editor";
import type {
  BirDocument,
  Docs,
  EntitySpec,
  FieldSpec,
  LayoutBlock,
  LayoutDecl,
  LayoutSlot,
  PatternRef,
  PsDocument,
  PsView,
  RelationSpec,
} from "./types";

export function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value);
}

export function cloneJson<T>(value: T): T {
  if (value === null || typeof value !== "object") return value;
  if (Array.isArray(value)) return value.map((item) => cloneJson(item)) as T;
  return Object.fromEntries(
    Object.entries(value as Record<string, unknown>).map(([key, child]) => [key, cloneJson(child)]),
  ) as T;
}

export function asDocs(documents: Record<string, JsonValue> | undefined): Docs {
  const source = documents ?? {};
  return {
    bir: (isRecord(source.bir) ? cloneJson(source.bir) : {}) as BirDocument,
    ps: (isRecord(source.ps) ? cloneJson(source.ps) : {}) as PsDocument,
  };
}

export function entitiesOf(bir: BirDocument): EntitySpec[] {
  return Array.isArray(bir.entities) ? bir.entities : [];
}

export function viewsOf(ps: PsDocument): PsView[] {
  return Array.isArray(ps.views) ? ps.views : [];
}

export function appOf(bir: BirDocument): { name: string; title: string } {
  const app: Record<string, unknown> = isRecord(bir.app) ? bir.app : {};
  return { name: typeof app.name === "string" ? app.name : "", title: typeof app.title === "string" ? app.title : "" };
}

export function fieldsOf(entity: EntitySpec | undefined): FieldSpec[] {
  return entity && Array.isArray(entity.fields) ? entity.fields : [];
}

export function relationsOf(entity: EntitySpec | undefined): RelationSpec[] {
  return entity && Array.isArray(entity.relations) ? entity.relations : [];
}

export function constraintsOf(entity: EntitySpec | undefined) {
  return entity && Array.isArray(entity.constraints) ? entity.constraints : [];
}

export function fieldNames(entity: EntitySpec | undefined): string[] {
  return fieldsOf(entity).map((field) => field.name).filter(Boolean);
}

export function relationNames(entity: EntitySpec | undefined): string[] {
  return relationsOf(entity).map((relation) => relation.name).filter(Boolean);
}

export function findEntity(bir: BirDocument, name: string | undefined): EntitySpec | undefined {
  if (!name) return undefined;
  return entitiesOf(bir).find((entity) => entity.name === name);
}

export function findEntityIndex(bir: BirDocument, name: string | undefined): number {
  if (!name) return -1;
  return entitiesOf(bir).findIndex((entity) => entity.name === name);
}

export function patternName(ref: PatternRef | undefined): string {
  if (typeof ref === "string") return ref;
  if (isRecord(ref) && typeof ref.name === "string") return ref.name;
  return "";
}

export function patternParams(ref: PatternRef | undefined): Record<string, JsonValue> {
  if (isRecord(ref) && isRecord(ref.params)) return ref.params as Record<string, JsonValue>;
  return {};
}

export function patternsOf(entity: EntitySpec | undefined): PatternRef[] {
  return entity && Array.isArray(entity.patterns) ? entity.patterns : [];
}

export function hasPattern(entity: EntitySpec | undefined, name: string): boolean {
  return patternsOf(entity).some((ref) => patternName(ref) === name);
}

export function relationTarget(entity: EntitySpec | undefined, relationName: string): string | undefined {
  const relation = relationsOf(entity).find((item) => item.name === relationName);
  if (!relation) return undefined;
  return relation.target || undefined;
}

export function fieldTypeOf(entity: EntitySpec | undefined, name: string): string | undefined {
  return fieldsOf(entity).find((field) => field.name === name)?.type;
}

/** Every field name a view references through columns, fields, groups or blocks. */
export function viewFieldNames(view: PsView): string[] {
  const out = new Set<string>();
  for (const column of Array.isArray(view.columns) ? view.columns : []) {
    if (column.name) out.add(column.name);
  }
  for (const name of Array.isArray(view.fields) ? view.fields : []) {
    if (name) out.add(name);
  }
  for (const group of Array.isArray(view.groups) ? view.groups : []) {
    for (const name of Array.isArray(group.fields) ? group.fields : []) {
      if (name) out.add(name);
    }
  }
  for (const block of Array.isArray(view.blocks) ? view.blocks : []) {
    for (const name of Array.isArray(block.fields) ? block.fields : []) {
      if (name) out.add(name);
    }
  }
  return [...out];
}

/** Plain list columns (not compose) as the pure-presentation rules require. */
export function plainColumnNames(view: PsView): string[] {
  return (Array.isArray(view.columns) ? view.columns : [])
    .filter((column) => !column.kind && !(Array.isArray(column.parts) && column.parts.length))
    .map((column) => column.name)
    .filter(Boolean);
}

export function versionAtLeast(version: string | undefined, minimum: string): boolean {
  if (!version) return false;
  const parse = (value: string) => value.split(".").map((part) => Number.parseInt(part, 10) || 0);
  const a = parse(version);
  const b = parse(minimum);
  for (let i = 0; i < Math.max(a.length, b.length); i++) {
    const left = a[i] ?? 0;
    const right = b[i] ?? 0;
    if (left !== right) return left > right;
  }
  return true;
}

export function isMainSlot(slot: LayoutSlot | undefined): boolean {
  return typeof slot === "string" && slot.trim() === "$main";
}

export function isArrange(slot: unknown): slot is { arrange: string; items?: Array<string | LayoutBlock>; [key: string]: unknown } {
  return isRecord(slot) && typeof slot.arrange === "string" && !("mode" in slot) && !("slots" in slot);
}

export function isNestedLayout(slot: unknown): slot is LayoutDecl {
  return isRecord(slot) && ("mode" in slot || "slots" in slot);
}

export function blocksOfSlot(slot: LayoutSlot | undefined): LayoutBlock[] {
  return Array.isArray(slot) ? slot : [];
}

export function slotShape(slot: LayoutSlot | undefined): "main" | "blocks" | "arrange" | "nested" | "empty" {
  if (isMainSlot(slot)) return "main";
  if (Array.isArray(slot)) return slot.length ? "blocks" : "empty";
  if (isArrange(slot)) return "arrange";
  if (isNestedLayout(slot)) return "nested";
  return "empty";
}

export function layoutModeOf(layout: LayoutDecl | null | undefined): string {
  return layout && typeof layout.mode === "string" ? layout.mode : "";
}

export function blocksOfLayout(layout: LayoutDecl | null | undefined): LayoutBlock[] {
  return layout && Array.isArray(layout.blocks) ? layout.blocks : [];
}

export function prettyStatus(status: string): string {
  return status || "draft";
}

export function uniqueName(base: string, existing: string[]): string {
  if (!existing.includes(base)) return base;
  let index = 2;
  while (existing.includes(`${base}${index}`)) index += 1;
  return `${base}${index}`;
}

export function lowerSnake(value: string): string {
  return value
    .replace(/([a-z0-9])([A-Z])/g, "$1_$2")
    .replace(/[^A-Za-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .toLowerCase() || "item";
}
