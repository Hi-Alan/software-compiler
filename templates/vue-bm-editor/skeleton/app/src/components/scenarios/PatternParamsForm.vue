<script setup lang="ts">
import type { JsonValue, PatternParamField } from "../../types/editor";
import { t } from "../../i18n";
import { cloneJson, emptyish } from "../../scenarios/params";
import ParamControl from "./ParamControl.vue";

const props = defineProps<{
  schema: Record<string, PatternParamField>;
  params: Record<string, JsonValue>;
  entityIndex: number;
}>();
const emit = defineEmits<{ (event: "update:params", value: Record<string, JsonValue>): void }>();

function update(key: string, value: JsonValue): void {
  emit("update:params", { ...cloneJson(props.params), [key]: value });
}

function missing(schema: PatternParamField, value: JsonValue | undefined): boolean {
  return Boolean(schema.required) && emptyish(value);
}
</script>

<template>
  <div class="pattern-params-form">
    <div v-for="[key, field] in Object.entries(schema)" :key="key" class="param-field" :data-testid="`param-${key}`">
      <label class="field-label">
        {{ key }}<span v-if="field.required" class="required-mark">*</span>
      </label>
      <ParamControl
        :schema="field"
        :model-value="params[key]"
        :entity-index="entityIndex"
        @update:model-value="update(key, $event)"
      />
      <!-- Pattern param descriptions are compiler truth from the registry and are written in English. lang="en" makes a screen reader switch voice instead of reading them with the Chinese one. -->
      <p v-if="field.description" class="field-help" lang="en">{{ field.description }}</p>
      <p v-if="missing(field, params[key])" class="field-error">{{ t("pattern.paramRequired") }}</p>
    </div>
  </div>
</template>
