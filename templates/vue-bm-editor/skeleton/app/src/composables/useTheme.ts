import { onMounted, ref, watch } from "vue";

const THEME_KEY = "bm-editor-theme";
type Theme = "light" | "dark";
const theme = ref<Theme>("light");

function preferred(): Theme {
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function apply(next: Theme) {
  document.documentElement.dataset.theme = next;
  document.documentElement.style.colorScheme = next;
}

export function useTheme() {
  onMounted(() => {
    const saved = localStorage.getItem(THEME_KEY);
    theme.value = saved === "light" || saved === "dark" ? saved : preferred();
    apply(theme.value);
  });

  watch(theme, (next) => {
    localStorage.setItem(THEME_KEY, next);
    apply(next);
  });

  function toggle() {
    theme.value = theme.value === "dark" ? "light" : "dark";
  }

  return { theme, toggle };
}
