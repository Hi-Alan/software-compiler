<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: string | number | null | undefined;
    options: Array<{ value: string; label: string; disabled?: boolean }>;
    placeholder?: string;
    disabled?: boolean;
    testid?: string;
  }>(),
  { placeholder: "", disabled: false, testid: "" },
);
const emit = defineEmits<{ (event: "update:modelValue", value: string): void }>();
</script>

<template>
  <select
    class="text-input"
    :value="modelValue == null ? '' : String(modelValue)"
    :disabled="disabled"
    :data-testid="testid || undefined"
    @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
  >
    <option v-if="placeholder" value="">{{ placeholder }}</option>
    <option v-for="option in options" :key="option.value" :value="option.value" :disabled="option.disabled">
      {{ option.label }}
    </option>
  </select>
</template>
