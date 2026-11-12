<script setup lang="ts">
defineProps<{
  tabs: Array<{ id: string; label: string; badge?: string | number }>;
  active: string;
}>();
const emit = defineEmits<{ (event: "select", id: string): void }>();
</script>

<template>
  <div class="tabs-bar" role="tablist">
    <button
      v-for="tab in tabs"
      :key="tab.id"
      type="button"
      role="tab"
      :aria-selected="active === tab.id"
      :class="{ active: active === tab.id }"
      :data-testid="`tab-${tab.id}`"
      @click="emit('select', tab.id)"
    >
      {{ tab.label }}
      <span v-if="tab.badge !== undefined && tab.badge !== ''" class="tab-badge">{{ tab.badge }}</span>
    </button>
  </div>
</template>
