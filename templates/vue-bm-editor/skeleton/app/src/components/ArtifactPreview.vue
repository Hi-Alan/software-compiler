<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { CompileArtifact } from "../types/editor";
import { t } from "../i18n";

const props = defineProps<{ artifacts: CompileArtifact[]; output?: string; compiling?: boolean }>();
const selected = ref(0);
const wrap = ref(false);

watch(() => props.artifacts, () => { selected.value = 0; }, { deep: true });
const active = computed(() => props.artifacts[selected.value]);
const content = computed(() => active.value?.content ?? active.value?.text ?? (!props.artifacts.length ? props.output ?? "" : ""));
const language = computed(() => active.value?.language || active.value?.path.split(".").pop() || "text");
</script>

<template>
  <section class="artifact-preview" :aria-label="t('compile.artifacts')">
    <header class="panel-head">
      <div><p class="eyebrow">{{ t("compile.output") }}</p><h2>{{ t("compile.artifacts") }}</h2></div>
      <label class="checkbox-label"><input v-model="wrap" type="checkbox" /> {{ t("compile.wrap") }}</label>
    </header>
    <div v-if="compiling" class="skeleton-list compact-skeleton" :aria-label="t('workspace.compiling')"><div v-for="n in 4" :key="n" class="skeleton-row"></div></div>
    <div v-else-if="!artifacts.length && !output" class="state-card empty-state compact-empty">
      <div class="empty-illustration" aria-hidden="true">▤</div>
      <h3>{{ t("compile.noArtifacts") }}</h3>
      <p>{{ t("compile.noArtifactsHint") }}</p>
    </div>
    <div v-else class="artifact-layout">
      <nav class="artifact-list" :aria-label="t('compile.artifacts')">
        <button
          v-for="(artifact, index) in artifacts"
          :key="`${artifact.path}-${index}`"
          type="button"
          :class="{ active: selected === index }"
          :title="artifact.path"
          @click="selected = index"
        >
          <span class="artifact-icon" aria-hidden="true">◇</span>
          <span>{{ artifact.name || artifact.title || artifact.path }}</span>
        </button>
        <button v-if="!artifacts.length && output" type="button" class="active">{{ t("compile.output") }}</button>
      </nav>
      <div class="artifact-code-wrap">
        <div class="artifact-code-head"><span>{{ active?.path || t("compile.output") }}</span><span class="badge badge-subtle">{{ language }}</span></div>
        <pre class="artifact-code" :class="{ wrap }"><code>{{ content }}</code></pre>
      </div>
    </div>
  </section>
</template>
