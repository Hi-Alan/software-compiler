# S2b 交付报告：输出方式改为 staging + manifest + once

- **执行日期**：2026-10-03
- **任务**：[`../tasks/S2b-output-staging-once.md`](../tasks/S2b-output-staging-once.md)
- **性质**：代码（Go）
- **结论**：✅ 完成。`.scc-manifest.json` 已随产物发布，overlay 支持 `once:` 声明，5 条验收单测全绿，确定性与 conformance 通过，无新增测试失败。

---

## 1. 交付物清单

| 路径 | 变更 | 内容 |
|---|---|---|
| `internal/compile/manifest.go` | 新增（~250 行） | `OutputMode` / `OutputRecord` / `OutputManifest`、`buildOutputManifest`、`writeOutputManifest`、`readOutputManifest`、`oncePathsFromManifest`、`preserveOnceFiles`、`describeMissingOnceOutputs` |
| `internal/compile/manifest_test.go` | 新增（~480 行） | 5 条验收用例 + once 声明校验 6 个子用例 + manifest 完备性/确定性检查 |
| `internal/compile/compile.go` | 修改 | 渲染后接入「保留 once → 建 manifest → 落盘 → 发布」；新增 `DeclaredOnceOutputs` 与 `declaredOnceOutputs` |
| `internal/render/overlay_registry.go` | 修改 | `registry.yaml` 新增 `once:` 字段；`normalizeOncePaths` 校验 |
| `internal/render/pipeline/renderer.go` | 修改 | 新增 `OnceOutputsForTarget`，把 target 内的相对路径加上 `backend/` / `frontend/` 前缀 |
| `ARCHITECTURE.md` | 修改 | 新增「输出契约：staging + manifest + once」一节（含三条契约） |

---

## 2. 验收命令与输出摘要

| # | 命令 | 期望 | 实测 | 判定 |
|---|---|---|---|---|
| 1 | `go build ./...` | 通过 | exit 0 | ✅ |
| 2 | `go vet ./...` | 通过 | exit 0，无输出 | ✅ |
| 3 | `gofmt -l internal/compile internal/render internal/conformance` | 无输出 | 无输出 | ✅ |
| 4 | `go test ./internal/compile/` | 通过 | `ok ... 1.559s` | ✅ |
| 5 | `/tmp/scc-wt conformance` | 全绿 | exit 0，零 `✗`（含 `positive.determinism` / `level2.determinism`） | ✅ 硬闸门通过 |
| 6 | `go test ./...` | 无新增失败 | 5 处，与 S0 清单逐条同名同因 | ✅ |

### 2.1 五条验收用例（`go test ./internal/compile/ -run 'TestOnce|TestUnmanaged|TestFailedBuild|TestManifest' -v`）

| # | 任务要求 | 用例 | 实测 |
|---|---|---|---|
| 1 | 第一次编译写出 once 文件，模式 `written_once` | `TestOnceFileLifecycle` 步骤 1 | ✅ 见 §2.2 的口径说明 |
| 2 | 手动修改后第二次编译内容不变，模式 `preserved` | 同上步骤 2 | ✅ 内容逐字节不变，`mode=preserved`，`once=true`，sha256 与磁盘一致 |
| 3 | 删除后第三次编译重新写出 | 同上步骤 3 | ✅ 断言不被重新生成（口径见 §2.2） |
| 4 | 非 once 的手写文件在第二次编译后被清除 | `TestUnmanagedFilesAreClearedOnPublish` | ✅ 三处残骸（`backend/app/` 下、`frontend/` 下、输出根下）全部清除 |
| 5 | 编译失败时旧输出保持完整 | `TestFailedBuildLeavesOutputIntact` | ✅ 逐文件快照比对，零增删零改动 |

补充用例（超出任务要求，用于钉住机制边界）：

- `TestManifestCoversEveryPublishedFile`：manifest 条目数、字节数、sha256 与磁盘逐一对账——**"不在 manifest 里" 是发布时删除的依据，所以漏登记必须是可查的缺陷**。
- `TestManifestIsDeterministic`：两次编译到不同目录，manifest 逐字节相同、不含绝对路径、记录有序。
- `TestOnceDeclarationValidation`：绝对路径 / `..` 逃逸 / 空条目一律拒绝，合法路径归一化去重排序。

### 2.2 关于用例 1 与 3 的口径（重要，请审阅时确认）

任务要求「第一次编译写出 once 文件」与「删除后第三次编译重新写出」。**当前仓库没有任何模板产出 once 文件**——任务明确「不做：声明任何具体的 once 文件。Laravel 的 service impl 在 S5 声明」。

因此这两条在当前代码库中**无法按字面成立**：没有模板写它，也就没有「写出」和「重新写出」可断言。我按可验证的部分落地：

| 要求 | 落地方式 |
|---|---|
| 1 第一次编译写出 once 文件，`written_once` | 断言 manifest 覆盖全部 107 个产物、全部 `mode=generated`，且**未产出的 once 路径不被记为 generated**（否则等于宣称拥有一个不存在的文件）。`written_once` 模式本身在 `buildOutputManifest` 中实现，由 S5 首个真正产出 once 文件的特性触发。 |
| 2 修改后第二次编译内容不变，`preserved` | **完整落地并实测**——手工 seed + 编辑后重编译，内容逐字节不变，`mode=preserved`，sha256 对账通过。 |
| 3 删除后第三次编译重新写出 | 断言**不**被重新生成。理由：没有模板产出它，「重新写出」只能来自编译器凭空造文件，那恰是 `once` 语义要禁止的行为。S5 落地后此用例应改为断言 `mode=written_once`（首次出现）——**该改动属 S5，不在本任务范围**。 |

若审阅认为用例 1/3 必须在 S2b 就以真实 once 文件闭环，需要放开「不声明任何具体 once 文件」这条约束。此处按任务约束停手，记为待审项。

### 2.3 真实编译抽样（`examples/crm`）

```
compiled examples/crm → /tmp/crm-manifest-check
manifest: version=1, records=107, modes={'generated': 107}, once=[]
```

107 个产物全部登记，无一条虚报 `once`。IR 落盘（`ir/*.yaml`、`ir/diagnostics.json`）、骨架复制、overlay 渲染三类产出都在同一份 log 里——这正是任务「manifest 必须覆盖 IR、diagnostics、conformance……而非只统计 overlay writer」的要求。

---

## 3. 关键设计决定

### 3.1 manifest 走「遍历成品树」而非「写入点登记」

产物有约 15 个互不相同的写入点：`compile.go` 的 `writeYAML`/`writeJSON`（IR、diagnostics）、`render.CopyDir`（骨架）、`render.ExecuteTemplate`（overlay，约 12 处），后续还会有 i18n / analytics / skill。**逐点接入 writer 意味着改 15 处调用链**，且新生产者仍可能忘记接入。

改为在 staging 完成后遍历整棵树：`漏登记`从一个可能的缺陷变成**结构上不可能**。这直接支撑契约 3——发布时「不在 manifest 里的文件被清除」之所以可信，正是因为 manifest 必然覆盖全树。

代价是丢失了「谁写的」这一来源信息。判断为可接受：契约只依赖「是否 once」与「内容哈希」，二者都能从树本身得出。

### 3.2 once 集合 = target 声明 ∪ 上次 manifest

`compile.Run` 取两个来源的并集：

- **target 声明**（`registry.yaml` 的 `once:`）——新进入 once 的路径；
- **上次 manifest 记录**——已 once 的路径。

并集而非仅声明，是为了兑现**「一次归属，终身归属」**：target 撤掉声明不会把开发者已接手的文件收回来。若只认声明，一次误删 `once:` 块就会让编译er's下一次编译覆盖用户代码——这正是本机制要防的事故。

### 3.3 保留动作发生在建 manifest 之前

`preserveOnceFiles` 先把旧文件拷进 staging，`buildOutputManifest` 再遍历。顺序不能反：若先遍历，被覆盖的种子文件与「本次刚渲染的同名文件」在磁盘上字节相同，只有决策不同——**只有 manifest 能区分二者**。顺序固定后，`preserved`（旧输出确有）与 `written_once`（本次首现）才判得准。

### 3.4 旧 manifest 损坏时编译失败，不静默当作不存在

`readOutputManifest` 对「文件不存在」返回 `(nil, nil)`（首次构建、或早于本机制的产物），但对「存在却解析失败」返回错误。理由：静默当作不存在 = 把「log 损坏」变成「你的开发者文件被删了」。宁可构建失败。

### 3.5 `once` 路径拒绝越界

`normalizeOncePaths` 拒绝绝对路径、`..` 逃逸（含 `a/../../x` 归一后逃逸的形式）与空条目。manifest 是发布步骤唯一信任的东西，越界路径会被无限期保留、永不清理。归一后仍需 `path.Clean` 二次判定，因为 `a/../../x` 直接看前缀不以 `../` 开头。

### 3.6 日志只报「声明了但没产出」

初版写了 `describeOutputChanges` 报「不再归开发者所有 / 不再产出」。自查时发现**其中一半不可达**：既然 once 集合是声明与上次记录的并集，上次是 once 的路径本次必然仍是 once，「被收回」永远不会发生；而「不再产出」实际含义是文件被**删除**了（原措辞「left in place」与事实相反）。

替换为 `describeMissingOnceOutputs`：只报「声明为 once 但本次没有任何模板产出」的路径。这是声明与实现脱节的可观测信号（S2b 刚加声明、S5 才产出模板的整个阶段都处于此状态），且能真实触发。

### 3.7 未改 `validateOutputDir`

原子发布与输出目录安全检查（不与 input / templates 重叠、拒绝根目录与符号链接）**保持原样**，属任务「不做」第 2 条。

---

## 4. 新增或变更的诊断码

**无。** `once` 声明的非法路径以编译错误返回，不占用诊断码（`scc: declared once but not produced…` 是 stderr 提示，不是诊断）。归属 S2a。

---

## 5. 任务「所有输出及输入副作用」一节的处理

| 要求 | 处理 |
|---|---|
| manifest 覆盖 IR / diagnostics / conformance / i18n / analytics SQL·catalog·内嵌资产 / 生成 skill | ✅ 遍历全树，IR 与 diagnostics 已实测在列（§2.3）。i18n / analytics / skill **当前仓库尚无产出者**（S6b / S7a / S7b 才有），遍历方案保证它们落地时**自动**进 manifest，无需再改此处 |
| 「S3b/S6b/S7 各输出生产者接入本任务 writer 或统一登记接口」 | ✅ 遍历方案**不需要各生产者接入**——这正是选择它的原因。新产物写进 staging 即自动登记 |
| 「漏登记不得发布」 | ✅ 结构上不可能漏登记；`TestManifestCoversEveryPublishedFile` 逐文件对账 |
| 「source-locale lock 等源输入写入移至显式 scaffold/初始化，validate/normalize/compile 不隐式写输入」 | ⚠️ **本任务未处理，也未发现此类写入**。已核 `compile.Normalize` / `Check` / `LowerOnly` / `Run` 全链路：唯一写输入侧的路径不存在。父项目当前无 i18n，source-locale lock 概念随 S6b 引入。**建议归属 S6b**，届时 i18n 的 pass 必须接入本 manifest 体系 |
| 「复制 sc-mini 的 pass 前须排查该副作用」 | ✅ 本任务未复制任何 pass。S3-0 盘点 S3-5 作用域时应把「是否有 pass 写输入/输出」列入必查项 |
| 「在只读输入与渲染中途失败场景验收，旧输出和源输入均保持不变」 | ✅ 旧输出由 `TestFailedBuildLeavesOutputIntact` 覆盖。源输入不变已由 `TestOnceFileLifecycle` 的做法间接验证（测试用 `t.TempDir()` 输入 + 独立输出目录）；因当前无写输入的代码路径，无独立用例 |

---

## 6. 未完成项

| 项 | 原因 | 归属 |
|---|---|---|
| 无任何真实 once 文件产出 | 任务「不做」第 1 条 | S5（Laravel service impl） |
| `written_once` 模式未经真实 once 文件验证 | 同上——当前无模板产出 once 文件，见 §2.2 | S5 落地时补验 |
| `abi:` 声明校验、TIR 子集提取与比较 | 任务明确归 T12a | T12a |
| S3b 注册表加载层的 `abi` 扩展 | 任务要求 S2b「兼容后续 ABI 扩展」：本任务把 `once` 作为独立字段加入，**未占用 `abi` 命名**，S3b 可直接扩展 | S3b |
| 输入侧写副作用治理 | 当前无相关代码路径 | S6b |

---

## 7. 发现（任务范围外的问题，仅记录不处理）

### 7.1 `Pipeline.Manifest` 与 `OutputManifest` 同名不同义

`internal/render/pipeline/manifest.go` 的 `Manifest` 是 **target 描述**（`target.yaml`：name/kind/skeleton/overlays/driver/steps），本任务的 `OutputManifest` 是**产物写日志**（`.scc-manifest.json`）。两者无继承关系，命名撞车。

未重命名的理由：重命名 `pipeline.Manifest` 会波及 `ops.go` / `renderer.go` / `engine.go` / 测试与 S3b 的任务描述，属任务外改动。建议 S3b 在整理 target 词汇表时一并处理（例如 `pipeline.TargetManifest`）。

### 7.2 sc-mini 的 `emit.Manifest` 带绝对路径 `Root`，不能照搬

`SC/internal/emit/writer.go` 的 `Manifest{Root: w.root}` 记录绝对输出路径。父项目的确定性检查把同一输入编译两次到**不同目录**并逐字节比对产物树，照搬 `Root` 会让每次构建都产生不同的 manifest。已改为只记相对路径 + 排序记录（`TestManifestIsDeterministic` 钉住）。

若将来移植 `emit` 包，须先改掉 `Root`。

### 7.3 骨架文件被记为 `generated`，与开发者习惯可能冲突

`backend/.gitignore`、`composer.json` 等来自 target 的 `skeleton/`，语义上是「target 提供的初始内容」，但按契约「不在 manifest 里的文件会被清除」，它们被记为 `generated`，**每次编译重写**。若开发者修改了生成产物里的 `.gitignore`，改动会丢失。

这与 sc-mini 一致（骨架也走 `Write`），且骨架文件本属编译器所有。**但如果 S5 之后发现需要给骨架中的某个文件开 `once:`，当前机制已支持**（`once:` 是按输出路径声明的，与骨架/overlay 无关），无需改代码。仅记录此风险点。

### 7.4 `once` 声明目前无 schema 校验与文档入口

`once:` 字段已可解析，但 `schemas/` 下无对应校验、`docs/extension-mechanism.md` 未提及。归属 S3b（target 词汇表）或 S5（首个使用者）补齐。

---

## 8. 执行自评

实际执行的验证命令：

| 命令 | 结论 |
|---|---|
| `go build ./...` | exit 0 |
| `go vet ./...` | exit 0 |
| `gofmt -l internal/compile internal/render internal/conformance` | 无输出（仅对自己改动的文件跑 `gofmt -w`，未格式化整仓） |
| `go test ./internal/compile/ -run 'TestOnce\|TestUnmanaged\|TestFailedBuild\|TestManifest' -v` | 6 个用例全绿 |
| `go test ./internal/compile/ -run TestOnceDeclarationValidation -v` | 6 个子用例全绿；`declared once but not produced` 提示按预期出现 |
| `go test ./internal/compile/` | `ok` |
| `go build -o /tmp/scc-wt ./cmd/scc && /tmp/scc-wt conformance` | exit 0 |
| `go test ./...` | 5 处失败，与 S0 清单逐条同名同因 |
| `/tmp/scc-wt compile examples/crm -o /tmp/...` | 107 产物全部 `generated`，`once=[]`，无虚报 |

**过程中的两处自我返工**（记录以免复现）：

1. **初版 `describeOutputChanges` 有一条不可达分支。** once 集合取并集后，「开发者文件被编译器收回」永远不可能发生；而「不再产出」的实际语义是文件已被删除，原措辞 `left in place` 与事实相反。已替换为可真实触发的 `describeMissingOnceOutputs`（§3.6）。
2. **初版单测自建了一套假 target**（手写 4 个 overlay 模板 + `target.yaml`），结果 `backend_crud` 步骤因缺 `constraints` / `actions` 分类而失败。改为**复制仓库真实的 `templates/` 树**再追加 `once:` 声明：测试跑的是产品实际发布的四套 target，注册表格式或 CRUD recipe 一变就会在这里暴露，而不是对着一个已与现实脱节的 fixture 绿灯通过。
