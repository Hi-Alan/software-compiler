<script setup lang="ts">
import { nextTick, ref } from "vue";
import { panelId, tabId } from "./tabs";

const props = defineProps<{
  tabs: Array<{ id: string; label: string; badge?: string | number }>;
  active: string;
  /** Ids must be unique on the page; two tab bars can be mounted at once. */
  idPrefix?: string;
  ariaLabel?: string;
}>();
const emit = defineEmits<{ (event: "select", id: string): void }>();

const prefix = props.idPrefix || "tabs";
const buttons = ref<HTMLButtonElement[]>([]);

function select(id: string): void {
  emit("select", id);
}

/** Roving tabindex: only the active tab is in the tab order, arrows move within it. */
function onKeydown(event: KeyboardEvent, index: number): void {
  const last = props.tabs.length - 1;
  const moves: Record<string, number> = {
    ArrowRight: index === last ? 0 : index + 1,
    ArrowLeft: index === 0 ? last : index - 1,
    Home: 0,
    End: last,
  };
  const next = moves[event.key];
  if (next === undefined) return;
  event.preventDefault();
  const target = props.tabs[next];
  if (!target) return;
  select(target.id);
  void nextTick(() => buttons.value[next]?.focus());
}
</script>

<template>
  <div class="tabs-bar" role="tablist" :aria-label="ariaLabel || undefined">
    <!-- Only the shown panel is in the DOM, so only the selected tab may point at one;
         a hidden tab would otherwise carry a dangling IDREF. -->
    <button
      v-for="(tab, index) in tabs"
      :id="tabId(prefix, tab.id)"
      :key="tab.id"
      ref="buttons"
      type="button"
      role="tab"
      :aria-selected="active === tab.id"
      :aria-controls="active === tab.id ? panelId(prefix, tab.id) : undefined"
      :tabindex="active === tab.id ? 0 : -1"
      :class="{ active: active === tab.id }"
      :data-testid="`tab-${tab.id}`"
      @click="select(tab.id)"
      @keydown="onKeydown($event, index)"
    >
      {{ tab.label }}
      <span v-if="tab.badge !== undefined && tab.badge !== ''" class="tab-badge">{{ tab.badge }}</span>
    </button>
  </div>
</template>
