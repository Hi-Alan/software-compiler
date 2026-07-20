# Laravel skeleton（SoftwareCompiler）

本目录是 `scc` **Laravel Renderer** 使用的上游骨架，不是独立应用文档。

- 编译时由 Renderer 复制本骨架，再用 [`../overlays/`](../overlays/)（Jet `*.jet` + [`registry.yaml`](../overlays/registry.yaml)）覆写 `scc_*` 旁路文件。
- 业务语义来自 Target IR；骨架只提供框架壳（require / 目录约定）。
- 使用方式见 [MVP.md](../../../MVP.md) 与 [docs/mvp/ir-mvp.md](../../../docs/mvp/ir-mvp.md)。

上游 Laravel 说明：<https://laravel.com/docs>。
