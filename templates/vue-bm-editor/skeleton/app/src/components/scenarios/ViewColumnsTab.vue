<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, fieldsOf, viewsOf } from "../../model/access";
import { newColumn } from "../../model/defaults";
import type { ColumnSpec } from "../../model/types";
import { emphasisOptions, fieldOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import TagListInput from "../ui/TagListInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ viewIndex: number }>();
const editor = useEditorState();
const docs = editor.documents;
const view = computed(() => viewsOf(docs.value.ps)[props.viewIndex]);
const host = computed(() => entitiesOf(docs.value.bir).find((entity) => entity.name === view.value?.entity));
const fields = computed(() => fieldOptions(host.value));
const columns = computed(() => (Array.isArray(view.value?.columns) ? view.value?.columns ?? [] : []));
const errors = computed(() => editor.errors.value.filter((issue) => issue.viewId === view.value?.id && issue.tab === "columns"));

function issueAt(index: number, suffix: string): string {
  return errors.value.find((issue) => issue.path === `presentation.yaml.views[${view.value?.id}].columns[${index}]${suffix}`)?.message ?? "";
}

function add(): void {
  if (!fields.value.length) return;
  editor.mutate(t("column.add"), (draft) => {
    const target = draft.ps.views?.[props.viewIndex];
    if (!target) return;
    if (!Array.isArray(target.columns)) target.columns = [];
    target.columns.push(newColumn(host.value, target.columns.map((column) => column.name), t("defaults.newColumn")));
  });
}

function patch(index: number, recipe: (column: ColumnSpec) => void): void {
  editor.mutate(t("column.title"), (draft) => {
    const column = draft.ps.views?.[props.viewIndex]?.columns?.[index];
    if (column) recipe(column);
  });
}

function setName(index: number, name: string): void {
  if (!name) return;
  patch(index, (column) => {
    column.name = name;
    const spec = fieldsOf(host.value).find((field) => field.name === name);
    if (!column.label && spec) column.label = spec.label || name;
  });
}

function setKind(index: number, kind: string): void {
  patch(index, (column) => {
    if (kind === "compose") {
      column.kind = "compose";
      const first = column.name || fieldsOf(host.value)[0]?.name || "";
      column.parts = [first];
      column.format = `{${first}}`;
    } else {
      delete column.kind;
      delete column.parts;
      delete column.format;
    }
  });
}

function setParts(index: number, parts: string[]): void {
  patch(index, (column) => {
    column.parts = parts;
    column.format = parts.map((part) => `{${part}}`).join(" · ");
  });
}

function composeFormat(column: ColumnSpec): string {
  return (column.parts ?? []).map((part) => `{${part}}`).join(" · ");
}

function move(index: number, direction: -1 | 1): void {
  const to = index + direction;
  if (to < 0 || to >= columns.value.length) return;
  editor.mutate(t("column.title"), (draft) => {
    const list = draft.ps.views?.[props.viewIndex]?.columns;
    if (!Array.isArray(list)) return;
    const [item] = list.splice(index, 1);
    if (item) list.splice(to, 0, item);
  });
}

function remove(index: number): void {
  editor.mutate(t("column.title"), (draft) => {
    draft.ps.views?.[props.viewIndex]?.columns?.splice(index, 1);
  });
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('view', 'columns')" :aria-labelledby="tabId('view', 'columns')" tabindex="0">
    <SectionCard :title="t('column.title')">
      <template #actions>
        <button class="button button-primary button-compact" type="button" data-testid="column-add" @click="add">＋ {{ t("column.add") }}</button>
      </template>
      <EmptyState v-if="!columns.length" :title="t('column.empty')" />
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t("column.name") }}</th>
              <th>{{ t("column.label") }}</th>
              <th>{{ t("column.emphasis") }}</th>
              <th>{{ t("column.kind") }}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr v-for="(column, index) in columns" :key="index" :data-testid="`column-row-${index}`">
              <td>
                <UiField :error="issueAt(index, '.name')">
                  <SelectInput :model-value="column.name" :options="fields" testid="column-name" @update:model-value="setName(index, $event)" />
                </UiField>
              </td>
              <td>
                <UiField :error="issueAt(index, '.label')">
                  <TextInput :model-value="column.label" testid="column-label" @update:model-value="patch(index, (target) => (target.label = $event))" />
                </UiField>
              </td>
              <td>
                <SelectInput
                  :model-value="column.emphasis ?? ''"
                  :options="emphasisOptions()"
                  @update:model-value="patch(index, (target) => (target.emphasis = $event))"
                />
              </td>
              <td>
                <SelectInput
                  :model-value="column.kind ?? ''"
                  :options="[
                    { value: '', label: t('common.none') },
                    { value: 'compose', label: t('column.kind.compose') },
                  ]"
                  @update:model-value="setKind(index, $event)"
                />
              </td>
              <td class="row-actions">
                <button class="icon-button" type="button" :disabled="index === 0" :aria-label="t('common.moveUp')" @click="move(index, -1)">↑</button>
                <button class="icon-button" type="button" :disabled="index === columns.length - 1" :aria-label="t('common.moveDown')" @click="move(index, 1)">↓</button>
                <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-for="(column, index) in columns" :key="`compose-${index}`">
        <div v-if="column.kind === 'compose'" class="compose-editor">
          <UiField :label="`${t('column.parts')} · ${column.name}`" :help="t('column.composeHint')">
            <TagListInput :model-value="column.parts" :add-label="t('common.add')" @update:model-value="setParts(index, $event)" />
          </UiField>
          <UiField :label="t('column.format')">
            <TextInput
              :model-value="column.format"
              :placeholder="composeFormat(column)"
              @update:model-value="patch(index, (target) => (target.format = $event))"
            />
          </UiField>
          <p class="field-help">{{ t("column.formatAuto", { format: composeFormat(column) }) }}</p>
        </div>
      </div>
      <div v-if="errors.length" class="issue-box">
        <p v-for="issue in errors" :key="issue.id" class="field-error">{{ issue.message }}</p>
      </div>
    </SectionCard>
  </section>
</template>
