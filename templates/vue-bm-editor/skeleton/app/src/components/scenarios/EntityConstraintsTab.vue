<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { entitiesOf, constraintsOf, fieldNames } from "../../model/access";
import { newConstraint } from "../../model/defaults";
import type { Constraint } from "../../model/types";
import { operatorOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import TagListInput from "../ui/TagListInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";

const props = defineProps<{ entityIndex: number }>();
const editor = useEditorState();
const { confirm } = useDialog();
const docs = editor.documents;
const selected = ref(0);
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const constraints = computed(() => constraintsOf(entity.value));
const current = computed(() => constraints.value[selected.value]);
const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entity.value?.name && issue.tab === "constraints"));
const fields = computed(() => fieldNames(entity.value));
const version = computed(() => String(docs.value.bir.version ?? ""));
const gated = computed(() => version.value === "0.1");

watch(
  () => constraints.value.length,
  (length) => {
    if (length === 0) selected.value = 0;
    else if (selected.value >= length) selected.value = length - 1;
  },
);

const kindOptions = computed(() => [
  { value: "validation", label: t("constraint.kind.validation") },
  { value: "invariant", label: t("constraint.kind.invariant") },
  { value: "precondition", label: t("constraint.kind.precondition") },
]);

const usesPredicate = computed(() => Boolean(current.value?.require));

function issueAt(suffix: string): string {
  return errors.value.find((issue) => issue.path === `entities[${props.entityIndex}].constraints[${selected.value}]${suffix}`)?.message ?? "";
}

function add(): void {
  const index = constraints.value.length;
  editor.mutate(t("constraint.add"), (draft) => {
    const host = draft.bir.entities?.[props.entityIndex];
    if (!host) return;
    if (!Array.isArray(host.constraints)) host.constraints = [];
    host.constraints.push(newConstraint(host));
  });
  selected.value = index;
}

function patch(recipe: (constraint: Constraint) => void): void {
  editor.mutate(t("constraint.title"), (draft) => {
    const constraint = draft.bir.entities?.[props.entityIndex]?.constraints?.[selected.value];
    if (constraint) recipe(constraint);
  });
}

function setKind(value: string): void {
  patch((constraint) => {
    constraint.kind = value;
    if (value !== "validation") delete constraint.target;
    if (value !== "precondition") delete constraint.require;
    if (value === "invariant") delete constraint.on;
    if (value === "precondition" && !constraint.require && !constraint.expression) constraint.expression = "true";
  });
}

function setMode(mode: "expression" | "predicate"): void {
  patch((constraint) => {
    if (mode === "predicate") {
      constraint.require = { field: fields.value[0] ?? "", op: "is_not_empty", values: [] };
      delete constraint.expression;
    } else {
      constraint.expression = constraint.expression || "true";
      delete constraint.require;
    }
  });
}

function setRequireField(field: string): void {
  patch((constraint) => {
    if (!constraint.require) constraint.require = { field: "", op: "is_not_empty" };
    constraint.require.field = field;
  });
}

function setRequireOp(op: string): void {
  patch((constraint) => {
    if (!constraint.require) constraint.require = { field: fields.value[0] ?? "", op: "is_not_empty" };
    constraint.require.op = op;
  });
}

function setRequireValues(values: string[]): void {
  patch((constraint) => {
    if (!constraint.require) constraint.require = { field: fields.value[0] ?? "", op: "is_not_empty" };
    constraint.require.values = values;
  });
}

async function remove(index: number): Promise<void> {
  const constraint = constraints.value[index];
  if (!constraint) return;
  const accepted = await confirm({
    title: t("constraint.deleteConfirm", { name: constraint.name || constraint.kind }),
    message: t("common.confirmDelete"),
    confirmLabel: t("common.delete"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("constraint.deleteConfirm", { name: constraint.name || constraint.kind }), (draft) => {
    draft.bir.entities?.[props.entityIndex]?.constraints?.splice(index, 1);
  });
  if (selected.value >= constraints.value.length) selected.value = Math.max(0, constraints.value.length - 1);
}

function selectedErrors() {
  const prefix = `entities[${props.entityIndex}].constraints[${selected.value}]`;
  return errors.value.filter((issue) => issue.path.startsWith(prefix));
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('entity', 'constraints')" :aria-labelledby="tabId('entity', 'constraints')" tabindex="0">
    <div v-if="gated" class="gate-card">
      <div><strong>{{ t("constraint.gate") }}</strong></div>
    </div>
    <div v-else class="master-detail">
      <aside class="master-list">
        <header class="master-list-head">
          <span class="eyebrow">{{ t("constraint.title") }}</span>
          <button class="button button-primary button-compact" type="button" data-testid="constraint-add" @click="add">＋ {{ t("constraint.add") }}</button>
        </header>
        <div v-if="!constraints.length" class="muted small">{{ t("constraint.empty") }}</div>
        <div
          v-for="(constraint, index) in constraints"
          :key="index"
          class="master-item"
          :class="{ active: index === selected }"
          role="button"
          tabindex="0"
          :data-testid="`constraint-item-${index}`"
          @click="selected = index"
          @keydown.enter="selected = index"
        >
          <strong>{{ constraint.name || constraint.kind }}</strong>
          <small>{{ constraint.kind }}<span v-if="constraint.target"> · {{ constraint.target }}</span></small>
          <span class="row-actions" @click.stop>
            <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
          </span>
        </div>
      </aside>

      <section v-if="current" class="master-panel">
        <SectionCard :title="t('constraint.title')">
          <div class="form-grid two-column">
            <UiField :label="t('constraint.name')">
              <TextInput :model-value="current.name" @update:model-value="patch((item) => (item.name = $event))" />
            </UiField>
            <UiField :label="t('constraint.kind')" :error="issueAt('.kind')" required>
              <SelectInput :model-value="current.kind" :options="kindOptions" @update:model-value="setKind" />
            </UiField>
            <UiField v-if="current.kind === 'validation'" :label="t('constraint.target')" :help="t('constraint.validationTargetHint')" :error="issueAt('.target')" required>
              <SelectInput :model-value="current.target" :options="fields.map((field) => ({ value: field, label: field }))" @update:model-value="patch((item) => (item.target = $event))" />
            </UiField>
            <UiField :label="t('constraint.message')" :error="issueAt('.message')" required>
              <TextInput :model-value="current.message" @update:model-value="patch((item) => (item.message = $event))" />
            </UiField>
          </div>

          <div v-if="current.kind !== 'invariant'" class="constraint-on">
            <UiField :label="t('constraint.on')" :help="t('constraint.predicateHint')">
              <TagListInput :model-value="current.on" :add-label="t('common.add')" @update:model-value="patch((item) => (item.on = $event))" />
            </UiField>
          </div>

          <div v-if="current.kind === 'precondition'" class="precondition-editor">
            <div class="segmented">
              <button type="button" :class="{ active: usesPredicate }" @click="setMode('predicate')">{{ t("constraint.require") }}</button>
              <button type="button" :class="{ active: !usesPredicate }" @click="setMode('expression')">{{ t("constraint.expression") }}</button>
            </div>
            <template v-if="usesPredicate">
              <div class="form-grid two-column">
                <UiField :label="t('interact.field')">
                  <SelectInput :model-value="current.require?.field" :options="fields.map((field) => ({ value: field, label: field }))" @update:model-value="setRequireField" />
                </UiField>
                <UiField :label="t('constraint.op')">
                  <SelectInput :model-value="current.require?.op" :options="operatorOptions()" @update:model-value="setRequireOp" />
                </UiField>
                <UiField :label="t('constraint.values')">
                  <TagListInput :model-value="current.require?.values" :add-label="t('common.add')" @update:model-value="setRequireValues" />
                </UiField>
              </div>
            </template>
            <UiField v-else :label="t('constraint.expression')" :help="t('constraint.expressionHint')">
              <TextInput :model-value="current.expression" @update:model-value="patch((item) => (item.expression = $event))" />
            </UiField>
          </div>
          <UiField v-else-if="current.kind === 'validation'" :label="t('constraint.expression')" :help="t('constraint.expressionHint')">
            <TextInput :model-value="current.expression" @update:model-value="patch((item) => (item.expression = $event))" />
          </UiField>

          <div v-if="selectedErrors().length" class="issue-box">
            <p v-for="issue in selectedErrors()" :key="issue.id" class="field-error">{{ issue.message }}</p>
          </div>
        </SectionCard>
      </section>
    </div>
  </section>
</template>
