<script setup lang="ts">
import { useI18n } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";

const editor = useEditorState();
const { t } = useI18n();

async function save(): Promise<void> {
  await editor.save();
}
</script>

<template>
  <div v-if="editor.dirty.value || editor.errors.value.length > 0 || editor.backendIssues.value.length > 0" class="save-bar" data-testid="save-bar">
    <div class="save-bar-copy">
      <strong v-if="editor.dirty.value">{{ t("common.unsaved") }}</strong>
      <span v-if="editor.errors.value.length > 0" class="save-bar-error">
        {{ t("workspace.saveBlocked", { count: editor.errors.value.length }) }}
        <span class="save-bar-first">{{ editor.errors.value[0]?.message }}</span>
      </span>
      <span v-else-if="editor.backendIssues.value.length > 0" class="save-bar-error">
        {{ editor.backendIssues.value.length }} · {{ editor.backendIssues.value[0]?.message }}
      </span>
      <span v-else class="muted small">{{ t("savebar.hint") }}</span>
    </div>
    <div class="save-bar-actions">
      <button class="button button-ghost button-compact" type="button" :disabled="!editor.dirty.value || editor.saving.value" data-testid="discard" @click="editor.discard()">
        {{ t("common.discard") }}
      </button>
      <button class="button button-primary button-compact" type="button" :disabled="!editor.canSave.value || editor.saving.value" data-testid="save" @click="save">
        {{ editor.saving.value ? t("common.saving") : t("common.save") }}
      </button>
    </div>
  </div>
</template>
