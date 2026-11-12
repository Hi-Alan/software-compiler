<script setup lang="ts">
import type { ClientIssue } from "../../model/validate";

withDefaults(defineProps<{ issues: ClientIssue[]; compact?: boolean }>(), { compact: false });
const emit = defineEmits<{ (event: "select", issue: ClientIssue): void }>();
</script>

<template>
  <ul v-if="issues.length" class="issue-list" :class="{ compact }">
    <li v-for="issue in issues" :key="issue.id">
      <button type="button" class="issue-item" @click="emit('select', issue)">
        <span class="issue-dot" :class="`issue-${issue.severity}`" aria-hidden="true">●</span>
        <span>{{ issue.message }}</span>
      </button>
    </li>
  </ul>
</template>
