<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { useToasts } from "../../composables/useToasts";
import { entitiesOf, fieldsOf } from "../../model/access";
import { newField } from "../../model/defaults";
import { fieldDeleteBlockers, removeField } from "../../model/operations";
import FieldForm from "./FieldForm.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ entityIndex: number }>();
const editor = useEditorState();
const toasts = useToasts();
const { confirm } = useDialog();
const docs = editor.documents;
const selected = ref(0);
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const fields = computed(() => fieldsOf(entity.value));
const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entity.value?.name));

watch(
  () => fields.value.length,
  (length) => {
    if (length === 0) selected.value = 0;
    else if (selected.value >= length) selected.value = length - 1;
  },
);

function add(): void {
  const index = fields.value.length;
  editor.mutate(t("field.add"), (draft) => {
    const target = draft.bir.entities?.[props.entityIndex];
    if (!target) return;
    if (!Array.isArray(target.fields)) target.fields = [];
    target.fields.push(newField(target.fields.map((field) => field.name), t("defaults.newField")));
  });
  selected.value = index;
}

async function remove(index: number): Promise<void> {
  const current = entity.value;
  const field = fields.value[index];
  if (!current || !field) return;
  const blockers = fieldDeleteBlockers(docs.value, current.name, field.name);
  if (blockers.length > 0) {
    toasts.error(`${t("field.title")} ${field.name}: ${blockers.join(", ")}`);
    return;
  }
  const accepted = await confirm({
    title: t("field.deleteConfirm", { name: field.name }),
    message: t("common.confirmDelete"),
    confirmLabel: t("common.delete"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("common.delete"), (draft) => removeField(draft, current.name, field.name));
  if (selected.value >= fields.value.length) selected.value = Math.max(0, fields.value.length - 1);
}

function move(index: number, direction: -1 | 1): void {
  const to = index + direction;
  if (to < 0 || to >= fields.value.length) return;
  editor.mutate(t("common.rename"), (draft) => {
    const list = draft.bir.entities?.[props.entityIndex]?.fields;
    if (!Array.isArray(list)) return;
    const [item] = list.splice(index, 1);
    if (item) list.splice(to, 0, item);
  });
  selected.value = to;
}

function issueCount(index: number): number {
  const prefix = `entities[${props.entityIndex}].fields[${index}]`;
  return errors.value.filter((issue) => issue.path.startsWith(prefix)).length;
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('entity', 'fields')" :aria-labelledby="tabId('entity', 'fields')" tabindex="0">
    <div v-if="entity" class="master-detail">
      <aside class="master-list">
        <header class="master-list-head">
          <span class="eyebrow">{{ t("field.title") }}</span>
          <button class="button button-primary button-compact" type="button" data-testid="field-add" @click="add">＋ {{ t("field.add") }}</button>
        </header>
        <div v-if="!fields.length" class="muted small">{{ t("field.empty") }}</div>
        <div
          v-for="(field, index) in fields"
          :key="index"
          class="master-item"
          :class="{ active: index === selected }"
          role="button"
          tabindex="0"
          :data-testid="`field-item-${index}`"
          @click="selected = index"
          @keydown.enter="selected = index"
        >
          <strong>{{ field.label || field.name || t("common.untitled") }}</strong>
          <small><code>{{ field.name }}</code> · {{ field.type }}</small>
          <span v-if="field.required" class="badge badge-required">{{ t("common.required") }}</span>
          <span v-if="issueCount(index)" class="badge badge-danger">{{ issueCount(index) }}</span>
          <span class="row-actions" @click.stop>
            <button class="icon-button" type="button" :disabled="index === 0" :aria-label="t('common.moveUp')" @click="move(index, -1)">↑</button>
            <button class="icon-button" type="button" :disabled="index === fields.length - 1" :aria-label="t('common.moveDown')" @click="move(index, 1)">↓</button>
            <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
          </span>
        </div>
      </aside>
      <section class="master-panel">
        <FieldForm v-if="fields.length" :entity-index="entityIndex" :field-index="selected" />
        <EmptyState v-else :title="t('field.select')" />
      </section>
    </div>
  </section>
</template>
