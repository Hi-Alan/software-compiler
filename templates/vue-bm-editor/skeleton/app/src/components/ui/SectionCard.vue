<script setup lang="ts">
defineProps<{ title?: string; eyebrow?: string; hint?: string }>();
</script>

<template>
  <section class="section-card">
    <header v-if="title || eyebrow" class="section-head">
      <div>
        <p v-if="eyebrow" class="eyebrow">{{ eyebrow }}</p>
        <h2 v-if="title">{{ title }}</h2>
        <p v-if="hint" class="field-help">{{ hint }}</p>
      </div>
      <div class="section-actions"><slot name="actions" /></div>
    </header>
    <div class="section-body"><slot /></div>
  </section>
</template>
