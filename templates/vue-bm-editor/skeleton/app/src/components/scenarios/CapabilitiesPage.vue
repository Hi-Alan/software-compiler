<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { useToasts } from "../../composables/useToasts";
import { uniqueName } from "../../model/access";
import { newCapability } from "../../model/defaults";
import { capabilityReferences, removeCapability } from "../../model/operations";
import { entityOptions, fieldTypeOptions } from "../../scenarios/options";
import type { ServiceParam } from "../../model/types";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import ToggleSwitch from "../ui/ToggleSwitch.vue";
import SectionCard from "../ui/SectionCard.vue";

const editor = useEditorState();
const toasts = useToasts();
const { confirm } = useDialog();
const docs = editor.documents;
const selected = ref(0);
const capabilities = computed(() => (Array.isArray(docs.value.bir.capabilities) ? docs.value.bir.capabilities : []));
const current = computed(() => capabilities.value[selected.value]);
const errors = computed(() => editor.errors.value.filter((issue) => issue.scope === "capabilities"));
const version = computed(() => String(docs.value.bir.version ?? ""));
const typeOptions = computed(() => fieldTypeOptions(editor.metamodel.value, version.value));
const entities = computed(() => entityOptions(docs.value));

watch(
  () => capabilities.value.length,
  (length) => {
    if (length === 0) selected.value = 0;
    else if (selected.value >= length) selected.value = length - 1;
  },
);

function issueAt(path: string): string {
  return errors.value.find((issue) => issue.path === path)?.message ?? "";
}

function patchCapability(recipe: (capability: NonNullable<typeof current.value>) => void): void {
  const index = selected.value;
  editor.mutate(t("capabilities.title"), (draft) => {
    const item = draft.bir.capabilities?.[index];
    if (item) recipe(item);
  });
}

function add(): void {
  const index = capabilities.value.length;
  editor.mutate(t("capabilities.add"), (draft) => {
    if (!Array.isArray(draft.bir.capabilities)) draft.bir.capabilities = [];
    draft.bir.capabilities.push(newCapability(draft.bir.capabilities.map((item) => item.name)));
  });
  selected.value = index;
}

async function remove(): Promise<void> {
  const item = current.value;
  if (!item) return;
  const refs = capabilityReferences(docs.value, item.name);
  if (refs.length > 0) {
    toasts.error(t("capabilities.referencedBy", { names: refs.join(", ") }));
    return;
  }
  const accepted = await confirm({
    title: t("capabilities.removeConfirm", { name: item.name }),
    message: t("common.confirmDelete"),
    confirmLabel: t("common.delete"),
    tone: "danger",
  });
  if (!accepted) return;
  editor.mutate(t("capabilities.title"), (draft) => removeCapability(draft, item.name));
}

function addParam(list: "inputs" | "outputs"): void {
  patchCapability((capability) => {
    if (!Array.isArray(capability[list])) capability[list] = [];
    const params = capability[list] as Array<{ name: string; type: string; target?: string; required?: boolean }>;
    params.push({ name: uniqueName("param", params.map((param) => param.name)), type: "string" });
  });
}

function removeParam(list: "inputs" | "outputs", index: number): void {
  patchCapability((capability) => {
    const params = capability[list];
    if (Array.isArray(params)) params.splice(index, 1);
  });
}

function addError(): void {
  patchCapability((capability) => {
    if (!Array.isArray(capability.errors)) capability.errors = [];
    capability.errors.push({ code: uniqueName("ERROR", capability.errors.map((item) => item.code)), retryable: false });
  });
}

function updateParam(list: "inputs" | "outputs", index: number, patch: Partial<ServiceParam>): void {
  patchCapability((capability) => {
    const param = capability[list]?.[index];
    if (param) Object.assign(param, patch);
  });
}

function setParamType(list: "inputs" | "outputs", index: number, type: string): void {
  updateParam(list, index, type === "reference" ? { type, target: entities.value[0]?.value ?? "" } : { type });
}

function visibleErrors(): typeof errors.value {
  const prefix = `capabilities[${selected.value}]`;
  return errors.value.filter((issue) => issue.path.startsWith(prefix));
}

function setParamName(list: "inputs" | "outputs", index: number, name: string): void {
  updateParam(list, index, { name });
}

function setParamRequired(list: "inputs" | "outputs", index: number, required: boolean): void {
  updateParam(list, index, { required });
}

function setParamTarget(list: "inputs" | "outputs", index: number, target: string): void {
  updateParam(list, index, { target });
}

function setErrorCode(index: number, code: string): void {
  patchCapability((capability) => {
    const item = capability.errors?.[index];
    if (item) item.code = code;
  });
}

function setErrorRetryable(index: number, retryable: boolean): void {
  patchCapability((capability) => {
    const item = capability.errors?.[index];
    if (item) item.retryable = retryable;
  });
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.application") }}</p>
        <h1>{{ t("capabilities.title") }}</h1>
        <p class="muted">{{ t("capabilities.hint") }}</p>
      </div>
      <button class="button button-primary button-compact" type="button" data-testid="capability-add" @click="add">＋ {{ t("capabilities.add") }}</button>
    </header>

    <div v-if="!capabilities.length" class="state-card empty-state">
      <div class="empty-illustration" aria-hidden="true">◈</div>
      <h3>{{ t("capabilities.empty") }}</h3>
      <button class="button button-primary button-compact" type="button" @click="add">{{ t("capabilities.add") }}</button>
    </div>

    <div v-else class="master-detail">
      <aside class="master-list">
        <button
          v-for="(item, index) in capabilities"
          :key="index"
          type="button"
          class="master-item"
          :class="{ active: index === selected }"
          :data-testid="`capability-item-${index}`"
          @click="selected = index"
        >
          <strong>{{ item.title || item.name }}</strong>
          <small>{{ item.name }}</small>
        </button>
      </aside>

      <section v-if="current" class="master-panel">
        <SectionCard :title="t('capabilities.title')">
          <template #actions>
            <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="remove">×</button>
          </template>
          <div class="form-grid two-column">
            <UiField :label="t('capabilities.name')" :help="t('capabilities.nameHint')" :error="issueAt(`capabilities[${selected}].name`)">
              <TextInput :model-value="current.name" testid="capability-name" @update:model-value="patchCapability((item) => (item.name = $event))" />
            </UiField>
            <UiField :label="t('capabilities.titleField')" :error="issueAt(`capabilities[${selected}].title`)">
              <TextInput :model-value="current.title" testid="capability-title" @update:model-value="patchCapability((item) => (item.title = $event))" />
            </UiField>
          </div>
          <UiField :label="t('capabilities.description')">
            <TextInput
              :model-value="current.description"
              multiline
              :rows="2"
              @update:model-value="patchCapability((item) => (item.description = $event))"
            />
          </UiField>
          <UiField :label="t('capabilities.usableIn')">
            <div class="tag-list">
              <span v-for="value in current.usable_in ?? []" :key="value" class="tag">{{ value }}</span>
              <span v-if="!(current.usable_in ?? []).length" class="muted small">{{ t("common.none") }}</span>
            </div>
          </UiField>
        </SectionCard>

        <SectionCard
          v-for="list in (['inputs', 'outputs'] as const)"
          :key="list"
          :title="list === 'inputs' ? t('capabilities.inputs') : t('capabilities.outputs')"
        >
          <template #actions>
            <button class="button button-ghost button-compact" type="button" @click="addParam(list)">＋ {{ list === "inputs" ? t("capabilities.addInput") : t("capabilities.addOutput") }}</button>
          </template>
          <div v-if="!(current[list] ?? []).length" class="muted small">{{ t("common.none") }}</div>
          <div v-else class="table-wrap">
            <table class="data-table compact-table">
              <thead>
                <tr><th>{{ t("common.name") }}</th><th>{{ t("common.type") }}</th><th>{{ t("field.target") }}</th><th>{{ t("common.required") }}</th><th /></tr>
              </thead>
              <tbody>
                <tr v-for="(param, index) in current[list]" :key="index">
                  <td><TextInput :model-value="param.name" @update:model-value="setParamName(list, index, $event)" /></td>
                  <td>
                    <SelectInput
                      :model-value="param.type"
                      :options="typeOptions"
                      @update:model-value="setParamType(list, index, $event)"
                    />
                  </td>
                  <td>
                    <SelectInput
                      v-if="param.type === 'reference'"
                      :model-value="param.target"
                      :options="entities"
                      :placeholder="t('field.noTarget')"
                      @update:model-value="setParamTarget(list, index, $event)"
                    />
                    <span v-else class="muted small">—</span>
                  </td>
                  <td><ToggleSwitch :model-value="param.required" @update:model-value="setParamRequired(list, index, $event)" /></td>
                  <td class="row-actions"><button class="icon-button" type="button" @click="removeParam(list, index)">×</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </SectionCard>

        <SectionCard :title="t('capabilities.errors')">
          <template #actions>
            <button class="button button-ghost button-compact" type="button" @click="addError">＋ {{ t("capabilities.addError") }}</button>
          </template>
          <div v-if="!(current.errors ?? []).length" class="muted small">{{ t("common.none") }}</div>
          <div v-else class="table-wrap">
            <table class="data-table compact-table">
              <thead><tr><th>{{ t("capabilities.errorCode") }}</th><th>{{ t("capabilities.retryable") }}</th><th /></tr></thead>
              <tbody>
                <tr v-for="(item, index) in current.errors" :key="index">
                  <td><TextInput :model-value="item.code" @update:model-value="setErrorCode(index, $event)" /></td>
                  <td><ToggleSwitch :model-value="item.retryable" @update:model-value="setErrorRetryable(index, $event)" /></td>
                  <td class="row-actions">
                    <button class="icon-button" type="button" @click="patchCapability((capability) => capability.errors?.splice(index, 1))">×</button>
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
