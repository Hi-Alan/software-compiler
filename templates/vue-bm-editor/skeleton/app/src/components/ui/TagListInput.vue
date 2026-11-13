<script setup lang="ts">
import { ref } from "vue";
import { t } from "../../i18n";

const props = withDefaults(
  defineProps<{
    modelValue: string[] | null | undefined;
    placeholder?: string;
    addLabel?: string;
    disabled?: boolean;
    testid?: string;
  }>(),
  { placeholder: "", addLabel: "+", disabled: false, testid: "" },
);
const emit = defineEmits<{ (event: "update:modelValue", value: string[]): void }>();
const draft = ref("");

function add(): void {
  const value = draft.value.trim();
  if (!value) return;
  const current = Array.isArray(props.modelValue) ? props.modelValue : [];
  if (current.includes(value)) {
    draft.value = "";
    return;
  }
  emit("update:modelValue", [...current, value]);
  draft.value = "";
}

function remove(value: string): void {
  const current = Array.isArray(props.modelValue) ? props.modelValue : [];
  emit("update:modelValue", current.filter((item) => item !== value));
}
</script>

<template>
  <div class="tag-list" :data-testid="testid || undefined">
    <span v-for="value in modelValue ?? []" :key="value" class="tag">
      {{ value }}
      <button v-if="!disabled" type="button" class="tag-remove" :aria-label="t('common.removeItem', { name: value })" @click="remove(value)">×</button>
    </span>
    <input
      v-if="!disabled"
      v-model="draft"
      class="text-input tag-input"
      :placeholder="placeholder"
      :aria-label="placeholder || 'add value'"
      @keydown.enter.prevent="add"
      @blur="add"
    />
    <button v-if="!disabled" class="button button-ghost button-compact" type="button" @click="add">{{ addLabel }}</button>
  </div>
</template>
