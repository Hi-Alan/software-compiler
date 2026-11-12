import manifestData from "../generated/editor-manifest.json";
import * as routeModule from "../generated/editor-routes";
import type { EditorManifest, NavigationEntry } from "../types/editor";

const manifest = manifestData as unknown as EditorManifest;
const routeExports = routeModule as unknown as Record<string, unknown>;

function asString(value: unknown): string | undefined {
  return typeof value === "string" && value.trim() ? value : undefined;
}

function appTitleOf(source: EditorManifest): string {
  return (
    asString(source.appTitle) ||
    asString(source.title) ||
    asString(source.app?.title) ||
    asString(source.app?.name) ||
    asString(routeExports.appTitle) ||
    asString((routeExports.default as EditorManifest | undefined)?.appTitle) ||
    "Editor"
  );
}

function listOf(value: unknown): unknown[] {
  if (Array.isArray(value)) return value;
  if (value && typeof value === "object") return Object.values(value);
  return [];
}

function routeOf(value: unknown, index: number): NavigationEntry | null {
  if (!value || typeof value !== "object") return null;
  const item = value as Record<string, unknown>;
  const path = asString(item.path) ?? asString(item.route) ?? asString(item.url);
  if (!path) return null;
  const title = asString(item.title) ?? asString(item.label) ?? asString(item.name) ?? `Entry ${index + 1}`;
  const id = asString(item.id) ?? asString(item.key) ?? asString(item.name) ?? `${path}-${index}`;
  return {
    ...item,
    id,
    title,
    path,
    icon: asString(item.icon),
    section: asString(item.section) ?? asString(item.group),
    entity: asString(item.entity),
    kind: asString(item.kind),
  } as NavigationEntry;
}

export function useManifest() {
  const defaultExport = routeExports.default;
  const routeBundle =
    defaultExport && typeof defaultExport === "object" ? (defaultExport as Record<string, unknown>) : routeExports;
  const routeSources = [
    routeBundle.routes,
    routeBundle.menus,
    routeBundle.navigation,
    manifest.routes,
    manifest.menus,
    manifest.navigation,
  ];
  const source = routeSources.find((candidate) => listOf(candidate).length > 0) ?? [];
  const routes = listOf(source)
    .map(routeOf)
    .filter((item): item is NavigationEntry => item !== null);
  const landing =
    asString(routeBundle.landing) ??
    asString(routeBundle.landingPath) ??
    asString(routeBundle.landing_path) ??
    asString(manifest.landing) ??
    asString(manifest.landingPath) ??
    routes.find((item) => item.kind === "list")?.path ??
    routes[0]?.path ??
    "/";
  return {
    appTitle: appTitleOf(manifest),
    routes,
    landing,
    manifest,
  };
}
