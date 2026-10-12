# R7-2 `pass-split-executed` — 方案 A 实施结果（**部分完成**）

- **批次**：R7-2（`pass-split-executed`），**实施** R7-1 §6.2 方案 A
- **基线**：`99b5c83`
- **提交**：`fc6ebc6`
- **隔离实验路径**：`/tmp/r7-2-verify`（`git worktree add --detach`，检出 SHA `99b5c83db0eb45a00e91b18fb61b74608a35c598`）
- **并行度**：1（全程单线，未并发跑 shell）

> **一句话结论**：**桥接函数搬移已完成并验证（3/3 函数体逐字节一致、v2 产物零漂移）；
> 但「删除 v1 文件」与「切断 tir」两项 ⛔ 未完成 —— 它们被一个我无权修改的文件挡死。**

---

## 0. 交付摘要

| # | 方案 A 的动作 | 状态 |
|---|---|---|
| 1 | 搬移 3 个纯 BIR 函数 → 新建 `bridge_bir.go` | ✅ **完成** |
| 2 | 删 `normalize.go` 的 `ColumnFor`/`TableFor` | ⛔ **未做**（被 #3 阻塞） |
| 3 | 删 v1 四文件 + 各自 `_test.go` | ⛔ **未做**（**硬阻塞**，见 §2） |
| 4 | 删 `naming.go` 的 4 个死符号 | ⛔ **未做**（`ToSnake`/`ResourcePath` 被 #3 阻塞） |
| 5 | `tir` 切断 | ⛔ **未达成**（#3 未做 ⇒ `lower.go` 仍在包内 ⇒ tir 仍在闭包） |

**#2/#4 不是"忘了做"，而是 #3 的直接下游**：这些符号的唯一调用点全在待删的 v1 文件里，
v1 文件不删它们就删不掉。详见 §3。

---

## 1. 已完成部分：桥接函数搬移

### 1.1 实际改动

| 动作 | 文件 |
|---|---|
| **新建** | `internal/pass/bridge_bir.go`（77 行） |
| 修改（纯删除） | `internal/pass/documentflow_lower.go`（-28）、`internal/pass/field_expand.go`（-19）、`internal/pass/lower.go`（-9） |

`git diff --stat`：**3 files changed, 56 deletions(-)，0 insertions** ⇒ **纯搬移，零逻辑改动**。

函数归位（采纳 R7-1 §2.3 的"合并版"建议，三者合一）：

| 符号 | 源（原基线行号） | 调用点 |
|---|---|---|
| `integerStored` | `field_expand.go:36-46` | `input_contract.go:90` |
| `lineFieldMap` | `documentflow_lower.go:258-284` | `documentflow_contract.go:50` |
| `findField` | `lower.go:738-745` | `documentflow_contract.go:57`（×2） |

### 1.2 函数体逐字节同一性（非"测试绿即等价"）

用 `git show HEAD:<file>` 取基线原文，与工作区 `bridge_bir.go` 的函数体做字符串比对：

```
lineFieldMap   body_identical=True
findField      body_identical=True
integerStored  body_identical=True
```

`integerStored` 的 7 行 RFC-0017 文档注释一并搬移（不是重写）。

---

## 2. ⛔ 硬阻塞：删除 v1 文件会打红 `compile.go`，而该文件不属本批文件域

### 2.1 实测（在 `/tmp/r7-2-verify`，检出 `99b5c83`）

删除 v1 四文件后跑 `go build ./...`：

```
# github.com/Alan/SoftwareCompiler/internal/compile
internal/compile/compile.go:130:87: undefined: pass.LowerOptions
internal/compile/compile.go:532:65: undefined: pass.LowerOptions
internal/compile/compile.go:542:55: undefined: pass.LowerOptions
internal/compile/compile.go:546:43: undefined: pass.LowerOptions
internal/compile/compile.go:582:33: undefined: pass.LowerToTargetPass
```

### 2.2 这 5 处是 **v1 路径**，R7-1 §1.4 的保留集清单**没有覆盖它们**

| 位置 | 所在函数 | 用途 |
|---|---|---|
| `compile.go:130` | `Run()` 的 `case PipelineV1` 分支 | v1 主路径 |
| `compile.go:532` | `LowerOnlyWithTargets` | v1 导出工具 |
| `compile.go:542` | `ProjectionOnly` | v1 导出工具 |
| `compile.go:546` | `runPasses` 的**参数类型** `opts pass.LowerOptions` | v1 签名 |
| `compile.go:582` | `runPasses` 函数体 `pass.LowerToTargetPass(...)` | v1 实际调用 |

⇒ **R7-1 §1.4 的「11 文件最小保留集」不完整**：它保留了 v2 需要的符号，
但**没有意识到 v1 路径本身也硬依赖 `pass`，且这5 个引用点在 `compile.go` 里**。

### 2.3 v1 四文件是**互相纠缠的簇**，不能只删一部分

实测：保留 `lower.go`、只删其余三个 ⇒ `lower.go` 立即报
`undefined: attachDocumentFlowDerives / attachMultiCompanyPartitions /
attachReceiptTransitionHooks / attachFrontendDerives / isComposite /
compositeColumns / compositeResourceFields`（7 个符号）。
⇒ **要么四个一起删，要么四个都不能删。** 而"一起删"正是 §2.1 撞红 `compile.go` 的那一步。

### 2.4 为什么我不能自己解决

`internal/compile/compile.go` 在我的 hard 禁止清单里（"那是另一个 agent 的文件域"）。
解锁需要**跨文件域协同**：由 `compile.go` 的属主先摘掉 v1 路径（`Run` 的 `case PipelineV1`
分支 + `LowerOnly*` + `ProjectionOnly` + `runPasses`），本批的删除才能落地。

---

## 3. 连带未做的两项及其因果

### 3.1 `normalize.go` 的 `ColumnFor` / `TableFor`

两方法的**全部**调用点（`grep -rnE` + Grep 工具双向复验）都在待删的 v1 文件里：

| 调用点 | 所在文件 |
|---|---|
| `lower.go:135,140,141,327,361,391,409,414,437,441,470,548,616` | v1 |
| `lower.go:324,347,566,615,631`（`TableFor`） | v1 |
| `documentflow_lower.go:64,92,93,109,110,118,120,152,156` | v1 |
| `multicompany_lower.go:32` | v1 |

⇒ R7-1 §4.1 说「删后全仓零引用」是对的，但那个结论**只在 v1 文件已删的前提下成立**。
v1 文件未删 ⇒ 两个方法仍被 30+ 处调用，删了立刻编译失败。

⚠️ 注意 `Enrichment` 结构体**确实必须保留**（`relation.go:13,14` + `compile.go:76`）——
这点 R7-1 §4.2 的判断成立，本批未动它。

### 3.2 `naming.go` 的 4 个符号

| 符号 | R7-1 判定 | 实测 |
|---|---|---|
| `Pluralize` | 全仓零调用 ✅ | 确认零调用（仅定义处） |
| `Ensure` | 全仓零调用 ✅ | 确认零调用（仅定义处） |
| `ToSnake` | 仅 `documentflow_lower.go:255,303` | ⚠️ 这两处在**待删文件**里，但**文件还在**，故仍被调用 |
| `ResourcePath` | 仅 `lower.go:254` | ⚠️ 同上 |

⇒ `ToSnake`/`ResourcePath` 的调用点随文件走，删文件才能删符号。
`Pluralize`/`Ensure` 名义上可删，但**留着一个删了一半的 `naming.go` 没有价值**，
且会让下批的 diff 更难读⇒ 一并留到下批与文件删除同一次提交。

⚠️ `TableName`/`FKName` 保留（`relation.go:24,29,63` 在用），R7-1 判断正确。

### 3.3 `tir` 未切断

```
$ go list -deps ./internal/pass | grep -E 'SoftwareCompiler/internal/tir$'
github.com/Alan/SoftwareCompiler/internal/tir
  tir命中数=1        ← 期望 0
```

两种独立手段复验一致：
- shell `go list -deps | grep -cE 'SoftwareCompiler/internal/tir$'` → `1`
- Grep 工具搜 `internal/tir"`（`internal/pass/` 下）→ 命中 7 个文件
  （`lower.go` / `field_expand.go` / `documentflow_lower.go` / `multicompany_lower.go` + 3 个测试）

⇒ **这不是搬移的缺陷，是 v1 文件未删的直接后果**。§2 解锁后此项自动成立。

---

## 4. 判据逐条证据

| # | 判据 | 结果 | 证据 |
|---|---|---|---|
| 1 | `go build ./...` 绿 | ✅ | 搬移后、gofmt 后、提交前各跑一次，`exit=0`；`go vet ./internal/pass/` 亦 `exit=0` |
| 2 | `tir` 已切断 | ⛔ **未达成** | 命中数 = 1（§3.3），因 v1 文件未删 |
| 3 | 行为等价（≥3 样例 `diff -r` 逐字节） | ✅ | 见 §5，含 `derive_mappings` 非空样例 |
| 4 | 保留集完整性（真实闭包复核） | ✅ | 见 §6 |
| 5 | 诊断集合不变（`KERN-011` 仍在产生） | ✅ | 见 §7 |
| 6 | 反向证有牙（≥2 种失败情形） | ✅ | 见 §8 |
| 7 | 回归 + v1 golden 零漂移 | ✅ | 见 §9 |
| 8 | 报告 | ✅ | 本文件 |

---

## 5. 判据 3：行为等价（`diff -r` 逐字节）

基线二进制 `/tmp/r7-2-base-scc`（改动前 `99b5c83` 构建）vs 最终 `/tmp/r7-2-final-scc`：

| 样例 | 覆盖点 | 结果 |
|---|---|---|
| `conformance/extensions/presentation.x6/input` | `prohibited` + PS 投影 | ✅ 逐字节一致 |
| `examples/led-erp` | document-flow（`derive_mappings` 4 字段） | ✅ 逐字节一致 |
| **`examples/led-erp-full`** | document-flow（`derive_mappings` **非空且含 alias 兜底**） | ✅ 逐字节一致 |

命令：`scc compile <dir> --pipeline v2 -o <out> -templates templates --backend laravel --frontend vue-tdesign`

### ⚠️ 桥接函数真被走到的证据（判据 3 明文要求）

`led-erp-full` 的 `capability.ir.yaml:3129-3141`：

```yaml
    derive_mappings:
        - source_entity: OrderLine
          target_entity: DeliveryOrderLine
          fields:
            - source_field: product
              target_field: product
            - source_field: qty
              target_field: shipped_qty
              compatibility: v1-document-flow-field-alias   # ← lineFieldMap 的兜底分支
            - source_field: seq
              target_field: seq
            - source_field: tenant
              target_field: tenant
```

`lineFieldMap` 的两处兜底（`qty→shipped_qty` 与空集默认）在这份产物里**都有可观测痕迹**。

---

## 6. 判据 4：保留集完整性（用真实调用图闭包，不扫包前缀）

**方法**：`go build ./...` 本身就是编译器的真实闭包判定——任何被误删的符号必然让某个包编不过。
另外对"pass 包的全部外部使用面"做了穷举（两种独立手段）：

| 手段 | 结果 |
|---|---|
| shell `grep -rnE 'pass\.[A-Z][A-Za-z0-9_]*' --include='*.go' .`（排除 pass 包内） | 24 行 |
| Grep 工具 `pass\.[A-Z][A-Za-z0-9_]*` | 24 行，**逐行一致** |

按调用方归类，确认**没有一个 v2 需要的文件被误删**：

| 外部调用方 | 用到的符号 | 归属 |
|---|---|---|
| `compile.go:266` | `BuildInputContract` | v2 主路径 ✅ 保留 |
| `compile.go:477` | `RelationPass` | v2 经 `Check()` ✅ 保留 |
| `compile.go:483` | `ExpandPass` | v2 经 `Check()` ✅ 保留 |
| `compile.go:518` | `NormalizePass` | v2 经 `Check()` ✅ 保留 |
| `compile.go:76` | `Enrichment` | v2 类型 ✅ 保留 |
| `conformance/runner.go:140` | `NormalizePass` | ✅ 保留 |
| `conformance/analytics*.go`、`cmd/scc/analytics.go` | `BuildInputContract` | ✅ 保留 |
| **`compile.go:130/532/542/546/582`** | **`LowerOptions` / `LowerToTargetPass`** | ⚠️ **v1 路径，阻塞删除** |

⇒ **本批删除的只有 3 个函数定义，零个文件、零个类型、零个导出符号。**
不存在"误删 v2 需要的文件"的风险面——因为本批根本没删文件。

---

## 7. 判据 5：`KERN-011` 诊断仍在 v2 路径产生

`relation.go` **完全未被本批触碰**，但仍做端到端实跑取证（不靠"没改所以没事"）：

```
$ scc compile conformance/level-1/negative/unpaired-reference/input --pipeline v2 ...
compile failed: KERN-011 at entities[1].fields[1]: reference Contact.customer to Customer requires a reciprocal collection on Customer

$ scc compile conformance/level-1/negative/unpaired-collection/input --pipeline v2 ...
compile failed: KERN-011 at entities[0].relations[0]: collection Customer.contacts of Contact requires a reciprocal reference field on Contact
```

⇒ `SeverityError` 级诊断在 v2 路径上**照常抛出**，无静默丢失。

---

## 8. 判据 6：反向证有牙（2 种失败情形，均在 `/tmp/r7-2-verify`）

### 8.1 失败一：删掉 `integerStored` 的定义 ⇒ 编译必红

```
internal/pass/field_expand.go:47:6:  undefined: integerStored
internal/pass/field_expand.go:70:6:  undefined: integerStored
internal/pass/field_expand.go:114:5: undefined: integerStored
internal/pass/field_expand.go:193:6: undefined: integerStored
```

⇒ 闸门有牙：桥接函数漏搬立刻编译失败，不会静默。
（**附带发现**：这 4 个 `field_expand.go` 的调用点证明该文件仍在被 v1 使用，
是 §2.3「v1 簇纠缠」的直接证据。）

### 8.2 失败二：篡改 `lineFieldMap` 的兜底 ⇒ v2 产物必漂移

把 `out["qty"] = "shipped_qty"` 改成 `"qty_changed"`，重编译 `scc` 跑 `led-erp-full`：

```diff
--- BASE/ir/capability.ir.yaml
+++ MUTANT/ir/capability.ir.yaml
@@ -3135,3 +3134,0 @@
-            - source_field: qty
-              target_field: shipped_qty
-              compatibility: v1-document-flow-field-alias
```

⇒ **IR 层漂移**（不只是 manifest 的 sha 变化），证明 `lineFieldMap` 在 v2 产物上是承重的。

两次实验后均已还原，`/tmp/r7-2-verify` 现为干净 `99b5c83`。

---

## 9. 判据 7：回归与 golden 零漂移

### 9.1 六包回归（`regress.sh test`）

| 包 | 结果 |
|---|---|
| `./internal/pass` | ✅ **PASS** |
| `./internal/lower` | ✅ PASS |
| `./internal/pattern` | ✅ PASS |
| `./internal/render/v2` | ✅ PASS |
| `./internal/compile` | ❌ FAIL（**基线同样 FAIL**） |
| `./internal/conformance` | ❌ FAIL（**基线同样 FAIL**） |

### 9.2 ⛔ 失败归属已用对照实验钉死（不是"应该没关系"）

在**干净基线 `99b5c83`**（隔离 worktree，已 `git checkout -- internal/pass/`）跑同两个包，
再用 `comm -13` 比对失败集：

| 集合 | 内容 |
|---|---|
| 基线失败（6 项） | `TestCompileRejectsUnknownBackend` / `TestCompileRendersFiles` / `TestOnceDeclarationValidation` / `TestOnceFileLifecycle` / `TestPresentationExtensionSuite` / `TestQuoteToCashDiagnosticsGolden` |
| 改动后失败（6 项） | **逐项完全相同** |
| **新引入的失败** | **空** ✅ |

失败原因与 v1→v2 默认值翻转（提交 `43d7ed1`，cutover-A）相关，例如：
`expected "  - /etc/passwd\n" to be rejected`、`no v2 backend target "nestjs"`。
**属先前批次遗留，非本批引入。**

### 9.3 golden 零漂移

```
$ git diff --stat -- testdata/ conformance/ internal/compile/testdata/
（空）
$ regress.sh regen v2ir   →  regenerated goldens (git diff --stat):（空）
```

⇒ **v1 golden 与 v2 golden 均零漂移。**

---

## 10. hard 禁止逐条自检

| 禁止项 | 自检 |
|---|---|
| 不得改 `internal/lower/lower.go:86` 文案 | ✅ `git diff --stat -- internal/lower/` 为空。`pass.BuildInputContract` 字面仍正确 |
| 不得改 `internal/tir/**`、`internal/render/pipeline/**` | ✅ 未触碰 |
| 不得改 `internal/compile/compile.go`、`cmd/scc/main.go` | ✅ 未触碰（这正是 §2 阻塞的原因） |
| 不得改 `conformance/targets.yaml`、`targetlayer.go` | ✅ 未触碰 |
| 不得跑容器 | ✅ 未跑 |
| 不得 `git add -A` / `--amend` | ✅ 逐个 `git add <file>`；提交前已看 `git status --short` 暂存列确认只有自己的 4 个文件 |
| 共享 worktree 禁用 `git checkout <commit> -- <dir>` 做对照 | ✅ 对照实验全在 `/tmp/r7-2-verify`（`git worktree add --detach`） |
| 不手工 `go test ./...`、不贴原始日志 | ✅ 只用 `regress.sh`，只读 `PASS`/`FAIL` 摘要 |
| `.jet` 模板 | ✅ 未触碰（本批不涉及） |

---

## 11. 未完成 / 如实声明

| 项 | 状态 | 原因 |
|---|---|---|
| 删除 v1 四文件 + 各自 `_test.go` | ⛔ **未做** | **硬阻塞**：`compile.go` v1 路径的 5 处 `pass.LowerOptions`/`pass.LowerToTargetPass` 引用；该文件属另一 agent 领域且被 hard 禁止（§2） |
| `tir` 切断 | ⛔ **未达成** | §2 的直接后果 |
| 删 `ColumnFor`/`TableFor` | ⛔ **未做** | 30+ 调用点全在未删的 v1 文件里（§3.1） |
| 删 `naming.go` 4 个符号 | ⛔ **未做** | `ToSnake`/`ResourcePath` 调用点在未删文件里；`Pluralize`/`Ensure` 留到与文件删除同批（§3.2） |
| 容器 / acceptance 实跑 | ⛔ **未做** | ⛔ hard 禁止：不得跑容器 |
| `internal/conformance/negativepatch.go` 对 `tir` 的依赖面 | ⛔ **未查** | 承 R7-1 §9 自报未完成项，不在本批 8 条判据内 |
| `integerStored` 的 bigint 分支行为等价 | ⚠️ **未直接覆盖** | 全仓 golden 只有 `storage_type: decimal`，**无任何 fixture 命中 `to_base`** ⇒ 该分支在现有样例里走不到。已用"函数体逐字节同一"（§1.2）替代作为等价性证据 |

---

## 12. 给下一批的解锁条件（单点）

**只要 `compile.go` 的属主摘掉 v1 路径**，本批剩余全部动作即可一次落地：

1. `Run()` 删 `case PipelineV1` 分支（`:102-236` 区段）
2. 删 `LowerOnly` / `LowerOnlyWithTargets` / `ProjectionOnly` / `runPasses`
3. 删 `internal/pass/{lower,field_expand,documentflow_lower,multicompany_lower}.go` + 3 个 `_test.go`
4. 删 `normalize.go` 的 `ColumnFor`/`TableFor`（保留 `Enrichment`）
5. 删 `naming.go` 的 `ToSnake`/`Pluralize`/`ResourcePath`/`Ensure`（保留 `TableName`/`FKName`）
6. 复验 `go list -deps ./internal/pass | grep -cE 'SoftwareCompiler/internal/tir$'` → 期望 `0`

⚠️ 步骤 3-5 **必须与步骤 1-2 同一次提交**：中间态不可编译
（R7-1 §5.3 已警示，本批实测复现了该性质）。

---

## 13. 本批对 R7-1 报告的修正

| # | R7-1 的结论 | 本轮实测裁决 |
|---|---|---|
| 1 | §1.4「11 文件最小保留集」完整 | ⛔ **不完整**。`compile.go` 的 v1 路径还有 5 处 `pass.LowerOptions`/`pass.LowerToTargetPass` 引用，R7-1 未纳入闭包分析（§2.2） |
| 2 | §1.4「可删的 7 个文件（实测剪掉后 `internal/pass` 与全仓均绿）」 | ⛔ **该"全仓均绿"不成立**。R7-1 只跑了 `go vet ./internal/pass/`（单包），未跑 `go build ./...`——**与它自己批评 R6-3 的正是同一个方法缺陷**（§2.1 实测 5 处红） |
| 3 | §1.2 已列出 `pass.LowerOptions` 未定义 | ⚠️ **看到了但没深究**：§1.2 的错误清单里就有这 5 条，但 §1.4 仍把 `lower.go` 划入"可删"，未解释这 5 条如何消失 |
| 4 | §6.2 方案 A 可直接落地 | ⚠️ **部分可落地**。搬移部分完全成立；删除部分需跨文件域协同 |
| 5 | §4.1「`ColumnFor`/`TableFor` 删后全仓零引用」 | ✅ 判断对，但**前提是 v1 文件已删**；本轮实测 30+ 调用点仍在（§3.1） |
| 6 | §6.3 `lower.go:86` 文案不改 | ✅ 正确，本批已遵守 |