# S2b：输出方式改为 staging + manifest + once

- **依赖**：S0-worktree
- **性质**：代码（Go）
- **规模**：小到中

## 背景

父项目先渲染到 staging 目录，再整体原子发布（`WT/internal/compile/compile.go` 第 97–144 行，`newStagingDir`、`publishStagingDir`）。因此每次编译都会清空输出，手写文件无法保留。sc-mini 的 `internal/emit/writer.go`（150 行）提供 `Write`（每次都写）和 `WriteOnce`（文件已存在就保留），并生成带 sha256 的 manifest。overlay 用 `once: true` 声明哪些文件只写一次。

## 必读

- `WT/internal/compile/compile.go`：`Run`、staging 和 publish 相关函数
- `WT/internal/render/pipeline/manifest.go`、`renderer.go`、`ops.go`
- `SC/internal/emit/writer.go`
- `SC/templates/gin/overlays/registry.yaml`：`once: true` 的声明方式
- `../00-decisions.md` §1 中的 D-output

## 目标

1. 渲染时记录 manifest：每个产物的路径、sha256，以及模式 `generated | written_once | preserved`。manifest 随产物一起发布，文件名 `.scc-manifest.json`；若父项目已有 manifest 惯例，沿用它。
2. 在 overlay 定义里支持 `once: true`。当 staging 中要写一个 once 文件、而旧输出目录里已经有同名文件时，就把旧文件拷进 staging，标记为 `preserved`，不用渲染结果覆盖。
3. 契约：旧输出中既不在新 manifest 里、也不是 once 的文件，发布时被清除。在 `ARCHITECTURE.md` 的输出一节写明这一点，或在该处补一段说明。

## 不做

- 声明任何具体的 once 文件。Laravel 的 service impl 在 S5 声明。
- 改变原子发布的语义（staging 失败时不发布，这一点保持不变）。

## 验收

- 新增单测（用 `t.TempDir`）：
  1. 第一次编译写出 once 文件，模式为 `written_once`；
  2. 手动修改它，第二次编译后内容不变，模式为 `preserved`；
  3. 删除它，第三次编译重新写出；
  4. 非 once 的手写文件在第二次编译后被清除；
  5. 编译失败时旧输出保持完整，不被替换。
- 确定性检查（`runDeterminism`）仍然通过：manifest 里不能有时间戳之类的不稳定字段。
- conformance 全绿。

## 交付物

- 代码、单测、文档增补
- `reports/S2b.md`
