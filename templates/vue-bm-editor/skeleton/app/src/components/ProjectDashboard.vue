<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { api, normalizeError } from "../api/client";
import type { BootstrapMetamodel, ProjectSummary } from "../types/editor";
import { formatDate, t } from "../i18n";
import { useDialog } from "../composables/useDialog";
import { useModalFocus } from "../composables/useModalFocus";
import { useToasts } from "../composables/useToasts";
import EmptyState from "./ui/EmptyState.vue";

const props = defineProps<{ title: string; metamodel: BootstrapMetamodel | null }>();
const emit = defineEmits<{ (event: "open", project: ProjectSummary): void; (event: "refresh-bootstrap"): void }>();

const projects = ref<ProjectSummary[]>([]);
const loading = ref(true);
const error = ref("");
const query = ref("");
const wizard = ref(false);
const wizardBackdrop = ref<HTMLElement | null>(null);
const wizardPanel = ref<HTMLElement | null>(null);
const nameInput = ref<HTMLInputElement | null>(null);
const form = ref({ name: "", path: "", template: "starter" });
const saving = ref(false);
const formError = ref("");
const { prompt } = useDialog();
const toasts = useToasts();

const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase();
  if (!needle) return projects.value;
  return projects.value.filter((project) =>
    [project.name, project.title, project.id, project.path, project.status].some((value) =>
      String(value ?? "").toLowerCase().includes(needle),
    ),
  );
});

const metamodelCount = computed(() => {
  if (!props.metamodel) return 0;
  const value = props.metamodel.documents;
  if (Array.isArray(value)) return value.length;
  if (value && typeof value === "object") return Object.keys(value).length;
  return 0;
});

/** Real count of available patterns, so the card shows data instead of a status label. */
const patternCount = computed(() => props.metamodel?.patterns?.length ?? 0);

const { onKeydown: onWizardKeydown } = useModalFocus({
  active: () => wizard.value,
  backdrop: wizardBackdrop,
  panel: wizardPanel,
  initial: () => wizardPanel.value?.querySelector<HTMLElement>("[data-testid='project-name']") ?? null,
  onEscape: () => (wizard.value = false),
});

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    projects.value = (await api.projects()).projects;
  } catch (caught) {
    const normalized = normalizeError(caught);
    error.value = normalized.message;
    toasts.fromError(normalized, t("dashboard.loadError"));
  } finally {
    loading.value = false;
  }
}

watch(
  () => form.value.name,
  (value) => {
    if (formError.value && value.trim() && validName(value.trim())) formError.value = "";
  },
);

function startCreate(): void {
  form.value = { name: "", path: "", template: "starter" };
  formError.value = "";
  wizard.value = true;
}

function validName(name: string): boolean {
  return /^[A-Za-z0-9_-]{1,80}$/.test(name) && !name.includes("..");
}

async function startClone(project: ProjectSummary): Promise<void> {
  const name = await prompt({
    title: t("dashboard.cloneTitle"),
    message: t("dashboard.cloneMessage", { name: project.name || project.id }),
    inputLabel: t("dashboard.cloneName"),
    value: `${project.name || project.id}-copy`,
    confirmLabel: t("common.clone"),
  });
  if (!name) return;
  if (!validName(name)) {
    toasts.error(t("dashboard.invalidName"));
    return;
  }
  saving.value = true;
  try {
    const response = await api.cloneProject({ source: project, name });
    projects.value = [...projects.value, response.project];
    toasts.success(t("common.clone"));
  } catch (caught) {
    toasts.fromError(caught, t("common.clone"));
  } finally {
    saving.value = false;
  }
}

/** Shows the message where the user must act, and puts the caret there. */
function failWith(message: string): void {
  formError.value = message;
  nameInput.value?.focus();
}

async function submitWizard(): Promise<void> {
  const name = form.value.name.trim();
  if (!name) {
    return failWith(t("dashboard.nameRequired"));
  }
  if (!validName(name)) {
    return failWith(t("dashboard.invalidName"));
  }
  if (projects.value.some((project) => project.name === name || project.id === name)) {
    return failWith(t("dashboard.exists"));
  }
  saving.value = true;
  formError.value = "";
  try {
    const response = await api.createProject({
      name,
      path: form.value.path.trim() || undefined,
      template: form.value.template,
    });
    projects.value = [...projects.value, response.project];
    wizard.value = false;
    toasts.success(t("dashboard.createProject"));
    emit("open", response.project);
  } catch (caught) {
    const normalized = normalizeError(caught);
    formError.value = normalized.message;
    toasts.fromError(caught, t("dashboard.createProject"));
  } finally {
    saving.value = false;
  }
}

function statusTone(status?: string): string {
  const value = String(status ?? "").toLowerCase();
  if (["error", "failed", "invalid"].includes(value)) return "danger";
  if (["ready", "compilable", "ok"].includes(value)) return "success";
  return "neutral";
}

function statusLabel(status?: string): string {
  const value = String(status ?? "draft").toLowerCase();
  if (value === "ready") return t("status.ready");
  if (value === "draft") return t("status.draft");
  if (value === "error") return t("status.error");
  return String(status ?? t("status.neutral"));
}

onMounted(load);
</script>

<template>
  <main class="dashboard" :aria-busy="loading">
    <section class="dashboard-hero">
      <div>
        <p class="eyebrow">{{ t("dashboard.workspace") }}</p>
        <h1>{{ title }}</h1>
        <p class="hero-copy">{{ t("dashboard.hero") }}</p>
      </div>
      <button class="button button-primary button-large" type="button" data-testid="new-project" @click="startCreate">＋ {{ t("dashboard.newProject") }}</button>
    </section>

    <section class="dashboard-stats" :aria-label="t('dashboard.summaryLabel')">
      <article class="stat-card"><span class="stat-value">{{ projects.length }}</span><span class="stat-label">{{ t("dashboard.projects") }}</span></article>
      <article class="stat-card"><span class="stat-value">{{ metamodelCount }}</span><span class="stat-label">{{ t("dashboard.documentSchemas") }}</span></article>
      <article class="stat-card"><span class="stat-value">{{ props.metamodel ? patternCount : "—" }}</span><span class="stat-label">{{ t("common.patterns") }}</span></article>
    </section>

    <section class="panel project-panel">
      <div class="panel-head sticky">
        <div>
          <p class="eyebrow">{{ t("dashboard.library") }}</p>
          <h2>{{ t("dashboard.projects") }}</h2>
        </div>
        <div class="toolbar">
          <label class="search-field">
            <span aria-hidden="true">⌕</span>
            <input v-model="query" type="search" :placeholder="t('dashboard.search')" :aria-label="t('dashboard.search')" />
          </label>
          <button class="button button-ghost" type="button" @click="load">{{ t("common.refresh") }}</button>
        </div>
      </div>

      <div v-if="loading" class="skeleton-list" :aria-label="t('dashboard.loading')">
        <div v-for="n in 3" :key="n" class="skeleton-card"><span></span><span></span><span></span></div>
      </div>
      <div v-else-if="error" class="state-card error-state" role="alert">
        <strong>{{ t("dashboard.loadError") }}</strong>
        <p>{{ error }}</p>
        <button class="button" type="button" @click="load">{{ t("common.retry") }}</button>
      </div>
      <EmptyState
        v-else-if="!filtered.length"
        :title="query ? t('dashboard.noMatch') : t('dashboard.empty')"
        :hint="query ? t('dashboard.noMatchHint') : t('dashboard.emptyHint')"
        icon="◇"
      >
        <button class="button button-primary" type="button" @click="startCreate">{{ t("dashboard.createProject") }}</button>
      </EmptyState>
      <div v-else class="project-grid">
        <article v-for="project in filtered" :key="project.id" class="project-card" :data-testid="`project-${project.name}`">
          <div class="project-card-top">
            <span class="project-avatar">{{ (project.name || project.id).slice(0, 1).toUpperCase() }}</span>
            <span class="badge" :class="`badge-${statusTone(project.status)}`">{{ statusLabel(project.status) }}</span>
          </div>
          <h3>{{ project.name || project.title || project.id }}</h3>
          <p class="project-path" :title="project.path || project.dir || project.id">{{ project.path || project.dir || project.id }}</p>
          <p v-if="project.updated_at" class="muted small">{{ t("dashboard.updated", { value: formatDate(project.updated_at) }) }}</p>
          <footer class="project-actions">
            <button class="button button-primary button-compact" type="button" @click="emit('open', project)">{{ t("common.open") }}</button>
            <button class="button button-ghost button-compact" type="button" :disabled="saving" @click="startClone(project)">{{ t("common.clone") }}</button>
          </footer>
        </article>
      </div>
    </section>

    <div v-if="wizard" ref="wizardBackdrop" class="dialog-backdrop" @click.self="wizard = false">
      <section
        ref="wizardPanel"
        class="dialog wizard"
        role="dialog"
        aria-modal="true"
        tabindex="-1"
        :aria-label="t('dashboard.newProjectTitle')"
        @keydown="onWizardKeydown"
      >
        <div class="dialog-heading">
          <div><p class="eyebrow">{{ t("dashboard.setup") }}</p><h2>{{ t("dashboard.newProjectTitle") }}</h2></div>
          <button class="icon-button" type="button" :aria-label="t('common.close')" @click="wizard = false">×</button>
        </div>
        <p class="dialog-message">{{ t("dashboard.createHint") }}</p>
        <div class="form-grid">
          <label class="field-label" for="project-name">{{ t("dashboard.projectName") }}</label>
          <input
            id="project-name"
            ref="nameInput"
            v-model="form.name"
            class="text-input"
            autofocus
            data-testid="project-name"
            :aria-invalid="Boolean(formError)"
            :aria-describedby="formError ? 'project-name-error' : undefined"
            @keydown.enter.prevent="submitWizard"
          />
          <!-- The error sits under the field it belongs to, not at the foot of the form. -->
          <p v-if="formError" id="project-name-error" class="field-error" role="alert">{{ formError }}</p>
          <label class="field-label" for="project-path">{{ t("dashboard.projectPath") }}</label>
          <input id="project-path" v-model="form.path" class="text-input" :placeholder="t('dashboard.projectPath')" />
          <label class="field-label" for="project-template">{{ t("dashboard.projectTemplate") }}</label>
          <select id="project-template" v-model="form.template" class="text-input">
            <option value="blank">{{ t("dashboard.templateBlank") }}</option>
            <option value="starter">{{ t("dashboard.templateStarter") }}</option>
          </select>
        </div>
        <div class="dialog-actions">
          <button class="button button-ghost" type="button" @click="wizard = false">{{ t("common.cancel") }}</button>
          <button class="button button-primary" type="button" :disabled="saving" data-testid="create-project" @click="submitWizard">
            {{ saving ? t("dashboard.creating") : t("dashboard.createProject") }}
          </button>
        </div>
      </section>
    </div>
  </main>
</template>
