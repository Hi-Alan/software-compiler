<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { entitiesOf, fieldsOf, viewsOf } from "../../model/access";
import SectionCard from "../ui/SectionCard.vue";

const emit = defineEmits<{ (event: "navigate", id: string): void; (event: "compile"): void }>();
const editor = useEditorState();
const docs = editor.documents;
const bir = computed(() => docs.value.bir);
const entities = computed(() => entitiesOf(bir.value));
const views = computed(() => viewsOf(docs.value.ps));
const fieldCount = computed(() => entities.value.reduce((sum, entity) => sum + fieldsOf(entity).length, 0));

const catalog = computed(() => {
  const meta = editor.metamodel.value;
  return {
    patterns: (meta?.patterns ?? []).map((entry) => entry.name).filter(Boolean),
    layout: meta?.layout?.block_kinds ?? [],
    interact: meta?.interaction_relations
      ? [
          ...(meta.interaction_relations.rule_bound_kinds ?? []),
          ...(meta.interaction_relations.pure_presentation_kinds ?? []),
        ]
      : [],
    fieldTypes: (meta?.field_types ?? []).map((spec) => spec.name),
  };
});

const projectName = computed(() => editor.project.value?.name || editor.project.value?.title || editor.project.value?.id || "");
const compileState = computed(() => editor.compileState.value);
</script>

<template>
  <div class="scenario-page">
    <header class="overview-hero">
      <div>
        <p class="eyebrow">{{ t("overview.title") }}</p>
        <h1>{{ projectName }}</h1>
        <p class="muted">{{ editor.project.value?.path || editor.project.value?.dir || "" }}</p>
      </div>
      <div class="overview-actions">
        <span class="badge" :class="compileState === 'compilable' ? 'badge-success' : 'badge-warning'">{{ compileState }}</span>
        <button class="button button-primary" type="button" @click="emit('compile')">▶ {{ t("common.compile") }}</button>
      </div>
    </header>

    <div class="overview-grid">
      <article class="stat-card"><span class="stat-value">{{ entities.length }}</span><span class="stat-label">{{ t("workspace.entities") }}</span></article>
      <article class="stat-card"><span class="stat-value">{{ fieldCount }}</span><span class="stat-label">{{ t("common.fields") }}</span></article>
      <article class="stat-card"><span class="stat-value">{{ views.length }}</span><span class="stat-label">{{ t("workspace.presentation") }}</span></article>
      <article class="stat-card"><span class="stat-value">{{ catalog.patterns.length }}</span><span class="stat-label">{{ t("overview.patterns") }}</span></article>
    </div>

    <SectionCard :title="t('overview.sections')" :eyebrow="t('overview.startHere')">
      <div class="overview-links">
        <button class="overview-link" type="button" data-testid="overview-app" @click="emit('navigate', 'app:settings')">
          <span class="overview-link-icon" aria-hidden="true">⚙</span>
          <span><strong>{{ t("overview.editApp") }}</strong><small>{{ t("appSettings.identity") }}</small></span>
          <span aria-hidden="true">→</span>
        </button>
        <button class="overview-link" type="button" data-testid="overview-entities" @click="emit('navigate', 'entities')">
          <span class="overview-link-icon" aria-hidden="true">◇</span>
          <span><strong>{{ t("overview.editEntities") }}</strong><small>{{ t("entities.hint") }}</small></span>
          <span aria-hidden="true">→</span>
        </button>
        <button class="overview-link" type="button" data-testid="overview-views" @click="emit('navigate', 'views')">
          <span class="overview-link-icon" aria-hidden="true">▤</span>
          <span><strong>{{ t("overview.editViews") }}</strong><small>{{ t("views.hint") }}</small></span>
          <span aria-hidden="true">→</span>
        </button>
        <button class="overview-link" type="button" @click="emit('navigate', 'compile')">
          <span class="overview-link-icon" aria-hidden="true">▶</span>
          <span><strong>{{ t("workspace.compile") }}</strong><small>{{ t("overview.compileHint") }}</small></span>
          <span aria-hidden="true">→</span>
        </button>
      </div>
    </SectionCard>

    <SectionCard :title="t('overview.catalog')" :eyebrow="t('dashboard.metamodel')">
      <div class="catalog-grid">
        <article class="catalog-card">
          <h3>{{ t("overview.patterns") }} <span class="badge">{{ catalog.patterns.length }}</span></h3>
          <div class="catalog-chips">
            <span v-for="name in catalog.patterns" :key="name" class="badge">{{ name }}</span>
            <span v-if="!catalog.patterns.length" class="muted small">{{ t("overview.noneRegistered") }}</span>
          </div>
        </article>
        <article class="catalog-card">
          <h3>{{ t("overview.layoutAssets") }} <span class="badge">{{ catalog.layout.length }}</span></h3>
          <div class="catalog-chips">
            <span v-for="name in catalog.layout" :key="name" class="badge">{{ name }}</span>
            <span v-if="!catalog.layout.length" class="muted small">{{ t("overview.noneRegistered") }}</span>
          </div>
        </article>
        <article class="catalog-card">
          <h3>{{ t("overview.interactAssets") }} <span class="badge">{{ catalog.interact.length }}</span></h3>
          <div class="catalog-chips">
            <span v-for="name in catalog.interact" :key="name" class="badge">{{ name }}</span>
            <span v-if="!catalog.interact.length" class="muted small">{{ t("overview.noneRegistered") }}</span>
          </div>
        </article>
        <article class="catalog-card">
          <h3>{{ t("overview.fieldTypes") }} <span class="badge">{{ catalog.fieldTypes.length }}</span></h3>
          <div class="catalog-chips">
            <span v-for="name in catalog.fieldTypes" :key="name" class="badge">{{ name }}</span>
          </div>
        </article>
      </div>
    </SectionCard>
  </div>
</template>
