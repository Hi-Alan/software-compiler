<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { appOf, versionAtLeast } from "../../model/access";
import { ensureApp, syncAppName } from "../../model/operations";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import TagListInput from "../ui/TagListInput.vue";
import SectionCard from "../ui/SectionCard.vue";

const editor = useEditorState();
const docs = editor.documents;
const app = computed(() => appOf(docs.value.bir));
const version = computed(() => String(docs.value.bir.version ?? ""));
const errors = computed(() => editor.errors.value.filter((issue) => issue.scope === "app"));

const versionOptions = computed(() => {
  const all = [...(editor.metamodel.value?.bir_versions ?? [])].sort();
  const current = version.value;
  const ordered = all.filter((item) => !current || versionAtLeast(item, current) || item === current);
  return ordered.map((item) => ({ value: item, label: item }));
});

const localesLocked = computed(() => !versionAtLeast(version.value, "0.6"));
const locales = computed(() => (Array.isArray(docs.value.bir.locales) ? (docs.value.bir.locales as string[]) : []));

function errorFor(path: string): string {
  return errors.value.find((issue) => issue.path === path)?.message ?? "";
}

function setVersion(next: string): void {
  if (!next || next === version.value) return;
  editor.mutate(t("appSettings.version"), (draft) => {
    if (typeof draft.bir.version === "string" && draft.bir.version && !versionAtLeast(next, draft.bir.version)) return;
    draft.bir.version = next;
  });
}

function upgradeTo(target: string): void {
  setVersion(target);
}

function setName(next: string): void {
  if (!next || next === app.value.name) return;
  editor.mutate(t("appSettings.appName"), (draft) => {
    ensureApp(draft);
    syncAppName(draft, next);
  });
}

function setTitle(next: string): void {
  if (next === app.value.title) return;
  editor.mutate(t("appSettings.appTitle"), (draft) => {
    const target = ensureApp(draft);
    target.title = next;
  });
}

function setLocales(next: string[]): void {
  editor.mutate(t("appSettings.locales"), (draft) => {
    if (next.length === 0) delete draft.bir.locales;
    else draft.bir.locales = next;
  });
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.application") }}</p>
        <h1>{{ t("appSettings.title") }}</h1>
        <p class="muted">{{ t("appSettings.versionHint") }}</p>
      </div>
      <span class="badge" :class="localesLocked ? 'badge-warning' : 'badge-success'">BIR {{ version || "?" }}</span>
    </header>

    <SectionCard :title="t('appSettings.identity')">
      <div class="form-grid two-column">
        <UiField :label="t('appSettings.version')" :help="t('appSettings.versionHint')" :error="errorFor('version')">
          <SelectInput :model-value="version" :options="versionOptions" :testid="'app-version'" @update:model-value="setVersion" />
        </UiField>
        <UiField :label="t('appSettings.appName')" :help="t('appSettings.appNameHint')" :error="errorFor('app.name')">
          <TextInput :model-value="app.name" :testid="'app-name'" @update:model-value="setName" />
        </UiField>
        <UiField :label="t('appSettings.appTitle')" :error="errorFor('app.title')">
          <TextInput :model-value="app.title" :testid="'app-title'" @update:model-value="setTitle" />
        </UiField>
      </div>
    </SectionCard>

    <SectionCard :title="t('appSettings.locales')" :hint="t('appSettings.localesHint')">
      <div v-if="localesLocked" class="gate-card">
        <div>
          <strong>{{ t("appSettings.localesLocked") }}</strong>
          <p class="muted small">{{ t("appSettings.capabilityGate", { version }) }}</p>
        </div>
        <button class="button button-primary button-compact" type="button" data-testid="upgrade-locales" @click="upgradeTo('0.6')">
          {{ t("appSettings.upgradeTo", { version: "0.6" }) }}
        </button>
      </div>
      <UiField v-else :error="errors.find((issue) => issue.path.startsWith('locales'))?.message || ''">
        <TagListInput
          :model-value="locales"
          :placeholder="'zh-CN'"
          :add-label="t('common.add')"
          :testid="'app-locales'"
          @update:model-value="setLocales"
        />
      </UiField>
    </SectionCard>
  </div>
</template>
