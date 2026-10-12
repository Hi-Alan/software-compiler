# B 批口径裁决材料 — v1 管线的去留（2026-10-11）

> ⚠️ **本文件已于 2026-10-11 22:5x 更新**：隔离实测推翻了初版两处关键数字 ——
> 断言点 **13 → 20**，失败形态 **「变红」→「闸门整体消失」**。
> **以 `PROGRESS.md` §19 与 `reports/R8-v1-deletion-closure.md` 为准。**

> **给 owner 的一页纸决策材料。** 所有代码事实由 lead 实测并双手段复验（shell `grep -E` + Grep 工具），
> 量化数据由 `r8-prover` 在隔离副本（`/tmp/r8-prover` @ `8159049`）实测。

---

## 1. 一句话结论

**§17.9 说的「删 v1 是一个纯工程动作」不成立，且比初版判断更严重。**

删 `LowerOnly` 会连带：① **`scc` 二进制编译不过**（`cmd/scc/main.go:14` import conformance）
⇒ **闸门整体消失而非变红**；② **20 个 conformance 投影断言点失去被测对象**；③ 13 个 golden 文件无替代。

**必须在三个口径里选一个**，不应由 agent 自行决定。**lead 明确否决「按原计划执行」。**

---

## 2. 事实（实测，可复核）

### 2.1 `LowerOnly` / `ProjectionOnly` 是活依赖，不是死代码

| 事实 | 证据 |
|---|---|
| `runner.go` 调用 `compile.LowerOnly` **8 处** | `:162 :297 :397 :461 :522 :668 :761` |
| `runner.go` 调用 `compile.ProjectionOnly` **1 处** | `:681` |
| 支撑 **20 个 `recordPass` 断言点** | 见 `reports/R8-v1-deletion-closure.md` §3.3 的逐调用点表 |
| 比对 **v1 形态 golden** | `backend.ir.yaml` × 6、`frontend.ir.yaml` × 6、`data.projection.yaml` × 1 |
| **4 个测试文件**调用 | `traceability_test.go`、`compile_test.go`、`masterdetail_test.go`、`x6_test.go` |

> ⚠️ **「13」这个数字是初版低估**。差额来自 `runner.go:761` 是**循环**（支撑 10 个 `x6.negative.*` 负例）
> + 3 个「一站式 golden」也依赖 `LowerOnly`。

### 2.2 失败形态不是「变红」，是**闸门整体消失**

`cmd/scc/main.go:14` `import conformance` ⇒ 摘掉 `LowerOnly` 后 **`scc` 二进制本身编译不过**。
`runner.go` 又是 **fail-fast**（每个检查点失败即 `return`，`runner.go:121/132/140…`），
`positive.projection`（`:164`）是第一个 v1 触点，**在它之前 0 个断言点通过**。

⇒ **「跑出来多少红」无法度量损失面**（恒为「第一个红点之前的 0」）。真实损失面须用**静态闭包**计算。

### 2.3 编译红点必须穷尽，首跑数字不可信

`go build ./...` / `go vet ./...` **都在首个错误处停** ⇒ 首跑只报 **8 处**，
逐个消解重编译 4 轮后才穷尽到 **27 处**（v1 死代码 5 + conformance 活依赖 8 + 测试 14）。

### 2.4 v2 **无等价物**（三条独立证据）

| # | 证据 |
|---|---|
| 1 | conformance 包对 v2 产物 **0 断言**（两种独立检索手段复核） |
| 2 | v2 golden 只存在于单测，输入源是 `examples/` 而非 `conformance/`，且**缺 unit-conversion / lifecycle / presentation.x6** |
| 3 | v2 `runV2`（`compile.go:239-456`）**完全不读 `presentation.yaml`**（grep 0 命中） |

**最强佐证**：`internal/conformance/closedset_v2_mechanism_test.go:19-24` 原文 ——
*"**Deleting v1 without this file would leave the mechanism green and empty.**"*
本项目此前已遇同类问题（v1 closedset 的 4 个机制测试），当时结论就是**必须手工补 v2 等价物**。
本次的 20 个断言点是同一类问题，**规模更大**（20 vs 4）。

### 2.5 双轨并存是**设计意图**，不是技术债

`internal/conformance/closedset.go` 有**两个并列入口**：

| 入口 | 管线 | 覆盖对象 | 行号 |
|---|---|---|---|
| `CheckClosedSetCoverage` | **v1** | v1 lowering 的闭集 | `:39-41` |
| `CheckV2ClosedSetCoverage` | **v2** | `internal/tir2` 的闭集 | `:53-55` |

源码注释：*"closed sets that live in the v2 lowering register through CheckV2ClosedSetCoverage instead"*。

**含义**：v1 在 conformance 里**仍承担正式职责**。A 批把**默认值**翻成 v2 与此不冲突 ——
**默认走新路 ≠ 旧路即刻废弃**。

### 2.6 判据 2 可达，但**不应作为删除目标**

`go list -deps ./internal/pass | grep internal/tir$` 命中 **1 → 0**，**删四文件即达成，与 `compile.go` 无关**。
保留集 **11 文件 / 1383 行**（删前 15 / 2703）。

⚠️ 但达成路径会同时拆掉 20 个断言点 ⇒ **它是结果，不是前提**。


---

## 3. 三个候选口径

> 下表的 A/B/C **与初版不同**——初版的「A」是「保留 v1 标注 sunset」，
> 现改为**与 `reports/R8-v1-deletion-closure.md` §6 一致**的三分法，
> 因为「保留 v1」与「分层删除」在实测中是两个不同的动作。

| | **A 按 §17.9 原计划** | **B 先补 v2 等价断言再删** | **C 分两步走** |
|---|---|---|---|
| **做法** | 删四文件 + 摘 `compile.go` 5 处，**一次提交** | 新增 v2 投影断言覆盖 20 个语义点 + 补 `unit-conversion`/`lifecycle`/`presentation.x6` 三类 v2 golden | 先摘 `runner.go` 8 处（断言点显式 skip 或改钉），**v1 代码与 13 个 golden 全留** |
| **改动量** | 4 文件删除 + 5 处摘除 | 20 断言点 + 3 类 golden + 接入闸门 | 仅 `runner.go` 8 处 |
| **`go build ./...`** | 🔴 **红**（`scc` 编译不过） | ✅ 绿（分两次提交：先补后删） | ✅ 绿 |
| **闸门后果** | 🔴 **闸门整体消失**（`main.go:14` import conformance） | ✅ 闸门不消失 | 🟡 闸门在，但 20 个断言点降为「不执行」 |
| **净损失** | **20 断言点 + 13 golden，无等价物接手** | 理论 0，但**卡在「v2 不读 `presentation.yaml`」** | 暂时失效，但**代码与 golden 都在，可回滚** |
| **达成判据 2** | ✅ 达成（但代价是拆闸门） | ✅ 达成 | ❌ 未达成 |
| **风险** | 🔴 **高**。「`go build` 绿」这一判据**无法满足**，且失败形态是「静默消失」而非红灯 | 🟡 中。工作量最大，但**唯一保住闸门强度** | 🟢 低。**唯一可回滚的两步走** |

### ⚠️ 方案 A 的致命问题

`cmd/scc/main.go:14` `import conformance` ⇒ A 会让 **`scc` 二进制编译不过**。
**若 CI 只看 `go build`，会得到「红」；若 CI 忽略该错误或改看别的信号，
失败形态就是「闸门静默消失」—— 这比红灯更贵，因为它不需要维护者同意就能造成损害。**

⚠️ **方案 C 若用 `skip` 而非删除，必须用 `recordSkip` 带 Reason 显式登记**，
否则重演本项目登记过的「skip 掩盖缺口」模式（`targetlayer.go:32-41` 原文：
skip「既不是通过也不是失败」）。

---

## 4. lead 建议

### ✅ 建议：**C 立即执行 + B 作为 S3d 切换前的正式门槛；明确否决 A**

理由：
1. **A 会破坏 `go build ./...` 这一最基本的验收判据** —— 这是 §17.9 写下的判据 1，
   而 A 恰好使它无法满足。任何忽略该错误的流程都会产生误导性信号。
2. **C 是唯一可回滚的两步走**：先摘调用点，v1 代码与 golden 全留。
   若后续发现 v2 等价物不足，可直接回滚而不必重建 golden。
3. **B 需要独立批次 + owner 逐扩展确认**，塞进当前轮次会让闸门长时间不可信。
4. 判据 2（`internal/pass` 不依赖 `tir`）**不该作为删 v1 的目标**——
   它是**结果**，不是**前提**。为达成它而拆掉 20 个断言点，是本末倒置。

**若你倾向 B**，请一并裁决：v2 侧缺失的等价覆盖清单（20 个断言点 + 3 类 golden）由谁补、何时补。
**特别注意**：B 的前置问题是「v2 `runV2` 不读 `presentation.yaml`」，
这意味着 `x6.frontend_projection` / `x6.data_projection` 的语义**当前无法在 v2 表达**。

---

## 5. 复核命令（供你自行验证）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# LowerOnly 的 9 处调用（注意：必须用 grep -E，用 \| 会静默返回 0）
/usr/bin/grep -nE 'compile\.LowerOnly|compile\.ProjectionOnly' internal/conformance/runner.go

# v1 golden 数量（应为 6 / 6 / 1）
find conformance -path '*expected*' -name 'backend.ir.yaml' | wc -l
find conformance -path '*expected*' -name 'frontend.ir.yaml' | wc -l
find conformance -path '*expected*' -name 'data.projection.yaml' | wc -l

# 🔴 scc 依赖 conformance ⇒ A 方案会让二进制编译不过
/usr/bin/grep -n 'internal/conformance' cmd/scc/main.go

# 双轨闭集入口（证明双轨是设计意图）
/usr/bin/grep -nE 'func Check.*ClosedSetCoverage' internal/conformance/closedset.go

# v2 完全不读 presentation.yaml（证明 B 的前置卡点）
/usr/bin/sed -n '239,456p' internal/compile/compile.go | /usr/bin/grep -c 'presentation'

# PipelineV1 的 10 处显式使用点
/usr/bin/grep -rn 'PipelineV1' --include='*.go' internal/ cmd/

# 判据 2 当前状态（应为 1，删四文件后为 0）
go list -deps ./internal/pass | /usr/bin/grep -cE 'internal/tir$'
```

---

## 6. 未决事项

| # | 事项 | 状态 |
|---|---|---|
| 1 | **B 批口径（本文件 §3）** | ⛔ **待 owner 裁决** |
| 2 | S3-0 行为矩阵 14 项逐档裁决 | ⛔ 待 owner 裁决（`tasks/S3-0-pattern-relanding-estimate.md`） |
| 3 | C 批 `gin.v2` 改名 | ⛔ 需追认任务书 |
| 4 | 量化数据（27 处编译红点 / 20 断言点 / 基线 50 vs 77） | ✅ **已完成**，见 §2 与 `reports/R8-v1-deletion-closure.md` |
| 5 | 方案 C 执行后的五包回归 | ⏳ 待 C 方案获批后执行 |

