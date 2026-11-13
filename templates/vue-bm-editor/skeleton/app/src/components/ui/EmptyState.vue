<script setup lang="ts">
/**
 * The one empty state. Every scene uses this instead of hand-rolling
 * `state-card empty-state`, so the illustration, heading level and action area
 * cannot drift between pages. `compact` is the in-pane variant used inside
 * cards, lists and the command palette.
 */
withDefaults(defineProps<{ title: string; hint?: string; icon?: string; compact?: boolean }>(), {
  hint: "",
  icon: "◇",
  compact: false,
});
</script>

<template>
  <div class="state-card empty-state" :class="{ 'compact-empty': compact }">
    <div v-if="icon" class="empty-illustration" aria-hidden="true">{{ icon }}</div>
    <h3>{{ title }}</h3>
    <p v-if="hint">{{ hint }}</p>
    <slot />
  </div>
</template>
