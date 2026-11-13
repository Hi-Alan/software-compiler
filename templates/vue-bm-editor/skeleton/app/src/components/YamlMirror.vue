<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import type { JsonValue } from "../types/editor";
import type { Docs } from "../model/types";
import { t } from "../i18n";
import { tabId } from "./ui/tabs";
import { lineDiff, toYaml, type DiffLine } from "../composables/useYaml";

const props = defineProps<{
  documents: Docs;
  savedDocuments: Docs;
  dirty?: boolean;
}>();
const activeDoc = ref<"bir" | "ps">("bir");
const mode = ref<"mirror" | "diff">("mirror");
const copied = ref(false);
// Collapsed by default: the read-only mirror must not own most of the viewport.
const expanded = ref(false);
const bodyId = "yaml-mirror-body";
// The prefix keeps these ids unique when other tab bars are mounted on the page.
const prefix = "yaml";

const ids = computed(() => ["bir", "ps"] as const);
const current = computed(() => activeDoc.value);
const currentLabel = computed(() => (current.value === "bir" ? t("yaml.bir") : t("yaml.ps")));
const generated = computed(() => toYaml((props.documents[current.value] ?? {}) as unknown as JsonValue));
const saved = computed(() => toYaml((props.savedDocuments[current.value] ?? {}) as unknown as JsonValue));
const diff = computed<DiffLine[]>(() => lineDiff(saved.value, generated.value));
const changedLines = computed(() => diff.value.filter((line) => line.kind !== "same").length);
const lineCount = computed(() => {
  const text = generated.value.replace(/\n$/, "");
  return text ? text.split("\n").length : 0;
});

/** Roving tabindex for the document tabs: only the selected tab is in the tab order. */
function onTabKey(event: KeyboardEvent, index: number): void {
  const last = ids.value.length - 1;
  const moves: Record<string, number> = {
    ArrowRight: index === last ? 0 : index + 1,
    ArrowLeft: index === 0 ? last : index - 1,
    Home: 0,
    End: last,
  };
  const next = moves[event.key];
  if (next === undefined) return;
  event.preventDefault();
  const target = ids.value[next];
  if (!target) return;
  activeDoc.value = target;
  void nextTick(() => document.getElementById(tabId(prefix, target))?.focus());
}

function setMode(next: "mirror" | "diff"): void {
  mode.value = next;
  if (next === "diff") expanded.value = true;
}

function textOf(value: unknown): string {
  return value === undefined || value === null ? "" : String(value);
}

async function copy(): Promise<void> {
  try {
    const text =
      mode.value === "diff"
        ? diff.value.map((line) => `${line.kind === "add" ? "+" : line.kind === "remove" ? "-" : " "} ${textOf(line.right ?? line.left)}`).join("\n")
        : generated.value;
    await navigator.clipboard.writeText(text);
    copied.value = true;
    setTimeout(() => (copied.value = false), 1600);
  } catch {
    copied.value = false;
  }
}
</script>

<template>
  <section class="yaml-mirror" :aria-label="t('yaml.readonly')">
    <div class="yaml-bar">
      <div class="yaml-tabs" role="tablist" :aria-label="t('yaml.readonly')">
        <button
          v-for="(id, index) in ids"
          :id="tabId(prefix, id)"
          :key="id"
          role="tab"
          type="button"
          :aria-selected="current === id"
          :aria-controls="bodyId"
          :tabindex="current === id ? 0 : -1"
          :class="{ active: current === id }"
          @click="activeDoc = id"
          @keydown="onTabKey($event, index)"
        >{{ id === "bir" ? t("yaml.bir") : t("yaml.ps") }}</button>
      </div>
      <div class="yaml-actions">
        <div class="segmented" role="group" :aria-label="t('yaml.readonly')">
          <button type="button" :class="{ active: mode === 'mirror' }" @click="mode = 'mirror'">{{ t("yaml.mirror") }}</button>
          <button type="button" :class="{ active: mode === 'diff' }" @click="setMode('diff')">{{ t("yaml.diff") }} <span v-if="changedLines" class="diff-count">{{ changedLines }}</span></button>
        </div>
        <span v-if="dirty" class="badge badge-warning">{{ t("yaml.pending") }}</span>
        <button class="button button-ghost button-compact" type="button" @click="copy">{{ copied ? t("common.copied") : t("common.copy") }}</button>
        <button
          class="button button-ghost button-compact"
          type="button"
          :aria-expanded="expanded"
          :aria-controls="bodyId"
          @click="expanded = !expanded"
        >{{ expanded ? t("yaml.collapse") : t("yaml.expand") }}</button>
      </div>
    </div>
    <div v-if="expanded" :id="bodyId" class="yaml-content" role="tabpanel" :aria-labelledby="tabId(prefix, current)" tabindex="0">
      <pre v-if="mode === 'mirror'"><code>{{ generated }}</code></pre>
      <div v-else-if="!diff.length" class="state-card compact-empty"><p>{{ t("yaml.noDiff") }}</p></div>
      <div v-else class="diff-view" role="table" :aria-label="`${currentLabel} ${t('yaml.diff')}`">
        <div v-for="(line, index) in diff" :key="index" class="diff-line" :class="`diff-${line.kind}`" role="row">
          <span class="diff-gutter" aria-hidden="true">{{ line.kind === "add" ? "+" : line.kind === "remove" ? "−" : " " }}</span>
          <code>{{ textOf(line.right ?? line.left) }}</code>
        </div>
      </div>
    </div>
    <p v-else :id="bodyId" class="yaml-summary" role="tabpanel" :aria-labelledby="tabId(prefix, current)" tabindex="0">{{ t("yaml.readonly") }} · {{ t("yaml.lines", { count: lineCount }) }}</p>
  </section>
</template>
