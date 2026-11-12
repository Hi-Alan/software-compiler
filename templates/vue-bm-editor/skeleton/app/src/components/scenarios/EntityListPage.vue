<script setup lang="ts">
import { computed, ref } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { useToasts } from "../../composables/useToasts";
import { entitiesOf, fieldsOf, patternName, patternsOf, relationsOf } from "../../model/access";
import { newEntity } from "../../model/defaults";
import { entityReferences, removeEntity } from "../../model/operations";
import EmptyState from "../ui/EmptyState.vue";

const emit = defineEmits<{ (event: "navigate", id: string): void }>();
const editor = useEditorState();
const toasts = useToasts();
const { confirm } = useDialog();
const query = ref("");
const docs = editor.documents;
const entities = computed(() => entitiesOf(docs.value.bir));
const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase();
  return entities.value
    .map((entity, index) => ({ entity, index }))
    .filter(({ entity }) => !needle || `${entity.name} ${entity.label}`.toLowerCase().includes(needle));
});

function issueCount(name: string): number {
  return editor.errors.value.filter((issue) => issue.entityName === name).length;
}

function add(): void {
  const names = entities.value.map((entity) => entity.name);
  const index = entities.value.length;
  editor.mutate(t("entities.add"), (draft) => {
    if (!Array.isArray(draft.bir.entities)) draft.bir.entities = [];
    draft.bir.entities.push(newEntity(names, t("entities.newLabel")));
  });
  toasts.success(t("entities.created", { name: entities.value[index]?.name ?? "" }));
  emit("navigate", `entity:${index}`);
}

async function remove(index: number): Promise<void> {
  const entity = entities.value[index];
  if (!entity) return;
  const refs = entityReferences(docs.value, entity.name);
  if (refs.length > 0) {
    toasts.error(t("entities.deleteBlocked", { refs: refs.join(", ") }));
    return;
  }
  const accepted = await confirm({
    title: t("entities.deleteConfirm", { name: entity.label || entity.name }),
    message: t("entity.deleteHint"),
    confirmLabel: t("common.delete"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("entities.delete"), (draft) => removeEntity(draft, entity.name));
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.entities") }}</p>
        <h1>{{ t("entities.title") }}</h1>
        <p class="muted">{{ t("entities.hint") }}</p>
      </div>
      <div class="scenario-actions">
        <label class="search-field">
          <span aria-hidden="true">⌕</span>
          <input v-model="query" type="search" :placeholder="t('entities.search')" :aria-label="t('entities.search')" />
        </label>
        <button class="button button-primary button-compact" type="button" data-testid="entity-add" @click="add">＋ {{ t("entities.add") }}</button>
      </div>
    </header>

    <EmptyState v-if="!entities.length" :title="t('entities.empty')" :icon="'◇'">
      <button class="button button-primary button-compact" type="button" @click="add">{{ t("entities.add") }}</button>
    </EmptyState>

    <div v-else class="entity-grid">
      <article v-for="{ entity, index } in filtered" :key="entity.name" class="entity-card" :data-testid="`entity-card-${index}`">
        <header class="entity-card-head">
          <div>
            <p class="eyebrow">{{ entity.name }}</p>
            <h3>{{ entity.label || entity.name }}</h3>
          </div>
          <span v-if="issueCount(entity.name)" class="badge badge-danger">{{ issueCount(entity.name) }}</span>
        </header>
        <p class="muted small">{{ t("entities.counts", { fields: fieldsOf(entity).length, relations: relationsOf(entity).length, patterns: patternsOf(entity).length }) }}</p>
        <div class="catalog-chips">
          <span v-for="pattern in patternsOf(entity)" :key="patternName(pattern)" class="badge">{{ patternName(pattern) }}</span>
        </div>
        <footer class="entity-card-actions">
          <button class="button button-primary button-compact" type="button" @click="emit('navigate', `entity:${index}`)">{{ t("entities.open") }}</button>
          <button class="icon-button" type="button" :aria-label="t('entities.delete')" @click="remove(index)">×</button>
        </footer>
      </article>
    </div>
  </div>
</template>
