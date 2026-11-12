import { readonly, ref } from "vue";
import { t } from "../i18n";
import type { ToastMessage } from "../types/editor";

const toasts = ref<ToastMessage[]>([]);
let nextId = 1;
const timers = new Map<number, ReturnType<typeof setTimeout>>();

function remove(id: number) {
  toasts.value = toasts.value.filter((item) => item.id !== id);
  const timer = timers.get(id);
  if (timer) clearTimeout(timer);
  timers.delete(id);
}

function push(message: string, tone: ToastMessage["tone"] = "info", duration = 4200) {
  const id = nextId++;
  toasts.value = [...toasts.value, { id, message, tone }].slice(-5);
  timers.set(id, setTimeout(() => remove(id), duration));
  return id;
}

export function useToasts() {
  return {
    toasts: readonly(toasts),
    push,
    remove,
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
