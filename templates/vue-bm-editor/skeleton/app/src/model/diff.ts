import type { DocumentPatch, JsonValue } from "../types/editor";
import type { Docs } from "./types";
import { isRecord } from "./access";

export function jsonEqual(a: unknown, b: unknown): boolean {
  if (a === b) return true;
  if (Array.isArray(a) && Array.isArray(b)) {
    if (a.length !== b.length) return false;
    return a.every((item, index) => jsonEqual(item, b[index]));
  }
  if (isRecord(a) && isRecord(b)) {
    const aKeys = Object.keys(a);
    const bKeys = Object.keys(b);
    if (aKeys.length !== bKeys.length) return false;
    return aKeys.every((key) => Object.prototype.hasOwnProperty.call(b, key) && jsonEqual(a[key], b[key]));
  }
  return false;
}

function encodeToken(token: string): string {
  return token.replace(/~/g, "~0").replace(/\//g, "~1");
}

function pointer(base: string, token: string | number): string {
  return `${base}/${encodeToken(String(token))}`;
}

/**
 * Produce the minimal-ish patch list that turns `before` into `after`.
 *
 * Objects recurse; arrays walk the common prefix and then add or remove at the
 * tail; scalars and type changes are a single `set`. Removals are emitted last
 * so an earlier path can never be removed before a later patch addresses it.
 */
export function diffDocument(doc: string, before: unknown, after: unknown): DocumentPatch[] {
  const changes: DocumentPatch[] = [];
  const removals: DocumentPatch[] = [];

  const walk = (base: string, left: unknown, right: unknown): void => {
    if (jsonEqual(left, right)) return;
    if (Array.isArray(left) && Array.isArray(right)) {
      const common = Math.min(left.length, right.length);
      for (let index = 0; index < common; index += 1) {
        walk(pointer(base, index), left[index], right[index]);
      }
      for (let index = left.length - 1; index >= right.length; index -= 1) {
        removals.push({ doc, op: "remove", path: base || "/", index });
      }
      for (let index = left.length; index < right.length; index += 1) {
        changes.push({ doc, op: "add", path: base || "/", index, value: right[index] as JsonValue });
      }
      return;
    }
    if (isRecord(left) && isRecord(right)) {
      for (const key of Object.keys(right)) {
        if (!Object.prototype.hasOwnProperty.call(left, key)) {
          changes.push({ doc, op: "set", path: pointer(base, key), value: right[key] as JsonValue });
        } else {
          walk(pointer(base, key), left[key], right[key]);
        }
      }
      for (const key of Object.keys(left)) {
        if (!Object.prototype.hasOwnProperty.call(right, key)) {
          removals.push({ doc, op: "remove", path: pointer(base, key) });
        }
      }
      return;
    }
    changes.push({ doc, op: "set", path: base || "/", value: right as JsonValue });
  };

  walk("", before, after);
  return [...changes, ...removals];
}

export function diffDocs(before: Docs, after: Docs): DocumentPatch[] {
  return [
    ...diffDocument("bir", before.bir, after.bir),
    ...diffDocument("ps", before.ps, after.ps),
  ];
}

export function patchCount(before: Docs, after: Docs): number {
  return diffDocs(before, after).length;
}
