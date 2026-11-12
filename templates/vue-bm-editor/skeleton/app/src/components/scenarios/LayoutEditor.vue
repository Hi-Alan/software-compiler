<script setup lang="ts">
import { computed } from "vue";
import type { LayoutModeDef } from "../../types/editor";
import { t } from "../../i18n";
import { blocksOfSlot, cloneJson, isArrange, isMainSlot, isNestedLayout, isRecord, layoutModeOf, slotShape } from "../../model/access";
import type { LayoutArrange, LayoutBlock, LayoutDecl, LayoutSlot } from "../../model/types";
import type { Option } from "../../scenarios/options";
import UiField from "../ui/UiField.vue";
import NumberInput from "../ui/NumberInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import SectionCard from "../ui/SectionCard.vue";
import LayoutBlockEditor from "./LayoutBlockEditor.vue";

const props = defineProps<{
  layout: LayoutDecl;
  depth: number;
  modes: Record<string, LayoutModeDef>;
  blockKinds: string[];
  arranges: string[];
  viewFields: string[];
  relations: Option[];
}>();
const emit = defineEmits<{ (event: "update", value: LayoutDecl): void }>();

const maxDepth = 3;
const mode = computed(() => layoutModeOf(props.layout));
const modeOptions = computed(() => Object.keys(props.modes).map((value) => ({ value, label: modeLabel(value) })));
const definition = computed<LayoutModeDef | undefined>(() => props.modes[mode.value]);
const slots = computed<Record<string, LayoutSlot>>(() => (isRecord(props.layout.slots) ? (props.layout.slots as Record<string, LayoutSlot>) : {}));
const slotNames = computed(() => definition.value?.slots ?? []);
const shapeOptions = computed<Option[]>(() => {
  const options: Option[] = [
    { value: "main", label: t("layout.slotShape.main") },
    { value: "blocks", label: t("layout.slotShape.blocks") },
    { value: "arrange", label: t("layout.slotShape.arrange") },
    { value: "empty", label: t("layout.slotShape.empty") },
  ];
  if (definition.value?.nestable !== false && props.depth < maxDepth) {
    options.splice(3, 0, { value: "nested", label: t("layout.slotShape.nested") });
  }
  return options;
});
const arrangeOptions = computed(() => props.arranges.map((value) => ({ value, label: arrangeLabel(value) })));

function modeLabel(value: string): string {
  const known = ["side-main", "dbl-side", "stack-2", "stack-3", "nsew"];
  return known.includes(value) ? t(`layout.mode.${value}` as never) : value;
}
function arrangeLabel(value: string): string {
  const known = ["stack", "row", "grid"];
  return known.includes(value) ? t(`layout.arrange.${value}` as never) : value;
}

function commit(next: LayoutDecl): void {
  emit("update", next);
}

function patch(recipe: (layout: LayoutDecl) => void): void {
  const next = cloneJson(props.layout);
  recipe(next);
  commit(next);
}

function setMode(value: string): void {
  patch((layout) => {
    layout.mode = value;
    delete layout.blocks;
    layout.slots = {};
    delete layout.side;
    if (value === "side-main") layout.side = "end";
  });
}

function currentSlot(name: string): LayoutSlot | undefined {
  return slots.value[name];
}

function shapeOf(name: string): string {
  const slot = currentSlot(name);
  if (slot === undefined && definition.value?.main_slot === name) return "main";
  return slotShape(slot);
}

function setShape(name: string, shape: string): void {
  patch((layout) => {
    if (!isRecord(layout.slots)) layout.slots = {};
    if (shape === "main") layout.slots[name] = "$main";
    else if (shape === "blocks") layout.slots[name] = [];
    else if (shape === "arrange") layout.slots[name] = { arrange: props.arranges[0] ?? "stack", items: [] };
    else if (shape === "nested") layout.slots[name] = { mode: firstNestableMode(), slots: {} };
    else delete layout.slots[name];
  });
}

function firstNestableMode(): string {
  const entry = Object.entries(props.modes).find(([, value]) => value.nestable !== false);
  return entry?.[0] ?? "stack-2";
}

function patchSlot(name: string, recipe: (slot: LayoutSlot) => void): void {
  const slot = currentSlot(name);
  if (slot === undefined) return;
  const next = cloneJson(slot);
  recipe(next);
  patch((layout) => {
    if (!isRecord(layout.slots)) layout.slots = {};
    layout.slots[name] = next;
  });
}

function blocks(name: string): LayoutBlock[] {
  return blocksOfSlot(currentSlot(name));
}

function addBlock(name: string): void {
  patchSlot(name, (slot) => {
    if (!Array.isArray(slot)) return;
    slot.push({ kind: props.blockKinds[0] ?? "stat-bar", title: t("layout.blocks") });
  });
}

function updateBlock(name: string, index: number, block: LayoutBlock): void {
  patchSlot(name, (slot) => {
    if (Array.isArray(slot) && slot[index]) slot[index] = block;
  });
}

function removeBlock(name: string, index: number): void {
  patchSlot(name, (slot) => {
    if (Array.isArray(slot)) slot.splice(index, 1);
  });
}

function arrangeOf(name: string): LayoutArrange | undefined {
  const slot = currentSlot(name);
  return isArrange(slot) ? (slot as unknown as LayoutArrange) : undefined;
}

function patchArrange(name: string, recipe: (arrange: LayoutArrange) => void): void {
  patchSlot(name, (slot) => {
    if (isArrange(slot)) recipe(slot as unknown as LayoutArrange);
  });
}

function arrangeItems(name: string): Array<string | LayoutBlock> {
  return arrangeOf(name)?.items ?? [];
}

function addArrangeBlock(name: string): void {
  const arrange = arrangeOf(name);
  if (!arrange) return;
  patchArrange(name, (target) => {
    if (!Array.isArray(target.items)) target.items = [];
    target.items.push({ kind: props.blockKinds[0] ?? "stat-bar", title: t("layout.blocks") });
  });
}

function addArrangeMain(name: string): void {
  patchArrange(name, (target) => {
    if (!Array.isArray(target.items)) target.items = [];
    target.items.push("$main");
  });
}

function updateArrangeBlock(name: string, index: number, block: LayoutBlock): void {
  patchArrange(name, (target) => {
    if (Array.isArray(target.items) && typeof target.items[index] === "object") target.items[index] = block;
  });
}

function removeArrangeItem(name: string, index: number): void {
  patchArrange(name, (target) => {
    if (Array.isArray(target.items)) target.items.splice(index, 1);
  });
}

function nested(name: string): LayoutDecl | undefined {
  const slot = currentSlot(name);
  return isNestedLayout(slot) ? slot : undefined;
}

function setNested(name: string, value: LayoutDecl): void {
  patch((layout) => {
    if (!isRecord(layout.slots)) layout.slots = {};
    layout.slots[name] = value;
  });
}

function hasMainInItems(name: string): boolean {
  return arrangeItems(name).some((item) => isMainSlot(item as LayoutSlot));
}
</script>

<template>
  <SectionCard :title="depth > 1 ? t('layout.nested') : t('layout.title')" :eyebrow="depth > 1 ? `#${depth}` : ''">
    <div class="form-grid two-column">
      <UiField :label="t('layout.mode')" required>
        <SelectInput :model-value="mode" :options="modeOptions" @update:model-value="setMode" />
      </UiField>
      <UiField v-if="mode === 'side-main'" :label="t('layout.side')">
        <SelectInput
          :model-value="layout.side ?? 'end'"
          :options="[
            { value: 'start', label: 'start' },
            { value: 'end', label: 'end' },
          ]"
          @update:model-value="patch((target) => (target.side = $event))"
        />
      </UiField>
    </div>

    <div class="layout-slots">
      <article v-for="slotName in slotNames" :key="slotName" class="layout-slot">
        <header class="layout-slot-head">
          <strong>{{ slotName }}</strong>
          <span v-if="definition?.main_slot === slotName" class="badge badge-required">{{ t("layout.main") }}</span>
          <SelectInput :model-value="shapeOf(slotName)" :options="shapeOptions" @update:model-value="setShape(slotName, $event)" />
        </header>

        <div v-if="shapeOf(slotName) === 'main'" class="main-marker">{{ t("layout.isMain") }}</div>

        <template v-else-if="shapeOf(slotName) === 'blocks'">
          <LayoutBlockEditor
            v-for="(block, index) in blocks(slotName)"
            :key="index"
            :block="block"
            :block-kinds="blockKinds"
            :view-fields="viewFields"
            :relations="relations"
            @update="updateBlock(slotName, index, $event)"
            @remove="removeBlock(slotName, index)"
          />
          <button class="button button-ghost button-compact" type="button" @click="addBlock(slotName)">＋ {{ t("layout.addBlock") }}</button>
        </template>

        <template v-else-if="shapeOf(slotName) === 'arrange'">
          <div class="form-grid two-column">
            <UiField :label="t('layout.arrange')">
              <SelectInput :model-value="arrangeOf(slotName)?.arrange ?? 'stack'" :options="arrangeOptions" @update:model-value="patchArrange(slotName, (target) => (target.arrange = $event))" />
            </UiField>
            <UiField v-if="arrangeOf(slotName)?.arrange === 'grid'" :label="t('layout.columns')">
              <NumberInput :model-value="arrangeOf(slotName)?.columns" :min="1" :max="6" @update:model-value="patchArrange(slotName, (target) => (target.columns = $event ?? 2))" />
            </UiField>
          </div>
          <div v-for="(item, index) in arrangeItems(slotName)" :key="index" class="arrange-item">
            <template v-if="typeof item === 'string'">
              <span class="badge badge-required">{{ t("layout.slotShape.main") }}</span>
              <button class="icon-button" type="button" @click="removeArrangeItem(slotName, index)">×</button>
            </template>
            <template v-else>
              <LayoutBlockEditor
                :block="item"
                :block-kinds="blockKinds"
                :view-fields="viewFields"
                :relations="relations"
                @update="updateArrangeBlock(slotName, index, $event)"
                @remove="removeArrangeItem(slotName, index)"
              />
            </template>
          </div>
          <div class="layout-actions">
            <button class="button button-ghost button-compact" type="button" @click="addArrangeBlock(slotName)">＋ {{ t("layout.addBlock") }}</button>
            <button v-if="!hasMainInItems(slotName)" class="button button-ghost button-compact" type="button" @click="addArrangeMain(slotName)">＋ {{ t("layout.main") }}</button>
          </div>
        </template>

        <template v-else-if="shapeOf(slotName) === 'nested' && nested(slotName)">
          <LayoutEditor
            :layout="nested(slotName)!"
            :depth="depth + 1"
            :modes="modes"
            :block-kinds="blockKinds"
            :arranges="arranges"
            :view-fields="viewFields"
            :relations="relations"
            @update="setNested(slotName, $event)"
          />
        </template>

        <p v-else class="muted small">{{ t("layout.emptySlot") }}</p>
      </article>
    </div>
  </SectionCard>
</template>
