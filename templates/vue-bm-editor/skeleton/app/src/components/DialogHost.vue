<script setup lang="ts">
import { ref, watch } from "vue";
import { useDialog } from "../composables/useDialog";
import { useModalFocus } from "../composables/useModalFocus";
import { t } from "../i18n";

const { current, close } = useDialog();
const backdrop = ref<HTMLElement | null>(null);
const panel = ref<HTMLElement | null>(null);
const input = ref<HTMLInputElement | HTMLTextAreaElement | null>(null);
const value = ref("");
const error = ref("");

watch(current, (state) => {
  error.value = "";
  value.value = state?.kind === "prompt" ? state.request.value ?? "" : "";
});

const { onKeydown } = useModalFocus({
  active: () => Boolean(current.value),
  backdrop,
  panel,
  initial: () => input.value,
  onEscape: () => cancel(),
});

function accept() {
  const state = current.value;
  if (!state) return;
  if (state.kind === "prompt") {
    const trimmed = value.value.trim();
    if (!trimmed) {
      error.value = t("dialog.valueRequired");
      return;
    }
    close(trimmed);
    return;
  }
  close(true);
}

function cancel() {
  close(current.value?.kind === "prompt" ? null : false);
}
</script>

<template>
  <div v-if="current" ref="backdrop" class="dialog-backdrop" @click.self="cancel">
    <section
      ref="panel"
      class="dialog"
      role="dialog"
      aria-modal="true"
      tabindex="-1"
      :aria-label="current.request.title"
      @keydown="onKeydown"
    >
      <div class="dialog-heading">
        <h2>{{ current.request.title }}</h2>
        <button class="icon-button" type="button" :aria-label="t('common.close')" @click="cancel">×</button>
      </div>
      <p v-if="current.request.message" class="dialog-message">{{ current.request.message }}</p>
      <template v-if="current.kind === 'prompt'">
        <label class="field-label" :for="'dialog-input'">{{ current.request.inputLabel || t("dialog.defaultValue") }}</label>
        <textarea
          v-if="current.request.multiline"
          id="dialog-input"
          ref="input"
          v-model="value"
          class="text-input dialog-input"
          rows="4"
          :placeholder="current.request.placeholder"
        />
        <input
          v-else
          id="dialog-input"
          ref="input"
          v-model="value"
          class="text-input"
          :placeholder="current.request.placeholder"
          @keydown.enter.prevent="accept"
        />
        <p v-if="error" class="field-error" role="alert">{{ error }}</p>
      </template>
      <div class="dialog-actions">
        <button class="button button-ghost" type="button" @click="cancel">
          {{ current.request.cancelLabel || t("common.cancel") }}
        </button>
        <button
          class="button"
          :class="current.request.tone === 'danger' ? 'button-danger' : 'button-primary'"
          type="button"
          @click="accept"
        >
          {{ current.request.confirmLabel || t("common.confirm") }}
        </button>
      </div>
    </section>
  </div>
</template>