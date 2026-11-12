<script setup lang="ts">
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useToasts } from "../../composables/useToasts";
import type { ClientIssue } from "../../model/validate";
import DiagnosticPanel from "../DiagnosticPanel.vue";

const emit = defineEmits<{ (event: "select-issue", issue: ClientIssue): void; (event: "jump", location: string, doc?: string): void }>();
const editor = useEditorState();
const toasts = useToasts();

async function refresh(): Promise<void> {
  try {
    await editor.refreshDiagnostics();
    toasts.success(t("workspace.reloaded"));
  } catch {
    toasts.error(t("workspace.reloadFailed"));
  }
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.inspector") }}</p>
        <h1>{{ t("diagnostics.title") }}</h1>
        <p class="muted">{{ t("diagnostics.client") }} · {{ t("diagnostics.compiler") }}</p>
      </div>
    </header>
    <div class="panel diagnostics-full">
      <DiagnosticPanel
        :diagnostics="editor.diagnostics.value"
        :completeness="editor.completeness.value"
        :issues="editor.issues.value"
        :loading="editor.loading.value"
        @refresh="refresh"
        @select-client="emit('select-issue', $event)"
        @jump="(location: string, doc?: string) => emit('jump', location, doc)"
      />
    </div>
  </div>
</template>
