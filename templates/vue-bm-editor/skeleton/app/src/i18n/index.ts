import { ref } from "vue";
import { en, zhCN, type MessageKey } from "./messages";

export type Locale = "zh-CN" | "en";
export type Interpolation = Record<string, string | number>;

const STORAGE_KEY = "bm-editor-locale";
const locale = ref<Locale>(readStoredLocale());

const dictionaries: Record<Locale, Record<MessageKey, string>> = {
  "zh-CN": zhCN,
  en,
};

function readStoredLocale(): Locale {
  try {
    return localStorage.getItem(STORAGE_KEY) === "en" ? "en" : "zh-CN";
  } catch {
    return "zh-CN";
  }
}

function interpolate(template: string, vars?: Interpolation): string {
  if (!vars) return template;
  return template.replace(/\{(\w+)\}/g, (match, key: string) =>
    Object.prototype.hasOwnProperty.call(vars, key) ? String(vars[key]) : match,
  );
}

/** Translate a key against the active locale. Reading locale.value makes it reactive. */
export function t(key: MessageKey, vars?: Interpolation): string {
  const dict = dictionaries[locale.value] ?? zhCN;
  const template = dict[key] ?? zhCN[key] ?? key;
  return interpolate(template, vars);
}

export function applyLocale(next: Locale): void {
  locale.value = next;
  try {
    localStorage.setItem(STORAGE_KEY, next);
  } catch {
    // A private-mode quota error must not break the switch.
  }
  document.documentElement.lang = next;
}

export function initLocale(): void {
  document.documentElement.lang = locale.value;
}

export function formatDate(value: string | undefined | null): string {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  try {
    return new Intl.DateTimeFormat(locale.value, { dateStyle: "medium", timeStyle: "short" }).format(date);
  } catch {
    return value;
  }
}

export function useI18n() {
  return {
    locale,
    t,
    setLocale: applyLocale,
    formatDate,
  };
}

export type { MessageKey };
