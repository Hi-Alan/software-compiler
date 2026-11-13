<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, fieldNames } from "../../model/access";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ entityIndex: number }>();
const editor = useEditorState();
const docs = editor.documents;
const entity = computed(() => entitiesOf(docs.value.bir)[props.entityIndex]);
const fields = computed(() => fieldNames(entity.value));
const listColumns = computed(() => (Array.isArray(entity.value?.list_columns) ? entity.value?.list_columns ?? [] : []));
const formFields = computed(() => (Array.isArray(entity.value?.form_fields) ? entity.value?.form_fields ?? [] : []));
const errors = computed(() => editor.errors.value.filter((issue) => issue.entityName === entity.value?.name && issue.tab === "hints"));

function toggle(kind: "list_columns" | "form_fields", name: string, checked: boolean): void {
  editor.mutate(t("hints.title"), (draft) => {
    const target = draft.bir.entities?.[props.entityIndex];
    if (!target) return;
    const current = Array.isArray(target[kind]) ? target[kind] : [];
    const set = new Set(current);
    if (checked) set.add(name);
    else set.delete(name);
    const next = fields.value.filter((field) => set.has(field));
    if (next.length === 0) delete target[kind];
    else target[kind] = next;
  });
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('entity', 'hints')" :aria-labelledby="tabId('entity', 'hints')" tabindex="0">
    <SectionCard :title="t('hints.title')" :hint="t('hints.hint')">
      <EmptyState v-if="!fields.length" :title="t('hints.empty')" />
      <div v-else class="hint-grid">
        <div class="hint-column">
          <h3>{{ t("hints.listColumns") }}</h3>
          <label v-for="name in fields" :key="`list-${name}`" class="hint-row">
            <input
              type="checkbox"
              :checked="listColumns.includes(name)"
              :data-testid="`hint-list-${name}`"
              @change="toggle('list_columns', name, ($event.target as HTMLInputElement).checked)"
            />
            <span>{{ name }}</span>
          </label>
        </div>
        <div class="hint-column">
          <h3>{{ t("hints.formFields") }}</h3>
          <label v-for="name in fields" :key="`form-${name}`" class="hint-row">
            <input
              type="checkbox"
              :checked="formFields.includes(name)"
              :data-testid="`hint-form-${name}`"
              @change="toggle('form_fields', name, ($event.target as HTMLInputElement).checked)"
            />
            <span>{{ name }}</span>
          </label>
        </div>
      </div>
      <div v-if="errors.length" class="issue-box">
        <p v-for="issue in errors" :key="issue.id" class="field-error">{{ issue.message }}</p>
      </div>
    </SectionCard>
  </section>
</template>
