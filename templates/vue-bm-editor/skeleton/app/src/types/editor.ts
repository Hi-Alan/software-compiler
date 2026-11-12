export type JsonPrimitive = string | number | boolean | null;
export type JsonValue = JsonPrimitive | JsonValue[] | { [key: string]: JsonValue };
export type DocumentTree = Record<string, JsonValue> | JsonValue[];
export type DocumentId = string;

export type SchemaKind =
  | "object"
  | "array"
  | "list"
  | "map"
  | "string"
  | "text"
  | "number"
  | "integer"
  | "boolean"
  | "enum"
  | "entity_ref"
  | "entity_name"
  | "field_ref"
  | "field_name"
  | "pattern_ref"
  | "view_ref"
  | "json"
  | "any"
  | string;

export type Applicability = {
  field?: string;
  key?: string;
  equals?: unknown;
  in?: unknown[];
  not_equals?: unknown;
  type?: string;
  for_types?: string[];
};

export interface SchemaNode {
  type: SchemaKind;
  title?: string;
  label?: string;
  description?: string;
  required?: boolean | string[];
  properties?: Record<string, SchemaNode>;
  items?: SchemaNode;
  additionalProperties?: boolean | SchemaNode;
  enum?: unknown[];
  values?: unknown[];
  options?: Array<{ value: unknown; label?: string } | unknown>;
  ref?: string;
  reference?: string;
  default?: JsonValue;
  minimum?: number;
  maximum?: number;
  pattern?: string;
  applicable_when?: Applicability | Applicability[];
  applicableWhen?: Applicability | Applicability[];
  for_types?: string[];
  format?: string;
  readOnly?: boolean;
  deprecated?: boolean;
  [key: string]: unknown;
}

export interface DocumentSchema {
  id?: string;
  label?: string;
  title?: string;
  description?: string;
  schema: SchemaNode;
}

export interface FieldTypeSpec {
  name: string;
  since?: string;
  composite?: boolean;
  param_keys?: string[];
  temporal?: boolean;
  localized?: boolean;
}

/**
 * One pattern parameter as the registry declares it. The server keeps the
 * nesting (item / fields / properties / key / value) so the editor can render a
 * structured control instead of a JSON box.
 */
export interface PatternParamField {
  type: string;
  required?: boolean;
  default?: JsonValue;
  description?: string;
  values?: string[];
  min_items?: number;
  min_length?: number;
  item?: PatternParamField;
  fields?: Record<string, PatternParamField>;
  required_fields?: string[];
  properties?: Record<string, PatternParamField>;
  key?: PatternParamField;
  value?: PatternParamField;
}

export interface PatternEntry {
  name: string;
  intent?: string;
  category?: string;
  status?: string;
  requires?: string[];
  params?: Record<string, PatternParamField>;
  go_param_keys?: string[];
}

export interface IdentifierRules {
  app_name: string;
  entity_name: string;
  member_name: string;
  action_name?: string;
  capability_name?: string;
  reserved_fields: string[];
}

export interface EdgeRules {
  strengths: string[];
  on_delete: string[];
  strength_on_delete: Record<string, string[]>;
  reparent_self_referential_only: boolean;
}

export interface LayoutModeDef {
  slots: string[];
  main_slot?: string;
  nestable?: boolean;
  default_side?: string;
}

export interface LayoutMeta {
  layout_modes?: Record<string, LayoutModeDef>;
  arranges?: string[];
  block_kinds?: string[];
  legacy_positions?: string[];
  max_depth?: number;
  params?: Record<string, { type?: string; enum?: string[]; description?: string }>;
}

export interface InteractionRelations {
  rule_bound_kinds?: string[];
  rule_bound_effects?: string[];
  pure_presentation_kinds?: string[];
  business_layer_kinds?: string[];
  business_layer_correction?: Record<string, string>;
}

export interface BootstrapMetamodel {
  documents?: DocumentSchema[] | Record<string, DocumentSchema | { label?: string; schema?: SchemaNode }>;
  schemas?: Record<string, SchemaNode | { label?: string; schema?: SchemaNode }>;
  vocabularies?: Record<string, unknown>;
  field_types?: FieldTypeSpec[];
  patterns?: PatternEntry[];
  layout?: LayoutMeta;
  interact?: unknown;
  identifiers?: IdentifierRules;
  edge_rules?: EdgeRules;
  interaction_relations?: InteractionRelations;
  bir_versions?: string[];
  relation_types?: string[];
  strengths?: string[];
  on_delete?: string[];
  pattern_categories?: string[];
  poea_family_map?: Record<string, string>;
  [key: string]: unknown;
}

export interface CsrfDescriptor {
  header?: string;
  token?: string;
  cookie?: string;
}

export interface BootstrapResponse {
  app_title?: string;
  title?: string;
  version?: string;
  metamodel?: BootstrapMetamodel;
  capabilities?: Record<string, unknown>;
  csrf?: CsrfDescriptor;
  csrf_token?: string;
  csrf_header?: string;
  default_project?: ProjectSummary;
  [key: string]: unknown;
}

export interface ProjectSummary {
  id: string;
  name: string;
  title?: string;
  path?: string;
  dir?: string;
  status?: string;
  updated_at?: string;
  description?: string;
  [key: string]: unknown;
}

export type PatchOperation = "set" | "add" | "remove" | "move" | "rename_key" | string;

export interface DocumentPatch {
  doc: DocumentId;
  op: PatchOperation;
  path: string;
  value?: unknown;
  index?: number;
}

export interface Diagnostic {
  code?: string;
  message?: string;
  severity?: "error" | "warning" | "info" | string;
  location?: string;
  path?: string;
  doc?: string;
  [key: string]: unknown;
}

export interface CompletenessFinding {
  code?: string;
  message?: string;
  entity?: string;
  severity?: string;
  location?: string;
  [key: string]: unknown;
}

export interface CompileArtifact {
  path: string;
  name?: string;
  title?: string;
  content?: string;
  text?: string;
  language?: string;
  mime?: string;
  [key: string]: unknown;
}

export interface ModelResponse {
  documents?: Record<DocumentId, JsonValue>;
  document?: JsonValue;
  yaml?: Record<DocumentId, string>;
  diagnostics?: Diagnostic[];
  check_diagnostics?: Diagnostic[];
  completeness?: CompletenessFinding[] | { findings?: CompletenessFinding[] };
  compile_state?: string;
  compileState?: string;
  compilable?: boolean;
  revision?: string | number;
  project?: ProjectSummary;
  error?: string;
  [key: string]: unknown;
}

export interface CompilePreview {
  url?: string;
  build_id?: string;
  frontend?: string;
  backend?: string;
  [key: string]: unknown;
}

export interface CompileResponse {
  artifacts?: CompileArtifact[] | Record<string, string>;
  files?: CompileArtifact[] | Record<string, string>;
  output?: string;
  yaml?: string;
  diagnostics?: Diagnostic[];
  compile_state?: string;
  compileState?: string;
  ok?: boolean;
  error?: string;
  message?: string;
  build_id?: string;
  preview?: CompilePreview;
  [key: string]: unknown;
}

export interface NavigationEntry {
  id: string;
  title: string;
  path: string;
  icon?: string;
  section?: string;
  entity?: string;
  kind?: string;
  [key: string]: unknown;
}

export interface EditorManifest {
  appTitle?: string;
  title?: string;
  app?: { title?: string; name?: string; [key: string]: unknown };
  menus?: NavigationEntry[];
  navigation?: NavigationEntry[];
  routes?: NavigationEntry[];
  landing?: string;
  landingPath?: string;
  sections?: unknown[];
  [key: string]: unknown;
}

export interface ToastMessage {
  id: number;
  tone: "success" | "error" | "warning" | "info";
  message: string;
}

export interface StateSnapshot {
  documents: Record<DocumentId, JsonValue>;
  yaml: Record<DocumentId, string>;
  label: string;
}
