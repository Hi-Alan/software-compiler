import type { JsonValue } from "../types/editor";
import { cloneJson, isRecord } from "../model/access";

export { cloneJson };

export function emptyish(value: JsonValue | undefined): boolean {
  if (value === undefined || value === null) return true;
  if (typeof value === "string") return value.trim() === "";
  if (Array.isArray(value)) return value.length === 0;
  if (isRecord(value)) return Object.keys(value).length === 0;
  return false;
}
