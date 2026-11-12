<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string;
    help?: string;
    error?: string;
    required?: boolean;
    inline?: boolean;
    testid?: string;
  }>(),
  { label: "", help: "", error: "", required: false, inline: false, testid: "" },
);
</script>

<template>
  <div class="ui-field" :class="{ 'ui-field-inline': inline }" :data-testid="testid || undefined">
    <label v-if="label" class="field-label">
      {{ label }}<span v-if="required" class="required-mark">*</span>
    </label>
    <slot />
    <p v-if="error" class="field-error" role="alert">{{ error }}</p>
    <p v-else-if="help" class="field-help">{{ help }}</p>
  </div>
</template>
