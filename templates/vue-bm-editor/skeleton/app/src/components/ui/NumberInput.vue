<script setup lang="ts">
import { ref, watch } from "vue";

const props = withDefaults(
  defineProps<{
    modelValue: number | null | undefined;
    min?: number;
    max?: number;
    step?: number;
    placeholder?: string;
    disabled?: boolean;
    testid?: string;
  }>(),
  { min: -1000000, max: 1000000, step: 1, placeholder: "", disabled: false, testid: "" },
);
const emit = defineEmits<{ (event: "update:modelValue", value: number | null): void }>();
const local = ref(props.modelValue == null ? "" : String(props.modelValue));

watch(
  () => props.modelValue,
  (value) => {
    if (local.value !== String(value ?? "")) local.value = value == null ? "" : String(value);
  },
);

function commit(): void {
  const raw = local.value.trim();
  if (!raw) {
    if (props.modelValue != null) emit("update:modelValue", null);
    return;
  }
  const parsed = Number(raw);
  if (!Number.isFinite(parsed)) {
    local.value = props.modelValue == null ? "" : String(props.modelValue);
    return;
  }
  const clamped = Math.min(props.max, Math.max(props.min, parsed));
  if (clamped !== props.modelValue) emit("update:modelValue", clamped);
}
</script>

<template>
  <input
    v-model="local"
    class="text-input number-input"
    type="number"
    :min="min"
    :max="max"
    :step="step"
    :placeholder="placeholder"
    :disabled="disabled"
    :data-testid="testid || undefined"
    @change="commit"
    @blur="commit"
  />
</template>
