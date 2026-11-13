import { t } from "../i18n";

/**
 * Compile states the backend reports (`cmd/bm-editor/validation.go`,
 * `compile_http.go`). The value is an enum, so it must never reach the screen raw:
 * a Chinese UI showing `compilable` is the defect this map exists to prevent.
 */
export function compileStateLabel(state: string): string {
  if (state === "compilable") return t("status.compilable");
  if (state === "draft") return t("status.draft");
  return t("status.neutral");
}

/** One sentence per state, shown as the badge tooltip. */
export function compileStateHint(state: string): string {
  if (state === "compilable") return t("status.compilableHint");
  if (state === "draft") return t("status.draftHint");
  return t("status.neutralHint");
}

export function compileStateTone(state: string): string {
  return state === "compilable" ? "success" : "warning";
}
