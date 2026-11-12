/**
 * Typed views over the two editable documents. They are deliberately
 * permissive: every interface keeps an index signature so unknown/new
 * properties survive an edit (the operation layer mutates a deep copy and the
 * patch diff only touches what changed). Required-ness mirrors the compiler
 * where the UI needs it, but the compiler remains the authority.
 */
import type { JsonValue } from "../types/editor";

export interface BirApp {
  name: string;
  title: string;
  [key: string]: unknown;
}

export interface UnitMember {
  unit: string;
  to_base: number;
  scale: number;
  [key: string]: unknown;
}

export interface UnitDimension {
  standard: string;
  members: UnitMember[];
  [key: string]: unknown;
}

export interface Currency {
  code: string;
  scale: number;
  [key: string]: unknown;
}

export interface ServiceParam {
  name: string;
  type: string;
  target?: string;
  required?: boolean;
  [key: string]: unknown;
}

export interface ServiceError {
  code: string;
  retryable?: boolean;
  [key: string]: unknown;
}

export interface Capability {
  kind: string;
  name: string;
  title: string;
  description?: string;
  usable_in?: string[];
  inputs?: ServiceParam[];
  outputs?: ServiceParam[];
  errors?: ServiceError[];
  [key: string]: unknown;
}

export interface ConstraintPredicate {
  field: string;
  op: string;
  values?: string[];
  [key: string]: unknown;
}

export interface Constraint {
  name?: string;
  kind: string;
  target?: string;
  expression?: string;
  message: string;
  on?: string[];
  require?: ConstraintPredicate | null;
  [key: string]: unknown;
}

export interface ActionAccumulate {
  target?: { entity?: string; field?: string; [key: string]: unknown };
  via?: string;
  op?: string;
  value?: { field?: string; [key: string]: unknown };
  [key: string]: unknown;
}

export interface ActionEffect {
  service?: string;
  mode?: string;
  accumulate?: ActionAccumulate | null;
  [key: string]: unknown;
}

export interface ActionBinding {
  param: string;
  from: string;
  field?: string;
  [key: string]: unknown;
}

export interface ActionDecl {
  name: string;
  entity: string;
  kind?: string;
  effects?: ActionEffect[];
  bindings?: ActionBinding[];
  [key: string]: unknown;
}

export type PatternRef = string | { name?: string; params?: Record<string, JsonValue>; [key: string]: unknown };

export interface FieldSpec {
  name: string;
  type: string;
  required?: boolean;
  label?: string;
  values?: string[];
  target?: string;
  strength?: string;
  on_delete?: string;
  computed?: string;
  editable?: boolean | null;
  currency?: string;
  unit?: string;
  scale?: number | null;
  reveal_field?: string;
  unique?: boolean;
  locales?: string[];
  fallback?: string;
  write_only?: boolean;
  sensitive?: boolean;
  [key: string]: unknown;
}

export interface RelationSpec {
  name: string;
  type: string;
  target: string;
  strength?: string;
  on_delete?: string;
  [key: string]: unknown;
}

export interface EntitySpec {
  name: string;
  label: string;
  fields?: FieldSpec[];
  relations?: RelationSpec[];
  patterns?: PatternRef[];
  constraints?: Constraint[];
  list_columns?: string[];
  form_fields?: string[];
  [key: string]: unknown;
}

export interface BirDocument {
  version?: string;
  app?: BirApp;
  locales?: string[];
  units?: Record<string, UnitDimension>;
  currencies?: Currency[];
  capabilities?: Capability[];
  actions?: ActionDecl[];
  entities?: EntitySpec[];
  [key: string]: unknown;
}

export interface ColumnSpec {
  name: string;
  label: string;
  kind?: string;
  parts?: string[];
  format?: string;
  emphasis?: string;
  [key: string]: unknown;
}

export interface FieldGroup {
  id: string;
  title?: string;
  fields: string[];
  [key: string]: unknown;
}

export interface FormBlock {
  id: string;
  type: string;
  title?: string;
  fields: string[];
  [key: string]: unknown;
}

export interface IncludeEntry {
  relation: string;
  fields: string[];
  limit?: number | null;
  order_by?: string[];
  depth?: number;
  [key: string]: unknown;
}

export interface ClosedPredicate {
  field: string;
  op: string;
  values?: string[];
  [key: string]: unknown;
}

export interface InteractionEntry {
  kind: string;
  source?: string;
  target?: string;
  binding?: string;
  effect?: string;
  when?: ClosedPredicate | null;
  advisory?: boolean;
  [key: string]: unknown;
}

export interface LayoutBlock {
  id?: string;
  kind: string;
  position?: string;
  title?: string;
  params?: Record<string, JsonValue>;
  [key: string]: unknown;
}

export interface LayoutArrange {
  arrange: string;
  columns?: number;
  items: Array<string | LayoutBlock>;
  [key: string]: unknown;
}

export interface LayoutDecl {
  mode?: string;
  side?: string;
  slots?: Record<string, LayoutSlot>;
  blocks?: LayoutBlock[];
  [key: string]: unknown;
}

/** The four author shapes a slot may hold, plus the `$main` marker. */
export type LayoutSlot = string | LayoutBlock[] | LayoutDecl | LayoutArrange;

export interface PsView {
  id?: string;
  entity?: string;
  kind?: string;
  mode?: string;
  path?: string;
  api?: string;
  columns?: ColumnSpec[];
  fields?: string[];
  groups?: FieldGroup[];
  blocks?: FormBlock[];
  includes?: IncludeEntry[];
  interact?: InteractionEntry[];
  layout?: LayoutDecl | null;
  [key: string]: unknown;
}

export interface PsDocument {
  version?: string;
  app?: string;
  views?: PsView[];
  [key: string]: unknown;
}

export interface Docs {
  bir: BirDocument;
  ps: PsDocument;
}

export type DocId = keyof Docs;
