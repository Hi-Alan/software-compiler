/**
 * The tab and its panel need cross-references (`aria-controls`, `aria-labelledby`),
 * so both sides derive the ids from one prefix instead of repeating literals.
 */
export function tabId(prefix: string, id: string): string {
  return `${prefix}-tab-${id}`;
}

export function panelId(prefix: string, id: string): string {
  return `${prefix}-panel-${id}`;
}
