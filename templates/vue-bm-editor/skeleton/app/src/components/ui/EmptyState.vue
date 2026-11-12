<script setup lang="ts">
withDefaults(defineProps<{ title: string; hint?: string; icon?: string }>(), { hint: "", icon: "◇" });
</script>

<template>
  <div class="state-card empty-state">
    <div class="empty-illustration" aria-hidden="true">{{ icon }}</div>
    <h3>{{ title }}</h3>
    <p v-if="hint">{{ hint }}</p>
    <slot />
  </div>
</template>
