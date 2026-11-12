<script setup lang="ts">
import { computed, ref } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { useToasts } from "../../composables/useToasts";
import { entitiesOf, viewsOf } from "../../model/access";
import { newView } from "../../model/defaults";
import { ensurePsIdentity } from "../../model/operations";
import type { PsView } from "../../model/types";
import { entityOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import EmptyState from "../ui/EmptyState.vue";

const emit = defineEmits<{ (event: "navigate", id: string): void }>();
const editor = useEditorState();
const toasts = useToasts();
const { confirm } = useDialog();
const query = ref("");
const wizardOpen = ref(false);
const entityName = ref("");
const kind = ref("list");
const formPath = ref("");
const formApi = ref("");
const docs = editor.documents;
const views = computed(() => viewsOf(docs.value.ps));
const entities = computed(() => entitiesOf(docs.value.bir));
const entityChoices = computed(() => entityOptions(docs.value));
const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase();
  return views.value
    .map((view, index) => ({ view, index }))
    .filter(({ view }) => !needle || `${view.id} ${view.entity} ${view.kind}`.toLowerCase().includes(needle));
});

const kindOptions = computed(() => [
  { value: "list", label: t("views.kind.list") },
  { value: "form", label: t("views.kind.form") },
  { value: "api", label: t("views.kind.api") },
]);

function kindLabel(value: string | undefined): string {
  const labels: Record<string, string> = { list: t("views.kind.list"), form: t("views.kind.form"), api: t("views.kind.api") };
  return labels[value ?? "list"] ?? value ?? "";
}

function modeLabel(value: string | undefined): string {
  const labels: Record<string, string> = { edit: t("views.mode.edit"), create: t("views.mode.create") };
  return labels[value ?? "edit"] ?? value ?? "";
}

function issueCount(viewId: string | undefined): number {
  return editor.errors.value.filter((issue) => issue.viewId === viewId).length;
}

function openWizard(): void {
  entityName.value = entities.value[0]?.name ?? "";
  kind.value = "list";
  formPath.value = "";
  formApi.value = "";
  wizardOpen.value = true;
}

function pathlessExists(name: string, viewKind: string): boolean {
  return views.value.some((view) => view.entity === name && view.kind === viewKind && !view.path);
}

function submit(): void {
  if (!entityName.value) {
    toasts.error(t("views.entityRequired"));
    return;
  }
  const entity = entities.value.find((item) => item.name === entityName.value);
  if (!entity) return;
  const hasPath = Boolean(formPath.value.trim());
  const hasApi = Boolean(formApi.value.trim());
  if (hasPath !== hasApi) {
    toasts.error(t("validation.pathPair"));
    return;
  }
  if (!hasPath && pathlessExists(entityName.value, kind.value)) {
    toasts.error(t("views.addBlocked", { kind: kind.value }));
    return;
  }
  const index = views.value.length;
  editor.mutate(t("views.add"), (draft) => {
    ensurePsIdentity(draft);
    if (!Array.isArray(draft.ps.views)) draft.ps.views = [];
    const view: PsView = newView(entity, kind.value, (draft.ps.views ?? []).map((item) => item.id ?? ""));
    if (hasPath) {
      view.path = formPath.value.trim();
      view.api = formApi.value.trim();
    }
    draft.ps.views.push(view);
  });
  toasts.success(t("views.created", { id: views.value[index]?.id ?? "" }));
  wizardOpen.value = false;
  emit("navigate", `view:${index}`);
}

async function remove(index: number): Promise<void> {
  const view = views.value[index];
  if (!view) return;
  const accepted = await confirm({
    title: t("views.deleteConfirm", { id: view.id || `#${index + 1}` }),
    message: t("common.confirmDelete"),
    confirmLabel: t("common.delete"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("views.deleteConfirm", { id: view.id || "" }), (draft) => {
    draft.ps.views?.splice(index, 1);
  });
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.presentation") }}</p>
        <h1>{{ t("views.title") }}</h1>
        <p class="muted">{{ t("views.hint") }}</p>
      </div>
      <div class="scenario-actions">
        <label class="search-field">
          <span aria-hidden="true">⌕</span>
          <input v-model="query" type="search" :placeholder="t('views.search')" :aria-label="t('views.search')" />
        </label>
        <button class="button button-primary button-compact" type="button" data-testid="view-add" @click="openWizard">＋ {{ t("views.add") }}</button>
      </div>
    </header>

    <section v-if="wizardOpen" class="wizard-card">
      <header class="panel-head">
        <div><p class="eyebrow">{{ t("dashboard.setup") }}</p><h2>{{ t("views.new") }}</h2></div>
        <button class="icon-button" type="button" :aria-label="t('common.close')" @click="wizardOpen = false">×</button>
      </header>
      <div class="form-grid two-column">
        <UiField :label="t('views.entity')" required>
          <SelectInput v-model="entityName" :options="entityChoices" testid="view-entity" />
        </UiField>
        <UiField :label="t('view.kind')" required>
          <SelectInput v-model="kind" :options="kindOptions" testid="view-kind" />
        </UiField>
        <template v-if="kind === 'form'">
          <UiField :label="t('view.path')" :help="t('view.pathHint')">
            <TextInput v-model="formPath" placeholder="/orders/import" testid="view-path" />
          </UiField>
          <UiField :label="t('view.api')" :help="t('view.apiHint')">
            <TextInput v-model="formApi" placeholder="import_orders" testid="view-api" />
          </UiField>
        </template>
      </div>
      <p class="field-help">{{ t("views.pathRequired") }}</p>
      <div class="dialog-actions">
        <button class="button button-ghost" type="button" @click="wizardOpen = false">{{ t("common.cancel") }}</button>
        <button class="button button-primary" type="button" data-testid="view-create" @click="submit">{{ t("views.add") }}</button>
      </div>
    </section>

    <EmptyState v-if="!views.length" :title="t('views.empty')" :icon="'▤'">
      <button class="button button-primary button-compact" type="button" @click="openWizard">{{ t("views.add") }}</button>
    </EmptyState>

    <div v-else class="table-wrap panel">
      <table class="data-table">
        <thead>
          <tr>
            <th>{{ t("view.id") }}</th>
            <th>{{ t("view.entity") }}</th>
            <th>{{ t("view.kind") }}</th>
            <th>{{ t("view.mode") }}</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <tr v-for="{ view, index } in filtered" :key="view.id || index" :data-testid="`view-row-${index}`">
            <td>
              <button class="link-button" type="button" @click="emit('navigate', `view:${index}`)">{{ view.id || `#${index + 1}` }}</button>
              <span v-if="issueCount(view.id)" class="badge badge-danger">{{ issueCount(view.id) }}</span>
            </td>
            <td>{{ view.entity }}</td>
            <td><span class="badge">{{ kindLabel(view.kind) }}</span></td>
            <td>{{ view.kind === "form" ? modeLabel(view.mode) : view.path || "—" }}</td>
            <td class="row-actions">
              <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
