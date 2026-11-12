<script setup lang="ts">
import { computed } from "vue";
import { t } from "../../i18n";
import { useEditorState } from "../../composables/useEditorState";
import { isRecord, uniqueName, versionAtLeast } from "../../model/access";
import type { UnitDimension } from "../../model/types";
import { useToasts } from "../../composables/useToasts";
import UiField from "../ui/UiField.vue";
import TextInput from "../ui/TextInput.vue";
import NumberInput from "../ui/NumberInput.vue";
import SelectInput from "../ui/SelectInput.vue";
import SectionCard from "../ui/SectionCard.vue";

const editor = useEditorState();
const toasts = useToasts();
const docs = editor.documents;
const version = computed(() => String(docs.value.bir.version ?? ""));
const gate = computed(() => !versionAtLeast(version.value, "0.4"));
const dimensions = computed(() => {
  const units = isRecord(docs.value.bir.units) ? docs.value.bir.units : {};
  return Object.entries(units).sort(([left], [right]) => left.localeCompare(right));
});
const errors = computed(() => editor.errors.value.filter((issue) => issue.scope === "units"));

function issueAt(path: string): string {
  return errors.value.find((issue) => issue.path === path)?.message ?? "";
}

function ensureUnits(draft: typeof docs.value): Record<string, UnitDimension> {
  if (!isRecord(draft.bir.units)) draft.bir.units = {};
  return draft.bir.units as Record<string, UnitDimension>;
}

function renameDimension(from: string, to: string): void {
  const name = to.trim();
  if (!name || name === from) return;
  editor.mutate(t("units.dimension"), (draft) => {
    const units = ensureUnits(draft);
    if (units[name]) {
      toasts.error(t("validation.duplicate", { field: t("units.dimension") }));
      return;
    }
    const dimension = units[from];
    if (!dimension) return;
    delete units[from];
    units[name] = dimension;
  });
}

function addDimension(): void {
  editor.mutate(t("units.addDimension"), (draft) => {
    const units = ensureUnits(draft);
    const name = uniqueName("dimension", Object.keys(units));
    units[name] = { standard: "ea", members: [{ unit: "ea", to_base: 1, scale: 0 }] };
  });
}

function removeDimension(name: string): void {
  editor.mutate(t("units.title"), (draft) => {
    const units = ensureUnits(draft);
    delete units[name];
    if (Object.keys(units).length === 0) delete draft.bir.units;
  });
}

function setStandard(name: string, standard: string): void {
  editor.mutate(t("units.standard"), (draft) => {
    const dimension = ensureUnits(draft)[name];
    if (dimension) dimension.standard = standard;
  });
}

function setMember(name: string, index: number, patch: { unit?: string; to_base?: number | null; scale?: number | null }): void {
  editor.mutate(t("units.members"), (draft) => {
    const member = ensureUnits(draft)[name]?.members?.[index];
    if (!member) return;
    if (patch.unit !== undefined) member.unit = patch.unit;
    if (patch.to_base !== undefined) member.to_base = patch.to_base ?? 1;
    if (patch.scale !== undefined) member.scale = patch.scale ?? 0;
  });
}

function addMember(name: string): void {
  editor.mutate(t("units.addMember"), (draft) => {
    const dimension = ensureUnits(draft)[name];
    if (!dimension) return;
    if (!Array.isArray(dimension.members)) dimension.members = [];
    const unit = uniqueName("unit", dimension.members.map((member) => member.unit));
    dimension.members.push({ unit, to_base: 2, scale: 0 });
  });
}

function removeMember(name: string, index: number): void {
  editor.mutate(t("units.members"), (draft) => {
    const dimension = ensureUnits(draft)[name];
    if (!dimension || !Array.isArray(dimension.members)) return;
    const removed = dimension.members[index]?.unit;
    dimension.members.splice(index, 1);
    if (removed && dimension.standard === removed) dimension.standard = dimension.members[0]?.unit ?? "";
  });
}

function upgrade(): void {
  editor.mutate(t("appSettings.upgradeTo", { version: "0.4" }), (draft) => {
    draft.bir.version = "0.4";
  });
}
</script>

<template>
  <div class="scenario-page">
    <header class="scenario-head">
      <div>
        <p class="eyebrow">{{ t("workspace.application") }}</p>
        <h1>{{ t("units.title") }}</h1>
        <p class="muted">{{ t("units.hint") }}</p>
      </div>
      <button class="button button-primary button-compact" type="button" :disabled="gate" data-testid="unit-add-dimension" @click="addDimension">
        ＋ {{ t("units.addDimension") }}
      </button>
    </header>

    <div v-if="gate" class="gate-card">
      <div>
        <strong>{{ t("units.gate") }}</strong>
        <p class="muted small">{{ t("appSettings.capabilityGate", { version }) }}</p>
      </div>
      <button class="button button-primary button-compact" type="button" @click="upgrade">{{ t("appSettings.upgradeTo", { version: "0.4" }) }}</button>
    </div>

    <SectionCard v-else :title="t('units.title')">
      <div v-if="!dimensions.length" class="state-card empty-state">
        <div class="empty-illustration" aria-hidden="true">▤</div>
        <h3>{{ t("units.empty") }}</h3>
      </div>
      <div v-else class="dimension-list">
        <article v-for="[name, dimension] in dimensions" :key="name" class="dimension-card" :data-testid="`unit-dimension-${name}`">
          <header class="dimension-head">
            <UiField :label="t('units.dimension')" :error="issueAt(`units.${name}`)">
              <TextInput :model-value="name" testid="unit-dimension-name" @update:model-value="renameDimension(name, $event)" />
            </UiField>
            <UiField :label="t('units.standard')" :help="t('units.standardHint')" :error="issueAt(`units.${name}.standard`)">
              <SelectInput
                :model-value="dimension.standard"
                :options="dimension.members.map((member) => ({ value: member.unit, label: member.unit }))"
                testid="unit-standard"
                @update:model-value="setStandard(name, $event)"
              />
            </UiField>
            <button class="icon-button" type="button" :aria-label="t('common.delete')" @click="removeDimension(name)">×</button>
          </header>
          <div class="table-wrap">
            <table class="data-table compact-table">
              <thead>
                <tr>
                  <th>{{ t("units.memberUnit") }}</th>
                  <th>{{ t("units.toBase") }}</th>
                  <th>{{ t("units.scale") }}</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                <tr v-for="(member, index) in dimension.members" :key="index">
                  <td>
                    <TextInput :model-value="member.unit" testid="unit-member-name" @update:model-value="setMember(name, index, { unit: $event })" />
                  </td>
                  <td>
                    <NumberInput :model-value="member.to_base" :min="1" :max="1000000" @update:model-value="setMember(name, index, { to_base: $event })" />
                  </td>
                  <td>
                    <NumberInput :model-value="member.scale" :min="0" :max="8" @update:model-value="setMember(name, index, { scale: $event })" />
                  </td>
                  <td class="row-actions">
                    <button class="icon-button" type="button" :aria-label="t('common.remove')" @click="removeMember(name, index)">×</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="dimension-actions">
            <button class="button button-ghost button-compact" type="button" @click="addMember(name)">＋ {{ t("units.addMember") }}</button>
            <span v-if="errors.find((issue) => issue.path.startsWith(`units.${name}`))" class="field-error">
              {{ errors.find((issue) => issue.path.startsWith(`units.${name}`))?.message }}
            </span>
          </div>
        </article>
      </div>
    </SectionCard>
  </div>
</template>
