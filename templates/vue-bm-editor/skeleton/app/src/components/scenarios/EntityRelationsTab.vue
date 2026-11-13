<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { useToasts } from "../../composables/useToasts";
import { entitiesOf, hasPattern, relationsOf } from "../../model/access";
import { newRelation } from "../../model/defaults";
import { ensureReciprocalReference, removeReciprocalReferences, removeRelation, renameRelation } from "../../model/operations";
import type { RelationSpec } from "../../model/types";
import { entityOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ entityIndex: number }>();
const editor = useEditorState();
const toasts = useToasts();
const { confirm } = useDialog();
const docs = editor.documents;
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const relations = computed(() => relationsOf(entity.value));
const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entity.value?.name));
const entities = computed(() => entityOptions(docs.value));
const masterDetailAvailable = computed(() => hasPattern(entity.value, "master-detail"));

function issueAt(index: number, suffix: string): string {
  return errors.value.find((issue) => issue.path === `entities[${props.entityIndex}].relations[${index}]${suffix}`)?.message ?? "";
}

function add(): void {
  const used = new Set(relations.value.map((relation) => relation.target));
  const target = entities.value.map((option) => option.value).find((name) => !used.has(name));
  if (!target) {
    toasts.error(t("relation.noTarget"));
    return;
  }
  editor.mutate(t("relation.add"), (draft) => {
    const host = draft.bir.entities?.[props.entityIndex];
    if (!host) return;
    if (!Array.isArray(host.relations)) host.relations = [];
    host.relations.push(newRelation(host.relations.map((relation) => relation.name), target));
    ensureReciprocalReference(draft, host.name, target);
  });
}

function patchRelation(index: number, recipe: (relation: RelationSpec) => void): void {
  editor.mutate(t("relation.title"), (draft) => {
    const relation = draft.bir.entities?.[props.entityIndex]?.relations?.[index];
    if (relation) recipe(relation);
  });
}

function rename(index: number, value: string): void {
  const current = relations.value[index];
  if (!current || !entity.value || !value || value === current.name) return;
  editor.mutate(t("relation.name"), (draft) => renameRelation(draft, entity.value?.name ?? "", current.name, value));
}

function setTarget(index: number, value: string): void {
  const host = entity.value;
  const relation = relations.value[index];
  if (!host || !relation || !value || value === relation.target) return;
  editor.mutate(t("relation.target"), (draft) => {
    const target = draft.bir.entities?.[props.entityIndex]?.relations?.[index];
    if (!target) return;
    removeReciprocalReferences(draft, host.name, relation.target);
    target.target = value;
    ensureReciprocalReference(draft, host.name, value);
  });
}

function setStrength(index: number, value: string): void {
  patchRelation(index, (relation) => {
    relation.strength = value;
    const allowed = value === "master_detail" ? ["restrict", "cascade"] : ["restrict", "set_null"];
    if (relation.on_delete && !allowed.includes(relation.on_delete)) delete relation.on_delete;
  });
}

function onDeleteOptions(relation: RelationSpec) {
  const values = relation.strength === "master_detail" ? ["restrict", "cascade"] : ["restrict", "set_null"];
  if (relation.target && relation.target === entity.value?.name) values.push("reparent");
  if (relation.on_delete && !values.includes(relation.on_delete)) values.push(relation.on_delete);
  return values.map((value) => ({ value, label: value }));
}

async function remove(index: number): Promise<void> {
  const relation = relations.value[index];
  if (!relation || !entity.value) return;
  const accepted = await confirm({
    title: t("relation.deleteConfirm", { name: relation.name }),
    message: t("common.confirmDelete"),
    confirmLabel: t("common.delete"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("relation.deleteConfirm", { name: relation.name }), (draft) => {
    removeReciprocalReferences(draft, entity.value?.name ?? "", relation.target);
    removeRelation(draft, entity.value?.name ?? "", relation.name);
  });
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('entity', 'relations')" :aria-labelledby="tabId('entity', 'relations')" tabindex="0">
    <SectionCard :title="t('relation.title')" :hint="t('relation.nameHint')">
      <template #actions>
        <button class="button button-primary button-compact" type="button" data-testid="relation-add" @click="add">＋ {{ t("relation.add") }}</button>
      </template>
      <EmptyState v-if="!relations.length" :title="t('relation.empty')" />
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t("relation.name") }}</th>
              <th>{{ t("relation.target") }}</th>
              <th>{{ t("relation.strength") }}</th>
              <th>{{ t("relation.onDelete") }}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr v-for="(relation, index) in relations" :key="index" :data-testid="`relation-row-${index}`">
              <td>
                <UiField :error="issueAt(index, '.name')">
                  <TextInput :model-value="relation.name" @update:model-value="rename(index, $event)" />
                </UiField>
              </td>
              <td>
                <UiField :error="issueAt(index, '.target')">
                  <SelectInput
                    :model-value="relation.target"
                    :options="entities"
                    :placeholder="t('field.noTarget')"
                    @update:model-value="setTarget(index, $event)"
                  />
                </UiField>
              </td>
              <td>
                <UiField :error="issueAt(index, '.strength')">
                  <SelectInput
                    :model-value="relation.strength ?? 'lookup'"
                    :options="[
                      { value: 'lookup', label: 'lookup' },
                      { value: 'master_detail', label: 'master_detail', disabled: !masterDetailAvailable },
                    ]"
                    @update:model-value="setStrength(index, $event)"
                  />
                </UiField>
                <p v-if="!masterDetailAvailable" class="field-help">{{ t("relation.masterDetailNeedsPattern") }}</p>
              </td>
              <td>
                <UiField :error="issueAt(index, '.on_delete')">
                  <SelectInput
                    :model-value="relation.on_delete ?? ''"
                    :options="onDeleteOptions(relation)"
                    :placeholder="t('common.none')"
                    @update:model-value="patchRelation(index, (target) => (target.on_delete = $event))"
                  />
                </UiField>
              </td>
              <td class="row-actions">
                <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </SectionCard>
  </section>
</template>
