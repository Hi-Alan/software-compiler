import { t } from "../i18n";
import type {
  BootstrapResponse,
  CompileResponse,
  CompletenessFinding,
  CsrfDescriptor,
  Diagnostic,
  DocumentPatch,
  ModelResponse,
  ProjectSummary,
} from "../types/editor";

const TOKEN_KEY = "bmEditorToken";
const LEGACY_TOKEN_KEY = "bm-editor-token";
const TOKEN_HEADER = "X-BM-Editor-Token";
const DEFAULT_TIMEOUT_MS = 20_000;
const COMPILE_TIMEOUT_MS = 90_000;

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details: unknown;

  constructor(message: string, status = 0, code = "api_error", details: unknown = undefined) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

let csrf: { header: string; token: string } | null = null;
let unauthorizedHandler: ((error: ApiError) => void) | null = null;

export function getToken(): string {
  return sessionStorage.getItem(TOKEN_KEY) || sessionStorage.getItem(LEGACY_TOKEN_KEY) || "";
}

export function setToken(token: string): void {
  const value = token.trim();
  if (value) {
    sessionStorage.setItem(TOKEN_KEY, value);
    sessionStorage.setItem(LEGACY_TOKEN_KEY, value);
  } else {
    clearToken();
  }
}

export function clearToken(): void {
  sessionStorage.removeItem(TOKEN_KEY);
  sessionStorage.removeItem(LEGACY_TOKEN_KEY);
}

function readCookie(name: string): string {
  const prefix = `${encodeURIComponent(name)}=`;
  for (const part of document.cookie.split(";")) {
    const trimmed = part.trim();
    if (trimmed.startsWith(prefix)) return decodeURIComponent(trimmed.slice(prefix.length));
  }
  return "";
}

export function setCsrf(descriptor: CsrfDescriptor | string | null | undefined): void {
  if (!descriptor) return;
  const header = typeof descriptor === "string" ? "X-CSRF-Token" : descriptor.header || "X-CSRF-Token";
  let token = typeof descriptor === "string" ? descriptor : descriptor.token || "";
  if (!token && typeof descriptor === "object" && descriptor.cookie) token = readCookie(descriptor.cookie);
  if (!token) {
    token =
      document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ||
      readCookie("csrf_token") ||
      readCookie("XSRF-TOKEN") ||
      "";
  }
  if (token) csrf = { header, token };
}

export function setUnauthorizedHandler(handler: ((error: ApiError) => void) | null): void {
  unauthorizedHandler = handler;
}

/** Consume a one-time `/login?token=` entry, then remove it from browser history. */
export function consumeLoginToken(): string | null {
  const url = new URL(window.location.href);
  const token = url.searchParams.get("token");
  if (!token) return null;
  url.searchParams.delete("token");
  const clean = `${url.pathname}${url.search}${url.hash}`;
  window.history.replaceState(window.history.state, "", clean);
  setToken(token);
  return token;
}

function requestHeaders(init: HeadersInit | undefined, hasBody: boolean): Headers {
  const headers = new Headers(init);
  if (hasBody && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");
  headers.set("Accept", "application/json");
  const token = getToken();
  if (token) headers.set(TOKEN_HEADER, token);
  if (csrf) headers.set(csrf.header, csrf.token);
  return headers;
}

async function parseBody(response: Response): Promise<{ value: unknown; text: string }> {
  const text = await response.text().catch(() => "");
  if (!text) return { value: null, text: "" };
  const type = response.headers.get("content-type") || "";
  if (type.includes("json") || /^\s*[{[]/.test(text)) {
    try {
      return { value: JSON.parse(text), text };
    } catch {
      return { value: text, text };
    }
  }
  return { value: text, text };
}

function messageOf(value: unknown, status: number): { message: string; code: string; details: unknown } {
  if (typeof value === "string" && value.trim()) return { message: value.trim(), code: "api_error", details: value };
  if (value && typeof value === "object") {
    const record = value as Record<string, unknown>;
    const nested = record.error;
    const message =
      (typeof record.message === "string" && record.message) ||
      (typeof nested === "string" && nested) ||
      (nested && typeof nested === "object" && typeof (nested as Record<string, unknown>).message === "string"
        ? String((nested as Record<string, unknown>).message)
        : "") ||
      (typeof record.detail === "string" && record.detail) ||
      t("error.requestFailed", { status: status || t("error.network") });
    const nestedCode = nested && typeof nested === "object" ? (nested as Record<string, unknown>).code : undefined;
    const code =
      (typeof record.code === "string" && record.code) ||
      (typeof nestedCode === "string" && nestedCode) ||
      "api_error";
    return { message, code: String(code), details: value };
  }
  return { message: t("error.requestFailed", { status: status || t("error.network") }), code: "api_error", details: value };
}

export function normalizeError(error: unknown): ApiError {
  if (error instanceof ApiError) return error;
  if (error instanceof DOMException && error.name === "AbortError") {
    return new ApiError(t("error.timeout"), 0, "timeout");
  }
  if (error instanceof Error) return new ApiError(error.message, 0, "network", error);
  return new ApiError(String(error || t("error.unknown")), 0, "unknown", error);
}

export interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  query?: Record<string, string | number | boolean | undefined | null>;
  body?: unknown;
  signal?: AbortSignal;
  timeoutMs?: number;
  headers?: HeadersInit;
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const url = new URL(path, window.location.origin);
  for (const [key, value] of Object.entries(options.query ?? {})) {
    if (value !== undefined && value !== null && value !== "") url.searchParams.set(key, String(value));
  }
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), timeoutMs);
  const abortExternal = () => controller.abort();
  options.signal?.addEventListener("abort", abortExternal, { once: true });
  if (options.signal?.aborted) controller.abort();
  const hasBody = options.body !== undefined;
  let response: Response;
  try {
    response = await fetch(url.toString(), {
      method: options.method ?? (hasBody ? "POST" : "GET"),
      headers: requestHeaders(options.headers, hasBody),
      body: hasBody ? JSON.stringify(options.body) : undefined,
      credentials: "same-origin",
      signal: controller.signal,
    });
  } catch (error) {
    throw normalizeError(error);
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", abortExternal);
  }

  const responseCsrf = response.headers.get("X-CSRF-Token") || response.headers.get("X-XSRF-Token");
  if (responseCsrf) setCsrf({ header: response.headers.get("X-CSRF-Header") || "X-CSRF-Token", token: responseCsrf });

  const parsed = await parseBody(response);
  if (!response.ok) {
    const normalized = messageOf(parsed.value || parsed.text, response.status);
    const error = new ApiError(normalized.message, response.status, normalized.code, normalized.details);
    if (response.status === 401 || response.status === 403) unauthorizedHandler?.(error);
    throw error;
  }
  return parsed.value as T;
}

function asArray<T>(value: unknown): T[] {
  if (Array.isArray(value)) return value as T[];
  if (value && typeof value === "object") return Object.values(value) as T[];
  return [];
}

function projectQuery(project: ProjectSummary | string, dir?: string): Record<string, string> {
  if (typeof project === "string") return { project, ...(dir ? { dir } : {}) };
  const path = project.path || project.dir;
  return { project: project.id, ...(path ? { dir: path } : {}), ...(dir ? { dir } : {}) };
}

export const api = {
  bootstrap(): Promise<BootstrapResponse> {
    return request<BootstrapResponse>("/api/bootstrap").then((response) => {
      if (response.csrf) setCsrf(response.csrf);
      else if (response.csrf_token) setCsrf({ header: response.csrf_header, token: response.csrf_token });
      else setCsrf({});
      return response;
    });
  },

  projects(): Promise<{ projects: ProjectSummary[] }> {
    return request<Record<string, unknown>>("/api/projects").then((response) => ({
      projects: asArray<ProjectSummary>(response.projects ?? response.items ?? response),
    }));
  },

  createProject(input: { name: string; path?: string; template?: string }): Promise<{ project: ProjectSummary }> {
    return request<Record<string, unknown>>("/api/projects", {
      body: { action: "create", ...input },
    }).then((response) => ({
      project: (response.project ?? { id: input.name, name: input.name, path: input.path }) as ProjectSummary,
    }));
  },

  cloneProject(input: { source: ProjectSummary | string; name: string; path?: string }): Promise<{ project: ProjectSummary }> {
    const source = typeof input.source === "string" ? input.source : input.source.id;
    return request<Record<string, unknown>>("/api/projects", {
      body: { action: "clone", source, name: input.name, path: input.path },
    }).then((response) => ({
      project: (response.project ?? { id: input.name, name: input.name, path: input.path }) as ProjectSummary,
    }));
  },

  model(project: ProjectSummary | string, dir?: string): Promise<ModelResponse> {
    return request<ModelResponse>("/api/model", { query: projectQuery(project, dir) });
  },

  apply(project: ProjectSummary | string, patches: DocumentPatch[], dir?: string): Promise<ModelResponse | { ok: boolean }> {
    return request<ModelResponse | { ok: boolean }>("/api/apply", {
      body: { ...projectQuery(project, dir), patches },
    });
  },

  compile(project: ProjectSummary | string, dir?: string, preview = true): Promise<CompileResponse> {
    return request<CompileResponse>(
      "/api/compile",
      { body: { ...projectQuery(project, dir), preview }, timeoutMs: COMPILE_TIMEOUT_MS },
    );
  },

  diagnostics(project: ProjectSummary | string, dir?: string): Promise<Diagnostic[]> {
    return request<Record<string, unknown>>("/api/diagnostics", { query: projectQuery(project, dir) }).then((response) =>
      asArray<Diagnostic>(response.diagnostics ?? response),
    );
  },

  completeness(project: ProjectSummary | string, dir?: string): Promise<CompletenessFinding[]> {
    return request<Record<string, unknown>>("/api/completeness", { query: projectQuery(project, dir) }).then((response) =>
      asArray<CompletenessFinding>(response.findings ?? response.completeness ?? response),
    );
  },

  logout(): Promise<void> {
    // POST only: /api/logout is not a GET route, and an empty options object
    // would default to GET.
    return request<Record<string, unknown>>("/api/logout", { method: "POST" }).then(() => undefined);
  },

  compileState(project: ProjectSummary | string, dir?: string): Promise<{ compile_state: string }> {
    return request<Record<string, unknown>>("/api/compile-state", { query: projectQuery(project, dir) }).then((response) => ({
      compile_state: String(response.compile_state ?? response.compileState ?? response.state ?? "draft"),
    }));
  },
};

export const TOKEN_STORAGE_KEY = TOKEN_KEY;
