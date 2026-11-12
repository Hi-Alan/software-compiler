<script setup lang="ts">
withDefaults(defineProps<{ modelValue: boolean | null | undefined; disabled?: boolean; label?: string; testid?: string }>(), {
  disabled: false,
  label: "",
  testid: "",
});
const emit = defineEmits<{ (event: "update:modelValue", value: boolean): void }>();
</script>

<template>
  <label class="toggle-switch">
    <input
      type="checkbox"
      :checked="modelValue === true"
      :disabled="disabled"
      :aria-label="label || undefined"
      :data-testid="testid || undefined"
      @change="emit('update:modelValue', ($event.target as HTMLInputElement).checked)"
    />
    <span v-if="label" class="toggle-label">{{ label }}</span>
  </label>
</template>
