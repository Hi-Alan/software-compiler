<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import type { Command } from "../types/command";
import { t } from "../i18n";
import { useModalFocus } from "../composables/useModalFocus";
import EmptyState from "./ui/EmptyState.vue";

const props = defineProps<{ open: boolean; commands: Command[] }>();
const emit = defineEmits<{ (event: "close"): void }>();
const query = ref("");
const active = ref(0);
const input = ref<HTMLInputElement | null>(null);
const list = ref<HTMLElement | null>(null);
const backdrop = ref<HTMLElement | null>(null);
const panel = ref<HTMLElement | null>(null);

const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase();
  const items = needle
    ? props.commands.filter((command) => `${command.label} ${command.hint ?? ""} ${command.group ?? ""} ${command.keywords ?? ""}`.toLowerCase().includes(needle))
    : props.commands;
  return items.slice(0, 40);
});

const groups = computed(() => {
  const result = new Map<string, Array<{ command: Command; index: number }>>();
  filtered.value.forEach((command, index) => {
    const key = command.group || t("palette.actions");
    result.set(key, [...(result.get(key) ?? []), { command, index }]);
  });
  return [...result.entries()];
});

watch(
  () => props.open,
  async (open) => {
    if (!open) return;
    query.value = "";
    active.value = 0;
    await nextTick();
    input.value?.focus();
  },
);

watch(filtered, () => {
  active.value = Math.min(active.value, Math.max(0, filtered.value.length - 1));
});

async function execute(command?: Command): Promise<void> {
  if (!command) return;
  emit("close");
  await command.run();
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "ArrowDown") {
    event.preventDefault();
    active.value = Math.min(active.value + 1, filtered.value.length - 1);
    scrollActive();
  } else if (event.key === "ArrowUp") {
    event.preventDefault();
    active.value = Math.max(active.value - 1, 0);
    scrollActive();
  } else if (event.key === "Enter") {
    event.preventDefault();
    void execute(filtered.value[active.value]);
  }
}

// Esc, the Tab loop and focus restore are the same here as in every other modal panel.
const { onKeydown: onModalKeydown } = useModalFocus({
  active: () => props.open,
  backdrop,
  panel,
  initial: () => input.value,
  onEscape: () => emit("close"),
});

function onPaletteKeydown(event: KeyboardEvent): void {
  onModalKeydown(event);
  onKeydown(event);
}

function scrollActive(): void {
  nextTick(() => list.value?.querySelector<HTMLElement>('[data-active="true"]')?.scrollIntoView({ block: "nearest" }));
}

onMounted(() => {
  if (props.open) input.value?.focus();
});
</script>

<template>
  <div v-if="open" ref="backdrop" class="palette-backdrop" @click.self="emit('close')">
    <section ref="panel" class="command-palette" role="dialog" aria-modal="true" :aria-label="t('palette.search')" @keydown="onPaletteKeydown">
      <div class="palette-search">
        <span aria-hidden="true">⌕</span>
        <input ref="input" v-model="query" type="search" :placeholder="t('palette.search')" :aria-label="t('palette.search')" autocomplete="off" />
        <kbd>Esc</kbd>
      </div>
      <div ref="list" class="palette-results" role="listbox" :aria-label="t('palette.actions')">
        <div v-for="[group, items] in groups" :key="group" class="palette-group">
          <p class="eyebrow">{{ group }}</p>
          <button
            v-for="entry in items"
            :key="entry.command.id"
            type="button"
            role="option"
            :aria-selected="active === entry.index"
            :data-active="active === entry.index"
            class="palette-item"
            :class="{ active: active === entry.index }"
            @mouseenter="active = entry.index"
            @click="execute(entry.command)"
          >
            <span class="palette-item-copy"><strong>{{ entry.command.label }}</strong><small v-if="entry.command.hint">{{ entry.command.hint }}</small></span>
            <kbd v-if="entry.command.shortcut">{{ entry.command.shortcut }}</kbd>
          </button>
        </div>
        <EmptyState v-if="!filtered.length" :title="t('palette.empty')" :icon="''" compact />
      </div>
      <footer class="palette-footer"><span>{{ t("palette.upDown") }}</span><span>{{ t("palette.enter") }}</span><span>{{ t("palette.esc") }}</span></footer>
    </section>
  </div>
</template>
