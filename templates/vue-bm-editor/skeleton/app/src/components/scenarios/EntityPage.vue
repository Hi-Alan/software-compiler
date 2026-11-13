<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, patternName, patternsOf } from "../../model/access";
import { renameEntity } from "../../model/operations";
import EntityFieldsTab from "./EntityFieldsTab.vue";
import EntityRelationsTab from "./EntityRelationsTab.vue";
import EntityPatternsTab from "./EntityPatternsTab.vue";
import EntityConstraintsTab from "./EntityConstraintsTab.vue";
import EntityHintsTab from "./EntityHintsTab.vue";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import TabsBar from "../ui/TabsBar.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ entityIndex: number; initialTab?: string }>();
const emit = defineEmits<{ (event: "navigate", id: string): void }>();
const editor = useEditorState();
const docs = editor.documents;
const activeTab = ref(props.initialTab || "basic");
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const entityName = computed(() => entity.value?.name ?? "");
const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entityName.value));

watch(
  () => props.initialTab,
  (next) => {
    if (next) activeTab.value = next;
  },
);

const tabs = computed(() => [
  { id: "basic", label: t("entity.tab.basic") },
  { id: "fields", label: t("entity.tab.fields"), badge: entity.value?.fields?.length ?? 0 },
  { id: "relations", label: t("entity.tab.relations"), badge: entity.value?.relations?.length ?? 0 },
  { id: "patterns", label: t("entity.tab.patterns"), badge: patternsOf(entity.value).length },
  { id: "constraints", label: t("entity.tab.constraints"), badge: entity.value?.constraints?.length ?? 0 },
  { id: "hints", label: t("entity.tab.hints") },
]);

function errorAt(path: string): string {
  return errors.value.find((issue) => issue.path === path)?.message ?? "";
}

function setName(next: string): void {
  const current = entity.value;
  if (!current || !next || next === current.name) return;
  editor.mutate(t("entity.name"), (draft) => renameEntity(draft, current.name, next));
  emit("navigate", `entity:${props.entityIndex}`);
}

function setLabel(next: string): void {
  const current = entity.value;
  if (!current || next === current.label) return;
  editor.mutate(t("entity.label"), (draft) => {
    const target = draft.bir.entities?.[props.entityIndex];
    if (target) target.label = next;
  });
}
</script>

<template>
  <div v-if="!entity" class="scenario-page">
    <EmptyState :title="t('entity.notFound')" icon="◇">
      <button class="button button-primary button-compact" type="button" @click="emit('navigate', 'entities')">{{ t("entities.title") }}</button>
    </EmptyState>
  </div>
  <div v-else class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">BIR · {{ t("common.entities") }}</p>
        <h1>{{ entity.label || entity.name }}</h1>
        <p class="muted"><code>{{ entity.name }}</code> · {{ t("entity.summary", { fields: entity.fields?.length ?? 0, relations: entity.relations?.length ?? 0, patterns: patternsOf(entity).length }) }}</p>
      </div>
      <div class="catalog-chips">
        <span v-for="pattern in patternsOf(entity)" :key="patternName(pattern)" class="badge">{{ patternName(pattern) }}</span>
      </div>
    </header>

    <TabsBar :tabs="tabs" :active="activeTab" id-prefix="entity" :aria-label="entity.label || entity.name" @select="activeTab = $event" />

    <section v-if="activeTab === 'basic'" class="tab-panel" role="tabpanel"
      :id="panelId('entity', 'basic')" :aria-labelledby="tabId('entity', 'basic')" tabindex="0">
      <div class="form-grid two-column">
        <UiField :label="t('entity.name')" :help="t('entity.nameHint')" :error="errorAt(`entities[${entityIndex}].name`)">
          <TextInput :model-value="entity.name" testid="entity-name" @update:model-value="setName" />
        </UiField>
        <UiField :label="t('entity.label')" :error="errorAt(`entities[${entityIndex}].label`)">
          <TextInput :model-value="entity.label" testid="entity-label" @update:model-value="setLabel" />
        </UiField>
      </div>
      <p class="field-help">{{ t("entity.renameWarning") }}</p>
      <div class="overview-grid">
        <article class="stat-card"><span class="stat-value">{{ entity.fields?.length ?? 0 }}</span><span class="stat-label">{{ t("common.fields") }}</span></article>
        <article class="stat-card"><span class="stat-value">{{ entity.relations?.length ?? 0 }}</span><span class="stat-label">{{ t("common.relations") }}</span></article>
        <article class="stat-card"><span class="stat-value">{{ patternsOf(entity).length }}</span><span class="stat-label">{{ t("common.patterns") }}</span></article>
        <article class="stat-card"><span class="stat-value">{{ entity.constraints?.length ?? 0 }}</span><span class="stat-label">{{ t("common.constraints") }}</span></article>
      </div>
    </section>

    <EntityFieldsTab v-else-if="activeTab === 'fields'" :entity-index="entityIndex" />
    <EntityRelationsTab v-else-if="activeTab === 'relations'" :entity-index="entityIndex" />
    <EntityPatternsTab v-else-if="activeTab === 'patterns'" :entity-index="entityIndex" />
    <EntityConstraintsTab v-else-if="activeTab === 'constraints'" :entity-index="entityIndex" />
    <EntityHintsTab v-else-if="activeTab === 'hints'" :entity-index="entityIndex" />
  </div>
</template>
