<script setup lang="ts">
import { ref, watch } from "vue";
import { useDebouncedCommit } from "../../composables/useDebouncedCommit";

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

const { schedule, flush } = useDebouncedCommit(commit);

/** Partial input such as "-" or "1e" must not be reverted under the cursor. */
function scheduleCommit(): void {
  const raw = local.value.trim();
  if (raw && !Number.isFinite(Number(raw))) return;
  schedule();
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
    @input="scheduleCommit"
    @change="flush"
    @blur="flush"
  />
</template>
