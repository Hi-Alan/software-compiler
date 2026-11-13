import { onBeforeUnmount } from "vue";

/** Wait after the last keystroke before the typed value is committed. */
export const COMMIT_DELAY_MS = 250;

/**
 * Debounce a commit so typing marks the document dirty without a flood of edits.
 * `flush` commits at once (blur, Enter, change) and cancels the pending run.
 */
export function useDebouncedCommit(commit: () => void, delay = COMMIT_DELAY_MS) {
  let timer: ReturnType<typeof setTimeout> | null = null;

  function cancel(): void {
    if (timer === null) return;
    clearTimeout(timer);
    timer = null;
  }

  function schedule(): void {
    cancel();
    timer = setTimeout(() => {
      timer = null;
      commit();
    }, delay);
  }

  function flush(): void {
    cancel();
    commit();
  }

  onBeforeUnmount(cancel);
  return { schedule, flush };
}
