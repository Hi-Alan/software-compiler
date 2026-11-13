<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { JsonValue, PatternEntry } from "../../types/editor";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { entitiesOf, patternName, patternParams, patternsOf } from "../../model/access";
import { newPatternRef, supportedParams } from "../../model/defaults";
import PatternParamsForm from "./PatternParamsForm.vue";
import SectionCard from "../ui/SectionCard.vue";
import EmptyState from "../ui/EmptyState.vue";
import { panelId, tabId } from "../ui/tabs";

const props = defineProps<{ entityIndex: number }>();
const editor = useEditorState();
const { confirm } = useDialog();
const docs = editor.documents;
const selected = ref(0);
const pickerOpen = ref(false);
const query = ref("");
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const patterns = computed(() => patternsOf(entity.value));
const current = computed(() => patterns.value[selected.value]);
const currentName = computed(() => patternName(current.value));
const currentParams = computed(() => patternParams(current.value));
const currentEntry = computed(() => patternsIndex.value.get(currentName.value));
const currentSchema = computed(() => (currentEntry.value ? supportedParams(currentEntry.value) : {}));
const version = computed(() => String(docs.value.bir.version ?? ""));

const patternsIndex = computed(() => {
  const out = new Map<string, PatternEntry>();
  for (const entry of editor.metamodel.value?.patterns ?? []) out.set(entry.name, entry);
  return out;
});

const available = computed(() => {
  const attached = new Set(patterns.value.map((ref) => patternName(ref)));
  const needle = query.value.trim().toLowerCase();
  return (editor.metamodel.value?.patterns ?? [])
    .filter((entry) => !attached.has(entry.name))
    .filter((entry) => version.value !== "0.1" || entry.name === "crud")
    .filter((entry) => !needle || `${entry.name} ${entry.category ?? ""} ${entry.intent ?? ""}`.toLowerCase().includes(needle))
    .sort((left, right) => left.name.localeCompare(right.name));
});

const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entity.value?.name && issue.tab === "patterns"));

watch(
  () => patterns.value.length,
  (length) => {
    if (length === 0) selected.value = 0;
    else if (selected.value >= length) selected.value = length - 1;
  },
);

const CATEGORY_KEYS: Record<string, Parameters<typeof t>[0]> = {
  data: "pattern.categories.data",
  process: "pattern.categories.process",
  security: "pattern.categories.security",
  integration: "pattern.categories.integration",
  presentation: "pattern.categories.presentation",
  governance: "pattern.categories.governance",
};

function categoryLabel(category: string | undefined): string {
  const key = category ? CATEGORY_KEYS[category] : undefined;
  return key ? t(key) : t("pattern.categories.other");
}

function add(entry: PatternEntry): void {
  const index = patterns.value.length;
  editor.mutate(t("pattern.add"), (draft) => {
    const host = draft.bir.entities?.[props.entityIndex];
    if (!host) return;
    if (!Array.isArray(host.patterns)) host.patterns = [];
    host.patterns.push(newPatternRef(entry, draft, host));
  });
  selected.value = index;
  pickerOpen.value = false;
  query.value = "";
}

async function remove(index: number): Promise<void> {
  if (patterns.value.length <= 1) return;
  const name = patternName(patterns.value[index]);
  const accepted = await confirm({
    title: t("pattern.removeConfirm", { name }),
    message: t("common.confirmDelete"),
    confirmLabel: t("common.remove"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("pattern.attached"), (draft) => {
    draft.bir.entities?.[props.entityIndex]?.patterns?.splice(index, 1);
  });
  if (selected.value >= patterns.value.length) selected.value = Math.max(0, patterns.value.length - 1);
}

function updateParams(params: Record<string, JsonValue>): void {
  const name = currentName.value;
  if (!name) return;
  editor.mutate(t("pattern.params"), (draft) => {
    const list = draft.bir.entities?.[props.entityIndex]?.patterns;
    if (!Array.isArray(list)) return;
    list[selected.value] = { name, params };
  });
}

function selectedIssues() {
  return errors.value.filter((issue) => issue.path === `entities[${props.entityIndex}].patterns`);
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('entity', 'patterns')" :aria-labelledby="tabId('entity', 'patterns')" tabindex="0">
    <div class="master-detail">
      <aside class="master-list">
        <header class="master-list-head">
          <span class="eyebrow">{{ t("pattern.attached") }}</span>
          <button class="button button-primary button-compact" type="button" data-testid="pattern-add" @click="pickerOpen = !pickerOpen">
            ＋ {{ t("pattern.add") }}
          </button>
        </header>
        <div
          v-for="(pattern, index) in patterns"
          :key="index"
          class="master-item"
          :class="{ active: index === selected }"
          role="button"
          tabindex="0"
          :data-testid="`pattern-item-${index}`"
          @click="selected = index"
          @keydown.enter="selected = index"
        >
          <strong>{{ patternName(pattern) }}</strong>
          <small>{{ patternsIndex.get(patternName(pattern))?.category || "" }}</small>
          <span class="row-actions" @click.stop>
            <button class="icon-button" type="button" :disabled="patterns.length <= 1" :aria-label="t('common.remove')" @click="remove(index)">×</button>
          </span>
        </div>
        <EmptyState v-if="!patterns.length" :title="t('pattern.empty')" />
        <p v-if="patterns.length <= 1" class="field-help">{{ t("pattern.lastCannotRemove") }}</p>

        <div v-if="pickerOpen" class="pattern-picker">
          <label class="search-field">
            <span aria-hidden="true">⌕</span>
            <input v-model="query" type="search" :placeholder="t('pattern.search')" :aria-label="t('pattern.search')" />
          </label>
          <p v-if="version === '0.1'" class="field-help">{{ t("pattern.gated") }}</p>
          <button
            v-for="entry in available"
            :key="entry.name"
            type="button"
            class="pattern-option"
            :data-testid="`pattern-option-${entry.name}`"
            @click="add(entry)"
          >
            <span>
              <strong>{{ entry.name }}</strong>
              <small>{{ categoryLabel(entry.category) }} · {{ entry.status || "" }}</small>
            </span>
            <span aria-hidden="true">＋</span>
          </button>
          <p v-if="!available.length" class="muted small">{{ t("common.noResults") }}</p>
        </div>
      </aside>

      <section class="master-panel">
        <SectionCard v-if="current" :title="currentName" :eyebrow="currentEntry ? categoryLabel(currentEntry.category) : ''">
          <template #actions>
            <span v-if="currentEntry?.status" class="badge">{{ currentEntry.status }}</span>
          </template>
          <p v-if="currentEntry?.intent" class="field-help">{{ currentEntry.intent }}</p>
          <p v-if="currentEntry?.requires?.length" class="field-help">{{ t("pattern.requires") }}: {{ currentEntry.requires.join(", ") }}</p>
          <div v-if="Object.keys(currentSchema).length" class="pattern-params-section">
            <h3>{{ t("pattern.params") }}</h3>
            <PatternParamsForm
              :schema="currentSchema"
              :params="currentParams"
              :entity-index="entityIndex"
              @update:params="updateParams"
            />
          </div>
          <p v-else class="muted small">{{ t("pattern.noParams") }}</p>
          <div v-if="selectedIssues().length" class="issue-box">
            <p v-for="issue in selectedIssues()" :key="issue.id" class="field-error">{{ issue.message }}</p>
          </div>
        </SectionCard>
        <EmptyState v-else :title="t('pattern.noSelection')" />
      </section>
    </div>
  </section>
</template>
