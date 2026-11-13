const PREFIX = "#/p/";

export type Route = { project: string; scene: string };

function decode(value: string): string {
  try {
    return decodeURIComponent(value);
  } catch {
    return "";
  }
}

/** Read `#/p/<project>/<scene>`. Returns null when the hash does not carry a project route. */
export function readRoute(): Route | null {
  const raw = window.location.hash;
  if (!raw.startsWith(PREFIX)) return null;
  const [project = "", scene = ""] = raw.slice(PREFIX.length).split("/");
  const name = decode(project);
  if (!name) return null;
  return { project: name, scene: decode(scene) };
}

function replaceHash(hash: string): void {
  if (window.location.hash === hash) return;
  const url = `${window.location.pathname}${window.location.search}${hash}`;
  window.history.replaceState(window.history.state, "", url);
}

export function writeRoute(project: string, scene: string): void {
  if (!project) return;
  replaceHash(`${PREFIX}${encodeURIComponent(project)}/${encodeURIComponent(scene)}`);
}

export function clearRoute(): void {
  replaceHash("");
}
