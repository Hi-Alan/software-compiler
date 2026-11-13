<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, viewsOf } from "../../model/access";
import type { IncludeEntry } from "../../model/types";
import { fieldOptions, relationOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import SelectInput from "../ui/SelectInput.vue";
import NumberInput from "../ui/NumberInput.vue";
import TagListInput from "../ui/TagListInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ viewIndex: number }>();
const editor = useEditorState();
const docs = editor.documents;
const view = computed(() => viewsOf(docs.value.ps)[props.viewIndex]);
const host = computed(() => entitiesOf(docs.value.bir).find((entity) => entity.name === view.value?.entity));
const includes = computed<IncludeEntry[]>(() => (Array.isArray(view.value?.includes) ? view.value?.includes ?? [] : []));
const relations = computed(() => relationOptions(host.value));
const errors = computed(() => editor.errors.value.filter((issue) => issue.viewId === view.value?.id && issue.tab === "structure"));

function issueAt(index: number, suffix: string): string {
  return errors.value.find((issue) => issue.path === `presentation.yaml.views[${view.value?.id}].includes[${index}]${suffix}`)?.message ?? "";
}

function targetEntity(relationName: string) {
  const relation = (host.value?.relations ?? []).find((item) => item.name === relationName);
  return (docs.value.bir.entities ?? []).find((entity) => entity.name === relation?.target);
}

function add(): void {
  const relation = relations.value[0]?.value;
  if (!relation) return;
  const target = targetEntity(relation);
  const firstField = (target?.fields ?? [])[0]?.name;
  editor.mutate(t("include.add"), (draft) => {
    const targetView = draft.ps.views?.[props.viewIndex];
    if (!targetView) return;
    if (!Array.isArray(targetView.includes)) targetView.includes = [];
    targetView.includes.push({ relation, fields: firstField ? [firstField] : [], depth: 1 });
  });
}

function patch(index: number, recipe: (include: IncludeEntry) => void): void {
  editor.mutate(t("include.title"), (draft) => {
    const include = draft.ps.views?.[props.viewIndex]?.includes?.[index];
    if (include) recipe(include);
  });
}

function setRelation(index: number, relationName: string): void {
  const target = targetEntity(relationName);
  const firstField = (target?.fields ?? [])[0]?.name;
  patch(index, (include) => {
    include.relation = relationName;
    include.fields = firstField ? [firstField] : [];
  });
}

function remove(index: number): void {
  editor.mutate(t("include.title"), (draft) => {
    draft.ps.views?.[props.viewIndex]?.includes?.splice(index, 1);
  });
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('view', 'structure')" :aria-labelledby="tabId('view', 'structure')" tabindex="0">
    <SectionCard :title="t('include.title')">
      <template #actions>
        <button class="button button-primary button-compact" type="button" :disabled="!relations.length" data-testid="include-add" @click="add">＋ {{ t("include.add") }}</button>
      </template>
      <EmptyState v-if="!includes.length" :title="t('include.empty')" />
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t("include.relation") }}</th>
              <th>{{ t("include.fields") }}</th>
              <th>{{ t("include.limit") }}</th>
              <th>{{ t("include.depth") }}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr v-for="(include, index) in includes" :key="index" :data-testid="`include-row-${index}`">
              <td>
                <UiField :error="issueAt(index, '.relation')">
                  <SelectInput :model-value="include.relation" :options="relations" @update:model-value="setRelation(index, $event)" />
                </UiField>
              </td>
              <td>
                <UiField :error="issueAt(index, '.fields')">
                  <TagListInput
                    :model-value="include.fields"
                    :add-label="t('common.add')"
                    @update:model-value="patch(index, (target) => (target.fields = $event))"
                  />
                </UiField>
                <div class="hint-grid compact">
                  <label v-for="field in fieldOptions(targetEntity(include.relation))" :key="field.value" class="hint-row">
                    <input
                      type="checkbox"
                      :checked="include.fields.includes(field.value)"
                      @change="patch(index, (target) => { const set = new Set(target.fields); if (($event.target as HTMLInputElement).checked) set.add(field.value); else set.delete(field.value); target.fields = [...set]; })"
                    />
                    <span>{{ field.label }}</span>
                  </label>
                </div>
              </td>
              <td>
                <NumberInput :model-value="include.limit" :min="1" :max="1000" @update:model-value="patch(index, (target) => (target.limit = $event))" />
              </td>
              <td>
                <UiField :error="issueAt(index, '.depth')">
                  <NumberInput :model-value="include.depth" :min="1" :max="5" @update:model-value="patch(index, (target) => (target.depth = $event ?? 1))" />
                </UiField>
              </td>
              <td class="row-actions"><button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button></td>
            </tr>
          </tbody>
        </table>
      </div>
    </SectionCard>
  </section>
</template>
