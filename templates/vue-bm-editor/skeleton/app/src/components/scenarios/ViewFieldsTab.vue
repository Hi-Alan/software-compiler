<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, fieldsOf, viewsOf } from "../../model/access";
import { newBlock, newGroup } from "../../model/defaults";
import type { FieldGroup, FormBlock, PsView } from "../../model/types";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import { panelId, tabId } from "../ui/tabs";

const props = defineProps<{ viewIndex: number }>();
const editor = useEditorState();
const docs = editor.documents;
const view = computed(() => viewsOf(docs.value.ps)[props.viewIndex]);
const host = computed(() => entitiesOf(docs.value.bir).find((entity) => entity.name === view.value?.entity));
const hostFields = computed(() => fieldsOf(host.value).map((field) => ({ name: field.name, label: field.label || field.name })));
const errors = computed(() => editor.errors.value.filter((issue) => issue.viewId === view.value?.id && issue.tab === "fields"));
const mode = computed<"simple" | "groups" | "blocks">(() => {
  if (Array.isArray(view.value?.groups) && view.value!.groups!.length > 0) return "groups";
  if (Array.isArray(view.value?.blocks) && view.value!.blocks!.length > 0) return "blocks";
  return "simple";
});
const simpleFields = computed(() => (Array.isArray(view.value?.fields) ? view.value?.fields ?? [] : []));
const groups = computed<FieldGroup[]>(() => (Array.isArray(view.value?.groups) ? view.value?.groups ?? [] : []));
const blocks = computed<FormBlock[]>(() => (Array.isArray(view.value?.blocks) ? view.value?.blocks ?? [] : []));

function patch(recipe: (target: PsView) => void): void {
  editor.mutate(t("view.tab.fields"), (draft) => {
    const target = draft.ps.views?.[props.viewIndex];
    if (target) recipe(target);
  });
}

function allFieldNames(): string[] {
  return hostFields.value.map((field) => field.name);
}

function setMode(next: "simple" | "groups" | "blocks"): void {
  if (next === mode.value) return;
  patch((target) => {
    const current = modeOf(target);
    const names =
      current === "simple"
        ? target.fields ?? []
        : current === "groups"
          ? (target.groups ?? []).flatMap((group) => group.fields)
          : (target.blocks ?? []).flatMap((block) => block.fields);
    const seed = names.length ? names : allFieldNames().slice(0, 2);
    delete target.fields;
    delete target.groups;
    delete target.blocks;
    if (next === "simple") target.fields = seed;
    else if (next === "groups") target.groups = [{ id: "basic", title: t("defaults.untitledGroup"), fields: seed }];
    else target.blocks = [{ id: "basic", type: "field-group", title: t("defaults.untitledBlock"), fields: seed }];
  });
}

function modeOf(target: PsView): "simple" | "groups" | "blocks" {
  if (Array.isArray(target.groups) && target.groups.length > 0) return "groups";
  if (Array.isArray(target.blocks) && target.blocks.length > 0) return "blocks";
  return "simple";
}

function toggleSimple(name: string, checked: boolean): void {
  patch((target) => {
    const current = new Set(target.fields ?? []);
    if (checked) current.add(name);
    else current.delete(name);
    target.fields = allFieldNames().filter((field) => current.has(field));
  });
}

function addGroup(): void {
  patch((target) => {
    if (!Array.isArray(target.groups)) target.groups = [];
    const ids = target.groups.map((group) => group.id);
    target.groups.push(newGroup(host.value, ids, t("defaults.untitledGroup")));
  });
}

function addBlock(): void {
  patch((target) => {
    if (!Array.isArray(target.blocks)) target.blocks = [];
    const ids = target.blocks.map((block) => block.id);
    target.blocks.push(newBlock(host.value, ids, t("defaults.untitledBlock")));
  });
}

function patchGroup(index: number, recipe: (group: FieldGroup) => void): void {
  patch((target) => {
    const group = target.groups?.[index];
    if (group) recipe(group);
  });
}

function patchBlock(index: number, recipe: (block: FormBlock) => void): void {
  patch((target) => {
    const block = target.blocks?.[index];
    if (block) recipe(block);
  });
}

function toggleInGroup(index: number, name: string, checked: boolean): void {
  patchGroup(index, (group) => {
    const current = new Set(group.fields);
    if (checked) current.add(name);
    else current.delete(name);
    group.fields = allFieldNames().filter((field) => current.has(field));
  });
}

function toggleInBlock(index: number, name: string, checked: boolean): void {
  patchBlock(index, (block) => {
    const current = new Set(block.fields);
    if (checked) current.add(name);
    else current.delete(name);
    block.fields = allFieldNames().filter((field) => current.has(field));
  });
}

function removeGroup(index: number): void {
  patch((target) => target.groups?.splice(index, 1));
}

function removeBlock(index: number): void {
  patch((target) => target.blocks?.splice(index, 1));
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('view', 'fields')" :aria-labelledby="tabId('view', 'fields')" tabindex="0">
    <SectionCard :title="t('formFields.mode')" :hint="t('formFields.hint')">
      <div class="segmented">
        <button type="button" :class="{ active: mode === 'simple' }" data-testid="form-mode-simple" @click="setMode('simple')">{{ t("formFields.simple") }}</button>
        <button type="button" :class="{ active: mode === 'groups' }" data-testid="form-mode-groups" @click="setMode('groups')">{{ t("formFields.groups") }}</button>
        <button type="button" :class="{ active: mode === 'blocks' }" data-testid="form-mode-blocks" @click="setMode('blocks')">{{ t("formFields.blocks") }}</button>
      </div>
    </SectionCard>

    <SectionCard v-if="mode === 'simple'" :title="t('formFields.selected')">
      <div class="hint-grid">
        <label v-for="field in hostFields" :key="field.name" class="hint-row">
          <input
            type="checkbox"
            :checked="simpleFields.includes(field.name)"
            :data-testid="`form-field-${field.name}`"
            @change="toggleSimple(field.name, ($event.target as HTMLInputElement).checked)"
          />
          <span>{{ field.label }} <code>{{ field.name }}</code></span>
        </label>
      </div>
    </SectionCard>

    <SectionCard v-else-if="mode === 'groups'" :title="t('formFields.groups')">
      <template #actions>
        <button class="button button-primary button-compact" type="button" data-testid="form-add-group" @click="addGroup">＋ {{ t("formFields.addGroup") }}</button>
      </template>
      <div v-for="(group, index) in groups" :key="index" class="field-group-card">
        <header class="field-group-head">
          <UiField :label="t('formFields.groupId')" required>
            <TextInput :model-value="group.id" @update:model-value="patchGroup(index, (target) => (target.id = $event))" />
          </UiField>
          <UiField :label="t('formFields.groupTitle')">
            <TextInput :model-value="group.title" @update:model-value="patchGroup(index, (target) => (target.title = $event))" />
          </UiField>
          <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="removeGroup(index)">×</button>
        </header>
        <div class="hint-grid">
          <label v-for="field in hostFields" :key="field.name" class="hint-row">
            <input
              type="checkbox"
              :checked="group.fields.includes(field.name)"
              @change="toggleInGroup(index, field.name, ($event.target as HTMLInputElement).checked)"
            />
            <span>{{ field.label }}</span>
          </label>
        </div>
      </div>
    </SectionCard>

    <SectionCard v-else :title="t('formFields.blocks')">
      <template #actions>
        <button class="button button-primary button-compact" type="button" data-testid="form-add-block" @click="addBlock">＋ {{ t("formFields.addBlock") }}</button>
      </template>
      <div v-for="(block, index) in blocks" :key="index" class="field-group-card">
        <header class="field-group-head">
          <UiField :label="t('formFields.blockId')" required>
            <TextInput :model-value="block.id" @update:model-value="patchBlock(index, (target) => (target.id = $event))" />
          </UiField>
          <UiField :label="t('formFields.blockTitle')">
            <TextInput :model-value="block.title" @update:model-value="patchBlock(index, (target) => (target.title = $event))" />
          </UiField>
          <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="removeBlock(index)">×</button>
        </header>
        <div class="hint-grid">
          <label v-for="field in hostFields" :key="field.name" class="hint-row">
            <input
              type="checkbox"
              :checked="block.fields.includes(field.name)"
              @change="toggleInBlock(index, field.name, ($event.target as HTMLInputElement).checked)"
            />
            <span>{{ field.label }}</span>
          </label>
        </div>
      </div>
    </SectionCard>

    <div v-if="errors.length" class="issue-box">
      <p v-for="issue in errors" :key="issue.id" class="field-error">{{ issue.message }}</p>
    </div>
  </section>
</template>
