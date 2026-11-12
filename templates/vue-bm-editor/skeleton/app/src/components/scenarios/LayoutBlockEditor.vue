<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { cloneJson, isRecord } from "../../model/access";
import type { LayoutBlock } from "../../model/types";
import type { Option } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import SelectInput from "../ui/SelectInput.vue";

const props = defineProps<{
  block: LayoutBlock;
  blockKinds: string[];
  positions?: string[];
  viewFields: string[];
  relations: Option[];
}>();
const emit = defineEmits<{ (event: "update", value: LayoutBlock): void; (event: "remove"): void }>();

const kindOptions = computed(() => props.blockKinds.map((kind) => ({ value: kind, label: blockLabel(kind) })));
const positionOptions = computed(() => (props.positions ?? []).map((value) => ({ value, label: positionLabel(value) })));

function blockLabel(kind: string): string {
  const known = ["stat-bar", "breakdown-table", "filter-bar", "related-list"];
  return known.includes(kind) ? t(`layout.blockKind.${kind}` as never) : kind;
}
function positionLabel(position: string): string {
  return ["top", "bottom", "sidebar"].includes(position) ? t(`layout.position.${position}` as never) : position;
}

function patch(recipe: (block: LayoutBlock) => void): void {
  const next = cloneJson(props.block);
  recipe(next);
  emit("update", next);
}

function setKind(kind: string): void {
  patch((block) => {
    block.kind = kind;
    delete block.params;
  });
}

function filterFields(): string[] {
  return isRecord(props.block.params) && Array.isArray(props.block.params.fields)
    ? (props.block.params.fields as string[])
    : [];
}

function toggleFilterField(name: string, checked: boolean): void {
  patch((block) => {
    if (!isRecord(block.params)) block.params = {};
    const current = filterFields();
    const next = checked ? [...new Set([...current, name])] : current.filter((item) => item !== name);
    block.params.fields = next;
  });
}

function setRelation(value: string): void {
  patch((block) => {
    if (!isRecord(block.params)) block.params = {};
    block.params.relation = value;
  });
}
</script>

<template>
  <div class="layout-block">
    <div class="form-grid two-column">
      <UiField :label="t('common.kind')">
        <SelectInput :model-value="block.kind" :options="kindOptions" @update:model-value="setKind" />
      </UiField>
      <UiField :label="t('common.title')">
        <TextInput :model-value="block.title" @update:model-value="patch((target) => (target.title = $event))" />
      </UiField>
      <UiField v-if="positions?.length" :label="t('common.mode')">
        <SelectInput :model-value="block.position ?? ''" :options="positionOptions" @update:model-value="patch((target) => (target.position = $event))" />
      </UiField>
      <UiField :label="t('common.id')" :help="t('common.optional')">
        <TextInput :model-value="block.id" @update:model-value="patch((target) => (target.id = $event))" />
      </UiField>
    </div>

    <div v-if="block.kind === 'filter-bar'" class="hint-grid compact">
      <label v-for="field in viewFields" :key="field" class="hint-row">
        <input type="checkbox" :checked="filterFields().includes(field)" @change="toggleFilterField(field, ($event.target as HTMLInputElement).checked)" />
        <span>{{ field }}</span>
      </label>
    </div>

    <UiField v-if="block.kind === 'related-list'" :label="t('layout.blockRelation')">
      <SelectInput :model-value="String((block.params as Record<string, unknown> | undefined)?.relation ?? '')" :options="relations" :placeholder="t('common.none')" @update:model-value="setRelation" />
    </UiField>

    <div class="layout-block-actions">
      <button class="icon-button" type="button" :aria-label="t('common.remove')" @click="emit('remove')">×</button>
    </div>
  </div>
</template>
