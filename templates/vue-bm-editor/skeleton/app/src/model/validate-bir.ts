import { t } from "../i18n";
import { hasPattern, isRecord, patternName, patternParams, versionAtLeast } from "./access";
import type { ActionDecl, Capability, Constraint, Docs, EntitySpec, FieldSpec, RelationSpec } from "./types";
import { CLOSED_OPERATOR_SET, CURRENCY_CODE, ERROR_CODE, LOCALE_TAG, UNIT_CODE, emptyValue } from "./validation-shared";
import type { ValidationContext } from "./validation-shared";

const FIELD_KINDS = new Set(["validation", "invariant", "precondition"]);
const ACTION_KINDS = new Set(["command"]);
const BINDING_SOURCES = new Set(["path", "body", "subject", "selection"]);

export function validateBir(ctx: ValidationContext): void {
  const { docs, version } = ctx;
  const app: Record<string, unknown> = isRecord(docs.bir.app) ? docs.bir.app : {};
  const entityNames = new Set((docs.bir.entities ?? []).map((entity) => entity.name).filter(Boolean));

  /* ---------------------------------------------------------------- */
  /* Application identity and version-gated tables                     */
  /* ---------------------------------------------------------------- */
  if (!version) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("common.version") }), scope: "app", doc: "bir", path: "version" });
  }
  const versions = ctx.metamodel?.bir_versions ?? [];
  if (version && versions.length > 0 && !versions.includes(version)) {
    ctx.push({ severity: "error", message: t("validation.unknownType", { name: version }), scope: "app", doc: "bir", path: "version" });
  }
  checkIdentifier(ctx, ctx.identifier("app_name"), String(app.name ?? ""), t("appSettings.appName"), {
    scope: "app", doc: "bir", path: "app.name",
  });
  if (!String(app.title ?? "").trim()) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("appSettings.appTitle") }), scope: "app", doc: "bir", path: "app.title" });
  }

  const locales = Array.isArray(docs.bir.locales) ? docs.bir.locales : null;
  if (locales) {
    if (!versionAtLeast(version, "0.6")) {
      ctx.push({ severity: "error", message: t("validation.versionGate", { version: "0.6" }), scope: "app", doc: "bir", path: "locales" });
    }
    if (locales.length === 0) {
      ctx.push({ severity: "error", message: t("appSettings.localesHint"), scope: "app", doc: "bir", path: "locales" });
    }
    const seen = new Set<string>();
    locales.forEach((tag, index) => {
      if (!LOCALE_TAG.test(String(tag))) {
        ctx.push({ severity: "error", message: t("validation.localeTag"), scope: "app", doc: "bir", path: `locales[${index}]` });
      } else if (seen.has(tag)) {
        ctx.push({ severity: "error", message: t("validation.localeDuplicate", { name: tag }), scope: "app", doc: "bir", path: `locales[${index}]` });
      }
      seen.add(tag);
    });
  }

  const currencies = Array.isArray(docs.bir.currencies) ? docs.bir.currencies : [];
  if (currencies.length > 0 && !versionAtLeast(version, "0.4")) {
    ctx.push({ severity: "error", message: t("validation.versionGate", { version: "0.4" }), scope: "currencies", doc: "bir", path: "currencies" });
  }
  const currencyCodes = new Set<string>();
  currencies.forEach((currency, index) => {
    if (!CURRENCY_CODE.test(String(currency.code ?? ""))) {
      ctx.push({ severity: "error", message: t("validation.currencyCode"), scope: "currencies", doc: "bir", path: `currencies[${index}].code` });
    } else if (currencyCodes.has(currency.code)) {
      ctx.push({ severity: "error", message: t("validation.currencyDuplicate", { name: currency.code }), scope: "currencies", doc: "bir", path: `currencies[${index}].code` });
    }
    currencyCodes.add(currency.code);
    if (typeof currency.scale !== "number" || currency.scale < 0 || currency.scale > 4) {
      ctx.push({ severity: "error", message: t("validation.currencyCode"), scope: "currencies", doc: "bir", path: `currencies[${index}].scale` });
    }
  });

  const units = isRecord(docs.bir.units) ? docs.bir.units : {};
  const unitEntries = Object.entries(units);
  if (unitEntries.length > 0 && !versionAtLeast(version, "0.4")) {
    ctx.push({ severity: "error", message: t("validation.versionGate", { version: "0.4" }), scope: "units", doc: "bir", path: "units" });
  }
  const declaredUnits = new Set<string>();
  for (const [dimensionName, dimension] of unitEntries) {
    const members = Array.isArray(dimension.members) ? dimension.members : [];
    if (!dimension.standard) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("units.standard") }), scope: "units", doc: "bir", path: `units.${dimensionName}.standard` });
    }
    if (members.length === 0) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("units.members") }), scope: "units", doc: "bir", path: `units.${dimensionName}.members` });
    }
    const memberNames = members.map((member) => member.unit);
    if (dimension.standard && !memberNames.includes(dimension.standard)) {
      ctx.push({ severity: "error", message: t("validation.unitStandard", { name: dimension.standard }), scope: "units", doc: "bir", path: `units.${dimensionName}.standard` });
    }
    members.forEach((member, index) => {
      if (!UNIT_CODE.test(String(member.unit ?? ""))) {
        ctx.push({ severity: "error", message: t("units.memberUnit"), scope: "units", doc: "bir", path: `units.${dimensionName}.members[${index}].unit` });
      } else if (declaredUnits.has(member.unit)) {
        ctx.push({ severity: "error", message: t("validation.unitDuplicate", { name: member.unit }), scope: "units", doc: "bir", path: `units.${dimensionName}.members[${index}].unit` });
      }
      declaredUnits.add(member.unit);
      if (typeof member.to_base !== "number" || member.to_base < 1) {
        ctx.push({ severity: "error", message: t("validation.required", { field: t("units.toBase") }), scope: "units", doc: "bir", path: `units.${dimensionName}.members[${index}].to_base` });
      }
      if (member.unit === dimension.standard && member.to_base !== 1) {
        ctx.push({ severity: "error", message: t("units.standardHint"), scope: "units", doc: "bir", path: `units.${dimensionName}.members[${index}].to_base` });
      }
      if (typeof member.scale !== "number" || member.scale < 0 || member.scale > 8) {
        ctx.push({ severity: "error", message: t("units.scale"), scope: "units", doc: "bir", path: `units.${dimensionName}.members[${index}].scale` });
      }
    });
  }

  validateCapabilities(ctx, entityNames);
  validateActions(ctx, entityNames);

  /* ---------------------------------------------------------------- */
  /* Entities                                                          */
  /* ---------------------------------------------------------------- */
  const entities = Array.isArray(docs.bir.entities) ? docs.bir.entities : [];
  if (entities.length === 0) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("common.entities") }), scope: "entities", doc: "bir", path: "entities" });
  }
  const seenEntities = new Set<string>();
  entities.forEach((entity, index) => validateEntity(ctx, entity, index, entityNames, version, seenEntities));
}

function validateEntity(
  ctx: ValidationContext,
  entity: EntitySpec,
  index: number,
  entityNames: Set<string>,
  version: string,
  seenEntities: Set<string>,
): void {
  const path = `entities[${index}]`;
  const base = { scope: "entity" as const, doc: "bir" as const, entityName: entity.name, tab: "basic" };
  if (!entity.name) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("entity.name") }), ...base, path: `${path}.name` });
  } else {
    const re = ctx.identifier("entity_name");
    if (re && !re.test(entity.name)) {
      ctx.push({ severity: "error", message: t("validation.identifier", { field: t("entity.name") }), ...base, path: `${path}.name` });
    }
    if (seenEntities.has(entity.name)) {
      ctx.push({ severity: "error", message: t("validation.duplicate", { field: t("entity.name") }), ...base, path: `${path}.name` });
    }
    seenEntities.add(entity.name);
  }
  if (!String(entity.label ?? "").trim()) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("entity.label") }), ...base, path: `${path}.label` });
  }

  const patterns = Array.isArray(entity.patterns) ? entity.patterns : [];
  if (patterns.length === 0) {
    ctx.push({ severity: "error", message: t("validation.patternEmpty"), ...base, tab: "patterns", path: `${path}.patterns` });
  }
  const seenPatterns = new Set<string>();
  for (const ref of patterns) {
    const name = patternName(ref);
    if (!name) continue;
    if (seenPatterns.has(name)) {
      ctx.push({ severity: "error", message: t("validation.duplicate", { field: `pattern ${name}` }), ...base, tab: "patterns", path: `${path}.patterns` });
    }
    seenPatterns.add(name);
    const entry = ctx.patternEntries.get(name);
    if (ctx.patternEntries.size > 0 && !entry) {
      ctx.push({ severity: "error", message: t("validation.patternUnknown", { name }), ...base, tab: "patterns", path: `${path}.patterns` });
    }
    if (version === "0.1" && (name !== "crud" || Object.keys(patternParams(ref)).length > 0)) {
      ctx.push({ severity: "error", message: t("pattern.gated"), ...base, tab: "patterns", path: `${path}.patterns` });
    }
    if (entry?.params) {
      const params = patternParams(ref);
      const goKeys = entry.go_param_keys ?? [];
      for (const [key, schema] of Object.entries(entry.params)) {
        // Authoring-only registry keys (host, max_page_size) are not part of
        // the runtime ParamSurface; demanding them would block every add.
        if (goKeys.length > 0 && !goKeys.includes(key)) continue;
        if (schema.required && emptyValue(params[key])) {
          ctx.push({ severity: "error", message: t("validation.required", { field: key }), ...base, tab: "patterns", path: `${path}.patterns` });
        }
      }
    }
  }

  const fields = Array.isArray(entity.fields) ? entity.fields : [];
  if (fields.length === 0) {
    ctx.push({ severity: "error", message: t("field.empty"), ...base, tab: "fields", path: `${path}.fields` });
  }
  const fieldNames = new Set<string>();
  const referenceTargets = new Map<string, string>();
  fields.forEach((field, fieldIndex) =>
    validateField(ctx, field, entity, index, fieldIndex, fieldNames, referenceTargets, entityNames, version),
  );

  const relations = Array.isArray(entity.relations) ? entity.relations : [];
  const relationNames = new Set<string>();
  const relationTargets = new Set<string>();
  relations.forEach((relation, relationIndex) =>
    validateRelation(ctx, relation, entity, index, relationIndex, relationNames, relationTargets, entityNames, version),
  );

  // KERN-011: a collection relation and its reciprocal reference field travel
  // together. Reporting the missing half here keeps a normal edit out of the
  // compiler's rejection path.
  const allEntities = ctx.docs.bir.entities ?? [];
  for (const field of fields) {
    if (field.type !== "reference" || !field.target || !entityNames.has(field.target)) continue;
    const targetEntity = allEntities.find((item) => item.name === field.target);
    const reciprocal = (targetEntity?.relations ?? []).some((relation) => relation.target === entity.name);
    if (!reciprocal) {
      ctx.push({
        severity: "error",
        message: t("validation.reciprocalCollection", { from: entity.name || "?", name: field.name || "?", to: field.target }),
        ...base,
        tab: "fields",
        path: `${path}.fields`,
      });
    }
  }
  for (const relation of relations) {
    if (!relation.target || !entityNames.has(relation.target)) continue;
    const targetEntity = allEntities.find((item) => item.name === relation.target);
    const reciprocal = (targetEntity?.fields ?? []).some((field) => field.type === "reference" && field.target === entity.name);
    if (!reciprocal) {
      ctx.push({
        severity: "error",
        message: t("validation.reciprocalReference", { from: entity.name || "?", name: relation.name || "?", to: relation.target }),
        ...base,
        tab: "relations",
        path: `${path}.relations`,
      });
    }
  }

  const constraints = Array.isArray(entity.constraints) ? entity.constraints : [];
  constraints.forEach((constraint, constraintIndex) =>
    validateConstraint(ctx, constraint, entity, index, constraintIndex),
  );

  for (const hint of entity.list_columns ?? []) {
    if (!fieldNames.has(hint)) {
      ctx.push({ severity: "warning", message: t("validation.fieldMissing", { name: hint }), ...base, tab: "hints", path: `${path}.list_columns` });
    }
  }
  for (const hint of entity.form_fields ?? []) {
    if (!fieldNames.has(hint)) {
      ctx.push({ severity: "warning", message: t("validation.fieldMissing", { name: hint }), ...base, tab: "hints", path: `${path}.form_fields` });
    }
  }

}

function validateField(
  ctx: ValidationContext,
  field: FieldSpec,
  entity: EntitySpec,
  entityIndex: number,
  fieldIndex: number,
  fieldNames: Set<string>,
  referenceTargets: Map<string, string>,
  entityNames: Set<string>,
  version: string,
): void {
  const path = `entities[${entityIndex}].fields[${fieldIndex}]`;
  const base = { scope: "entity" as const, doc: "bir" as const, entityName: entity.name, tab: "fields" as const };
  const fieldLabel = field.name || `#${fieldIndex + 1}`;
  const re = ctx.identifier("member_name");
  if (!field.name) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("field.name") }), ...base, path: `${path}.name` });
  } else {
    if (re && !re.test(field.name)) {
      ctx.push({ severity: "error", message: t("validation.identifier", { field: t("field.name") }), ...base, path: `${path}.name` });
    }
    const reserved = ctx.metamodel?.identifiers?.reserved_fields ?? ["id", "created_at", "updated_at"];
    if (reserved.includes(field.name)) {
      ctx.push({ severity: "error", message: t("validation.reserved", { field: field.name }), ...base, path: `${path}.name` });
    }
    if (fieldNames.has(field.name)) {
      ctx.push({ severity: "error", message: t("validation.duplicate", { field: t("field.name") }), ...base, path: `${path}.name` });
    }
    fieldNames.add(field.name);
  }
  const spec = ctx.fieldTypes.get(field.type);
  if (!field.type) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("field.type") }), ...base, path: `${path}.type` });
  } else if (ctx.fieldTypes.size > 0 && !spec) {
    ctx.push({ severity: "error", message: t("validation.unknownType", { name: field.type }), ...base, path: `${path}.type` });
  } else if (spec?.since && !versionAtLeast(version, spec.since)) {
    ctx.push({ severity: "error", message: t("validation.versionGate", { version: spec.since }), ...base, path: `${path}.type` });
  }

  if (field.type === "enum") {
    const values = Array.isArray(field.values) ? field.values : [];
    if (values.length === 0) {
      ctx.push({ severity: "error", message: t("validation.enumEmpty"), ...base, path: `${path}.values` });
    }
    const seen = new Set<string>();
    values.forEach((value) => {
      if (!value) ctx.push({ severity: "error", message: t("validation.enumEmpty"), ...base, path: `${path}.values` });
      else if (seen.has(value)) ctx.push({ severity: "error", message: t("validation.enumDuplicate", { name: value }), ...base, path: `${path}.values` });
      seen.add(value);
    });
  } else if (Array.isArray(field.values) && field.values.length > 0) {
    ctx.push({ severity: "error", message: t("validation.valuesOnlyEnum"), ...base, path: `${path}.values` });
  }

  if (field.type === "reference") {
    if (!field.target) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("field.target") }), ...base, path: `${path}.target` });
    } else if (!entityNames.has(field.target)) {
      ctx.push({ severity: "error", message: t("validation.referenceTarget", { name: field.target }), ...base, path: `${path}.target` });
    } else if (referenceTargets.has(field.target)) {
      ctx.push({ severity: "error", message: t("validation.duplicate", { field: `${t("field.target")} ${field.target}` }), ...base, path: `${path}.target` });
    } else {
      referenceTargets.set(field.target, field.name);
    }
  } else if (field.target) {
    ctx.push({ severity: "error", message: t("validation.targetOnlyReference"), ...base, path: `${path}.target` });
  }

  if (field.computed) {
    if (field.editable !== false) {
      ctx.push({ severity: "error", message: t("validation.computedEditable"), ...base, path: `${path}.editable` });
    }
  } else if (field.editable !== undefined && field.editable !== null) {
    ctx.push({ severity: "error", message: t("validation.computedEditable"), ...base, path: `${path}.editable` });
  }
  if (field.unique && !["string", "integer", "enum"].includes(field.type)) {
    ctx.push({ severity: "error", message: t("validation.uniqueScalar"), ...base, path });
  }
  if (field.write_only && field.sensitive) {
    ctx.push({ severity: "error", message: t("validation.visibilityExclusive"), ...base, path });
  }
  if (field.sensitive && field.required) {
    ctx.push({ severity: "error", message: t("validation.sensitiveRequired"), ...base, path: `${path}.required` });
  }
  if (field.type === "reference" || field.strength || field.on_delete) {
    validateEdge(ctx, base, path, entity, fieldLabel, field.strength, field.on_delete, field.target, field.required, entity.name);
  }
  if (field.type === "money" && field.currency && !CURRENCY_CODE.test(field.currency)) {
    ctx.push({ severity: "error", message: t("validation.currencyCode"), ...base, path: `${path}.currency` });
  }
  if (field.type === "quantity" && field.unit && !UNIT_CODE.test(field.unit)) {
    ctx.push({ severity: "error", message: t("validation.unitDuplicate", { name: field.unit }), ...base, path: `${path}.unit` });
  }
  if (field.type === "localized_string") {
    const locales = ctx.docs.bir.locales ?? [];
    if (locales.length === 0) {
      ctx.push({ severity: "error", message: t("validation.localesMissing"), ...base, path: `${path}.locales` });
    }
    for (const locale of field.locales ?? []) {
      if (!locales.includes(locale)) {
        ctx.push({ severity: "error", message: t("validation.fieldLocales", { name: locale }), ...base, path: `${path}.locales` });
      }
    }
    if (field.fallback && !locales.includes(field.fallback)) {
      ctx.push({ severity: "error", message: t("validation.fieldLocales", { name: field.fallback }), ...base, path: `${path}.fallback` });
    }
  }
}

function validateRelation(
  ctx: ValidationContext,
  relation: RelationSpec,
  entity: EntitySpec,
  entityIndex: number,
  relationIndex: number,
  relationNames: Set<string>,
  relationTargets: Set<string>,
  entityNames: Set<string>,
  version: string,
): void {
  const path = `entities[${entityIndex}].relations[${relationIndex}]`;
  const base = { scope: "entity" as const, doc: "bir" as const, entityName: entity.name, tab: "relations" as const };
  const re = ctx.identifier("member_name");
  if (!relation.name) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("relation.name") }), ...base, path: `${path}.name` });
  } else {
    if (re && !re.test(relation.name)) {
      ctx.push({ severity: "error", message: t("validation.identifier", { field: t("relation.name") }), ...base, path: `${path}.name` });
    }
    if (relationNames.has(relation.name)) {
      ctx.push({ severity: "error", message: t("validation.duplicate", { field: t("relation.name") }), ...base, path: `${path}.name` });
    }
    relationNames.add(relation.name);
  }
  if (relation.type !== "collection") {
    ctx.push({ severity: "error", message: t("validation.unknownType", { name: relation.type || "" }), ...base, path: `${path}.type` });
  }
  if (!relation.target) {
    ctx.push({ severity: "error", message: t("relation.targetRequired"), ...base, path: `${path}.target` });
  } else if (!entityNames.has(relation.target)) {
    ctx.push({ severity: "error", message: t("validation.referenceTarget", { name: relation.target }), ...base, path: `${path}.target` });
  } else if (relationTargets.has(relation.target)) {
    ctx.push({ severity: "error", message: t("validation.duplicate", { field: `${t("relation.target")} ${relation.target}` }), ...base, path: `${path}.target` });
  } else {
    relationTargets.add(relation.target);
  }
  if (version === "0.1" && (relation.strength || relation.on_delete)) {
    ctx.push({ severity: "error", message: t("validation.versionGate", { version: "0.2" }), ...base, path });
  }
  validateEdge(ctx, base, path, entity, relation.name, relation.strength, relation.on_delete, relation.target, false, entity.name);
}

function validateEdge(
  ctx: ValidationContext,
  base: { scope: "entity"; doc: "bir"; entityName: string; tab: "fields" | "relations" },
  path: string,
  entity: EntitySpec,
  edgeLabel: string,
  strength: string | undefined,
  onDelete: string | undefined,
  target: string | undefined,
  required: boolean | undefined,
  selfName: string,
): void {
  const rules = ctx.metamodel?.edge_rules;
  const strengths = rules?.strengths ?? ["lookup", "master_detail"];
  const onDeletes = rules?.on_delete ?? ["restrict", "set_null", "cascade", "reparent"];
  const effective = strength || "lookup";
  if (strength && !strengths.includes(strength)) {
    ctx.push({ severity: "error", message: t("validation.edgeCombination"), ...base, path: `${path}.strength` });
  }
  if (onDelete && !onDeletes.includes(onDelete)) {
    ctx.push({ severity: "error", message: t("validation.edgeCombination"), ...base, path: `${path}.on_delete` });
  }
  if (effective === "master_detail" && !hasPattern(entity, "master-detail")) {
    ctx.push({ severity: "error", message: t("validation.masterDetailPattern", { name: edgeLabel }), ...base, path: `${path}.strength` });
  }
  if (onDelete === "cascade" && effective !== "master_detail") {
    ctx.push({ severity: "error", message: t("validation.edgeCombination"), ...base, path: `${path}.on_delete` });
  }
  if (onDelete === "set_null" && effective === "master_detail") {
    ctx.push({ severity: "error", message: t("validation.edgeCombination"), ...base, path: `${path}.on_delete` });
  }
  if (onDelete === "set_null" && required) {
    ctx.push({ severity: "error", message: t("validation.edgeCombination"), ...base, path: `${path}.on_delete` });
  }
  if (onDelete === "reparent" && target !== selfName) {
    ctx.push({ severity: "error", message: t("validation.edgeCombination"), ...base, path: `${path}.on_delete` });
  }
}

function validateConstraint(
  ctx: ValidationContext,
  constraint: Constraint,
  entity: EntitySpec,
  entityIndex: number,
  constraintIndex: number,
): void {
  const path = `entities[${entityIndex}].constraints[${constraintIndex}]`;
  const base = { scope: "entity" as const, doc: "bir" as const, entityName: entity.name, tab: "constraints" as const };
  const fieldNames = new Set((entity.fields ?? []).map((field) => field.name));
  if (!FIELD_KINDS.has(constraint.kind)) {
    ctx.push({ severity: "error", message: t("validation.unknownType", { name: constraint.kind || "" }), ...base, path: `${path}.kind` });
    return;
  }
  if (!String(constraint.message ?? "").trim()) {
    ctx.push({ severity: "error", message: t("validation.required", { field: t("constraint.message") }), ...base, path: `${path}.message` });
  }
  if (constraint.kind === "validation") {
    if (!constraint.target) {
      ctx.push({ severity: "error", message: t("constraint.validationTargetHint"), ...base, path: `${path}.target` });
    } else if (!fieldNames.has(constraint.target)) {
      ctx.push({ severity: "error", message: t("validation.fieldMissing", { name: constraint.target }), ...base, path: `${path}.target` });
    }
  }
  if (constraint.kind === "precondition") {
    const hasPredicate = Boolean(constraint.require);
    const hasExpression = Boolean(constraint.expression);
    if (hasPredicate === hasExpression) {
      ctx.push({ severity: "error", message: t("constraint.predicateHint"), ...base, path });
    }
    if (constraint.require) {
      if (!constraint.require.field || !fieldNames.has(constraint.require.field)) {
        ctx.push({ severity: "error", message: t("validation.fieldMissing", { name: constraint.require.field || "" }), ...base, path: `${path}.require.field` });
      }
      if (!CLOSED_OPERATOR_SET.has(constraint.require.op)) {
        ctx.push({ severity: "error", message: t("validation.interactKind", { name: constraint.require.op || "" }), ...base, path: `${path}.require.op` });
      }
    }
  }
}

function validateCapabilities(ctx: ValidationContext, entityNames: Set<string>): void {
  const capabilities: Capability[] = Array.isArray(ctx.docs.bir.capabilities) ? ctx.docs.bir.capabilities : [];
  const fieldTypes = new Set(ctx.fieldTypes.keys());
  const names = new Set<string>();
  capabilities.forEach((capability, index) => {
    const path = `capabilities[${index}]`;
    const base = { scope: "capabilities" as const, doc: "bir" as const };
    const re = ctx.identifier("capability_name");
    if (!capability.name) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("capabilities.name") }), ...base, path: `${path}.name` });
    } else {
      if (re && !re.test(capability.name)) {
        ctx.push({ severity: "error", message: t("validation.capabilityName"), ...base, path: `${path}.name` });
      }
      if (names.has(capability.name)) {
        ctx.push({ severity: "error", message: t("validation.duplicate", { field: t("capabilities.name") }), ...base, path: `${path}.name` });
      }
      names.add(capability.name);
    }
    if (capability.kind !== "service") {
      ctx.push({ severity: "error", message: t("validation.capabilityKind", { name: capability.kind || "" }), ...base, path: `${path}.kind` });
    }
    for (const usable of capability.usable_in ?? []) {
      if (usable !== "action_effect") {
        ctx.push({ severity: "error", message: t("validation.usableIn"), ...base, path: `${path}.usable_in` });
      }
    }
    for (const list of ["inputs", "outputs"] as const) {
      const params = capability[list] ?? [];
      const seen = new Set<string>();
      params.forEach((param, paramIndex) => {
        const paramPath = `${path}.${list}[${paramIndex}]`;
        if (!param.name || (re && !re.test(param.name))) {
          ctx.push({ severity: "error", message: t("validation.serviceParam", { name: param.name || "" }), ...base, path: `${paramPath}.name` });
        } else if (seen.has(param.name)) {
          ctx.push({ severity: "error", message: t("validation.duplicate", { field: t("capabilities.name") }), ...base, path: `${paramPath}.name` });
        }
        seen.add(param.name);
        if (fieldTypes.size > 0 && !fieldTypes.has(param.type)) {
          ctx.push({ severity: "error", message: t("validation.unknownType", { name: param.type || "" }), ...base, path: `${paramPath}.type` });
        }
        if (param.type === "reference") {
          if (!param.target) {
            ctx.push({ severity: "error", message: t("validation.required", { field: t("field.target") }), ...base, path: `${paramPath}.target` });
          } else if (!entityNames.has(param.target)) {
            ctx.push({ severity: "error", message: t("validation.referenceTarget", { name: param.target }), ...base, path: `${paramPath}.target` });
          }
        }
      });
    }
    (capability.errors ?? []).forEach((error, errorIndex) => {
      if (!ERROR_CODE.test(String(error.code ?? ""))) {
        ctx.push({ severity: "error", message: t("validation.errorCode", { name: error.code || "" }), ...base, path: `${path}.errors[${errorIndex}].code` });
      }
    });
  });
}

function validateActions(ctx: ValidationContext, entityNames: Set<string>): void {
  const actions: ActionDecl[] = Array.isArray(ctx.docs.bir.actions) ? ctx.docs.bir.actions : [];
  const capabilityNames = new Set((ctx.docs.bir.capabilities ?? []).map((capability) => capability.name));
  const keys = new Set<string>();
  actions.forEach((action, index) => {
    const path = `actions[${index}]`;
    const base = { scope: "actions" as const, doc: "bir" as const };
    const re = ctx.identifier("action_name");
    if (!action.name) {
      ctx.push({ severity: "error", message: t("validation.required", { field: t("actions.name") }), ...base, path: `${path}.name` });
    } else {
      if (re && !re.test(action.name)) {
        ctx.push({ severity: "error", message: t("validation.identifier", { field: t("actions.name") }), ...base, path: `${path}.name` });
      }
      const key = `${action.entity}.${action.name}`;
      if (keys.has(key)) {
        ctx.push({ severity: "error", message: t("actions.duplicate"), ...base, path: `${path}.name` });
      }
      keys.add(key);
    }
    if (!action.entity || !entityNames.has(action.entity)) {
      ctx.push({ severity: "error", message: t("validation.actionEntity", { name: action.entity || "" }), ...base, path: `${path}.entity` });
    }
    if (action.kind && !ACTION_KINDS.has(action.kind)) {
      ctx.push({ severity: "error", message: t("validation.actionKind", { name: action.kind }), ...base, path: `${path}.kind` });
    }
    const effects = Array.isArray(action.effects) ? action.effects : [];
    if (action.kind === "command" && effects.length === 0) {
      ctx.push({ severity: "error", message: t("validation.actionEffects"), ...base, path: `${path}.effects` });
    }
    effects.forEach((effect, effectIndex) => {
      const effectPath = `${path}.effects[${effectIndex}]`;
      const hasService = Boolean(effect.service);
      const hasAccumulate = Boolean(effect.accumulate);
      if (hasService === hasAccumulate) {
        ctx.push({ severity: "error", message: t("validation.actionEffectVariant"), ...base, path: effectPath });
        return;
      }
      if (hasService) {
        if (!capabilityNames.has(effect.service ?? "")) {
          ctx.push({ severity: "error", message: t("validation.actionService", { name: effect.service || "" }), ...base, path: `${effectPath}.service` });
        }
        if (effect.mode && effect.mode !== "sync") {
          ctx.push({ severity: "error", message: t("validation.unknownType", { name: effect.mode }), ...base, path: `${effectPath}.mode` });
        }
      } else if (effect.accumulate) {
        if (action.kind === "command") {
          ctx.push({ severity: "error", message: t("validation.actionEffectVariant"), ...base, path: `${effectPath}.accumulate` });
        }
        const targetEntity = effect.accumulate.target?.entity;
        if (!targetEntity || !entityNames.has(targetEntity)) {
          ctx.push({ severity: "error", message: t("validation.accumulateTarget", { name: targetEntity || "" }), ...base, path: `${effectPath}.accumulate.target.entity` });
        }
        const host = (ctx.docs.bir.entities ?? []).find((entity) => entity.name === action.entity);
        const hostFields = new Set((host?.fields ?? []).map((field) => field.name));
        if (!effect.accumulate.value?.field || !hostFields.has(effect.accumulate.value.field)) {
          ctx.push({ severity: "error", message: t("validation.fieldMissing", { name: effect.accumulate.value?.field || "" }), ...base, path: `${effectPath}.accumulate.value.field` });
        }
        if (!effect.accumulate.via) {
          ctx.push({ severity: "error", message: t("validation.required", { field: t("actions.via") }), ...base, path: `${effectPath}.accumulate.via` });
        }
      }
    });
    (action.bindings ?? []).forEach((binding, bindingIndex) => {
      if (!binding.param) {
        ctx.push({ severity: "error", message: t("validation.required", { field: t("actions.param") }), ...base, path: `${path}.bindings[${bindingIndex}].param` });
      }
      if (!BINDING_SOURCES.has(binding.from)) {
        ctx.push({ severity: "error", message: t("validation.bindingFrom", { name: binding.from || "" }), ...base, path: `${path}.bindings[${bindingIndex}].from` });
      }
    });
  });
}

function checkIdentifier(
  ctx: ValidationContext,
  re: RegExp | null,
  value: string,
  label: string,
  base: { scope: "app"; doc: "bir"; path: string },
): void {
  if (!value.trim()) {
    ctx.push({ severity: "error", message: t("validation.required", { field: label }), ...base });
  } else if (re && !re.test(value)) {
    ctx.push({ severity: "error", message: t("validation.identifier", { field: label }), ...base });
  }
}

export function entityIndexByName(docs: Docs, name: string | undefined): number {
  return (docs.bir.entities ?? []).findIndex((entity) => entity.name === name);
}

export function fieldIssueEntityName(issue: { entityName?: string }): string | undefined {
  return issue.entityName;
}
