import type { JsonValue } from "../types/editor";
import { t } from "../i18n";

function scalar(value: JsonValue): string {
  if (value === null || value === undefined) return "null";
  if (typeof value === "boolean" || typeof value === "number") return String(value);
  const text = String(value);
  if (!text) return '""';
  if (/^(?:true|false|null|~|yes|no|on|off|-?\d+(?:\.\d+)?)$/i.test(text)) return JSON.stringify(text);
  if (/[:#\[\]{},&*!|>'"%@`]/.test(text) || /^\s|\s$/.test(text) || text.includes("\n")) {
    return JSON.stringify(text);
  }
  return text;
}

function inline(value: JsonValue): string {
  if (Array.isArray(value)) return `[${value.map(inline).join(", ")}]`;
  if (value && typeof value === "object") return `{${Object.entries(value).map(([k, v]) => `${scalar(k)}: ${inline(v)}`).join(", ")}}`;
  return scalar(value);
}

function compact(value: JsonValue): boolean {
  if (value === null || typeof value !== "object") return true;
  const values = Array.isArray(value) ? value : Object.values(value);
  return values.length <= 4 && values.every((item) => item === null || typeof item !== "object" || (Array.isArray(item) && item.length === 0));
}

function emit(value: JsonValue, indent: number, lines: string[]): void {
  const pad = " ".repeat(indent);
  if (Array.isArray(value)) {
    if (!value.length) {
      lines.push(`${pad}[]`);
      return;
    }
    for (const item of value) {
      if (item && typeof item === "object" && !compact(item)) {
        const nested: string[] = [];
        emit(item, indent + 2, nested);
        const first = nested.shift() ?? "";
        lines.push(`${pad}- ${first.trimStart()}`);
        lines.push(...nested);
      } else {
        lines.push(`${pad}- ${inline(item)}`);
      }
    }
    return;
  }
  if (value && typeof value === "object") {
    if (!Object.keys(value).length) {
      lines.push(`${pad}{}`);
      return;
    }
    for (const [key, child] of Object.entries(value)) {
      if (child && typeof child === "object" && !compact(child)) {
        lines.push(`${pad}${scalar(key)}:`);
        emit(child, indent + 2, lines);
      } else {
        lines.push(`${pad}${scalar(key)}: ${inline(child)}`);
      }
    }
    return;
  }
  lines.push(`${pad}${scalar(value)}`);
}

export function toYaml(value: JsonValue): string {
  if (value === null || typeof value !== "object") return `${scalar(value)}\n`;
  const lines: string[] = [];
  emit(value, 0, lines);
  return `${lines.join("\n")}\n`;
}

export type DiffLine = { kind: "same" | "add" | "remove" | "meta"; left?: string; right?: string };

/** A compact readable line diff using the classic longest-common-subsequence. */
export function lineDiff(before: string, after: string): DiffLine[] {
  const a = before.split("\n");
  const b = after.split("\n");
  const rows = a.length;
  const cols = b.length;
  const cap = 250;
  if (rows > cap || cols > cap) {
    return [
      { kind: "remove", left: before },
      { kind: "add", right: after },
      { kind: "meta", left: t("yaml.largeDocument") },
    ];
  }
  const dp: number[][] = Array.from({ length: rows + 1 }, () => new Array<number>(cols + 1).fill(0));
  for (let i = rows - 1; i >= 0; i--) {
    for (let j = cols - 1; j >= 0; j--) {
      const row = dp[i];
      if (!row) continue;
      row[j] = a[i] === b[j] ? (dp[i + 1]?.[j + 1] ?? 0) + 1 : Math.max(dp[i + 1]?.[j] ?? 0, dp[i]?.[j + 1] ?? 0);
    }
  }
  const result: DiffLine[] = [];
  let i = 0;
  let j = 0;
  while (i < rows && j < cols) {
    if (a[i] === b[j]) {
      result.push({ kind: "same", left: a[i] ?? "", right: b[j] ?? "" });
      i++;
      j++;
    } else if ((dp[i + 1]?.[j] ?? 0) >= (dp[i]?.[j + 1] ?? 0)) {
      const value = a[i] ?? "";
      result.push({ kind: "remove", left: value });
      i++;
    } else {
      const value = b[j] ?? "";
      result.push({ kind: "add", right: value });
      j++;
    }
  }
  while (i < rows) {
    result.push({ kind: "remove", left: a[i++] ?? "" });
  }
  while (j < cols) {
    result.push({ kind: "add", right: b[j++] ?? "" });
  }
  return result;
}
