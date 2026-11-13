<script setup lang="ts">
import { useToasts } from "../composables/useToasts";
import { t } from "../i18n";

const { toasts, remove, pause, resume } = useToasts();
</script>

<template>
  <div class="toast-stack" aria-live="polite" aria-atomic="false">
    <div
      v-for="toast in toasts"
      :key="toast.id"
      class="toast"
      :class="`toast-${toast.tone}`"
      role="status"
      @mouseenter="pause(toast.id)"
      @mouseleave="resume(toast.id)"
      @focusin="pause(toast.id)"
      @focusout="resume(toast.id)"
    >
      <span class="toast-dot" aria-hidden="true"></span>
      <span class="toast-message">{{ toast.message }}</span>
      <button class="icon-button" type="button" :aria-label="t('toast.dismiss', { message: toast.message })" @click="remove(toast.id)">×</button>
    </div>
  </div>
</template>
