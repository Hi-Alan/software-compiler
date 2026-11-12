<script setup lang="ts">
import { computed, ref } from "vue";
import { t } from "../i18n";
import type { ClientIssue } from "../model/validate";
import type { CompletenessFinding, Diagnostic } from "../types/editor";

const props = withDefaults(
  defineProps<{
    diagnostics: Diagnostic[];
    completeness: CompletenessFinding[];
    issues?: ClientIssue[];
    loading?: boolean;
    compact?: boolean;
  }>(),
  { issues: () => [], loading: false, compact: false },
);
const emit = defineEmits<{
  (event: "jump", location: string, doc?: string): void;
  (event: "select-client", issue: ClientIssue): void;
  (event: "refresh"): void;
}>();
const filter = ref("all");

type Row =
  | { kind: "client"; issue: ClientIssue; severity: string }
  | { kind: "diagnostic"; item: Diagnostic; severity: string }
  | { kind: "completeness"; item: CompletenessFinding; severity: string };

function severityOf(value: string | undefined): string {
  return String(value ?? "warning").toLowerCase();
}

const rows = computed<Row[]>(() => [
  ...props.issues.map((issue) => ({ kind: "client" as const, issue, severity: issue.severity })),
  ...props.diagnostics.map((item) => ({
    kind: "diagnostic" as const,
    item,
    severity: severityOf(String(item.severity ?? "warning")),
  })),
  ...props.completeness.map((item) => ({
    kind: "completeness" as const,
    item,
    severity: severityOf(String(item.severity ?? "info")),
  })),
]);

const shown = computed(() => {
  if (filter.value === "all") return rows.value;
  return rows.value.filter((row) => row.severity.includes(filter.value));
});
const errorCount = computed(() => rows.value.filter((row) => row.severity === "error").length);
const warnCount = computed(() => rows.value.filter((row) => row.severity.includes("warn") || row.severity === "info").length);
const clientCount = computed(() => props.issues.length);

function codeOf(row: Row): string {
  if (row.kind === "client") return "EDITOR";
  return String(row.item.code ?? (row.kind === "completeness" ? "COMP" : "FINDING"));
}
function messageOf(row: Row): string {
  if (row.kind === "client") return row.issue.message;
  return String(row.item.message ?? row.item.code ?? "—");
}
function locationOf(row: Row): string {
  if (row.kind === "client") return row.issue.path;
  const item = row.item as Diagnostic & CompletenessFinding;
  return String(item.location ?? item.path ?? item.entity ?? "");
}
function kindLabel(row: Row): string {
  if (row.kind === "client") return t("diagnostics.client");
  if (row.kind === "diagnostic") return t("diagnostics.compiler");
  return t("diagnostics.completenessLabel");
}

function activate(row: Row): void {
  if (row.kind === "client") emit("select-client", row.issue);
  else emit("jump", locationOf(row), (row.item as Diagnostic).doc);
}
</script>

<template>
  <section class="diagnostic-panel" :class="{ compact }" aria-label="Diagnostics">
    <header class="panel-head sticky">
      <div class="diagnostic-title">
        <p class="eyebrow">{{ t("workspace.inspector") }}</p>
        <h2>{{ t("diagnostics.title") }}</h2>
      </div>
      <button class="icon-button" type="button" :aria-label="t('diagnostics.refresh')" @click="emit('refresh')">↻</button>
    </header>
    <div class="diagnostic-summary">
      <span class="badge badge-danger">{{ t("diagnostics.errors", { count: errorCount }) }}</span>
      <span class="badge badge-warning">{{ t("diagnostics.warnings", { count: warnCount }) }}</span>
      <span class="badge badge-subtle">{{ t("diagnostics.total", { count: rows.length }) }}</span>
      <span v-if="clientCount" class="badge">{{ t("diagnostics.editor") }} {{ clientCount }}</span>
    </div>
    <div class="filter-chips" role="group" :aria-label="t('diagnostics.filterLabel')">
      <button v-for="value in ['all', 'error', 'warning', 'info']" :key="value" type="button" :class="{ active: filter === value }" @click="filter = value">
        {{ value === "all" ? t("common.all") : value === "error" ? t("common.error") : value === "warning" ? t("common.warning") : t("common.info") }}
      </button>
    </div>
    <div v-if="loading" class="skeleton-list compact-skeleton"><div v-for="n in 3" :key="n" class="skeleton-row"></div></div>
    <div v-else-if="!shown.length" class="state-card empty-state compact-empty" role="status">
      <div class="empty-illustration" aria-hidden="true">✓</div>
      <p>{{ rows.length ? t("diagnostics.emptyFilter") : t("diagnostics.empty") }}</p>
    </div>
    <ul v-else class="diagnostic-list">
      <li v-for="(row, index) in shown" :key="index" class="diagnostic-item" :class="`severity-${row.severity}`">
        <button class="diagnostic-button" type="button" :aria-label="`${codeOf(row)}: ${messageOf(row)}`" @click="activate(row)">
          <span class="diagnostic-severity" aria-hidden="true">{{ row.severity === "error" ? "!" : "•" }}</span>
          <span class="diagnostic-copy">
            <span class="diagnostic-code">{{ codeOf(row) }} <small>{{ kindLabel(row) }}</small></span>
            <span class="diagnostic-message">{{ messageOf(row) }}</span>
            <small v-if="locationOf(row)" class="diagnostic-location">{{ locationOf(row) }}</small>
          </span>
        </button>
      </li>
    </ul>
  </section>
</template>
