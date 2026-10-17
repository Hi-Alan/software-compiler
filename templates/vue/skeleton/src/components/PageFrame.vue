<script setup lang="ts">
/**
 * PageFrame — renders a layout region tree (S6a batch 2, INTERACTION.md §9.5).
 *
 * Recursive by design. The tree is data, not a compile-time structure: the
 * compiler emits it as one JSON literal and this component walks it. A component
 * that unrolled the five modes at compile time would need a branch per nesting
 * level, which means the compiler would have to know the ceiling in order to
 * render the tree — and a tree one level deeper would compile to a page missing
 * its innermost region, silently. Walking data keeps the ceiling where it belongs:
 * in the validator that refuses to emit a deeper tree at all.
 *
 * The page supplies content through two slots: `main` for the record table (the
 * `$main` marker) and `block` for a named region. Both are forwarded down through
 * every level, so a region declared at the root renders inside a slot three levels
 * down without the page knowing the tree's shape.
 */
import type { LayoutNode, LayoutRegions } from './layout'

const props = defineProps<{
  node: LayoutNode
  /** Region id → the region the page renders there. */
  regions: LayoutRegions
}>()

defineSlots<{
  main(): unknown
  block(props: { id: string; kind: string; title?: string }): unknown
}>()

/**
 * One region's slot arguments. `kind` and `title` are read off the page's region
 * table rather than the tree, because the tree carries ids only: a tree that also
 * spelled each region's kind would be a second place the region's identity is
 * stated, and the page's table is the one the compiler validated against the
 * target's fragment set.
 *
 * A missing table entry yields an empty kind, which renders an empty div — so the
 * compiler's refusal of an unknown kind (context_layout.go) is what keeps that
 * case unreachable rather than merely unlikely.
 */
function blockArgs(id: string): { id: string; kind: string; title?: string } {
  const region = props.regions[id]
  return { id, kind: region?.kind ?? '', title: region?.title }
}

/** A slot the mode does not declare is absent from the tree, not rendered empty. */
function slot(name: string): LayoutNode | undefined {
  return props.node.slots?.[name]
}

function has(name: string): boolean {
  return slot(name) !== undefined
}

/** The class list a template node carries: its mode, plus the side-main side. */
function templateClass(mode: string, side?: string): string[] {
  const out = ['layout-template', `layout-${mode}`]
  if (mode === 'side-main' && side) out.push(`side-${side}`)
  return out
}

/**
 * A grid's column count, defaulted. The compiler already defaults it, so this is
 * the runtime's own guard rather than a second rule: a grid arriving with no
 * column count renders two columns instead of `repeat(0, …)`, which is not a
 * layout but an empty page.
 */
function gridStyle(node: LayoutNode): Record<string, string> | undefined {
  if (node.arrange !== 'grid') return undefined
  const cols = node.columns && node.columns > 0 ? node.columns : 2
  return { gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))` }
}

/** Whether this node is nsew — the one mode whose geometry is not a flat list. */
function isNsew(node: LayoutNode): boolean {
  return node.type === 'template' && node.mode === 'nsew'
}
</script>

<template>
  <!--
    The record table. Its own branch because $main is the one node whose content
    comes from the page's slot rather than from the region table.
  -->
  <div v-if="node.type === 'main'" class="layout-main">
    <slot name="main" />
  </div>

  <!-- A plain block list: one region per id, in the order the tree declared. -->
  <div v-else-if="node.type === 'blocks'" class="layout-blocks">
    <div v-for="id in node.block_ids ?? []" :key="id" class="layout-block">
      <slot name="block" v-bind="blockArgs(id)" />
    </div>
  </div>

  <!--
    An arrange group: stack / row / grid, one div per member. A $main among the
    members renders in the group's own flow, so a page declaring "filter bar
    beside the table" gets the table beside it rather than hoisted above the row.
  -->
  <div
    v-else-if="node.type === 'arrange'"
    class="layout-arrange"
    :class="'arrange-' + (node.arrange || 'stack')"
    :style="gridStyle(node)"
  >
    <div v-if="has('$main')" class="layout-block layout-block-main"><slot name="main" /></div>
    <div v-for="id in node.block_ids ?? []" :key="id" class="layout-block">
      <slot name="block" v-bind="blockArgs(id)" />
    </div>
  </div>

  <!-- stack-2: top over bottom. -->
  <div v-else-if="node.type === 'template' && node.mode === 'stack-2'" :class="templateClass('stack-2')">
    <PageFrame v-if="has('top')" :node="slot('top')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="has('bottom')" :node="slot('bottom')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
  </div>

  <!-- stack-3: top over middle over bottom. -->
  <div v-else-if="node.type === 'template' && node.mode === 'stack-3'" :class="templateClass('stack-3')">
    <PageFrame v-if="has('top')" :node="slot('top')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="has('middle')" :node="slot('middle')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="has('bottom')" :node="slot('bottom')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
  </div>

  <!--
    side-main: the side slot before or after main per the declared side. The
    ORDER of the two branches is the whole mode — a side-main that always rendered
    the side last would ignore `side: start` while still looking right in the
    default case.
  -->
  <div v-else-if="node.type === 'template' && node.mode === 'side-main'" :class="templateClass('side-main', node.side)">
    <PageFrame v-if="node.side === 'start' && has('side')" :node="slot('side')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="has('main')" :node="slot('main')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="node.side !== 'start' && has('side')" :node="slot('side')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
  </div>

  <!-- dbl-side: start / main / end, fixed order. The compiler refuses to nest it. -->
  <div v-else-if="node.type === 'template' && node.mode === 'dbl-side'" :class="templateClass('dbl-side')">
    <PageFrame v-if="has('start')" :node="slot('start')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="has('main')" :node="slot('main')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
    <PageFrame v-if="has('end')" :node="slot('end')!" :regions="regions">
      <template #main><slot name="main" /></template>
      <template #block="s"><slot name="block" v-bind="s" /></template>
    </PageFrame>
  </div>

  <!-- nsew: north / (west center east) / south. -->
  <div v-else-if="isNsew(node)" :class="templateClass('nsew')">
    <div v-if="has('north')" class="layout-slot layout-north">
      <PageFrame :node="slot('north')!" :regions="regions">
        <template #main><slot name="main" /></template>
        <template #block="s"><slot name="block" v-bind="s" /></template>
      </PageFrame>
    </div>
    <div class="layout-nsew-middle">
      <div v-if="has('west')" class="layout-slot layout-west">
        <PageFrame :node="slot('west')!" :regions="regions">
          <template #main><slot name="main" /></template>
          <template #block="s"><slot name="block" v-bind="s" /></template>
        </PageFrame>
      </div>
      <div v-if="has('center')" class="layout-slot layout-center">
        <PageFrame :node="slot('center')!" :regions="regions">
          <template #main><slot name="main" /></template>
          <template #block="s"><slot name="block" v-bind="s" /></template>
        </PageFrame>
      </div>
      <div v-if="has('east')" class="layout-slot layout-east">
        <PageFrame :node="slot('east')!" :regions="regions">
          <template #main><slot name="main" /></template>
          <template #block="s"><slot name="block" v-bind="s" /></template>
        </PageFrame>
      </div>
    </div>
    <div v-if="has('south')" class="layout-slot layout-south">
      <PageFrame :node="slot('south')!" :regions="regions">
        <template #main><slot name="main" /></template>
        <template #block="s"><slot name="block" v-bind="s" /></template>
      </PageFrame>
    </div>
  </div>
</template>

<style scoped>
.layout-template { display: flex; flex-direction: column; gap: 16px; }
.layout-side-main { flex-direction: row; align-items: flex-start; }
.layout-side-main.side-start { flex-direction: row-reverse; }
.layout-dbl-side { flex-direction: row; align-items: flex-start; }
.layout-dbl-side > * { flex: 1 1 0; min-width: 0; }
.layout-nsew-middle { display: flex; flex-direction: row; gap: 16px; align-items: flex-start; }
.layout-nsew-middle > * { flex: 1 1 0; min-width: 0; }
.layout-arrange { display: flex; gap: 16px; }
.layout-arrange.arrange-stack { flex-direction: column; }
.layout-arrange.arrange-row { flex-direction: row; }
.layout-arrange.arrange-grid { display: grid; }
.layout-block-main { min-width: 0; }
</style>
