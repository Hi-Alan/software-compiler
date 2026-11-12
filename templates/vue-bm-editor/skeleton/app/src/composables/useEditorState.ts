import { computed, ref, shallowRef } from "vue";
import { api, normalizeError, type ApiError } from "../api/client";
import { t } from "../i18n";
import type {
  BootstrapMetamodel,
  CompileArtifact,
  CompileResponse,
  CompletenessFinding,
  Diagnostic,
  DocumentPatch,
  JsonValue,
  ModelResponse,
  ProjectSummary,
} from "../types/editor";
import { asDocs, cloneJson } from "../model/access";
import { diffDocs, jsonEqual } from "../model/diff";
import type { Docs } from "../model/types";
import { errorsOf, validateModel } from "../model/validate";
import { useToasts } from "./useToasts";

const MAX_HISTORY = 60;

function isRecordValue(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value);
}

function documentsFrom(response: ModelResponse): Docs {
  if (isRecordValue(response.documents)) return asDocs(response.documents as Record<string, JsonValue>);
  const document = (response.document ?? response.model ?? response.bir) as JsonValue | undefined;
  return asDocs({ bir: (document ?? {}) as JsonValue, ps: (response.ps as JsonValue | undefined) ?? {} });
}

function diagnosticList(response: ModelResponse): Diagnostic[] {
  const list = [...(response.diagnostics ?? []), ...(response.check_diagnostics ?? [])];
  return list.filter((item) => item && typeof item === "object");
}

function completenessList(response: ModelResponse): CompletenessFinding[] {
  const value = response.completeness;
  return Array.isArray(value) ? value : (value?.findings ?? []);
}

function stateOf(response: ModelResponse): string {
  const state = response.compile_state ?? response.compileState;
  if (state) return String(state);
  return response.compilable ? "compilable" : "draft";
}

function artifactList(response: CompileResponse): CompileArtifact[] {
  const source = response.artifacts ?? response.files ?? {};
  if (Array.isArray(source)) return source;
  if (!isRecordValue(source)) return [];
  return Object.entries(source).map(([path, value]) => {
    if (isRecordValue(value)) return { ...(value as unknown as CompileArtifact), path };
    return { path, content: String(value) };
  });
}

export function diagnosticsFromError(error: ApiError): Diagnostic[] {
  if (!isRecordValue(error.details)) return [];
  const list = (error.details as Record<string, unknown>).diagnostics;
  return Array.isArray(list) ? (list as Diagnostic[]) : [];
}

const project = shallowRef<ProjectSummary | null>(null);
const documents = ref<Docs>({ bir: {}, ps: {} });
const savedDocuments = ref<Docs>({ bir: {}, ps: {} });
const diagnostics = ref<Diagnostic[]>([]);
const completeness = ref<CompletenessFinding[]>([]);
const metamodel = shallowRef<BootstrapMetamodel | null>(null);
const compileState = ref("draft");
const artifacts = ref<CompileArtifact[]>([]);
const compileOutput = ref("");
const compilePreview = ref("");
const dirty = ref(false);
const busy = ref(false);
const loading = ref(false);
const saving = ref(false);
const compiling = ref(false);
const initialized = ref(false);
const error = ref("");
const backendIssues = ref<Diagnostic[]>([]);
const revision = ref(0);
const lastAction = ref("");
const past = shallowRef<Docs[]>([]);
const future = shallowRef<Docs[]>([]);
const toasts = useToasts();

const issues = computed(() => validateModel(documents.value, metamodel.value));
const errors = computed(() => errorsOf(issues.value));
const canSave = computed(() => dirty.value && !saving.value && errors.value.length === 0);
const canUndo = computed(() => past.value.length > 0);
const canRedo = computed(() => future.value.length > 0);

function setDocuments(next: Docs): void {
  documents.value = next;
}

function pushHistory(previous: Docs): void {
  past.value = [...past.value, cloneJson(previous)].slice(-MAX_HISTORY);
  future.value = [];
}

function applyModel(response: ModelResponse): void {
  const next = documentsFrom(response);
  setDocuments(next);
  savedDocuments.value = cloneJson(next);
  diagnostics.value = diagnosticList(response);
  completeness.value = completenessList(response);
  compileState.value = stateOf(response);
  backendIssues.value = [];
  error.value = "";
  dirty.value = false;
  past.value = [];
  future.value = [];
  lastAction.value = "";
  revision.value += 1;
}

async function bootstrap(): Promise<void> {
  const response = await api.bootstrap();
  metamodel.value = response.metamodel ?? null;
}

async function open(next: ProjectSummary): Promise<void> {
  loading.value = true;
  error.value = "";
  backendIssues.value = [];
  try {
    project.value = next;
    const response = await api.model(next);
    applyModel(response);
    artifacts.value = [];
    compileOutput.value = "";
    compilePreview.value = "";
    initialized.value = true;
    toasts.success(t("dashboard.projectOpened", { name: next.name || next.id }));
  } catch (caught) {
    const normalized = normalizeError(caught);
    error.value = normalized.message;
    initialized.value = false;
    throw normalized;
  } finally {
    loading.value = false;
  }
}

async function refresh(): Promise<void> {
  if (!project.value) return;
  const response = await api.model(project.value);
  applyModel(response);
}

async function refreshDiagnostics(): Promise<void> {
  if (!project.value) return;
  const [nextDiagnostics, nextCompleteness, state] = await Promise.all([
    api.diagnostics(project.value).catch(() => diagnostics.value),
    api.completeness(project.value).catch(() => completeness.value),
    api.compileState(project.value).catch(() => ({ compile_state: compileState.value })),
  ]);
  diagnostics.value = nextDiagnostics;
  completeness.value = nextCompleteness;
  compileState.value = state.compile_state;
}

/** Mutate the working copy locally. One call is one undo step and one future patch set. */
function mutate(label: string, recipe: (docs: Docs) => void): void {
  const before = documents.value;
  const next = cloneJson(before);
  recipe(next);
  if (jsonEqual(before, next)) return;
  pushHistory(before);
  setDocuments(next);
  dirty.value = true;
  lastAction.value = label;
  backendIssues.value = [];
  revision.value += 1;
}

async function save(): Promise<boolean> {
  if (!project.value) return false;
  if (!dirty.value) return true;
  if (errors.value.length > 0) {
    toasts.error(t("workspace.saveBlocked", { count: errors.value.length }));
    return false;
  }
  const patches: DocumentPatch[] = diffDocs(savedDocuments.value, documents.value);
  if (patches.length === 0) {
    dirty.value = false;
    return true;
  }
  saving.value = true;
  error.value = "";
  try {
    const response = (await api.apply(project.value, patches)) as ModelResponse;
    if (isRecordValue(response?.documents)) {
      applyModel(response);
    } else {
      const fresh = await api.model(project.value);
      applyModel(fresh);
    }
    toasts.success(t("workspace.saved"));
    return true;
  } catch (caught) {
    const normalized = normalizeError(caught);
    backendIssues.value = diagnosticsFromError(normalized);
    error.value = normalized.message;
    toasts.error(`${t("workspace.saveFailed")}: ${normalized.message}`);
    return false;
  } finally {
    saving.value = false;
  }
}

function discard(): void {
  setDocuments(cloneJson(savedDocuments.value));
  dirty.value = false;
  backendIssues.value = [];
  past.value = [];
  future.value = [];
  revision.value += 1;
  toasts.info(t("workspace.restored"));
}

function undo(): void {
  const previous = past.value[past.value.length - 1];
  if (!previous) return;
  const current = documents.value;
  setDocuments(cloneJson(previous));
  past.value = past.value.slice(0, -1);
  future.value = [cloneJson(current), ...future.value].slice(0, MAX_HISTORY);
  dirty.value = true;
  revision.value += 1;
}

function redo(): void {
  const next = future.value[0];
  if (!next) return;
  const current = documents.value;
  setDocuments(cloneJson(next));
  future.value = future.value.slice(1);
  past.value = [...past.value, cloneJson(current)].slice(-MAX_HISTORY);
  dirty.value = true;
  revision.value += 1;
}

async function compile(preview = true): Promise<void> {
  if (!project.value) return;
  if (dirty.value) {
    const saved = await save();
    if (!saved) return;
  }
  compiling.value = true;
  error.value = "";
  try {
    const response = await api.compile(project.value, undefined, preview);
    artifacts.value = artifactList(response);
    compileOutput.value = response.output ?? response.yaml ?? "";
    compilePreview.value = response.preview?.url ?? "";
    if (response.diagnostics) diagnostics.value = response.diagnostics;
    if (response.compile_state ?? response.compileState) {
      compileState.value = String(response.compile_state ?? response.compileState);
    }
    await refreshDiagnostics().catch(() => undefined);
    const hasErrors = diagnostics.value.some((item) => item.severity === "error");
    if (hasErrors || response.ok === false || response.error) toasts.warning(t("workspace.compileWarn"));
    else toasts.success(t("workspace.compileDone"));
  } catch (caught) {
    const normalized = normalizeError(caught);
    backendIssues.value = diagnosticsFromError(normalized);
    error.value = normalized.message;
    toasts.error(`${t("workspace.compileFailed")}: ${normalized.message}`);
    throw normalized;
  } finally {
    compiling.value = false;
  }
}

function close(): void {
  project.value = null;
  setDocuments({ bir: {}, ps: {} });
  savedDocuments.value = { bir: {}, ps: {} };
  diagnostics.value = [];
  completeness.value = [];
  artifacts.value = [];
  compileOutput.value = "";
  compilePreview.value = "";
  compileState.value = "draft";
  backendIssues.value = [];
  dirty.value = false;
  past.value = [];
  future.value = [];
  initialized.value = false;
  error.value = "";
  revision.value += 1;
}

export function useEditorState() {
  return {
    project,
    documents,
    savedDocuments,
    diagnostics,
    completeness,
    metamodel,
    compileState,
    artifacts,
    compileOutput,
    compilePreview,
    dirty,
    busy,
    loading,
    saving,
    compiling,
    initialized,
    error,
    backendIssues,
    revision,
    lastAction,
    issues,
    errors,
    canSave,
    canUndo,
    canRedo,
    bootstrap,
    open,
    refresh,
    refreshDiagnostics,
    mutate,
    save,
    discard,
    undo,
    redo,
    compile,
    close,
  };
}
