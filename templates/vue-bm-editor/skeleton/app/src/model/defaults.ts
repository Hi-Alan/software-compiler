import { t } from "../i18n";
import type { JsonValue, PatternEntry, PatternParamField } from "../types/editor";
import { cloneJson, isRecord, lowerSnake, uniqueName } from "./access";
import type {
  ActionDecl,
  Capability,
  ColumnSpec,
  Constraint,
  Currency,
  Docs,
  EntitySpec,
  FieldGroup,
  FieldSpec,
  FormBlock,
  PsView,
  RelationSpec,
  UnitDimension,
} from "./types";

export function newEntity(existing: string[], label: string): EntitySpec {
  const name = uniqueName("NewEntity", existing);
  const fieldNames: string[] = [];
  return {
    name,
    label: label || name,
    fields: [field("name", "string", true), field("title", "string", false)],
    patterns: ["crud"],
    list_columns: fieldNames,
  };

  function field(fieldName: string, type: string, required: boolean): FieldSpec {
    fieldNames.push(fieldName);
    return { name: fieldName, type, required, label: fieldName === "name" ? t("defaults.name") : t("defaults.title") };
  }
}

export function newField(existing: string[], label: string): FieldSpec {
  const name = uniqueName("new_field", existing);
  return { name, type: "string", label: label || name };
}

export function newRelation(existing: string[], target: string): RelationSpec {
  return { name: uniqueName("new_relation", existing), type: "collection", target };
}

export function newConstraint(entity: EntitySpec | undefined): Constraint {
  const target = (entity?.fields ?? [])[0]?.name ?? "";
  return { name: uniqueName("new_rule", (entity?.constraints ?? []).map((item) => item.name ?? "")), kind: "validation", target, expression: "true", message: t("constraint.kind.validation") };
}

export function newView(entity: EntitySpec, kind: string, existingIds: string[]): PsView {
  const fields = (entity.fields ?? []).map((field) => field.name).filter(Boolean);
  const base = `${lowerSnake(entity.name)}.${kind}.custom`;
  const id = uniqueName(base, existingIds);
  const view: PsView = { id, entity: entity.name, kind };
  if (kind === "form") {
    view.mode = "edit";
    view.fields = fields.slice(0, Math.min(2, fields.length));
  } else {
    view.columns = fields.slice(0, Math.min(2, fields.length)).map((name) => ({
      name,
      label: (entity.fields ?? []).find((field) => field.name === name)?.label || name,
    }));
  }
  return view;
}

export function newColumn(entity: EntitySpec | undefined, existing: string[], label: string): ColumnSpec {
  const fields = (entity?.fields ?? []).map((field) => field.name);
  const name = fields.find((item) => !existing.includes(item)) ?? uniqueName("column", existing);
  const spec = (entity?.fields ?? []).find((field) => field.name === name);
  return { name, label: spec?.label || label || name };
}

export function newGroup(entity: EntitySpec | undefined, existing: string[], title: string): FieldGroup {
  const id = uniqueName("group", existing);
  const first = (entity?.fields ?? [])[0]?.name;
  return { id, title: title || id, fields: first ? [first] : [] };
}

export function newBlock(entity: EntitySpec | undefined, existing: string[], title: string): FormBlock {
  const id = uniqueName("block", existing);
  const first = (entity?.fields ?? [])[0]?.name;
  return { id, type: "field-group", title: title || id, fields: first ? [first] : [] };
}

export function newCapability(existing: string[]): Capability {
  return {
    kind: "service",
    name: uniqueName("new_service", existing),
    title: t("defaults.newCapability"),
    description: "",
    usable_in: ["action_effect"],
    inputs: [],
    outputs: [],
    errors: [],
  };
}

export function newAction(entity: EntitySpec | undefined, capability: string, existing: string[]): ActionDecl {
  return {
    name: uniqueName("new_action", existing),
    entity: entity?.name ?? "",
    kind: "command",
    effects: capability ? [{ service: capability, mode: "sync" }] : [],
    bindings: [],
  };
}

export function newCurrency(existing: string[]): Currency {
  return { code: uniqueName("USD", existing), scale: 2 };
}

export function newUnitDimension(existing: string[]): { name: string; dimension: UnitDimension } {
  const name = uniqueName("dimension", existing);
  return { name, dimension: { standard: "ea", members: [{ unit: "ea", to_base: 1, scale: 0 }] } };
}

/** Registry keys the Go ParamSurface does not accept are intentionally not
 * copied into a new selection: the runtime decoder rejects unknown fields, and
 * some registry files still carry authoring-only keys (host, max_page_size). */
export function supportedParams(entry: PatternEntry): Record<string, PatternParamField> {
  const keys = entry.go_param_keys ?? [];
  if (keys.length === 0) return entry.params ?? {};
  return Object.fromEntries(Object.entries(entry.params ?? {}).filter(([key]) => keys.includes(key)));
}

export function newPatternRef(entry: PatternEntry, docs: Docs, entity: EntitySpec | undefined): string | { name: string; params: Record<string, JsonValue> } {
  const params: Record<string, JsonValue> = {};
  for (const [key, schema] of Object.entries(supportedParams(entry))) {
    const value = defaultParamValue(schema, docs, entity);
    if (value !== undefined) params[key] = value;
  }
  if (Object.keys(params).length === 0) return entry.name;
  return { name: entry.name, params };
}

export function defaultParamValue(
  schema: PatternParamField,
  docs: Docs,
  entity: EntitySpec | undefined,
  depth = 0,
): JsonValue | undefined {
  if (depth > 8) return undefined;
  if (schema.default !== undefined) return cloneJson(schema.default);
  switch (schema.type) {
    case "boolean":
      return false;
    case "integer":
      return 0;
    case "enum":
      return schema.values?.[0] ?? "";
    case "field_name":
      return "";
    case "entity_name":
      return docs.bir.entities?.find((item) => item.name !== entity?.name)?.name ?? entity?.name ?? "";
    case "relation_name":
      return "";
    case "list":
      if (schema.item) {
        if (schema.min_items && schema.min_items > 0) {
          const item = defaultParamValue(schema.item, docs, entity, depth + 1);
          return item === undefined ? [] : [item];
        }
        return [];
      }
      return [];
    case "map":
      return {};
    case "object":
      return defaultObjectValue(schema, docs, entity, depth);
    default:
      return schema.required ? "" : undefined;
  }
}

function defaultObjectValue(
  schema: PatternParamField,
  docs: Docs,
  entity: EntitySpec | undefined,
  depth: number,
): Record<string, JsonValue> {
  const out: Record<string, JsonValue> = {};
  const fields: Record<string, PatternParamField> = {
    ...(isRecord(schema.properties) ? schema.properties : {}),
    ...(isRecord(schema.fields) ? schema.fields : {}),
  };
  for (const [key, field] of Object.entries(fields)) {
    const value = defaultParamValue(field, docs, entity, depth + 1);
    if (value !== undefined) out[key] = value;
  }
  return out;
}

/** Defaults for a freshly attached pattern, with required-but-empty params omitted
 * so the client validator can say what the author still has to choose. */
export function patternParamsFromRef(ref: unknown): Record<string, JsonValue> {
  if (isRecord(ref) && isRecord(ref.params)) return ref.params as Record<string, JsonValue>;
  return {};
}
