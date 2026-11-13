<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, plainColumnNames, viewFieldNames, viewsOf } from "../../model/access";
import type { InteractionEntry } from "../../model/types";
import { operatorOptions } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import SelectInput from "../ui/SelectInput.vue";
import ToggleSwitch from "../ui/ToggleSwitch.vue";
import TagListInput from "../ui/TagListInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ viewIndex: number }>();
const editor = useEditorState();
const docs = editor.documents;
const view = computed(() => viewsOf(docs.value.ps)[props.viewIndex]);
const host = computed(() => entitiesOf(docs.value.bir).find((entity) => entity.name === view.value?.entity));
const entries = computed<InteractionEntry[]>(() => (Array.isArray(view.value?.interact) ? view.value?.interact ?? [] : []));
const declaredFields = computed(() => viewFieldNames(view.value ?? {}));
const plainFields = computed(() => plainColumnNames(view.value ?? {}));
const validations = computed(() =>
  (host.value?.constraints ?? []).filter((constraint) => constraint.kind === "validation").map((constraint) => constraint.name ?? "").filter(Boolean),
);
const relations = computed(() => editor.metamodel.value?.interaction_relations);
const isForm = computed(() => view.value?.kind === "form");
const errors = computed(() => editor.errors.value.filter((issue) => issue.viewId === view.value?.id && issue.tab === "interact"));

const kindOptions = computed(() => {
  const rel = relations.value;
  if (isForm.value) {
    return (rel?.rule_bound_kinds ?? []).map((kind) => ({ value: kind, label: `${kind} · ${t("interact.class.ruleBound")}` }));
  }
  return (rel?.pure_presentation_kinds ?? []).map((kind) => ({ value: kind, label: `${kind} · ${t("interact.class.pure")}` }));
});
const effectOptions = computed(() => (relations.value?.rule_bound_effects ?? []).map((effect) => ({ value: effect, label: effect })));

function issueAt(index: number, suffix: string): string {
  return errors.value.find((issue) => issue.path === `presentation.yaml.views[${view.value?.id}].interact[${index}]${suffix}`)?.message ?? "";
}

function add(): void {
  const kind = kindOptions.value[0]?.value;
  if (!kind) return;
  editor.mutate(t("interact.add"), (draft) => {
    const target = draft.ps.views?.[props.viewIndex];
    if (!target) return;
    if (!Array.isArray(target.interact)) target.interact = [];
    if (isForm.value) {
      target.interact.push({
        kind,
        target: declaredFields.value[0] ?? "",
        effect: effectOptions.value[0]?.value ?? "reveal",
        binding: validations.value[0] ?? "",
      });
    } else {
      target.interact.push({
        kind,
        source: plainFields.value[0] ?? "",
        target: plainFields.value[1] ?? plainFields.value[0] ?? "",
        when: { field: plainFields.value[0] ?? "", op: "is_not_empty", values: [] },
      });
    }
  });
}

function patch(index: number, recipe: (entry: InteractionEntry) => void): void {
  editor.mutate(t("interact.title"), (draft) => {
    const entry = draft.ps.views?.[props.viewIndex]?.interact?.[index];
    if (entry) recipe(entry);
  });
}

function setKind(index: number, kind: string): void {
  patch(index, (entry) => {
    entry.kind = kind;
    if (isForm.value) {
      entry.target = declaredFields.value[0] ?? "";
      entry.effect = effectOptions.value[0]?.value ?? "reveal";
      entry.binding = validations.value[0] ?? "";
      delete entry.when;
    } else {
      entry.source = plainFields.value[0] ?? "";
      entry.target = plainFields.value[1] ?? plainFields.value[0] ?? "";
      entry.when = { field: plainFields.value[0] ?? "", op: "is_not_empty", values: [] };
      delete entry.binding;
      delete entry.effect;
    }
  });
}

function setAdvisory(index: number, advisory: boolean): void {
  patch(index, (entry) => {
    entry.advisory = advisory;
    if (advisory && !entry.when) entry.when = { field: declaredFields.value[0] ?? "", op: "is_not_empty", values: [] };
    if (!advisory) delete entry.when;
  });
}

function remove(index: number): void {
  editor.mutate(t("interact.title"), (draft) => {
    draft.ps.views?.[props.viewIndex]?.interact?.splice(index, 1);
  });
}

function isRuleBound(kind: string): boolean {
  return (relations.value?.rule_bound_kinds ?? []).includes(kind);
}

function isPure(kind: string): boolean {
  return (relations.value?.pure_presentation_kinds ?? []).includes(kind);
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('view', 'interact')" :aria-labelledby="tabId('view', 'interact')" tabindex="0">
    <SectionCard :title="t('interact.title')" :hint="isForm ? t('interact.ruleBoundHint') : t('interact.pureHint')">
      <template #actions>
        <button class="button button-primary button-compact" type="button" :disabled="!kindOptions.length" data-testid="interact-add" @click="add">＋ {{ t("interact.add") }}</button>
      </template>
      <p v-if="!validations.length && isForm" class="field-help">{{ t("interact.noConstraints") }}</p>
      <EmptyState v-if="!entries.length" :title="t('interact.empty')" />
      <div v-else class="interact-list">
        <article v-for="(entry, index) in entries" :key="index" class="interact-card">
          <header class="interact-head">
            <UiField :label="t('interact.kind')" :error="issueAt(index, '.kind')">
              <SelectInput :model-value="entry.kind" :options="kindOptions" @update:model-value="setKind(index, $event)" />
            </UiField>
            <span class="badge">{{ isRuleBound(entry.kind) ? t("interact.class.ruleBound") : isPure(entry.kind) ? t("interact.class.pure") : t("interact.class.business") }}</span>
            <ToggleSwitch
              v-if="isRuleBound(entry.kind)"
              :model-value="entry.advisory === true"
              :label="t('interact.advisory')"
              @update:model-value="setAdvisory(index, $event)"
            />
            <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove(index)">×</button>
          </header>

          <template v-if="isForm || entry.advisory">
            <div class="form-grid two-column">
              <UiField :label="t('interact.target')" :error="issueAt(index, '.target')">
                <SelectInput
                  :model-value="entry.target ?? ''"
                  :options="declaredFields.map((field) => ({ value: field, label: field }))"
                  @update:model-value="patch(index, (target) => (target.target = $event))"
                />
              </UiField>
              <UiField :label="t('interact.effect')" :error="issueAt(index, '.effect')">
                <SelectInput
                  :model-value="entry.effect ?? ''"
                  :options="effectOptions"
                  @update:model-value="patch(index, (target) => (target.effect = $event))"
                />
              </UiField>
              <UiField v-if="!entry.advisory" :label="t('interact.binding')" :error="issueAt(index, '.binding')">
                <SelectInput
                  :model-value="entry.binding ?? ''"
                  :options="validations.map((name) => ({ value: name, label: name }))"
                  :placeholder="validations.length ? t('common.none') : t('interact.noConstraints')"
                  @update:model-value="patch(index, (target) => (target.binding = $event))"
                />
              </UiField>
            </div>
            <div v-if="entry.advisory" class="form-grid two-column">
              <UiField :label="t('interact.field')">
                <SelectInput
                  :model-value="entry.when?.field ?? ''"
                  :options="declaredFields.map((field) => ({ value: field, label: field }))"
                  @update:model-value="patch(index, (target) => { if (!target.when) target.when = { field: '', op: 'is_not_empty' }; target.when.field = $event; })"
                />
              </UiField>
              <UiField :label="t('interact.op')">
                <SelectInput
                  :model-value="entry.when?.op ?? 'is_not_empty'"
                  :options="operatorOptions()"
                  @update:model-value="patch(index, (target) => { if (!target.when) target.when = { field: '', op: 'is_not_empty' }; target.when.op = $event; })"
                />
              </UiField>
              <UiField :label="t('interact.values')">
                <TagListInput
                  :model-value="entry.when?.values"
                  :add-label="t('common.add')"
                  @update:model-value="patch(index, (target) => { if (!target.when) target.when = { field: '', op: 'is_not_empty' }; target.when.values = $event; })"
                />
              </UiField>
            </div>
          </template>

          <template v-else-if="isPure(entry.kind)">
            <div class="form-grid two-column">
              <UiField :label="t('interact.source')">
                <SelectInput
                  :model-value="entry.source ?? ''"
                  :options="plainFields.map((field) => ({ value: field, label: field }))"
                  @update:model-value="patch(index, (target) => (target.source = $event))"
                />
              </UiField>
              <UiField :label="t('interact.target')" :error="issueAt(index, '.target')">
                <SelectInput
                  :model-value="entry.target ?? ''"
                  :options="plainFields.map((field) => ({ value: field, label: field }))"
                  @update:model-value="patch(index, (target) => (target.target = $event))"
                />
              </UiField>
              <UiField :label="t('interact.field')" :error="issueAt(index, '.when.field')">
                <SelectInput
                  :model-value="entry.when?.field ?? ''"
                  :options="plainFields.map((field) => ({ value: field, label: field }))"
                  @update:model-value="patch(index, (target) => { if (!target.when) target.when = { field: '', op: 'is_not_empty' }; target.when.field = $event; })"
                />
              </UiField>
              <UiField :label="t('interact.op')">
                <SelectInput
                  :model-value="entry.when?.op ?? 'is_not_empty'"
                  :options="operatorOptions()"
                  @update:model-value="patch(index, (target) => { if (!target.when) target.when = { field: '', op: 'is_not_empty' }; target.when.op = $event; })"
                />
              </UiField>
              <UiField :label="t('interact.values')">
                <TagListInput
                  :model-value="entry.when?.values"
                  :add-label="t('common.add')"
                  @update:model-value="patch(index, (target) => { if (!target.when) target.when = { field: '', op: 'is_not_empty' }; target.when.values = $event; })"
                />
              </UiField>
            </div>
          </template>

          <div v-if="errors.filter((issue) => issue.path.startsWith(`presentation.yaml.views[${view?.id}].interact[${index}]`)).length" class="issue-box">
            <p v-for="issue in errors.filter((item) => item.path.startsWith(`presentation.yaml.views[${view?.id}].interact[${index}]`))" :key="issue.id" class="field-error">{{ issue.message }}</p>
          </div>
        </article>
      </div>
    </SectionCard>
  </section>
</template>
