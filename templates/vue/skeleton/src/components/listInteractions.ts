// Pure-presentation helpers (spec/11 §2.3). The compiler emits each relation's
// condition as a compiled arrow function, and the page passes those functions
// here: this module holds the generic part of the four fixed effects — how a
// linkage merges into the list request, how a badge counts, which rows a
// selection addresses, and when the batch guard holds — so every generated list
// page does not repeat them.
export type Row = Record<string, unknown>

export interface Linkage {
  source: string
  target: string
  when: (v: Row) => boolean
}

export function applyLinkages(active: Record<string, unknown>, values: Row, linkages: Linkage[]): void {
  for (const link of linkages) {
    if (link.when(values)) {
      active[link.target] = values[link.source]
    }
  }
}

export function countRows(rows: Row[], guard: (row: Row) => boolean): number {
  let n = 0
  for (const row of rows) {
    if (guard(row)) n += 1
  }
  return n
}

export function selectedRows(rows: Row[], keys: (string | number)[]): Row[] {
  const wanted = new Set(keys.map(String))
  return rows.filter((row) => wanted.has(String(row.id)))
}

// A selected key that is not in the loaded rows cannot be checked, so the guard
// refuses rather than admitting a row it never saw: the batch entry stays
// disabled until the selection is verifiable.
export function selectionGuardHolds(rows: Row[], keys: (string | number)[], guards: ((row: Row) => boolean)[]): boolean {
  if (keys.length === 0) return false
  const wanted = new Set(keys.map(String))
  const chosen = selectedRows(rows, keys)
  if (chosen.length !== wanted.size) return false
  return guards.every((guard) => chosen.every((row) => guard(row)))
}
