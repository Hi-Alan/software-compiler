<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, viewsOf } from "../../model/access";
import { setViewEntity } from "../../model/operations";
import type { PsView } from "../../model/types";
import { entityOptions } from "../../scenarios/options";
import ViewColumnsTab from "./ViewColumnsTab.vue";
import ViewFieldsTab from "./ViewFieldsTab.vue";
import ViewIncludesTab from "./ViewIncludesTab.vue";
import ViewInteractTab from "./ViewInteractTab.vue";
import ViewLayoutTab from "./ViewLayoutTab.vue";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import TabsBar from "../ui/TabsBar.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ viewIndex: number; initialTab?: string }>();
const emit = defineEmits<{ (event: "navigate", id: string): void }>();
const editor = useEditorState();
const docs = editor.documents;
const activeTab = ref(props.initialTab || "basic");
const view = computed(() => viewsOf(docs.value.ps)[props.viewIndex]);
const errors = computed(() => editor.errors.value.filter((issue) => issue.viewId === view.value?.id));
const entities = computed(() => entityOptions(docs.value));

watch(
  () => props.initialTab,
  (next) => {
    if (next) activeTab.value = next;
  },
);

watch(
  () => view.value?.kind,
  (kind) => {
    const allowed = tabs.value.map((tab) => tab.id);
    if (!allowed.includes(activeTab.value)) activeTab.value = "basic";
    void kind;
  },
);

const kindOptions = computed(() => [
  { value: "list", label: t("views.kind.list") },
  { value: "form", label: t("views.kind.form") },
  { value: "api", label: t("views.kind.api") },
]);
const modeOptions = computed(() => [
  { value: "edit", label: t("views.mode.edit") },
  { value: "create", label: t("views.mode.create") },
]);

const tabs = computed(() => {
  const kind = view.value?.kind;
  const items: Array<{ id: string; label: string; badge?: number }> = [{ id: "basic", label: t("view.tab.basic") }];
  if (kind === "list" || kind === "api") items.push({ id: "columns", label: t("view.tab.columns"), badge: view.value?.columns?.length ?? 0 });
  if (kind === "form") items.push({ id: "fields", label: t("view.tab.fields") });
  items.push({ id: "structure", label: t("view.tab.structure"), badge: view.value?.includes?.length ?? 0 });
  if (kind === "list" || kind === "form") items.push({ id: "interact", label: t("view.tab.interact"), badge: view.value?.interact?.length ?? 0 });
  if (kind === "list") items.push({ id: "layout", label: t("view.tab.layout") });
  return items;
});

function kindLabel(value: string | undefined): string {
  const labels: Record<string, string> = { list: t("views.kind.list"), form: t("views.kind.form"), api: t("views.kind.api") };
  return labels[value ?? "list"] ?? value ?? "";
}

function issueAt(suffix: string): string {
  return errors.value.find((issue) => issue.path === `presentation.yaml.views[${view.value?.id}]${suffix}`)?.message ?? "";
}

function patch(recipe: (target: PsView) => void): void {
  editor.mutate(t("views.title"), (draft) => {
    const target = draft.ps.views?.[props.viewIndex];
    if (target) recipe(target);
  });
}

function setId(value: string): void {
  if (!value || value === view.value?.id) return;
  patch((target) => {
    target.id = value;
  });
}

function setEntity(value: string): void {
  if (!value || value === view.value?.entity) return;
  const current = view.value;
  if (!current) return;
  editor.mutate(t("view.entity"), (draft) => {
    const target = draft.ps.views?.[props.viewIndex];
    if (target) setViewEntity(draft, target, value);
  });
}

function setKind(value: string): void {
  patch((target) => {
    target.kind = value;
    if (value === "form") {
      delete target.columns;
      if (!target.mode) target.mode = "edit";
      if (!target.fields?.length && !target.groups?.length && !target.blocks?.length) {
        const host = entitiesOf(docs.value.bir).find((entity) => entity.name === target.entity);
        target.fields = (host?.fields ?? []).slice(0, 2).map((field) => field.name);
      }
    } else {
      delete target.mode;
      delete target.fields;
      delete target.groups;
      delete target.blocks;
      delete target.path;
      delete target.api;
      if (!target.columns?.length) {
        const host = entitiesOf(docs.value.bir).find((entity) => entity.name === target.entity);
        target.columns = (host?.fields ?? []).slice(0, 2).map((field) => ({ name: field.name, label: field.label || field.name }));
      }
    }
    if (value !== "list") delete target.layout;
  });
}
</script>

<template>
  <div v-if="!view" class="scenario-page">
    <EmptyState :title="t('view.notFound')" icon="◇">
      <button class="button button-primary button-compact" type="button" @click="emit('navigate', 'views')">{{ t("views.title") }}</button>
    </EmptyState>
  </div>
  <div v-else class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">PS · {{ t("common.views") }}</p>
        <h1>{{ view.id || t("common.untitled") }}</h1>
        <p class="muted">{{ view.entity }} · {{ kindLabel(view.kind) }}</p>
      </div>
      <span v-if="errors.length" class="badge badge-danger">{{ errors.length }}</span>
    </header>

    <TabsBar :tabs="tabs" :active="activeTab" id-prefix="view" :aria-label="view.id || t('common.untitled')" @select="activeTab = $event" />

    <section v-if="activeTab === 'basic'" class="tab-panel" role="tabpanel"
      :id="panelId('view', 'basic')" :aria-labelledby="tabId('view', 'basic')" tabindex="0">
      <div class="form-grid two-column">
        <UiField :label="t('view.id')" :help="t('view.idHint')" :error="issueAt('.id')" required>
          <TextInput :model-value="view.id" testid="view-id" @update:model-value="setId" />
        </UiField>
        <UiField :label="t('view.entity')" :error="issueAt('.entity')" required>
          <SelectInput :model-value="view.entity" :options="entities" @update:model-value="setEntity" />
        </UiField>
        <UiField :label="t('view.kind')" :error="issueAt('.kind')" required>
          <SelectInput :model-value="view.kind" :options="kindOptions" testid="view-kind" @update:model-value="setKind" />
        </UiField>
        <UiField v-if="view.kind === 'form'" :label="t('view.mode')" :error="issueAt('.mode')" required>
          <SelectInput :model-value="view.mode" :options="modeOptions" testid="view-mode" @update:model-value="patch((target) => (target.mode = $event))" />
        </UiField>
        <template v-if="view.kind === 'form'">
          <UiField :label="t('view.path')" :help="t('view.pathHint')" :error="issueAt('.path')">
            <TextInput :model-value="view.path" placeholder="/orders/import" @update:model-value="patch((target) => (target.path = $event))" />
          </UiField>
          <UiField :label="t('view.api')" :help="t('view.apiHint')">
            <TextInput :model-value="view.api" placeholder="import_orders" @update:model-value="patch((target) => (target.api = $event))" />
          </UiField>
        </template>
      </div>
      <p class="field-help">{{ t("view.entityChangeWarning") }}</p>
    </section>

    <ViewColumnsTab v-else-if="activeTab === 'columns'" :view-index="viewIndex" />
    <ViewFieldsTab v-else-if="activeTab === 'fields'" :view-index="viewIndex" />
    <ViewIncludesTab v-else-if="activeTab === 'structure'" :view-index="viewIndex" />
    <ViewInteractTab v-else-if="activeTab === 'interact'" :view-index="viewIndex" />
    <ViewLayoutTab v-else-if="activeTab === 'layout'" :view-index="viewIndex" />
  </div>
</template>
