export type Command = {
  id: string;
  label: string;
  hint?: string;
  shortcut?: string;
  group?: string;
  keywords?: string;
  run: () => void | Promise<void>;
};
