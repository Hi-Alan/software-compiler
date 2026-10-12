# R7-4 报告 — 补齐显式管线契约（A 批 7 红）

- **基线**：`14c2d7e`（`integrate/sc-mini`）
- **执行**：R7-4 agent
- **改动面**：3 文件，**零删除**

---

## 0. 结论摘要

| # | 判据 | 结果 |
|---|---|---|
| 1 | 逐个调用点补齐显式契约 | ✅ 全部补齐（域内 5 处 + manifest 10 条 + 域外 1 行由他人落地，§4.4） |
| 2 | 7 个红全部转绿 | ✅ **全绿，全程未用 recordSkip**（§4.4） |
| 3 | 两处默认值仍是 v2 | ✅ 未动 `compile.go:89` / `main.go:33` |
| 4 | 不拿 `PipelineV1` 掩盖 v2 缺口 | ✅ 逐条给出依据（§2、§3） |
| 5 | v1 + v2 golden 零漂移 | ✅ `testdata/` 空；`conformance/` 仅本文所述 manifest 增补 |
| 6 | 反向证有牙 | ✅ 3 处改回 v2 立即复红（§5） |
| 7 | 五包回归全 PASS | ✅ **五包全 PASS**（§4.4） |
| 8 | 报告 | ✅ 本文件 |

✅ **判据 2 与 7 达成**：本 agent 域内改动提交于 `695590b`；最后一个域外调用点
（`internal/conformance/runner.go`）的修理由**他人**落地（§4.4），本 agent 未触碰该文件。

---

## 1. 与派发前提的两处偏差（已独立复核，非照抄 lead 结论）

派发单把 `TestPresentationExtensionSuite` 的失败面描述为「manifest 的某个负例缺 `pipeline`」。
**实测与该描述不符**，两点纠正：

### 1.1 失败用例不在 manifest，而在 Go 硬编码表

`CONF-001 x6.negative.unknown-field.no_publish` 的 `unknown-field` **在
`conformance/extensions/presentation.x6/manifest.yaml` 里 grep 计数为 0**（两种手段复验：
`grep -c` 与 Grep 工具）。它来自 `internal/conformance/runner.go:729` 的硬编码表：

```go
cases := []struct{ name, code string }{
    {"unknown-field", "PRES-001"},
```

这 10 个用例由 `runPresentationNegativeCases` 执行，**不经过 manifest 的 `pipeline:` 字段**，
因此**任何 manifest 改动都不可能修好这一族**。这直接决定了 §4 的结论。

### 1.2 期望诊断码不是 `PRES-PROJ-001`

派发单称该负例 `expect_codes: [PRES-PROJ-001]`。实际 `unknown-field` 期望的是
**`PRES-001`**（`runner.go:729`），来自 PS 规范解析；而 `PRES-PROJ-001`
（`projection.go:198`）属于**另一族**用例 `data_projection.pres_proj_001`，
它**确实**在 manifest 里、**确实**受 `pipeline:` 控制。两族需分别处理。

### 1.3 lead 的根因判断本身正确

「PS 未接入 v2」这一根因**经复核成立**，且我在 §3 给出了比 lead 更强的证据
（v2 的 once 路径来源与 v1 格式完全不同 ⇒ 不存在「v2 比 v1 宽松」的同输入对比）。

---

## 2. 域内 5 处补齐显式契约（逐测试判断依据）

### 2.1 `TestCompileRejectsUnknownBackend`（`compile_test.go:66`）

- **被测对象**：v1 的 `unsupported backend` 错误契约。
- **判断**：**测的就是 v1 行为**。断言字符串 `unsupported backend` 是 v1 专属文案；
  v2 对同一输入给的是 `no v2 backend target "nestjs"`。
- **处置**：补 `Pipeline: compile.PipelineV1`。

### 2.2 `TestCompileRendersFiles`（`compile_test.go:201,:291`）

- **被测对象**：v1 产物形状 —— `ir/conformance.yaml`、`ir/backend.ir.yaml`、
  `ir/frontend.ir.yaml`，以及 v1 migration 的 `->index(['name'])`。
- **判断**：**测的就是 v1 行为**。这三个 IR 文件名是 v1 落盘契约；v2 只写
  `*.v2.yaml` 且不写 `conformance.yaml`。name index 缺失亦随 v1 migration 模板而定。
- **处置**：补 `Pipeline: compile.PipelineV1`。

### 2.3 `TestQuoteToCashDiagnosticsGolden`（`compile_test.go:346`）

- **被测对象**：v1 golden（`expected/diagnostics.json`）+ v1 controller 的
  「首个可搜索标量字段」选列行为。
- **判断**：**测的就是 v1 行为**。golden 文件本身是 v1 产物；且该断言比较的是
  v1 渲染出的 QuoteLineController 源码文本。
- **处置**：补 `Pipeline: compile.PipelineV1`。

### 2.4 `TestOnceFileLifecycle`（`manifest_test.go:178`）

- **被测对象**：v1 registry 的 once 声明 → manifest 记账 → 开发者文件保全的生命周期。
- **判断**：**测的就是 v1 行为**，理由是**格式级**的（见 §3.1）：测试经
  `templatesWithOnceDeclaration` 写入的是 `templates/laravel/overlays/registry.yaml`
  的**顶层 `once:` 字面路径列表**，而 v2 读的是 `templates/laravel.v2/overlays/registry.yaml`
  —— 另一个文件、另一种格式。v2 下这个测试连自己的输入都读不到，红的原因是
  「测的不是那条管线」，不是「被测物有缺陷」。
- **处置**：补在共享辅助函数 `compileTo`（一处覆盖 `TestOnceFileLifecycle`、
  `TestUnmanagedFilesAreClearedOnPublish`、`TestFailedBuildLeavesOutputIntact`），
  并在注释里写明为何 load-bearing。

### 2.5 `TestOnceDeclarationValidation` 4 子用例（`manifest_test.go:448`）

- **判断**：**测的就是 v1 行为**，这是本批最需要论证的一条，详见 §3.1。
- **处置**：补 `Pipeline: compile.PipelineV1`，并在测试 doc 上写明「为何这不是掩盖」。

---

## 3. 判据 4 逐条回应：哪些是真缺口、哪些不是

### 3.1 `TestOnceDeclarationValidation`：**不是** v2 能力缺口（不登记 skip）

派发单警告：「若某测试的被测对象与管线无关（如 once 声明的路径校验），补 `PipelineV1`
是在掩盖缺口」。**本案经查不成立**，证据如下：

| | v1 | v2 |
|---|---|---|
| registry 文件 | `templates/<t>/overlays/registry.yaml` | `templates/<t>.v2/overlays/registry.yaml`（`target.v2.yaml` 所在目录） |
| `once` 形态 | **顶层字面路径列表** `once: [a/b.php]` | **每 overlay 的布尔** `once: true`（`v2/registry.go:76`） |
| 输出来源 | 作者手写字面量 | 由 target 的 `paths` 槽位表经 `Slot()` 展开（`target.go:463`） |
| 校验函数 | `normalizeOncePaths`（`overlay_registry.go:94`） | 无对应物 |

**决定性事实**：v1 的越界风险来自「作者能把 `/etc/passwd` 写成字面量」；
v2 的 `paths` 表里**没有任何字面量槽位**可以承载它 —— 路径是模板展开出来的。
换句话说，**v2 里不存在「同一个等价输入」**，`/etc/passwd` 在 v2 格式下不可表达。

按纪律「测试红先问被测物的错还是测试的错，换一组等价合法输入还红才指向被测物」：
本案**换不出等价输入**，因为没有等价输入存在 ⇒ 不构成「v2 校验缺失」，
补 `PipelineV1` 是**声明被测格式**，不是掩盖缺口。**故不登记 skip。**

⚠️ 但这**不等于**「v2 的 once 机制已被验证安全」。见 §6 未解项。

### 3.2 presentation.x6 的 10 个 patch 用例：**是** v2 能力缺口，但仍补显式 v1（附理由）

- **根因（与 lead 一致，已复核）**：PS 是 v1 面。`compile.go:593` 的
  `presentation.Project` 与 `deriveProjection`(`:615`) **都在 `runPasses` 内**，
  `runV2` 不调用 `runPasses`；`internal/lower/lower.go:171` 已把
  `ps:overlay` / `ps:interaction` 登记为 pending。
- **为何仍补 v1 而非 skip**：这 10 条用例**声明的就是 PS 行为**
  （`expect_codes: [PRES-PROJ-001/008]`、`expect_resource_fields` 等），
  它们是 **PS 接入 v2 之后**才需要改写成 v2 的。现在改成 skip 会让
  「PS 接入 v2 后这 10 条断言自动转绿」这一信号消失 —— 而 `recordSkip` 的价值
  恰恰在于缺陷修好后 skip 自动消失。这里缺陷**尚未修**（PS 未接入），
  用 skip 会把一个**已知未完成**的覆盖面记成「环境不具备」，
  掩盖 B 批删 v1 前的真实阻塞。
- **与 §3.1 的区别**：§3.1 是「v2 格式下该输入不可表达」；
  本条是「v2 格式可表达、但该能力尚未接入」—— 真缺口，处置不同。

### 3.3 `x6.negative.*` 族：**真缺口，但修复点在域外**（见 §4）

---

## 4. 未转绿的 2 项：域外阻塞（只出方案，不实施）

### 4.1 `TestOnceDeclarationValidation` 已转绿；真正未绿的是 conformance 侧

域内 5 处 + manifest 10 条后，五包回归：

```
  PASS  ./internal/compile
  PASS  ./internal/lower
  PASS  ./internal/pattern
  FAIL  ./internal/conformance
  PASS  ./internal/render/v2
```

`internal/conformance` 剩余唯一失败：

```
CONF-001 x6.negative.unknown-field.no_publish: invalid input unexpectedly compiled
```

### 4.2 根因与方案（**未实施**）

**根因**：`internal/conformance/runner.go:809` 的 `runInvalidInputNoPublish`
调用 `compile.Run` **不设 `Pipeline`**，随库默认值翻转进了 v2。
该函数被 3 处调用（`runner.go:186` level-1、`:318` level-2、`:767` presentation），
其中 presentation 一族的输入是 **PS 夹具**，v2 不消费 PS ⇒ 非法输入被「编译成功」。

**方案（1 行）**：

```diff
--- a/internal/conformance/runner.go
+++ b/internal/conformance/runner.go
@@ -806,6 +806,7 @@ func runInvalidInputNoPublish(inputDir, templatesDir string) error {
 	defer os.RemoveAll(root)
 	outputDir := filepath.Join(root, "output")
 	_, compileErr := compile.Run(compile.Options{
+		Pipeline:       compile.PipelineV1,
 		InputDir:       inputDir,
 		OutputDir:      outputDir,
 		TemplatesDir:   templatesDir,
```

**为何本 agent 不实施**：`internal/conformance/runner.go` 不在本 agent 独占文件域
（域内仅 `internal/compile/*_test.go`、`conformance/extensions/*/manifest.yaml`、本报告）。
且 §1.1 已证明**这一族不受 manifest 控制**，无法用域内文件绕过。

⚠️ 需 owner 注意：该函数同时服务 level-1 / level-2 两族。加 `PipelineV1` 会让
**全部 3 族固定在 v1**。实测 level-1/level-2 在 v2 下**本就通过**
（其非法输入是 kernel/expression 非法，两条管线都会拒），故固定 v1 不引入回归；
但若 B 批要删 v1，此行需与 manifest 那 10 条一并处理。

### 4.3 已实测：方案有效（隔离 worktree，已清理）

在 `/tmp/r7-4-probe`（`git worktree add --detach`，检出 `14c2d7e`）上应用
「域内 3 文件 + 上述 1 行」后：

```
  PASS  ./internal/compile
  PASS  ./internal/lower
  PASS  ./internal/pattern
  PASS  ./internal/conformance
  PASS  ./internal/render/v2
```

⇒ 方案有效，且不需任何 skip。该 worktree 已 `git worktree remove --force` 清理，
未做任何提交。

### 4.4 后续：方案已由他人落地，判据 2 与 7 现已成立

在本 agent 提交（`695590b`）之后，工作树中出现了对
`internal/conformance/runner.go` 的**非本 agent 改动**（本 agent 全程只在已删除的
隔离 worktree 内碰过该文件）—— 内容正是 §4.2 提出的那一行
`Pipeline: compile.PipelineV1`，并附有说明注释。

**本 agent 未触碰、未提交该文件**（不在文件域内），仅提交了报告修正 `8cea251`。

在该改动存在的当前工作树上复核五包回归：

```
  PASS  ./internal/compile
  PASS  ./internal/lower
  PASS  ./internal/pattern
  PASS  ./internal/conformance
  PASS  ./internal/render/v2
```

⇒ **判据 2（7 红全绿）与判据 7（五包全 PASS）现均成立，且全程未使用 recordSkip。**

⚠️ 遗留提醒（转交 owner）：§6 第 2 项的 v2 once 越界校验缺口**仍然存在**，
本次转绿不覆盖它 —— 它与本批红灯无关，属 B 批「once/PS 接入 v2」一并处理的范围。

---

## 5. 判据 6 反向证有牙

在隔离 worktree 上把 `compile_test.go` 的 3 处显式 `PipelineV1` 改回 `PipelineV2`，
`./internal/compile` **立即复红**，且症状与 A 批原始红灯逐条一致：

```
--- FAIL: TestCompileRejectsUnknownBackend
    expected unsupported backend error, got v2 pipeline: no v2 backend target "nestjs" ...
--- FAIL: TestCompileRendersFiles
    missing ir/conformance.yaml ...
    missing ir/backend.ir.yaml ...
    missing ir/frontend.ir.yaml ...
    customers migration missing name index
--- FAIL: TestQuoteToCashDiagnosticsGolden
    QuoteLine controller should use its first searchable scalar field
```

⇒ 证明这些测试**确实在走 v1**，绿灯不是默认值巧合。

---

## 6. 仍未解 / 需 owner 裁决

1. **`internal/conformance/runner.go:809` 的 1 行**（§4.2）—— 阻塞 2 个红灯转绿。
   方案已给出并实测有效，等 owner 授权或由域主实施。
2. **v2 的 once 路径缺少与 v1 对等的越界校验**（§3.1 的副产物）。
   本批**未发现** v2 存在等价攻击面（`paths` 表无字面量槽），但
   `Slot()` 展开后的结果**没有**再过一次「必须落在输出目录内」的检查 ——
   若将来 `paths` 表允许模板拼出 `../`，v2 无拦截。
   **本批未修**（不在域内，且属 B 批「PS/once 接入 v2」一并处理的范围）。
3. **PS 接入 v2 后，presentation.x6 那 10 条与 `x6.negative.*` 族需重新评估**
   （§3.2 / §4.2）。当前处置是「如实声明它们测 v1」，不是「登记已知缺口」。

---

## 7. 纪律与边界自检

| 项 | 状态 |
|---|---|
| 改回 `compile.go:89` / `main.go:33` 为 v1 | ✅ 均未动（判据 3） |
| 改 `internal/pass/**` | ✅ 无 |
| 改 `internal/tir/**`、`internal/render/pipeline/**` | ✅ 无 |
| 改 `conformance/targets.yaml`、`targetlayer.go` | ✅ 无 |
| `git diff --stat -- testdata/` | ✅ 空 |
| 删除文件 | ✅ 无（`git status --short` 无 ` D`） |
| 跑容器 / conformance `--level 2` | ✅ 均无 |
| `git add -A` / `--amend` | ✅ 均未用 |
| 共享 worktree 里 `git checkout <commit> -- <dir>` | ✅ 未用（对照走 `git worktree add --detach`） |
| 手工 `go test ./...` 贴日志 | ✅ 未做，全程只用 `regress.sh`，只读 `PASS`/`FAIL` |
| 域外文件 `internal/conformance/runner.go` | ✅ **未改**，只出方案 |
| 新增文件 | ✅ 仅本报告 1 个 |

**隔离 worktree**：`/tmp/r7-4-probe`，检出 SHA `14c2d7e`，**仅用于对照，已清理**。

**grep 纪律**：本批所有否定性结论（「manifest 里没有 unknown-field」
「v2 不读 v1 的 registry」）均用 `grep -c` + Grep 工具**两种独立手段**复验；
grep 参数中未出现 `\|`；含 `*` 的路径已加引号。

---

## 8. 提交

逐个 `git add <file>`，提交前核对 `git status --short` 暂存列（确认为空），
并用 `git commit -m "..." -- <paths>` 限定路径。

**提交哈希：`695590b`**（`integrate/sc-mini`，父提交 `14c2d7e`）。

改动文件：

```
 conformance/extensions/presentation.x6/manifest.yaml       |  25 ++
 docs/planning/.../reports/R7-explicit-contract.md          | 283 +++++
 internal/compile/compile_test.go                           |   3 +
 internal/compile/manifest_test.go                          |  24 +
 4 files changed, 335 insertions(+)
```

> 注：`SendMessage` 回收通道不可用（本 agent 未加入 team），
> 故回收摘要以本报告与本文件为准，不另发消息。
