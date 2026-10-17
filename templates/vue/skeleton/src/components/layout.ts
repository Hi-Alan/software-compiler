/**
 * The layout region's data shapes (S6a batch 2, INTERACTION.md §9.5).
 *
 * They live in their own module rather than inside PageFrame.vue's
 * `<script setup>` because a page template needs them too: the emitted page
 * parses the compiler's tree literal as a `LayoutNode` and hands PageFrame a
 * region table keyed by id. Exporting them from the component would make the
 * page import a type out of a `.vue` file, which is a thing a bundler resolves
 * for values and not reliably for types.
 */

/** The four node shapes. `type` decides which other fields are meaningful. */
export type LayoutNodeType = 'template' | 'arrange' | 'blocks' | 'main'

/**
 * One node of the normalized region tree.
 *
 * `legacy` is not read by the renderer — it is carried so the emitted page's
 * reader can tell a synthesized nesting (from a three-position `blocks`
 * declaration) from an authored one. Dropping it would leave the artifact unable
 * to answer "why is there a sidebar inside the bottom slot".
 */
export interface LayoutNode {
  type: LayoutNodeType
  mode?: string
  side?: string
  arrange?: string
  columns?: number
  legacy?: boolean
  /** The regions this node holds, in the order the tree declared them. */
  block_ids?: string[]
  slots?: Record<string, LayoutNode>
}

/**
 * One region as the page addresses it: the same `id` the tree's `block_ids`
 * carry, plus the kind and title the compiler read off the declaration.
 */
export interface LayoutRegion {
  kind: string
  title?: string
}

/** The page's region table: region id → region. */
export type LayoutRegions = Record<string, LayoutRegion>
