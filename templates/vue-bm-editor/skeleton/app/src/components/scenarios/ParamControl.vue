<script setup lang="ts">
import { computed, ref } from "vue";
import type { JsonValue, PatternParamField } from "../../types/editor";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { cloneJson, entitiesOf, fieldNames, isRecord, relationNames } from "../../model/access";
import { defaultParamValue } from "../../model/defaults";
import TextInput from "../ui/TextInput.vue";
import NumberInput from "../ui/NumberInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import ToggleSwitch from "../ui/ToggleSwitch.vue";
import TagListInput from "../ui/TagListInput.vue";

const props = defineProps<{
  schema?: PatternParamField | null;
  modelValue?: JsonValue;
  entityIndex: number;
  label?: string;
}>();

const emit = defineEmits<{ (event: "update:modelValue", value: JsonValue): void }>();
const editor = useEditorState();
const docs = editor.documents;
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const newKey = ref("");

const currentValue = computed<JsonValue | undefined>(() =>
  props.modelValue === undefined ? (props.schema?.default as JsonValue | undefined) : props.modelValue,
);

const type = computed(() => {
  const declared = props.schema?.type;
  if (declared) return declared;
  const value = currentValue.value;
  if (Array.isArray(value)) return "list";
  if (isRecord(value)) return "object";
  if (typeof value === "number") return "integer";
  if (typeof value === "boolean") return "boolean";
  return "string";
});

const fields = computed<Record<string, PatternParamField>>(() => {
  if (isRecord(props.schema?.fields)) return props.schema.fields;
  if (isRecord(props.schema?.properties)) return props.schema.properties;
  if (isRecord(currentValue.value)) {
    const inferred: Record<string, PatternParamField> = {};
    for (const [key, value] of Object.entries(currentValue.value)) inferred[key] = inferSchema(value);
    return inferred;
  }
  return {};
});

function inferSchema(value: unknown): PatternParamField {
  if (Array.isArray(value)) return { type: "list" };
  if (isRecord(value)) return { type: "object" };
  if (typeof value === "boolean") return { type: "boolean" };
  if (typeof value === "number") return { type: "integer" };
  return { type: "string" };
}

const requiredFields = computed(() => new Set(props.schema?.required_fields ?? []));
const listValues = computed<JsonValue[]>(() => (Array.isArray(currentValue.value) ? currentValue.value : []));
const objectValue = computed<Record<string, JsonValue>>(() => (isRecord(currentValue.value) ? (currentValue.value as Record<string, JsonValue>) : {}));
const mapEntries = computed(() => Object.entries(objectValue.value));
const selectOptions = computed(() => {
  switch (type.value) {
    case "field_name":
      return fieldNames(entity.value).map((value) => ({ value, label: value }));
    case "entity_name":
      return (docs.value.bir.entities ?? []).map((item) => ({ value: item.name, label: item.label ? `${item.label} (${item.name})` : item.name }));
    case "relation_name":
      return relationNames(entity.value).map((value) => ({ value, label: value }));
    case "enum":
      return (props.schema?.values ?? []).map((value) => ({ value, label: value }));
    default:
      return [];
  }
});
const supportsSelect = computed(() => ["field_name", "entity_name", "relation_name", "enum"].includes(type.value));
const isObjectList = computed(() => type.value === "list" && Boolean(props.schema?.item));
const isStringList = computed(() => type.value === "list" && !props.schema?.item);
const allowsExtraKeys = computed(
  () =>
    type.value === "map" ||
    (type.value === "object" && !isRecord(props.schema?.fields) && !isRecord(props.schema?.properties)),
);

function update(value: JsonValue): void {
  emit("update:modelValue", value);
}

function setKey(key: string, value: JsonValue): void {
  update({ ...cloneJson(objectValue.value), [key]: value });
}

function removeKey(key: string): void {
  const next = cloneJson(objectValue.value);
  delete next[key];
  update(next);
}

function addKey(): void {
  const key = newKey.value.trim();
  if (!key || key in objectValue.value) return;
  const value = props.schema?.value ? defaultParamValue(props.schema.value, docs.value, entity.value) ?? "" : "";
  setKey(key, value);
  newKey.value = "";
}

function addListItem(): void {
  const itemSchema = props.schema?.item ?? { type: "string" };
  const value = defaultParamValue(itemSchema, docs.value, entity.value) ?? "";
  update([...listValues.value, value]);
}

function setListItem(index: number, value: JsonValue): void {
  const next = [...listValues.value];
  next[index] = value;
  update(next);
}

function removeListItem(index: number): void {
  update(listValues.value.filter((_, itemIndex) => itemIndex !== index));
}

function setStringList(values: string[]): void {
  update(values);
}

function listStrings(): string[] {
  return listValues.value.filter((item): item is string => typeof item === "string");
}
</script>

<template>
  <div class="param-control" :class="`param-${type}`">
    <template v-if="type === 'boolean'">
      <ToggleSwitch :model-value="currentValue === true" :label="label" @update:model-value="update($event)" />
    </template>
    <template v-else-if="type === 'integer' || type === 'number'">
      <NumberInput :model-value="typeof currentValue === 'number' ? currentValue : null" @update:model-value="update($event)" />
    </template>
    <template v-else-if="supportsSelect">
      <SelectInput
        :model-value="currentValue == null ? '' : String(currentValue)"
        :options="selectOptions"
        :placeholder="t('common.none')"
        @update:model-value="update($event)"
      />
    </template>
    <template v-else-if="isStringList">
      <TagListInput :model-value="listStrings()" :add-label="t('common.add')" @update:model-value="setStringList" />
      <p v-if="!listStrings().length" class="muted small">{{ t("pattern.paramEmpty") }}</p>
    </template>
    <template v-else-if="isObjectList">
      <div class="param-object-list">
        <article v-for="(item, index) in listValues" :key="index" class="param-object-card">
          <header class="param-object-head">
            <span class="eyebrow">#{{ index + 1 }}</span>
            <button class="icon-button" type="button" :aria-label="t('common.remove')" @click="removeListItem(index)">×</button>
          </header>
          <ParamControl
            :schema="schema?.item ?? null"
            :model-value="item"
            :entity-index="entityIndex"
            @update:model-value="setListItem(index, $event)"
          />
        </article>
        <button class="button button-ghost button-compact" type="button" @click="addListItem">＋ {{ t("pattern.addItem") }}</button>
      </div>
    </template>
    <template v-else-if="type === 'map' || type === 'object'">
      <div class="param-object">
        <div v-for="[key, value] in Object.entries(fields)" :key="key" class="param-field">
          <label class="field-label">
            {{ key }}<span v-if="requiredFields.has(key)" class="required-mark">*</span>
          </label>
          <ParamControl
            :schema="value"
            :model-value="objectValue[key]"
            :entity-index="entityIndex"
            @update:model-value="setKey(key, $event)"
          />
          <p v-if="value.description" class="field-help">{{ value.description }}</p>
        </div>
        <div v-if="allowsExtraKeys" class="param-map-rows">
          <div v-for="[key, value] in mapEntries.filter(([key]) => !(key in fields))" :key="key" class="param-map-row">
            <span class="badge">{{ key }}</span>
            <ParamControl
              :schema="schema?.value ?? inferSchema(value)"
              :model-value="value"
              :entity-index="entityIndex"
              @update:model-value="setKey(key, $event)"
            />
            <button class="icon-button" type="button" :aria-label="t('common.remove')" @click="removeKey(key)">×</button>
          </div>
          <div class="param-map-add">
            <TextInput v-model="newKey" :placeholder="t('pattern.paramKey')" />
            <button class="button button-ghost button-compact" type="button" @click="addKey">＋ {{ t("pattern.addKey") }}</button>
          </div>
        </div>
      </div>
    </template>
    <template v-else>
      <TextInput :model-value="currentValue == null ? '' : String(currentValue)" @update:model-value="update($event)" />
    </template>
  </div>
</template>
