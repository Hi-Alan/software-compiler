import type { BootstrapMetamodel } from "../types/editor";
import { t } from "../i18n";
import { versionAtLeast } from "../model/access";
import type { Docs, EntitySpec } from "../model/types";

export interface Option {
  value: string;
  label: string;
  disabled?: boolean;
}

export function fieldTypeOptions(metamodel: BootstrapMetamodel | null, version: string): Option[] {
  const specs = metamodel?.field_types ?? [];
  if (specs.length === 0) return [];
  return specs.map((spec) => ({
    value: spec.name,
    label: spec.name,
    disabled: Boolean(spec.since && !versionAtLeast(version, spec.since)),
  }));
}

export function entityOptions(docs: Docs): Option[] {
  return (docs.bir.entities ?? []).map((entity) => ({
    value: entity.name,
    label: entity.label ? `${entity.label} (${entity.name})` : entity.name,
  }));
}

export function relationOptions(entity: EntitySpec | undefined): Option[] {
  return (entity?.relations ?? []).map((relation) => ({
    value: relation.name,
    label: `${relation.name} → ${relation.target}`,
  }));
}

export function fieldOptions(entity: EntitySpec | undefined): Option[] {
  return (entity?.fields ?? []).map((field) => ({ value: field.name, label: field.label ? `${field.label} (${field.name})` : field.name }));
}

export function patternKindOptions(metamodel: BootstrapMetamodel | null): Option[] {
  const relations = metamodel?.interaction_relations;
  const out: Option[] = [];
  for (const kind of relations?.rule_bound_kinds ?? []) out.push({ value: kind, label: `${kind} · ${t("interact.class.ruleBound")}` });
  for (const kind of relations?.pure_presentation_kinds ?? []) out.push({ value: kind, label: `${kind} · ${t("interact.class.pure")}` });
  for (const kind of relations?.business_layer_kinds ?? []) out.push({ value: kind, label: `${kind} · ${t("interact.class.business")}`, disabled: true });
  return out;
}

export function emphasisOptions(): Option[] {
  return [
    { value: "", label: t("common.none") },
    { value: "primary", label: t("column.emphasis.primary") },
    { value: "secondary", label: t("column.emphasis.secondary") },
    { value: "muted", label: t("column.emphasis.muted") },
    { value: "status", label: t("column.emphasis.status") },
  ];
}

export function operatorOptions(): Option[] {
  return ["is_empty", "is_not_empty", "equals", "not_equals", "is_true", "is_false", "one_of", "ref_is_sentinel", "greater_than", "less_than"].map(
    (op) => ({ value: op, label: op }),
  );
}
