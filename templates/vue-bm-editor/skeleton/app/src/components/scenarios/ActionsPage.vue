<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useToasts } from "../../composables/useToasts";
import { fieldOptions, entityOptions } from "../../scenarios/options";
import { newAction } from "../../model/defaults";
import type { ActionAccumulate, ActionEffect, ActionDecl } from "../../model/types";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import SectionCard from "../ui/SectionCard.vue";

const editor = useEditorState();
const toasts = useToasts();
const docs = editor.documents;
const selected = ref(0);
const actions = computed(() => (Array.isArray(docs.value.bir.actions) ? docs.value.bir.actions : []));
const current = computed(() => actions.value[selected.value]);
const errors = computed(() => editor.errors.value.filter((issue) => issue.scope === "actions"));
const entities = computed(() => entityOptions(docs.value));
const capabilityOptions = computed(() =>
  (docs.value.bir.capabilities ?? []).map((capability) => ({
    value: capability.name,
    label: capability.title ? `${capability.title} (${capability.name})` : capability.name,
  })),
);
const hostEntity = computed(() => (docs.value.bir.entities ?? []).find((entity) => entity.name === current.value?.entity));
const hostFields = computed(() => fieldOptions(hostEntity.value));
const kindOptions = computed(() => [
  { value: "command", label: t("actions.command") },
  { value: "", label: t("actions.enrichment") },
]);
const variantOptions = computed(() => [
  { value: "service", label: t("actions.service") },
  { value: "accumulate", label: t("actions.accumulate") },
]);
const fromOptions = computed(() => ["path", "body", "subject", "selection"].map((value) => ({ value, label: value })));

watch(
  () => actions.value.length,
  (length) => {
    if (length === 0) selected.value = 0;
    else if (selected.value >= length) selected.value = length - 1;
  },
);

function issueAt(path: string): string {
  return errors.value.find((issue) => issue.path === path)?.message ?? "";
}

function patchAction(recipe: (action: ActionDecl) => void): void {
  const index = selected.value;
  editor.mutate(t("actions.title"), (draft) => {
    const item = draft.bir.actions?.[index];
    if (item) recipe(item);
  });
}

function add(): void {
  const capability = capabilityOptions.value[0]?.value;
  if (!capability) {
    toasts.error(t("actions.commandNeedsCapability"));
    return;
  }
  const entity = docs.value.bir.entities?.[0];
  if (!entity) {
    toasts.error(t("entities.empty"));
    return;
  }
  const index = actions.value.length;
  editor.mutate(t("actions.add"), (draft) => {
    if (!Array.isArray(draft.bir.actions)) draft.bir.actions = [];
    draft.bir.actions.push(newAction(entity, capability, draft.bir.actions.map((item) => item.name)));
  });
  selected.value = index;
}

function remove(): void {
  editor.mutate(t("actions.title"), (draft) => {
    if (Array.isArray(draft.bir.actions)) draft.bir.actions.splice(selected.value, 1);
  });
}

function setEffect(index: number, effect: ActionEffect): void {
  patchAction((action) => {
    if (!Array.isArray(action.effects)) action.effects = [];
    action.effects[index] = effect;
  });
}

function setVariant(index: number, variant: string): void {
  if (variant === "accumulate") {
    setEffect(index, {
      accumulate: {
        target: { entity: entities.value[0]?.value ?? "", field: "" },
        via: "",
        op: "add",
        value: { field: "" },
      },
    });
  } else {
    setEffect(index, { service: capabilityOptions.value[0]?.value ?? "", mode: "sync" });
  }
}

function updateAccumulate(index: number, recipe: (accumulate: ActionAccumulate) => void): void {
  const effect = current.value?.effects?.[index];
  if (!effect?.accumulate) return;
  setEffect(index, { ...effect, accumulate: { ...effect.accumulate } });
  patchAction((action) => {
    const target = action.effects?.[index]?.accumulate;
    if (target) recipe(target);
  });
}

function setAccumulateField(index: number, key: "via" | "op", value: string): void {
  updateAccumulate(index, (accumulate) => {
    accumulate[key] = value;
  });
}

function setAccumulateTarget(index: number, key: "entity" | "field", value: string): void {
  updateAccumulate(index, (accumulate) => {
    if (!accumulate.target) accumulate.target = { entity: "", field: "" };
    accumulate.target[key] = value;
  });
}

function setAccumulateValue(index: number, value: string): void {
  updateAccumulate(index, (accumulate) => {
    if (!accumulate.value) accumulate.value = { field: "" };
    accumulate.value.field = value;
  });
}

function addEffect(): void {
  patchAction((action) => {
    if (!Array.isArray(action.effects)) action.effects = [];
    action.effects.push({ service: capabilityOptions.value[0]?.value ?? "", mode: "sync" });
  });
}

function addBinding(): void {
  patchAction((action) => {
    if (!Array.isArray(action.bindings)) action.bindings = [];
    action.bindings.push({ param: "", from: "body" });
  });
}

function targetFields(entityName: string | undefined) {
  const entity = (docs.value.bir.entities ?? []).find((item) => item.name === entityName);
  return fieldOptions(entity);
}

function visibleErrors() {
  return errors.value.filter((issue) => issue.path.startsWith(`actions[${selected.value}]`));
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.application") }}</p>
        <h1>{{ t("actions.title") }}</h1>
        <p class="muted">{{ t("actions.hint") }}</p>
      </div>
      <button
        class="button button-primary button-compact"
        type="button"
        :disabled="!capabilityOptions.length"
        :title="!capabilityOptions.length ? t('actions.commandNeedsCapability') : ''"
        data-testid="action-add"
        @click="add"
      >
        ＋ {{ t("actions.add") }}
      </button>
    </header>
    <p v-if="!capabilityOptions.length" class="field-help">{{ t("actions.commandNeedsCapability") }}</p>

    <div v-if="!actions.length" class="state-card empty-state">
      <div class="empty-illustration" aria-hidden="true">▶</div>
      <h3>{{ t("actions.empty") }}</h3>
    </div>

    <div v-else class="master-detail">
      <aside class="master-list">
        <button
          v-for="(item, index) in actions"
          :key="index"
          type="button"
          class="master-item"
          :class="{ active: index === selected }"
          :data-testid="`action-item-${index}`"
          @click="selected = index"
        >
          <strong>{{ item.name }}</strong>
          <small>{{ item.entity }}</small>
        </button>
      </aside>

      <section v-if="current" class="master-panel">
        <SectionCard :title="t('actions.title')">
          <template #actions>
            <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove">×</button>
          </template>
          <div class="form-grid two-column">
            <UiField :label="t('actions.name')" :error="issueAt(`actions[${selected}].name`)">
              <TextInput :model-value="current.name" testid="action-name" @update:model-value="patchAction((action) => (action.name = $event))" />
            </UiField>
            <UiField :label="t('actions.entity')" :error="issueAt(`actions[${selected}].entity`)">
              <SelectInput
                :model-value="current.entity"
                :options="entities"
                @update:model-value="patchAction((action) => (action.entity = $event))"
              />
            </UiField>
            <UiField :label="t('actions.kind')" :error="issueAt(`actions[${selected}].kind`)">
              <SelectInput
                :model-value="current.kind ?? ''"
                :options="kindOptions"
                @update:model-value="patchAction((action) => (action.kind = $event))"
              />
            </UiField>
          </div>
          <p v-if="!current.kind" class="field-help">{{ t("actions.enrichmentHint") }}</p>
        </SectionCard>

        <SectionCard :title="t('actions.effects')">
          <template #actions>
            <button class="button button-ghost button-compact" type="button" @click="addEffect">＋ {{ t("actions.addEffect") }}</button>
          </template>
          <div v-if="!(current.effects ?? []).length" class="muted small">{{ t("common.none") }}</div>
          <div v-else class="effect-list">
            <article v-for="(effect, index) in current.effects" :key="index" class="effect-card">
              <header class="effect-head">
                <UiField :label="t('actions.effectVariant')">
                  <SelectInput
                    :model-value="effect.service ? 'service' : 'accumulate'"
                    :options="variantOptions"
                    @update:model-value="setVariant(index, $event)"
                  />
                </UiField>
                <button class="icon-button" type="button" @click="patchAction((action) => action.effects?.splice(index, 1))">×</button>
              </header>
              <template v-if="effect.service">
                <div class="form-grid two-column">
                  <UiField :label="t('actions.service')" :error="issueAt(`actions[${selected}].effects[${index}].service`)">
                    <SelectInput
                      :model-value="effect.service"
                      :options="capabilityOptions"
                      @update:model-value="patchAction((action) => { const target = action.effects?.[index]; if (target) target.service = $event; })"
                    />
                  </UiField>
                  <UiField :label="t('actions.mode')">
                    <TextInput :model-value="effect.mode || 'sync'" readonly />
                  </UiField>
                </div>
              </template>
              <template v-else-if="effect.accumulate">
                <div class="form-grid two-column">
                  <UiField :label="t('actions.targetEntity')">
                    <SelectInput
                      :model-value="effect.accumulate.target?.entity ?? ''"
                      :options="entities"
                      @update:model-value="setAccumulateTarget(index, 'entity', $event)"
                    />
                  </UiField>
                  <UiField :label="t('actions.targetField')">
                    <SelectInput
                      :model-value="effect.accumulate.target?.field ?? ''"
                      :options="targetFields(effect.accumulate.target?.entity)"
                      @update:model-value="setAccumulateTarget(index, 'field', $event)"
                    />
                  </UiField>
                  <UiField :label="t('actions.via')">
                    <TextInput :model-value="effect.accumulate.via ?? ''" @update:model-value="setAccumulateField(index, 'via', $event)" />
                  </UiField>
                  <UiField :label="t('actions.op')">
                    <SelectInput :model-value="effect.accumulate.op ?? 'add'" :options="[{ value: 'add', label: 'add' }]" @update:model-value="setAccumulateField(index, 'op', $event)" />
                  </UiField>
                  <UiField :label="t('actions.valueField')">
                    <SelectInput
                      :model-value="effect.accumulate.value?.field ?? ''"
                      :options="hostFields"
                      @update:model-value="setAccumulateValue(index, $event)"
                    />
                  </UiField>
                </div>
              </template>
            </article>
          </div>
        </SectionCard>

        <SectionCard :title="t('actions.bindings')">
          <template #actions>
            <button class="button button-ghost button-compact" type="button" @click="addBinding">＋ {{ t("actions.addBinding") }}</button>
          </template>
          <div v-if="!(current.bindings ?? []).length" class="muted small">{{ t("common.none") }}</div>
          <div v-else class="table-wrap">
            <table class="data-table compact-table">
              <thead><tr><th>{{ t("actions.param") }}</th><th>{{ t("actions.from") }}</th><th>{{ t("actions.sourceField") }}</th><th /></tr></thead>
              <tbody>
                <tr v-for="(binding, index) in current.bindings" :key="index">
                  <td>
                    <TextInput
                      :model-value="binding.param"
                      @update:model-value="patchAction((action) => { const target = action.bindings?.[index]; if (target) target.param = $event; })"
                    />
                  </td>
                  <td>
                    <SelectInput
                      :model-value="binding.from"
                      :options="fromOptions"
                      @update:model-value="patchAction((action) => { const target = action.bindings?.[index]; if (target) target.from = $event; })"
                    />
                  </td>
                  <td>
                    <SelectInput
                      :model-value="binding.field ?? ''"
                      :options="hostFields"
                      :placeholder="t('common.none')"
                      @update:model-value="patchAction((action) => { const target = action.bindings?.[index]; if (target) target.field = $event; })"
                    />
                  </td>
                  <td class="row-actions">
                    <button class="icon-button" type="button" @click="patchAction((action) => action.bindings?.splice(index, 1))">×</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </SectionCard>

        <div v-if="visibleErrors().length" class="issue-box">
          <p v-for="issue in visibleErrors()" :key="issue.id" class="field-error">{{ issue.message }}</p>
        </div>
      </section>
    </div>
  </div>
</template>
