<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, fieldsOf, hasPattern } from "../../model/access";
import { renameField, setFieldType } from "../../model/operations";
import type { FieldSpec } from "../../model/types";
import { entityOptions, fieldTypeOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import NumberInput from "../ui/NumberInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import ToggleSwitch from "../ui/ToggleSwitch.vue";
import TagListInput from "../ui/TagListInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ entityIndex: number; fieldIndex: number }>();
const editor = useEditorState();
const docs = editor.documents;
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const field = computed<FieldSpec | undefined>(() => fieldsOf(entity.value)[props.fieldIndex]);
const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entity.value?.name));
const version = computed(() => String(docs.value.bir.version ?? ""));
const typeOptions = computed(() => fieldTypeOptions(editor.metamodel.value, version.value));
const entities = computed(() => entityOptions(docs.value));
const localeOptions = computed(() => {
  const appLocales = Array.isArray(docs.value.bir.locales) ? (docs.value.bir.locales as string[]) : [];
  const fieldLocales = Array.isArray(field.value?.locales) ? (field.value.locales as string[]) : [];
  return [...new Set([...fieldLocales, ...appLocales])].map((value) => ({ value, label: value }));
});
const strengthOptions = computed(() => {
  const available = hasPattern(entity.value, "master-detail");
  return [
    { value: "lookup", label: "lookup" },
    { value: "master_detail", label: "master_detail", disabled: !available },
  ];
});
const onDeleteOptions = computed(() => {
  const strength = field.value?.strength === "master_detail" ? "master_detail" : "lookup";
  const values = strength === "master_detail" ? ["restrict", "cascade"] : ["restrict", "set_null"];
  if (field.value?.target && field.value.target === entity.value?.name) values.push("reparent");
  const current = field.value?.on_delete;
  if (current && !values.includes(current)) values.push(current);
  return values.map((value) => ({ value, label: value }));
});
const revealOptions = computed(() =>
  fieldsOf(entity.value)
    .filter((item) => item.name !== field.value?.name)
    .map((item) => ({ value: item.name, label: item.label ? `${item.label} (${item.name})` : item.name })),
);

function issue(suffix = ""): string {
  const prefix = `entities[${props.entityIndex}].fields[${props.fieldIndex}]`;
  return errors.value.find((item) => item.path === `${prefix}${suffix}`)?.message ?? "";
}

function mutateField(label: string, recipe: (target: FieldSpec) => void): void {
  editor.mutate(label, (draft) => {
    const target = draft.bir.entities?.[props.entityIndex]?.fields?.[props.fieldIndex];
    if (target) recipe(target);
  });
}

function setName(raw: string): void {
  const current = field.value;
  // Identifiers hold no spaces, so trimming turns a whitespace-only entry into the
  // required-field error instead of a misleading "bad identifier" one.
  const next = raw.trim();
  if (!current || next === current.name) return;
  editor.mutate(t("field.name"), (draft) => {
    const host = draft.bir.entities?.[props.entityIndex];
    if (host) renameField(draft, host.name, current.name, next, props.fieldIndex);
  });
}

function setType(next: string): void {
  if (!next) return;
  mutateField(t("field.type"), (target) => setFieldType(target, next));
}

function setRequired(next: boolean): void {
  mutateField(t("field.required"), (target) => {
    target.required = next;
    if (next) target.sensitive = false;
  });
}

function setWriteOnly(next: boolean): void {
  mutateField(t("field.writeOnly"), (target) => {
    target.write_only = next;
    if (next) target.sensitive = false;
  });
}

function setSensitive(next: boolean): void {
  mutateField(t("field.sensitive"), (target) => {
    target.sensitive = next;
    if (next) {
      target.write_only = false;
      target.required = false;
    }
  });
}

function setComputed(next: string): void {
  mutateField(t("field.computed"), (target) => {
    target.computed = next;
    if (next.trim()) target.editable = false;
    else delete target.editable;
  });
}

function setEditable(next: boolean): void {
  mutateField(t("field.editable"), (target) => {
    target.editable = next;
  });
}

function setStrength(next: string): void {
  mutateField(t("field.strength"), (target) => {
    target.strength = next || "lookup";
    const allowed = next === "master_detail" ? ["restrict", "cascade"] : ["restrict", "set_null"];
    if (target.on_delete && !allowed.includes(target.on_delete)) delete target.on_delete;
  });
}

function setTarget(next: string): void {
  mutateField(t("field.target"), (target) => {
    target.target = next;
    if (target.on_delete === "reparent" && next !== entity.value?.name) delete target.on_delete;
  });
}

function setLocales(next: string[]): void {
  mutateField(t("field.locales"), (target) => {
    if (next.length === 0) delete target.locales;
    else target.locales = next;
  });
}

function setEnumValues(next: string[]): void {
  mutateField(t("field.enumValues"), (target) => {
    target.values = next;
  });
}
</script>

<template>
  <div v-if="field" class="field-form">
    <SectionCard :title="t('field.title')" :eyebrow="entity?.label || entity?.name">
      <div class="form-grid two-column">
        <UiField :label="t('field.name')" :help="t('field.nameHint')" :error="issue('.name')" required>
          <TextInput :model-value="field.name" testid="field-name" @update:model-value="setName" />
        </UiField>
        <UiField :label="t('field.label')" :error="issue('.label')">
          <TextInput :model-value="field.label" testid="field-label" @update:model-value="mutateField(t('field.label'), (target) => (target.label = $event))" />
        </UiField>
        <UiField :label="t('field.type')" :error="issue('.type')" required>
          <SelectInput :model-value="field.type" :options="typeOptions" testid="field-type" @update:model-value="setType" />
        </UiField>
        <div class="toggle-row">
          <ToggleSwitch :model-value="field.required" :label="t('field.required')" testid="field-required" @update:model-value="setRequired" />
          <ToggleSwitch :model-value="field.unique" :label="t('field.unique')" @update:model-value="mutateField(t('field.unique'), (target) => (target.unique = $event))" />
          <ToggleSwitch :model-value="field.write_only" :label="t('field.writeOnly')" @update:model-value="setWriteOnly" />
          <ToggleSwitch :model-value="field.sensitive" :label="t('field.sensitive')" @update:model-value="setSensitive" />
        </div>
      </div>
      <p class="field-help">{{ t("field.visibilityHint") }}</p>
    </SectionCard>

    <SectionCard
      v-if="['enum', 'reference', 'decimal', 'money', 'quantity', 'localized_string'].includes(field.type)"
      :title="t('field.params')"
      :eyebrow="field.type"
    >
      <div class="form-grid two-column">
        <template v-if="field.type === 'enum'">
          <UiField :label="t('field.enumValues')" :help="t('field.enumHint')" :error="issue('.values')">
            <TagListInput :model-value="field.values" :add-label="t('common.add')" @update:model-value="setEnumValues" />
          </UiField>
        </template>
        <template v-if="field.type === 'reference'">
          <UiField :label="t('field.target')" :error="issue('.target')" required>
            <SelectInput :model-value="field.target" :options="entities" :placeholder="t('field.noTarget')" @update:model-value="setTarget" />
          </UiField>
          <UiField :label="t('field.strength')" :error="issue('.strength')">
            <SelectInput :model-value="field.strength ?? 'lookup'" :options="strengthOptions" @update:model-value="setStrength" />
          </UiField>
          <UiField :label="t('field.onDelete')" :error="issue('.on_delete')">
            <SelectInput
              :model-value="field.on_delete ?? ''"
              :options="onDeleteOptions"
              :placeholder="t('common.none')"
              @update:model-value="mutateField(t('field.onDelete'), (target) => (target.on_delete = $event))"
            />
          </UiField>
          <UiField :label="t('field.revealField')" :error="issue('.reveal_field')">
            <SelectInput
              :model-value="field.reveal_field ?? ''"
              :options="revealOptions"
              :placeholder="t('common.none')"
              @update:model-value="mutateField(t('field.revealField'), (target) => (target.reveal_field = $event))"
            />
          </UiField>
          <p class="field-help">{{ t("relation.masterDetailNeedsPattern") }}</p>
        </template>
        <template v-if="field.type === 'money'">
          <UiField :label="t('field.currency')" :error="issue('.currency')" required>
            <TextInput :model-value="field.currency" placeholder="CNY" @update:model-value="mutateField(t('field.currency'), (target) => (target.currency = $event))" />
          </UiField>
        </template>
        <template v-if="field.type === 'quantity'">
          <UiField :label="t('field.unit')" :error="issue('.unit')" required>
            <TextInput :model-value="field.unit" placeholder="ea" @update:model-value="mutateField(t('field.unit'), (target) => (target.unit = $event))" />
          </UiField>
        </template>
        <template v-if="['decimal', 'money', 'quantity'].includes(field.type)">
          <UiField :label="t('field.scale')" :error="issue('.scale')">
            <NumberInput :model-value="field.scale" :min="0" :max="8" @update:model-value="mutateField(t('field.scale'), (target) => (target.scale = $event))" />
          </UiField>
        </template>
        <template v-if="field.type === 'localized_string'">
          <UiField :label="t('field.locales')" :help="t('field.localesHint')" :error="issue('.locales')">
            <TagListInput :model-value="field.locales" :add-label="t('common.add')" @update:model-value="setLocales" />
          </UiField>
          <UiField :label="t('field.fallback')" :error="issue('.fallback')">
            <SelectInput
              :model-value="field.fallback ?? ''"
              :options="localeOptions"
              :placeholder="t('common.none')"
              @update:model-value="mutateField(t('field.fallback'), (target) => (target.fallback = $event))"
            />
          </UiField>
        </template>
      </div>
    </SectionCard>

    <SectionCard :title="t('field.advanced')">
      <div class="form-grid two-column">
        <UiField :label="t('field.computed')" :help="t('field.computedHint')" :error="issue('.computed')">
          <TextInput :model-value="field.computed" placeholder="expression" @update:model-value="setComputed" />
        </UiField>
        <UiField v-if="field.computed" :label="t('field.editable')" :help="t('field.computedHint')">
          <ToggleSwitch :model-value="field.editable" @update:model-value="setEditable" />
        </UiField>
      </div>
    </SectionCard>
  </div>
  <EmptyState v-else :title="t('field.select')" />
</template>
