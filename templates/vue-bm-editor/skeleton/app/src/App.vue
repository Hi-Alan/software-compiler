<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import ProjectDashboard from "./components/ProjectDashboard.vue";
import Workspace from "./components/Workspace.vue";
import DialogHost from "./components/DialogHost.vue";
import ToastStack from "./components/ToastStack.vue";
import { api, clearToken, consumeLoginToken, setCsrf, setToken, setUnauthorizedHandler } from "./api/client";
import { useEditorState } from "./composables/useEditorState";
import { useManifest } from "./composables/useManifest";
import { useTheme } from "./composables/useTheme";
import { useToasts } from "./composables/useToasts";
import { useDialog } from "./composables/useDialog";
import { t, useI18n, type Locale } from "./i18n";
import { clearRoute, readRoute, writeRoute } from "./scenarios/route";
import type { ProjectSummary } from "./types/editor";

const editor = useEditorState();
const toasts = useToasts();
const { theme, toggle } = useTheme();
const { confirm } = useDialog();
const { locale, setLocale } = useI18n();
const manifest = useManifest();
const tokenInput = ref("");
const tokenRequired = ref(false);
const booting = ref(true);
const bootError = ref("");
const opened = ref(false);
const authBusy = ref(false);

const appTitle = computed(() => manifest.appTitle || t("app.brand"));
const activeProject = computed<ProjectSummary | null>(() => editor.project.value);

watch([appTitle, locale], () => {
  document.title = appTitle.value === t("app.brand") ? t("app.brand") : `${appTitle.value} · ${t("app.brand")}`;
}, { immediate: true });

function requireToken(): void {
  tokenRequired.value = true;
  opened.value = false;
}

async function start(): Promise<void> {
  // Always try one bootstrap: the session cookie is shared across tabs, so a new
  // tab (for example the preview tab) can be authenticated without a sessionStorage token.
  booting.value = true;
  bootError.value = "";
  try {
    await editor.bootstrap();
    tokenRequired.value = false;
    await restoreRoute();
  } catch (caught) {
    bootError.value = caught instanceof Error ? caught.message : String(caught);
    tokenRequired.value = true;
  } finally {
    booting.value = false;
  }
}

async function submitToken(): Promise<void> {
  const value = tokenInput.value.trim();
  if (!value) {
    bootError.value = t("token.required");
    return;
  }
  authBusy.value = true;
  setToken(value);
  tokenInput.value = "";
  try {
    await start();
    if (!tokenRequired.value) toasts.success(t("token.signedIn"));
  } catch (caught) {
    toasts.fromError(caught, t("token.connectFailed"));
  } finally {
    authBusy.value = false;
  }
}

/** Reopen `#/p/<project>/<scene>` after a refresh. Unknown projects fall back to the list. */
async function restoreRoute(): Promise<void> {
  const route = readRoute();
  if (!route) return;
  try {
    const { projects } = await api.projects();
    const match = projects.find((item) => item.name === route.project || item.id === route.project);
    if (!match) {
      clearRoute();
      return;
    }
    await openProject(match);
  } catch {
    clearRoute();
  }
}

async function openProject(next: ProjectSummary): Promise<void> {
  try {
    await editor.open(next);
    opened.value = true;
    // A restored deep link keeps its scene; the workspace reads the hash on mount.
    const name = next.name || next.id || "";
    if (readRoute()?.project !== name) writeRoute(name, "overview");
  } catch (caught) {
    bootError.value = caught instanceof Error ? caught.message : String(caught);
    toasts.fromError(caught, t("dashboard.projectOpened", { name: next.name || next.id }));
  }
}

async function closeProject(): Promise<void> {
  if (editor.dirty.value) {
    const accepted = await confirm({ title: t("workspace.leaveConfirm"), confirmLabel: t("common.discard"), tone: "danger" });
    if (!accepted) return;
  }
  editor.close();
  opened.value = false;
  clearRoute();
}

function changeLocale(next: Locale): void {
  setLocale(next);
}

async function signOut(): Promise<void> {
  try {
    await api.logout();
  } catch {
    // The local session is dropped even when the server cannot confirm the logout.
  }
  clearToken();
  setCsrf(null);
  requireToken();
  toasts.info(t("token.signOut"));
}

onMounted(() => {
  consumeLoginToken();
  setUnauthorizedHandler(() => {
    requireToken();
    bootError.value = t("token.expired");
  });
  void start();
});
</script>

<template>
  <div class="app-shell">
    <header class="app-bar">
      <button class="brand" type="button" :aria-label="appTitle" @click="opened ? closeProject() : undefined">
        <span class="brand-mark" aria-hidden="true">◈</span>
        <span>
          <strong>{{ appTitle }}</strong>
          <small>{{ t("app.subtitle") }}</small>
        </span>
      </button>
      <div class="app-bar-actions">
        <div class="segmented locale-switch" role="group" :aria-label="t('app.language')">
          <button type="button" :class="{ active: locale === 'zh-CN' }" data-testid="locale-zh" @click="changeLocale('zh-CN')">{{ t("app.zh") }}</button>
          <button type="button" :class="{ active: locale === 'en' }" data-testid="locale-en" @click="changeLocale('en')">{{ t("app.en") }}</button>
        </div>
        <button
          class="button button-ghost button-compact"
          type="button"
          :aria-pressed="theme === 'dark'"
          :aria-label="t('app.darkMode')"
          :title="t('app.themeSwitchTo', { theme: theme === 'dark' ? t('app.themeLight') : t('app.themeDark') })"
          data-testid="theme-toggle"
          @click="toggle"
        >
          <span aria-hidden="true">{{ theme === "dark" ? "☀" : "☾" }}</span>
          <span class="compact-hide">{{ theme === "dark" ? t("app.themeLight") : t("app.themeDark") }}</span>
        </button>
        <button v-if="!tokenRequired && !booting" class="button button-ghost button-compact" type="button" @click="signOut">{{ t("app.signOut") }}</button>
      </div>
    </header>

    <div v-if="booting" class="boot-screen" role="status" aria-live="polite">
      <div class="boot-card">
        <span class="spinner" aria-hidden="true"></span>
        <h1>{{ t("token.booting") }}</h1>
        <p>{{ t("token.bootingHint") }}</p>
      </div>
    </div>

    <section v-else-if="tokenRequired" class="boot-screen">
      <form class="boot-card token-card" @submit.prevent="submitToken">
        <p class="eyebrow">{{ t("token.eyebrow") }}</p>
        <h1>{{ t("token.title") }}</h1>
        <p class="muted">{{ t("token.hint") }}</p>
        <label class="field-label" for="startup-token">{{ t("token.label") }}</label>
        <input id="startup-token" v-model="tokenInput" class="text-input" type="password" autocomplete="off" spellcheck="false" autofocus />
        <p v-if="bootError" class="field-error" role="alert">{{ bootError }}</p>
        <button class="button button-primary button-large" type="submit" data-testid="login" :disabled="authBusy">
          {{ authBusy ? t("token.connecting") : t("token.open") }}
        </button>
      </form>
    </section>

    <ProjectDashboard v-else-if="!opened" :title="appTitle" :metamodel="editor.metamodel.value" @open="openProject" @refresh-bootstrap="start" />
    <Workspace v-else-if="activeProject" :project="activeProject" @back="closeProject" />

    <DialogHost />
    <ToastStack />
  </div>
</template>
