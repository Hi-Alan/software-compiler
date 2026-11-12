<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { versionAtLeast } from "../../model/access";
import { newCurrency } from "../../model/defaults";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import NumberInput from "../ui/NumberInput.vue";
import SectionCard from "../ui/SectionCard.vue";

const editor = useEditorState();
const docs = editor.documents;
const version = computed(() => String(docs.value.bir.version ?? ""));
const gate = computed(() => !versionAtLeast(version.value, "0.4"));
const currencies = computed(() => (Array.isArray(docs.value.bir.currencies) ? docs.value.bir.currencies : []));
const errors = computed(() => editor.errors.value.filter((issue) => issue.scope === "currencies"));

function issueAt(path: string): string {
  return errors.value.find((issue) => issue.path === path)?.message ?? "";
}

function setAt(index: number, patch: { code?: string; scale?: number | null }): void {
  editor.mutate(t("currencies.title"), (draft) => {
    const list = Array.isArray(draft.bir.currencies) ? draft.bir.currencies : [];
    const item = list[index];
    if (!item) return;
    if (patch.code !== undefined) item.code = patch.code;
    if (patch.scale !== undefined) item.scale = patch.scale ?? 0;
  });
}

function add(): void {
  editor.mutate(t("currencies.add"), (draft) => {
    if (!Array.isArray(draft.bir.currencies)) draft.bir.currencies = [];
    draft.bir.currencies.push(newCurrency(draft.bir.currencies.map((item) => item.code)));
  });
}

function remove(index: number): void {
  editor.mutate(t("currencies.title"), (draft) => {
    if (Array.isArray(draft.bir.currencies)) draft.bir.currencies.splice(index, 1);
  });
}

function upgrade(): void {
  editor.mutate(t("appSettings.upgradeTo", { version: "0.4" }), (draft) => {
    draft.bir.version = "0.4";
  });
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.application") }}</p>
        <h1>{{ t("currencies.title") }}</h1>
        <p class="muted">{{ t("currencies.hint") }}</p>
      </div>
      <button class="button button-primary button-compact" type="button" :disabled="gate" data-testid="currency-add" @click="add">
        ＋ {{ t("currencies.add") }}
      </button>
    </header>

    <div v-if="gate" class="gate-card">
      <div>
        <strong>{{ t("currencies.gate") }}</strong>
        <p class="muted small">{{ t("appSettings.capabilityGate", { version }) }}</p>
      </div>
      <button class="button button-primary button-compact" type="button" data-testid="upgrade-currencies" @click="upgrade">
        {{ t("appSettings.upgradeTo", { version: "0.4" }) }}
      </button>
    </div>

    <SectionCard v-else :title="t('currencies.title')">
      <div v-if="!currencies.length" class="state-card empty-state">
        <div class="empty-illustration" aria-hidden="true">¤</div>
        <h3>{{ t("currencies.empty") }}</h3>
      </div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t("currencies.code") }}</th>
              <th>{{ t("currencies.scale") }}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr v-for="(currency, index) in currencies" :key="index" :data-testid="`currency-row-${index}`">
              <td>
                <UiField :error="issueAt(`currencies[${index}].code`)" :help="t('currencies.codeHint')">
                  <TextInput :model-value="currency.code" testid="currency-code" @update:model-value="setAt(index, { code: $event })" />
                </UiField>
              </td>
              <td>
                <UiField :error="issueAt(`currencies[${index}].scale`)">
                  <NumberInput :model-value="currency.scale" :min="0" :max="4" testid="currency-scale" @update:model-value="setAt(index, { scale: $event })" />
                </UiField>
              </td>
              <td class="row-actions">
                <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </SectionCard>
  </div>
</template>
