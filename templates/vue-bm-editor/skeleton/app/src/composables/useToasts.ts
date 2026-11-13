import { readonly, ref } from "vue";
import { t } from "../i18n";
import type { ToastMessage } from "../types/editor";

const toasts = ref<ToastMessage[]>([]);
let nextId = 1;
const timers = new Map<number, ReturnType<typeof setTimeout>>();

/** Remaining lifetime per toast, so a paused toast resumes where it stopped. */
const remaining = new Map<number, number>();
const startedAt = new Map<number, number>();
const durations = new Map<number, number>();

function clearTimer(id: number): void {
  const timer = timers.get(id);
  if (timer) clearTimeout(timer);
  timers.delete(id);
}

function remove(id: number) {
  toasts.value = toasts.value.filter((item) => item.id !== id);
  clearTimer(id);
  remaining.delete(id);
  startedAt.delete(id);
  durations.delete(id);
}

function arm(id: number, ms: number): void {
  remaining.set(id, ms);
  startedAt.set(id, Date.now());
  clearTimer(id);
  timers.set(
    id,
    setTimeout(() => remove(id), ms),
  );
}

function push(message: string, tone: ToastMessage["tone"] = "info", duration = 4200) {
  const id = nextId++;
  toasts.value = [...toasts.value, { id, message, tone }].slice(-5);
  durations.set(id, duration);
  arm(id, duration);
  return id;
}

/**
 * A toast covers the bottom of the inspector, so a reader needs to be able to
 * stop the clock. Hovering (or focusing) freezes it; leaving resumes with the
 * time that was left instead of restarting the full duration.
 */
function pause(id: number): void {
  const started = startedAt.get(id);
  const left = remaining.get(id);
  if (started === undefined || left === undefined) return;
  arm(id, Math.max(0, left - (Date.now() - started)));
  clearTimer(id);
  timers.delete(id);
}

function resume(id: number): void {
  const left = remaining.get(id);
  if (left === undefined) return;
  arm(id, left > 0 ? left : (durations.get(id) ?? 4200));
}

export function useToasts() {
  return {
    toasts: readonly(toasts),
    push,
    remove,
    pause,
    resume,
    success: (message: string) => push(message, "success"),
    error: (message: string) => push(message, "error", 7000),
    warning: (message: string) => push(message, "warning"),
    info: (message: string) => push(message, "info"),
    fromError: (error: unknown, fallback?: string) => {
      const message = error instanceof Error ? error.message : String(error || "");
      push(message || fallback || t("error.requestFailed", { status: t("error.network") }), "error");
    },
  };
}
