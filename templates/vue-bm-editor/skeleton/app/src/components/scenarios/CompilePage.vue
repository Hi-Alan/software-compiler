<script setup lang="ts">
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import ArtifactPreview from "../ArtifactPreview.vue";

const editor = useEditorState();

async function run(): Promise<void> {
  try {
    await editor.compile(true);
  } catch {
    // editorState surfaced the normalized error.
  }
}

function openPreview(): void {
  if (editor.compilePreview.value) window.open(editor.compilePreview.value, "_blank", "noopener");
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("compile.build") }}</p>
        <h1>{{ t("compile.title") }}</h1>
        <p class="muted">{{ t("overview.compileHint") }}</p>
      </div>
      <div class="scenario-actions">
        <button
          v-if="editor.compilePreview.value"
          class="button button-ghost button-compact"
          type="button"
          :title="t('compile.openPreviewHint')"
          data-testid="open-preview"
          @click="openPreview"
        >
          {{ t("compile.openPreview") }}
        </button>
        <button
          class="button button-primary button-compact"
          type="button"
          :disabled="editor.compiling.value"
          :title="t('workspace.compileHint')"
          data-testid="compile-run"
          @click="run"
        >
          {{ editor.compiling.value ? t("workspace.compiling") : t("compile.run") }}
        </button>
      </div>
    </header>
    <section class="editor-pane compile-page">
      <ArtifactPreview
        :artifacts="editor.artifacts.value"
        :output="editor.compileOutput.value"
        :compiling="editor.compiling.value"
      />
    </section>
  </div>
</template>
