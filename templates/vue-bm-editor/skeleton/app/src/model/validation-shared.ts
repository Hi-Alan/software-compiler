import type { BootstrapMetamodel, FieldTypeSpec, PatternEntry } from "../types/editor";
import type { Docs } from "./types";

/** The narrow area an issue belongs to; pages filter their inline list by it. */
export type IssueScope =
  | "app"
  | "currencies"
  | "units"
  | "capabilities"
  | "actions"
  | "entities"
  | "entity"
  | "views"
  | "view";

export interface ClientIssue {
  id: string;
  severity: "error" | "warning";
  message: string;
  scope: IssueScope;
  doc: "bir" | "ps";
  path: string;
  entityName?: string;
  viewId?: string;
  tab?: string;
}

export type IssueInput = Omit<ClientIssue, "id">;

export interface ValidationContext {
  docs: Docs;
  metamodel: BootstrapMetamodel | null;
  version: string;
  issues: ClientIssue[];
  push: (issue: IssueInput) => void;
  fieldTypes: Map<string, FieldTypeSpec>;
  patternEntries: Map<string, PatternEntry>;
  identifier: (kind: "app_name" | "entity_name" | "member_name" | "action_name" | "capability_name") => RegExp | null;
}

/** The shared closed operator set (RFC-0020 §6, the same ten in BIR and PS). */
export const CLOSED_OPERATORS = [
  "is_empty",
  "is_not_empty",
  "equals",
  "not_equals",
  "is_true",
  "is_false",
  "one_of",
  "ref_is_sentinel",
  "greater_than",
  "less_than",
] as const;

export const CLOSED_OPERATOR_SET = new Set<string>(CLOSED_OPERATORS);

export const LOCALE_TAG = /^[A-Za-z]{2,8}(?:[_-][A-Za-z0-9]{2,8})*$/;
export const CURRENCY_CODE = /^[A-Z]{3}$/;
export const UNIT_CODE = /^[A-Za-z0-9]{1,16}$/;
export const ERROR_CODE = /^[A-Z][A-Z0-9_]*$/;

export function emptyValue(value: unknown): boolean {
  if (value === undefined || value === null) return true;
  if (typeof value === "string") return value.trim() === "";
  if (Array.isArray(value)) return value.length === 0;
  if (typeof value === "object") return Object.keys(value as Record<string, unknown>).length === 0;
  return false;
}

export function regexOf(source: string | undefined | null): RegExp | null {
  if (!source) return null;
  try {
    return new RegExp(source);
  } catch {
    return null;
  }
}

export function metamodelFieldTypes(metamodel: BootstrapMetamodel | null): Map<string, FieldTypeSpec> {
  const out = new Map<string, FieldTypeSpec>();
  for (const spec of metamodel?.field_types ?? []) {
    if (spec && typeof spec.name === "string") out.set(spec.name, spec);
  }
  return out;
}

export function metamodelPatterns(metamodel: BootstrapMetamodel | null): Map<string, PatternEntry> {
  const out = new Map<string, PatternEntry>();
  for (const entry of metamodel?.patterns ?? []) {
    if (entry && typeof entry.name === "string") out.set(entry.name, entry);
  }
  return out;
}
