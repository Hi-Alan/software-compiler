import { nextTick, onBeforeUnmount, watch, type Ref } from "vue";

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

interface ModalFocusOptions {
  /** True while the modal is on screen. */
  active: () => boolean;
  backdrop: Ref<HTMLElement | null>;
  panel: Ref<HTMLElement | null>;
  onEscape: () => void;
  /** First element to focus. Defaults to the first focusable child, then the panel. */
  initial?: () => HTMLElement | null | undefined;
}

/**
 * Focus behaviour shared by every modal panel: the page around it becomes
 * inert, Tab cycles inside it, Esc closes it, and focus returns to the trigger.
 * Without this the background stays tabbable and Esc only works once focus has
 * already wandered into the panel.
 */
export function useModalFocus(options: ModalFocusOptions) {
  let inerted: HTMLElement[] = [];
  let restoreTo: HTMLElement | null = null;

  function focusables(): HTMLElement[] {
    const root = options.panel.value;
    if (!root) return [];
    return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE)).filter((el) => el.tabIndex >= 0);
  }

  /** Every sibling on the path from the backdrop to <body>, so the app bar goes inert too. */
  function setBackgroundInert(on: boolean): void {
    if (!on) {
      for (const el of inerted) el.removeAttribute("inert");
      inerted = [];
      return;
    }
    const node = options.backdrop.value;
    if (!node) return;
    let current: HTMLElement | null = node;
    while (current.parentElement) {
      const parent: HTMLElement = current.parentElement;
      for (const child of Array.from(parent.children)) {
        const el = child as HTMLElement;
        if (el === current || el.hasAttribute("inert")) continue;
        el.setAttribute("inert", "");
        inerted.push(el);
      }
      if (parent === document.body) break;
      current = parent;
    }
  }

  watch(options.active, async (isActive, wasActive) => {
    if (isActive) {
      restoreTo = document.activeElement instanceof HTMLElement ? document.activeElement : null;
      await nextTick();
      setBackgroundInert(true);
      (options.initial?.() ?? focusables()[0] ?? options.panel.value)?.focus();
      return;
    }
    setBackgroundInert(false);
    const target = restoreTo;
    restoreTo = null;
    if (wasActive) target?.focus();
  });

  /** Bind to the panel: keeps Tab and Shift+Tab inside the modal. */
  function onKeydown(event: KeyboardEvent): void {
    if (event.key !== "Tab" || !options.panel.value) return;
    const items = focusables();
    const first = items[0];
    const last = items[items.length - 1];
    if (!first || !last) {
      event.preventDefault();
      return;
    }
    const active = document.activeElement;
    const inside = active instanceof Node && options.panel.value.contains(active);
    if (event.shiftKey) {
      if (!inside || active === first) {
        event.preventDefault();
        last.focus();
      }
      return;
    }
    if (!inside || active === last) {
      event.preventDefault();
      first.focus();
    }
  }

  function onDocumentKeydown(event: KeyboardEvent): void {
    if (!options.active() || event.key !== "Escape") return;
    event.preventDefault();
    options.onEscape();
  }

  document.addEventListener("keydown", onDocumentKeydown);
  onBeforeUnmount(() => {
    document.removeEventListener("keydown", onDocumentKeydown);
    setBackgroundInert(false);
  });

  return { onKeydown };
}
