# Vue skeleton（SoftwareCompiler）

本目录是 `scc` **vue-tdesign Renderer** 使用的上游骨架（Vue 3 + Vite + TypeScript），不是独立前端脚手架说明。

- 编译时由 Renderer 复制本骨架，再用 [`../overlays/`](../overlays/) 覆写 `scc_*` 旁路文件（列表/表单页等）。
- 控件与皮肤词法只出现在 Renderer / overlays；Business IR 不含 TDesign 专名。
- 使用方式见 [MVP.md](../../../MVP.md) 与 [docs/mvp/extending-targets.md](../../../docs/mvp/extending-targets.md)。

上游 Vite + Vue 说明：<https://vuejs.org/guide/typescript/overview.html>。
