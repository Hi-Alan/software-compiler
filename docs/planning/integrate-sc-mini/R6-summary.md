# R6 阶段总结（2026-10-11 21:0x）

> 提交链：`bf01b56` → `6badef2`（prohibited 移植）→ `57873a3`（R6-1 闸门）→
> `192a26c` `cc714a9`（R6-3 B 批前置报告）→ `8466ae6`（gin.v2 修复）
> 六包回归 `PASS`：`lower` / `render/v2` / `compile` / `pattern` / `conformance` / `diagnostic`

## 1. 已完成

### Task 1：`prohibited` 写入侧拒绝能力移植到 v2（`6badef2`）
v1 对授权裁剪字段发 `prohibited`（`WriteRejectedFields`，`write-path-validation-fix.md` §3）；
v2 原本 `continue` **跳过** ⇒ 值通过校验、insert 时被静默丢弃、请求却报告成功。

| 层 | 改动 |
|---|---|
| `internal/lower/endpoint.go` | `validation()`裁剪分支发 `prohibited`，create/update 各一份（update 防别名） |
| `internal/render/v2/context.go` + `context_fragments.go` | `FieldRuleView.Prohibited` |
| `templates/{laravel,laravel-cap}.v2` | `prohibited.rule.jet` + registry 键 + 模板 `nullable` 守卫 |
| `internal/compile/v2_authz_test.go` | **改断言方向**（详见 §3） |
| golden | `led-erp/backend.ir.v2.yaml` **+12 行、零删除** |

### Task 2 未启动（A 批待 owner 放行）

### R6-1（`57873a3`）：`prohibited` 全backend target 闸门
新增 `internal/render/v2/prohibited_target_test.go`。**判据 1/3/4 完成，判据 1 揭出真回归。**

### R6-3（`192a26c`+ `cc714a9`）：B 批前置收敛报告
`docs/planning/integrate-sc-mini/reports/R6-cutover-B-prereq.md`。**零代码改动。**

### gin.v2 修复（`8466ae6`）
R6-1 揭出的回归，由 lead 亲自核实并修复（见 §2）。

## 2. 🔴 本轮最重要的一条：一个「全绿的闸门」其实是盲的

`6badef2` 让**每个** backend target 都收到 `prohibited`，但 `gin.v2` 的 registry 没有这个键
⇒ **gin 从「能编译」变成「不能编译」**：

```
compile failed: entity Customer: field ssn: overlays/registry.yaml:
  constraints.prohibited is not registered
```

**为什么所有闸门都没抓到**：
- `render/v2/pipeline_test.go:254`（`TestBuildFieldRulesRejectsUnhandledConstraintKind`）用
  fixture target 断言「未注册的 kind **必须报错**」—— 这是**负向**断言，
  **而 gin 的状态恰好就是「未注册」** ⇒ 该测试对 gin **永远绿**。
- conformance 绿是因为 `crm-gin` 配的 `examples/crm` **不声明字段级授权**
  （`grep readable_by` 零命中，两种方法复核）⇒ 永远走不到被裁分支。
  这与 GAP-006 / GAP-008 **同型**：闸门是绿的，但它是盲的。
- lead 的五包回归也绿 —— 因为 `go test` 不编译模板目标。

⇒ **推广（本项目第 N 次同型）**：
**负向断言（"X 必须被拒绝"）无法发现"X 从未被支持"。**
**「每个 target 都注册了 K」的判据必须是正向遍历断言**，不能用「缺了会报错」代替。
这与 MEMORY §3.4「只有能变红的东西才算接活」是同一条，但这里更精确：
**闸门绿是因为它断言的是失败路径，而缺陷恰好在它没覆盖的那条路上。**

修复：给 `gin.v2` 加 `scc.Prohibited` 检查（片段体是 Go 表达式，与 laravel 的框架规则名不同形态，
需要自己的实现）+ registry 键。已实跑：gin 恢复编译，
`gen_validation_Customer.go:22/40` 两条写路径均带 `scc.Checks(scc.Prohibited)`。

## 3. 一处测试断言的方向性错误（已改，不是迁就实现）

`internal/compile/v2_authz_test.go:265`原注释「a cropped field is out of the write contract」，
断言裁剪字段**不得出现**在 validation 集合里。

**权威规定相反**：`reports/S3a-3*.md:35` 明确「crop 字段…create/update Validation 全部剔除
（v1 `dp.CroppedSet`/`WriteRejectedFields` 的语义）」，而 `write-path-validation-fix.md:145`
写明剔除的实现是**发 `prohibited` 约束**。

⇒ 「不得出现」编码的正是 `prohibited` 要关闭的那个缺陷。
⇒ 已改为断言「**必须在场，且规则集恰为 `[prohibited]`**」，并把这段推理写进注释，
防止下一个 agent 再把它改回去。
⇒ **推广：与本项目 MEMORY §3.7「语义变更后回头审计同批写的测试」同型——
   测试可以「绿着说错话」，绿不是对的证据。**

## 4. B 批结论（R6-3 核实，lead 未逐条复核，仅采信结论方向）

⛔ **不能删 v1**。六项前置：2 项闭合、1 项部分、**3 项未闭合**。

**三类阻塞**：

| 类 | 内容 |
|---|---|
| **A. 需 owner 裁决（3）** | gin T2 空洞（GAP-008）归类；`laravel-cap` 报告口径；S3-0 行为矩阵 14 项逐档|
| **B. 工程阻塞（5）** | ① `internal/pass` 必须**拆分保留**（`BuildInputContract` 在 `runV2` 内、 `NormalizePass` 被 runner 用）；② **3 个纯 BIR 函数物理住在待删文件里**（`lineFieldMap`/`findField`/`integerStored`），不搬则删文件即 v2 编译失败；③ `normalize` 需再拆；④ `internal/tir` 删除清单**漏 2 处**（`internal/presentation`、`internal/render/registry.go`）；⑤ C 批须纳入 `gin.v2` |
| **C. 登记但不阻断** | 若干 pending |

**§16.5 #3「删 analytics 子命令」证伪成立**：`BuildInputContract` 有 **4 个生产调用点**，
删 CLI 只去掉 1 个。

⚠️ **R6-3 自报的未完成项**：前置 #2-5 的实际闭合（本批禁止改 `targets.yaml`/跑容器）、
`negativepatch.go` 逐符号依赖未查、桥接函数搬移只验编译未验行为逐字节一致。

## 5. 下一个决策点

| # | 事项 | 建议 |
|---|---|---|
| 1 | **放行 A 批**（`--pipeline` 默认翻 v2，两处各一行，零删除） | ✅ 建议放行。R6-2 派发单已就绪（`R6-dispatch.md` §3），可即刻开工 |
| 2 | **gin T2 空洞归类** | 维持 GAP-008 登记不阻断（§16.5 #2 已建议） |
| 3 | **`internal/pass` 拆分方案** | R6-3 给了方案，需 owner 拍板「拆留哪些」 |

## 6. 复用知识（写给下一个会话/agent）

1. **负向断言 ≠ 覆盖**：「未注册必须报错」测不出「从未注册」。见 §2。
2. **模板改动必须实跑渲染**：Go template **没有 `and` 函数**
   （`{{ if and ... }}` → `parsing if: unexpected keyword 'and'`），
   必须嵌套 `if`。`.jet` 改动只看测试绿会漏。
3. **新增 target 约束必须跑 `scc compile --backend <该target>`**，`go test` 不编译模板目标。
4. **`.v2` 目录共 5 个**：`gin.v2` / `laravel.v2` / `laravel-cap.v2` / `vue.v2` / `vue-cap.v2`。
5. **gin 片段形态与 laravel 不同**：gin 是 Go 表达式（`scc.Checks(scc.Prohibited)`），
   laravel 是框架规则名（`'prohibited'`）⇒ **不能照抄**。
6. **本机陷阱**（第 N 次）：无 `rg`；BSD grep 的 `\|` 与 `\b` 静默返回空；
   `grep -E` 无 `\s`；zsh `--include=*.go` 要加引号；`sed -i` 间歇失败⇒用 Edit 工具。
7. **回归只用** `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，
   只读 `PASS`/`FAIL` 摘要行，⛔ 勿把原始日志贴回上下文。