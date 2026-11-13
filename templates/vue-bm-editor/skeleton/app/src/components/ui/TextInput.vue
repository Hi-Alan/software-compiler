<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useDebouncedCommit } from "../../composables/useDebouncedCommit";

const props = withDefaults(
  defineProps<{
    modelValue: string | number | null | undefined;
    placeholder?: string;
    disabled?: boolean;
    readonly?: boolean;
    type?: "text" | "password" | "search";
    multiline?: boolean;
    rows?: number;
    testid?: string;
  }>(),
  { placeholder: "", disabled: false, readonly: false, type: "text", multiline: false, rows: 3, testid: "" },
);
const emit = defineEmits<{ (event: "update:modelValue", value: string): void }>();

const local = ref(props.modelValue == null ? "" : String(props.modelValue));
const element = ref<HTMLInputElement | HTMLTextAreaElement | null>(null);

watch(
  () => props.modelValue,
  (value) => {
    const text = value == null ? "" : String(value);
    if (element.value && document.activeElement === element.value) return;
    if (local.value !== text) local.value = text;
  },
);

onMounted(() => {
  local.value = props.modelValue == null ? "" : String(props.modelValue);
});

function commit(): void {
  const text = props.modelValue == null ? "" : String(props.modelValue);
  if (local.value !== text) emit("update:modelValue", local.value);
}

const { schedule, flush } = useDebouncedCommit(commit);

function onKeydown(event: KeyboardEvent): void {
  if (!props.multiline && event.key === "Enter") {
    event.preventDefault();
    flush();
  }
}
</script>

<template>
  <textarea
    v-if="multiline"
    ref="element"
    v-model="local"
    class="text-input"
    :rows="rows"
    :placeholder="placeholder"
    :disabled="disabled"
    :readonly="readonly"
    :data-testid="testid || undefined"
    @input="schedule"
    @change="flush"
    @blur="flush"
  />
  <input
    v-else
    ref="element"
    v-model="local"
    class="text-input"
    :type="type"
    :placeholder="placeholder"
    :disabled="disabled"
    :readonly="readonly"
    :data-testid="testid || undefined"
    @input="schedule"
    @change="flush"
    @blur="flush"
    @keydown="onKeydown"
  />
</template>
