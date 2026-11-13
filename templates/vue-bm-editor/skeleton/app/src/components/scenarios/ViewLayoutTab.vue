<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { useDialog } from "../../composables/useDialog";
import { blocksOfLayout, cloneJson, entitiesOf, isRecord, viewsOf } from "../../model/access";
import type { LayoutBlock, LayoutDecl } from "../../model/types";
import SectionCard from "../ui/SectionCard.vue";
import LayoutEditor from "./LayoutEditor.vue";
import LayoutBlockEditor from "./LayoutBlockEditor.vue";
import { panelId, tabId } from "../ui/tabs";
import EmptyState from "../ui/EmptyState.vue";

const props = defineProps<{ viewIndex: number }>();
const editor = useEditorState();
const { confirm } = useDialog();
const docs = editor.documents;
const view = computed(() => viewsOf(docs.value.ps)[props.viewIndex]);
const host = computed(() => entitiesOf(docs.value.bir).find((entity) => entity.name === view.value?.entity));
const layout = computed<LayoutDecl | null>(() => (isRecord(view.value?.layout) ? (view.value?.layout as LayoutDecl) : null));
const modes = computed(() => editor.metamodel.value?.layout?.layout_modes ?? {});
const blockKinds = computed(() => editor.metamodel.value?.layout?.block_kinds ?? ["stat-bar", "breakdown-table", "filter-bar", "related-list"]);
const arranges = computed(() => editor.metamodel.value?.layout?.arranges ?? ["stack", "row", "grid"]);
const positions = computed(() => editor.metamodel.value?.layout?.legacy_positions ?? ["top", "bottom", "sidebar"]);
const maxDepth = computed(() => editor.metamodel.value?.layout?.max_depth ?? 3);
const viewFields = computed(() =>
  Array.from(new Set([...(view.value?.columns ?? []).map((column) => column.name), ...(view.value?.fields ?? [])])).filter(Boolean),
);
const relations = computed(() => (host.value?.relations ?? []).map((relation) => ({ value: relation.name, label: `${relation.name} → ${relation.target}` })));
const errors = computed(() => editor.errors.value.filter((issue) => issue.viewId === view.value?.id && issue.tab === "layout"));
const isLegacy = computed(() => Boolean(layout.value && Array.isArray(layout.value.blocks) && !layout.value.mode));

function commit(next: LayoutDecl | null): void {
  editor.mutate(t("layout.title"), (draft) => {
    const target = draft.ps.views?.[props.viewIndex];
    if (!target) return;
    if (next) target.layout = next;
    else delete target.layout;
  });
}

function addMode(): void {
  const first = Object.keys(modes.value)[0] ?? "side-main";
  commit({ mode: first, slots: {}, side: first === "side-main" ? "end" : undefined });
}

function addLegacy(): void {
  commit({ blocks: [] });
}

async function removeLayout(): Promise<void> {
  const accepted = await confirm({ title: t("layout.remove"), message: t("common.confirmDelete"), confirmLabel: t("common.delete"), tone: "danger" });
  if (!accepted) return;
  commit(null);
}

function legacyBlocks(): LayoutBlock[] {
  return blocksOfLayout(layout.value);
}

function setLegacyBlock(index: number, block: LayoutBlock): void {
  const next = cloneJson(layout.value ?? { blocks: [] });
  if (!Array.isArray(next.blocks)) next.blocks = [];
  next.blocks[index] = block;
  commit(next);
}

function removeLegacyBlock(index: number): void {
  const next = cloneJson(layout.value ?? { blocks: [] });
  next.blocks?.splice(index, 1);
  commit(next);
}

function addLegacyBlock(): void {
  const next = cloneJson(layout.value ?? { blocks: [] });
  if (!Array.isArray(next.blocks)) next.blocks = [];
  next.blocks.push({ kind: blockKinds.value[0] ?? "stat-bar", position: positions.value[0] ?? "top", title: t("layout.blocks") });
  commit(next);
}
</script>

<template>
  <section class="tab-panel" role="tabpanel" :id="panelId('view', 'layout')" :aria-labelledby="tabId('view', 'layout')" tabindex="0">
    <EmptyState v-if="!layout" :title="t('layout.title')" :hint="t('layout.hint', { depth: maxDepth })" icon="▥">
      <div class="scenario-actions">
        <button class="button button-primary button-compact" type="button" data-testid="layout-add-mode" @click="addMode">＋ {{ t("layout.addMode") }}</button>
        <button class="button button-ghost button-compact" type="button" data-testid="layout-add-legacy" @click="addLegacy">＋ {{ t("layout.legacy") }}</button>
      </div>
    </EmptyState>

    <template v-else>
      <div class="layout-toolbar">
        <span class="badge">{{ isLegacy ? t("layout.legacy") : layout.mode }}</span>
        <button class="button button-ghost button-compact" type="button" @click="removeLayout">{{ t("layout.remove") }}</button>
      </div>

      <SectionCard v-if="isLegacy" :title="t('layout.legacy')" :hint="t('layout.hint', { depth: maxDepth })">
        <LayoutBlockEditor
          v-for="(block, index) in legacyBlocks()"
          :key="index"
          :block="block"
          :block-kinds="blockKinds"
          :positions="positions"
          :view-fields="viewFields"
          :relations="relations"
          @update="setLegacyBlock(index, $event)"
          @remove="removeLegacyBlock(index)"
        />
        <button class="button button-ghost button-compact" type="button" data-testid="layout-add-block" @click="addLegacyBlock">＋ {{ t("layout.addBlock") }}</button>
      </SectionCard>

      <LayoutEditor
        v-else
        :layout="layout"
        :depth="1"
        :modes="modes"
        :block-kinds="blockKinds"
        :arranges="arranges"
        :view-fields="viewFields"
        :relations="relations"
        @update="commit"
      />
      <p class="field-help">{{ t("layout.hint", { depth: maxDepth }) }}</p>
    </template>

    <div v-if="errors.length" class="issue-box">
      <p v-for="issue in errors" :key="issue.id" class="field-error">{{ issue.message }}</p>
    </div>
  </section>
</template>
