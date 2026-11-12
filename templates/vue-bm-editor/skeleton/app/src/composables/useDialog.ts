import { shallowRef } from "vue";

export type ConfirmRequest = {
  title: string;
  message?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  tone?: "default" | "danger";
};

export type PromptRequest = ConfirmRequest & {
  value?: string;
  placeholder?: string;
  inputLabel?: string;
  multiline?: boolean;
};

type DialogState =
  | { kind: "confirm"; request: ConfirmRequest; resolve: (value: boolean) => void }
  | { kind: "prompt"; request: PromptRequest; resolve: (value: string | null) => void };

const current = shallowRef<DialogState | null>(null);

export function useDialog() {
  function confirm(request: ConfirmRequest): Promise<boolean> {
    if (current.value) return Promise.resolve(false);
    return new Promise((resolve) => {
      current.value = { kind: "confirm", request, resolve };
    });
  }

  function prompt(request: PromptRequest): Promise<string | null> {
    if (current.value) return Promise.resolve(null);
    return new Promise((resolve) => {
      current.value = { kind: "prompt", request, resolve };
    });
  }

  function close(result: boolean | string | null) {
    const state = current.value;
    if (!state) return;
    current.value = null;
    if (state.kind === "confirm") state.resolve(Boolean(result));
    else state.resolve(typeof result === "string" ? result : null);
  }

  return { current, confirm, prompt, close };
}
