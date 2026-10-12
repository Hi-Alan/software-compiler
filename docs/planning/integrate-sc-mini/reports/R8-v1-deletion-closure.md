# R8：v1 管线删除的依赖闭包与闸门损失面（取证报告）

> **作者**：r8-prover（取证 agent）
> **隔离路径**：`/tmp/r8-prover`（`git worktree add --detach`）
> **检出 SHA**：`81590491922184c8baa361a64cf1fece6722c8ff`（`integrate/sc-mini`，A批已执行态）
> **主 worktree 未被修改**（收尾核验三连见 §6）
> **所有破坏性实验只在隔离副本内进行**

---

## 1. 结论（一句话）

**§17.9 的「唯一动作」不成立**：删除 v1 四文件 + 摘`compile.go` 的 v1 路径后，
`go build ./...` **不能变绿**——真正的阻塞是 **`internal/conformance/runner.go` 的 8 处活依赖（8 处）**，
而 `compile.go` 的 5 处只是**第一层**、且**可编译性代价最低**的一层；
被这8 处支撑的**20 个 conformance 断言点在 v2 管线中无等价物**（证据见 §4），
`runner.go` 是**编进 `scc` 二进制的生产代码**（`cmd/scc/main.go:14`），不是测试代码
⇒ **闸门不是「变红」而是「整个 conformance 闸门无法编译、直接消失」**。

---

## 2. 证据表 A：精确编译红点清单

### 2.1 判定命令

```bash
# 隔离副本内
rm -f internal/pass/{lower,field_expand,documentflow_lower,multicompany_lower}.go
# 再摘 compile.go 的 v1 路径（Run 的 PipelineV1 分支 + LowerOnly /
#   LowerOnlyWithTargets / ProjectionOnly / runPasses / deriveProjection）
go build ./...      # 判定唯一依据
go vet ./...        # 补充测试文件红点
```

### 2.2 红点全表（按文件分组）

| # | 文件:行 | 缺失符号 | 类别 | 说明 |
|---|---|---|---|---|
| 1 | `internal/compile/compile.go:130` | `pass.LowerOptions` | **(a)** | `Run` 的 `case PipelineV1` 主体 |
| 2 | `internal/compile/compile.go:532` | `pass.LowerOptions` | **(a)** | `LowerOnlyWithTargets` |
| 3 | `internal/compile/compile.go:542` | `pass.LowerOptions` | **(a)** | `ProjectionOnly` |
| 4 | `internal/compile/compile.go:546` | `pass.LowerOptions` | **(a)** | `runPasses` 参数类型 |
| 5 | `internal/compile/compile.go:582` | `pass.LowerToTargetPass` | **(a)** | `runPasses` 函数体 |
| 6 | `internal/conformance/runner.go:162` | `compile.LowerOnly` | **(b)** | `Run()` → `positive.*_projection` |
| 7 | `internal/conformance/runner.go:297` | `compile.LowerOnly` | **(b)** | `runLevel2` → `level2.*_projection` |
| 8 | `internal/conformance/runner.go:397` | `compile.LowerOnly` | **(b)** | `runProcurementGolden` |
| 9 | `internal/conformance/runner.go:461` | `compile.LowerOnly` | **(b)** | `runUnitConversionGolden` |
| 10 | `internal/conformance/runner.go:522` | `compile.LowerOnly` | **(b)** | `runLifecycleGolden` |
| 11 | `internal/conformance/runner.go:668` | `compile.LowerOnly` | **(b)** | `runPresentationX6` |
| 12 | `internal/conformance/runner.go:681` | `compile.ProjectionOnly` | **(b)** | `runPresentationX6` |
| 13 | `internal/conformance/runner.go:761` | `compile.LowerOnly` | **(b)** | `runPresentationNegativeCases`（循环内，驱动 10 个负例） |
| 14 | `internal/pass/documentflow_lower_test.go:92` | `attachDocumentFlowDerives` | **(c)** | v1 私有函数 |
| 15 | `internal/pass/documentflow_lower_test.go:179` | `attachDocumentFlowDerives` | **(c)** | 同上 |
| 16 | `internal/pass/lower_order_test.go:25` | `orderTablesByFK` | **(c)** | v1 私有函数 |
| 17 | `internal/pass/lower_order_test.go:44` | `orderTablesByFK` | **(c)** | 同上 |
| 18 | `internal/pass/lower_order_test.go:69` | `orderTablesByFK` | **(c)** | 同上 |
| 19 | `internal/pass/multicompany_lower_test.go:40` | `attachMultiCompanyPartitions` | **(c)** | v1 私有函数 |
| 20 | `internal/pass/multicompany_lower_test.go:68` | `attachMultiCompanyPartitions` | **(c)** | 同上 |
| 21 | `internal/compile/x6_test.go:14` | `LowerOnlyWithTargets` | **(c)** | 同包测试 |
| 22 | `internal/compile/compile_test.go:27` | `compile.LowerOnly` | **(c)** | 外部测试包 |
| 23 | `internal/compile/compile_test.go:47` | `compile.LowerOnly` | **(c)** | 同上 |
| 24 | `internal/compile/masterdetail_test.go:40` | `compile.LowerOnly` | **(c)** | 同上 |
| 25 | `internal/compile/masterdetail_test.go:67` | `compile.LowerOnly` | **(c)** | 同上 |
| 26 | `internal/conformance/traceability_test.go:45` | `compile.LowerOnly` | **(c)** | 同上 |
| 27 | `internal/conformance/traceability_test.go:69` | `compile.LowerOnly` | **(c)** | 同上 |

**合计27 处**：**(a) 5 处 + (b) 8 处 + (c) 14 处**。

### 2.3 三个必须记录的口径事实

1. **`go build ./...` 与 `go vet ./...` 都会在首个错误处停**，直接输出**低估**红点。
   本表的 (c) 类 14 处是靠**逐个shim 掉前序错误、反复重编译**才穷尽的
   （`x6_test.go` → `compile_test.go` → `masterdetail_test.go` → `traceability_test.go`，4轮）。
   ⇒ **单次 `go build`/`go vet` 的红点数不是闭包大小。**

2. **(b) 类是「生产代码红点」**：`internal/conformance` 被 `cmd/scc/main.go:14` import，
   runner.go 是**编进 `scc` 二进制**的。这与「测试红点」性质完全不同——
   它意味着 **`scc` 二进制本身编译不过**，而不是「测试失败」。

3. **v1 四文件对包外只暴露 2 个符号**：`LowerOptions` / `LowerToTargetPass`
   （其余 19 个顶层声明全是小写私有函数）。
   全仓引用**只有 `internal/compile/compile.go` 一个消费者**（5 处，两种独立手段复核一致：
   shell `grep -E` + Grep 工具）。
   ⇒ **`internal/pass` → `internal/compile` 的依赖是单向且唯一的**，
   这解释了为什么 §17.4 判定「5 处」是对的——**但它只覆盖了第一层**。

---

## 3. 证据表 B：conformance 闸门损失量化

### 3.1 删除前基线（准确数字，含口径）

| 口径 | 命令 | 删除前结果 |
|---|---|---|
| **单跑** | `scc conformance --level all` | **T0 compiler: 50 passed, 0 skipped**（T1/T2 均 0） |
| **聚合** | `regress.sh conformance presentation.x6` | **T0 compiler: 77 passed, 0 skipped** |

**两种口径数字不同（50 vs 77），差异来源已定位**：
`--level all` **不含 extensions**（实测 `grep -c 'x6\.'` = **0**）；
扩展单跑走**聚合口径**（50 个 T0 + 27 个 x6 = 77）。
⇒ **owner 裁决时请以「聚合 77」为损失面分母，单跑 50 只覆盖 T0 层。**

### 3.2 删除后：闸门不是变红，而是消失

**实测**：把 runner.go 的 8 处调用替换为「v1 入口已移除」错误后跑 conformance：

```
FAIL  conformance presentation.x6
conformance failed: CONF-001 positive.projection: R8-SIM: v1 LowerOnly removed
已通过断言点数：0
```

**根因（源码证据）**：runner.go 是 **fail-fast**——每个检查点失败即
`return report, confError(...)`（`runner.go:121/132/140/143…`）。
`positive.projection`（`:164`）是**第一个** v1 触点，**在它之前 0 个断言点通过**。

⇒ **「跑出来多少红」无法度量损失面**（恒为「第一个红点之前的 0」）。
真实损失面必须用**静态闭包**计算，即下表。

### 3.3 静态闭包：被这 8 处支撑的断言点 = **20 个**

| 调用点 | 所属函数 | 支撑的 `recordPass` 断言点 | 数量 |
|---|---|---|---|
| `:162` | `Run()` | `positive.backend_projection`(`:169`)、`positive.frontend_projection`(`:173`) | 2 |
| `:297` | `runLevel2` | `level2.backend_projection`(`:304`)、`level2.frontend_projection`(`:308`) | 2 |
| `:397` | `runProcurementGolden` | `level2.procurement`(`:413`) | 1 |
| `:461` | `runUnitConversionGolden` | `level2.unit_conversion`(`:477`) | 1 |
| `:522` | `runLifecycleGolden` | `level2.lifecycle`(`:538`) | 1 |
| `:668` | `runPresentationX6` | `x6.backend_projection`(`:675`)、`x6.frontend_projection`(`:679`) | 2 |
| `:681` | `runPresentationX6` | `x6.data_projection`(`:688`) | 1 |
| `:761` | `runPresentationNegativeCases` | `x6.negative.*`（**10 个 case 循环**，`:728-739`硬编码表） | **10** |
| | | **合计** | **20** |

> ⚠️ **对 lead 派发单的一处修正**：派发单写「13 个 recordPass 断言点」。
> 实测为 **20 个**——差异来自 `runner.go:761` 是**循环**（10 个负例 case），
> 且 `level2.procurement` / `unit_conversion` / `lifecycle` 这 3 个
> 「一站式golden」各自也依赖 `LowerOnly`，常被漏计。
> （派发单给的 8 个**行号**全部正确。）

**损失面占聚合基线的比例：20 / 77 ≈ 26%。**

### 3.4 被比对的金丝雀（golden）资产

| 类型 | 数量 | 路径 |
|---|---|---|
| `backend.ir.yaml` | 6 | `conformance/{level-1/quote-to-cash, level-2/{quote-to-cash,procurement,unit-conversion,lifecycle}, extensions/presentation.x6}/expected/` |
| `frontend.ir.yaml` | 6 | 同上 |
| `data.projection.yaml` | 1 | `conformance/extensions/presentation.x6/expected/` |

**这13 个文件在 v2 侧无对应物**（§4）。

---

## 4. 证据表 C：v2 是否已有等价物？—— **无等价物**

判据：v2 管线（`internal/lower` + `internal/tir2`）是否覆盖与这 20 个断言点**同样的语义**。

### 4.1 三条否定性证据（每条两种独立手段复核）

**证据 1：conformance 包完全不比对 v2 产物。**
- `grep -rnE "backend\.ir\.v2|RunV2|runV2" --include="*.go" internal/conformance/` → **0 命中**
- Grep 工具同pattern → **0 命中**
⇒ **v2 的产物形态在 conformance 闸门里没有任何断言点。**
（唯一相关命中是 `runner.go:818` 的一句注释，说明负例走 v1 路径。）

**证据 2：v2 golden 只存在于单测，且输入源与覆盖面都不同。**
- v2 golden 位置：`internal/compile/testdata/v2ir/{crm,led-erp,led-erp-full,lookup-demo,procurement,quote-to-cash}/`
  （`v2_ir_test.go:39 TestV2IRGolden`）
- **输入源是 `examples/<name>`（`v2_ir_test.go:45`），不是 `conformance/`**
- **覆盖面缺口**：

  | v1 golden 覆盖的输入 | v2 golden 是否覆盖 |
  |---|---|
  | level-1/quote-to-cash | ⚠️ 部分（`examples/quote-to-cash`，**不同输入**） |
  | level-2/quote-to-cash | ⚠️ 同上 |
  | level-2/procurement | ⚠️ 同上 |
  | **level-2/unit-conversion** | ❌ **完全缺失**（`ls testdata/v2ir/` 无此项） |
  | **level-2/lifecycle** | ❌ **完全缺失** |
  | **extensions/presentation.x6** | ❌ **完全缺失** |

**证据 3：v2 管线根本不读 `presentation.yaml`，DP 语义不同。**
- `runV2`（`compile.go:239-456`）全文 grep `presentation\.` / `deriveProjection` → **0 命中**
- v2 的 DP 走 `projection.DeriveV2(check.Capability)`（`compile.go:271`），
  **只从 CapIR 派生，不读 PS**
- 后果：`x6.data_projection`（依赖 PS 驱动的 views 段）与 `x6.frontend_projection`
  （依赖 `presentation.Project`，`compile.go:593`，**该调用位于 v1 `runPasses` 内**）
  在 v2 中**没有语义对应物**
- 佐证：`closedset_v2_mechanism_test.go:27-29` 明写
  「presentation.yaml, which the v2 pipeline never reads (runV2 ... does not consume it)」

### 4.2 项目自己已有的先例（强证据）

`internal/conformance/closedset_v2_mechanism_test.go:19-24` 在补v2 机制覆盖时写道：

> "**Nothing on the v2 side replaces them**: the v2 suites ... only prove that ...
> **Deleting v1 without this file would leave the mechanism green and empty.**"

⇒ **本项目此前已遇到过同一问题（v1 closedset 的 4 个机制测试）**，
当时的结论是：**必须手工补写 v2 等价测试，v2 侧不会自动继承**。
本次的 20 个投影断言点是**同一类**问题，且**规模更大**（20 vs 4）。

### 4.3 形态差异（佐证「不是简单替换」）

| | v1 golden 头部 | v2 golden 头部 |
|---|---|---|
| `backend.ir.yaml` | `version` / `target` / `schema.tables` | `app` / `entities.fields` |
| 数据投影 | PS 驱动，含 views 段 | `DeriveV2`，仅 CapIR 派生 |

⇒ **不是改名或改路径，是两种不同的产物语义**。

**结论：20 个断言点在 v2 中无等价物。**

---

## 5. 证据表 D：删除后 `internal/pass` 的最小保留集

### 5.1 核心判据达成

```bash
go list -deps ./internal/pass | grep -E 'internal/tir$'
```

| 阶段 | 命中数 |
|---|---|
| 删除前 | **1** |
| 删除后（四文件删除后立即测） | **0** ✅ |

⇒ **§17.9 判据 2 达成**：`internal/pass` 对 `internal/tir` 的依赖已完全切断。
（注意：该判据在**只删四文件**时就已达成，与 `compile.go` 无关。）

### 5.2 剩余保留集

| 项| 删除前 | 删除后 |
|---|---|---|
| 非测试文件数 | 15 | **11** |
| 总行数 | 2703 | **1383** |

剩余 11 个文件（按行数）：
`contract.go` 411 / `expand.go` 169 / `input_contract.go` 157 / `relation.go` 145 /
`actions.go` 141 / `documentflow_contract.go` 78 / `bridge_bir.go` 70 /
`reporting.go` 66 / `normalize.go` 63 / `service.go` 47 / `naming.go` 36

**这些文件一个都不能再删**（§17.5 的勘误已记录：`RelationPass` 产出 `Enrichment` 且产出 `KERN-011`，
误删是**静默丢校验**；`compile.go:477/483/518` 是 **v2 路径**的活依赖）。

---

## 6. 三方案各自的代价（供 owner 裁决）

### 方案A：按 §17.9 原计划一次提交（删四文件 + 摘 compile.go v1 路径）

| 项 | 内容 |
|---|---|
| 改动量 | 4 文件删除 + `compile.go` 摘 5 处 |
| `go build ./...` | ❌ **红**（`runner.go` 8 处 undefined） |
| 闸门后果 | 🔴 **`scc` 二进制编译不过 ⇒ conformance 闸门整体消失** |
| 净损失 | **20 个断言点 + 13 个golden 文件，无等价物接手** |
| 风险 | 🔴 **高**。「`go build` 绿」这一验收判据**无法满足**，且失败形态是「闸门静默消失」而非「变红」——CI 若只看 `go build` 会给出误导性信号 |

### 方案 B：先补 v2 等价断言，再删 v1（参照 `closedset_v2_mechanism_test.go` 先例）

| 项 | 内容 |
|---|---|
| 改动量 | 新增 v2 投影断言（覆盖 20 个语义点）+ 补 `unit-conversion` / `lifecycle` / `presentation.x6` 三类 v2 golden + 接入 conformance 闸门 |
| `go build ./...` | ✅ 绿（分两次提交：先补后删） |
| 闸门后果 | ✅ 闸门不消失，且覆盖面**可能不降** |
| 净损失 | **理论 0**，但需先解一个前置问题：**v2 不读 `presentation.yaml`** ⇒ `x6.frontend_projection` / `x6.data_projection` 的语义**当前无法在 v2 表达** |
| 风险 | 🟡 **中**。工作量最大；但它是唯一能保住闸门强度的路径 |

### 方案 C：分两步走——先摘 conformance 的 v1 断言（保留 v1 代码）

| 项 | 内容 |
|---|---|
| 改动量 | 只摘 `runner.go` 8 处 + 把 20 个断言点显式 `skip` 或改钉 v2 |
| `go build ./...` | ✅ 绿 |
| 闸门后果 | 🟡 闸门保留，但**20 个断言点从「强制」降为「不执行」** |
| 净损失 | **20 个断言点暂时失效，但代码与 golden 都还在**（可回滚） |
| 风险 | 🟢 **低**。**这是唯一能把「删除」拆成可回滚两步的方案** |
| ⚠️ 陷阱 | 若用 `skip` 而非删除，**必须显式登记**，否则重演 §17.6(c)「skip 掩盖缺口」 |

---

## 7. 复用知识（防回退）

1. **`go build ./...` / `go vet ./...` 都在首个错误处停** ⇒ 单次输出的红点数**不是闭包大小**。
   本次靠 4轮 shim 才从表面 8 处穷尽到真实 27 处。
   ⇒ **固化：红点清单必须靠「逐个消解前序错误 + 重编译」穷尽，不能取首跑输出。**

2. **`internal/conformance` 是生产代码，不是测试代码**（`cmd/scc/main.go:14`）。
   ⇒ runner.go 的红点会让 **`scc` 二进制编译失败**，后果比测试红点严重一个量级。

3. **conformance runner 是 fail-fast**（`runner.go:121` 等处`return report, confError(...)`）
   ⇒ **闸门损失无法用「跑出来几个红」度量**，必须用**静态调用点 → recordPass 闭包**计算。

4. **循环内的调用点会放大断言点数量**：`runner.go:761` 一处调用支撑 **10 个**断言点。
   ⇒ **「数调用点」不等于「数断言点」，必须逐个展开循环。**

5. **删v1 的依赖是分层的**：`internal/pass`（无外部依赖）→ `internal/compile`（5 处）→ **`internal/conformance`（8 处，阻塞）**。
   只测到第二层就会得出「5 处即可」的错误结论。

6. **v2 golden 不自动继承 v1 语义**。本项目已有先例（`closedset_v2_mechanism_test.go:19-24`）：
   v1 机制测试被删时，v2 侧**零覆盖**，必须手工补写。

7. **`--level all` 不含 extensions**（实测 x6 命中 0）⇒ conformance 数字**必须注明口径**
   （单跑 50 / 聚合 77）。

---

## 8. 未完成项（如实登记）

| # | 未完成项 | 原因 |
|---|---|---|
| 1 | **未测量「20 个断言点改为 skip 后」的实际回归数字** | 已用静态闭包精确计算（20个），且实测证明 fail-fast 使动态测量无意义；改测需先决定 skip 策略，属owner 裁决范围 |
| 2 | **未实施方案 B 的 v2 等价断言补写** | 超出本次取证范围（派发单明确「只取证，不改主 worktree」） |
| 3 | **`unit-conversion` / `lifecycle` / `presentation.x6` 三类 v2 golden 是否可生成，未实测** | 需先解前置问题「v2 不读 `presentation.yaml`」；本次仅确认其在 `testdata/v2ir/` 中**不存在** |
| 4 | **未跑删除后的五包回归** | `go build` 未绿时回归无意义（`scc` 二进制编译不过）；且隔离副本已被破坏性实验污染，需重建 |
| 5 | **`internal/render/pipeline`（11 文件）的删除闭包未测** | 派发单范围限定为「`internal/pass` 四文件 + `compile.go`」；pipeline 的依赖面是独立的下一步 |

---

## 9. 收尾核验

| 核验项 | 期望 | 实测结果 |
|---|---|---|
| `git stash list` | 空 | ✅ **空** |
| `git worktree remove /tmp/r8-prover` | 已清理 | ✅ **已移除**（`ls` 确认目录不存在，`git worktree list` 无该项） |
| `git diff HEAD --stat`（主 worktree） | 应为空 | ⚠️ **非空，但不含任何本次改动**——见下方说明 |

### 9.1 关于 `git diff HEAD --stat` 非空的说明（如实登记）

主 worktree 当前有 5 个文件处于 modified 状态：
`.workbuddy/memory/2026-10-11.md`、`docs/planning/integrate-sc-mini/PROGRESS.md`、
`internal/render/overlay_registry.go`、`internal/render/v2/target.go`、
`internal/render/v2/pipeline_test.go`，以及 1 个 untracked `R8-B-batch-decision.md`。

**这些改动不是 r8-prover 造成的**，判定依据：
1. r8-prover 的全部 shell 命令均以 `cd /tmp/r8-prover` 开头，唯一在主 worktree 的写操作是
   `Write` 报告文件 `reports/R8-v1-deletion-closure.md`；
2. 内容为 **GAP-009 的 v2 `paths` 越界校验修复**（`target.go` 引入
   `render.NormalizeOutputPath` 并在 `Slot()` 加校验），与本次 v1 删除取证无关；
3. mtime 落在 22:15–22:20 区间，与本会话并发。

⇒ **未做任何清理、回滚或`git checkout`**（这类操作会销毁他人的在途工作）。
建议由lead 确认这些改动的归属会话后再决定处置。

### 9.2 隔离纪律执行情况

全部破坏性实验（4 次文件删除、`compile.go`/`runner.go`/5 个测试文件的改写与 4 轮 shim）
**只发生在 `/tmp/r8-prover`**，该副本已清理。
主 worktree 未执行 `git checkout -- <dir>`、未执行 `git stash push`、未执行 `git add`、未执行 `git commit`。