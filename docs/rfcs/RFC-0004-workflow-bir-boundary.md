# RFC-0004: Workflow–BIR Boundary

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-25 |
| **Related** | [`approval`](../patterns/approval.md)；[spec/05-actions-and-capabilities.md](../../spec/05-actions-and-capabilities.md)；[POEA §3.2](../../theory/POEA.md)；[BM-SPEC §1 / §3](../../theory/BM-SPEC.md)；语料 SN-31 / SF-32 / IN-13 / WD-20 |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md)；[POEA §3.2](../../theory/POEA.md)；[corpus/inventory.md §6](../../corpus/inventory.md) |
| **Conformance** | Level 3（边界纪律；合入校验机制在本 RFC `accepted` 前 Unspecified） |
| **Reference** | Quote-to-Cash `actions:`；WD-20 BPF（观察，不入库） |

---

## 1. Summary

固定 **自由 workflow 与 BIR 的边界**：

1. **图（节点 / 边 / 循环）不进 BIR** — 危险的是把任意图编进可分析模型，不是「用流程引擎实现审批」。
2. **人审业务用 `approval`（+ `lifecycle`）表达包络** — 不另立 `workflow` Pattern。
3. **同流程实例中的额外步骤在 BM 单独描述** — 复用 **ActionRule（`actions:`）+ Capability Registry**（选 A），不塞进 approval 参数。
4. **引擎产品与拓扑属 Target** — 可选 `realized_by: workflow_runtime`；合入校验要求可观测行为 ⊆ BM 声明。

本 RFC **不**入库自由 `workflow` Pattern，**不**入库 bpf，**不**规定具体 BPM 产品。

---

## 2. Motivation

语料把「含循环的自由编排」标为可分析性红线（SF-32、SN-31、IN-13），POEA 曾将 `workflow` 与 `approval` 二分并划掉前者。实践中仍有合理需求：

- Target 用 Camunda / Temporal / 自研 BPM **实现**审批跑次（ApprovalRun / StepRun / Task）；
- 同一流程实例里夹带通知、发短信、PDF 等副作用；
- 建模者希望验证「编排会不会让业务失控」，而不把整张图画进 BIR。

若继续「workflow = 禁止讨论」，会把合法的 **Target 适配器**与危险的 **图进模型**混为一谈。若把自由图升格为与 approval 同级 Pattern，则直接踩红线。

需要一条纪律：BIR 管**包络与声明式副作用**；Target 管**如何编排**；校验管**合取不旁路**。

---

## 3. Design

### 3.1 分层

```text
BIR / BM
├── approval（+ lifecycle）     ← 人审业务包络：when / 路由 / freeze / on_approve|reject
├── actions + capabilities      ← 「额外步骤」单独描述（Escape）
└── （不写）节点、边、循环、引擎产品名

Target
└── workflow runtime            ← 可把 approval 跑次与 ActionRule 副作用编进同一流程实例
                                 realized_by 只在 Target，不进 BIR
```

| 层 | 负责 | 不负责 |
|----|------|--------|
| `approval` | 人审不变量与宿主 lifecycle 绑定 | 发短信、To-Do、循环、引擎选型 |
| `actions` / Capability | 额外副作用与可调用能力契约 | 冒充审批路由或改状态机拓扑 |
| Target workflow | 编排实现；可同实例混跑 | 扩大 BIR 未声明的业务语义 |

### 3.2 合入校验（合取，非仅白名单）

实现机制（编译期 / 合入门禁）在本 RFC `accepted` 前 **Unspecified**；语义要求如下：

1. **人审面**：引擎对宿主的 `approve` / `reject` / 待批冻结 ⊆ `approval` 包络；不可发明 lifecycle 没有的变迁。
2. **Escape 面**：同实例多调的 Service ⊆ BM 已声明的 `actions` / `capabilities`，且满足 `usable_in`。
3. **交叉**：Escape **不得**旁路 `freeze_on_submit`、rbac、SoD；旁路 = 错误，不是「workflow 实现细节」。

### 3.3 与既有蓝本对齐

Quote-to-Cash 已将「订单确认后发短信」写在 `actions:`，而非 `approval` params——本 RFC 将此提升为流程族纪律，而非特例。

---

## 4. Alternatives considered — 为何选 A（复用 ActionRule）

在「额外步骤须在 BM 单独描述」前提下，曾考虑：

| | 工件 | 结论 |
|---|------|------|
| **A（采纳）** | 复用 `actions`（ActionRule）+ Capability Registry | **本 RFC 锁定** |
| **B（拒绝）** | 新开一等「process participation / workflow attachment」（仍无图，只列注入数据 / 允许动作 / 伴随能力） | 本版不做 |

**为何选 A、不用 B：**

1. **已有同构物**：[`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) 的 `actions:` 已表达「状态变更 → 调 Service」；[spec/05](../../spec/05-actions-and-capabilities.md) 已定义 ActionRule。再造「流程参与」= 重复词汇。
2. **YAGNI / 正交性（POEA）**：新工件须证明不可由既有组合表达。当前缺口是**纪律与校验**（引擎 ⊆ 包络），不是缺一种声明语法。
3. **防空心化（BM-SPEC §3.6）**：独立「workflow attachment」易把编排语义偷渡回 BM；ActionRule 强制事件-条件-能力调用，且计入 Escape 红线，更难上帝化。
4. **升格条件**：仅当 ActionRule 无法表达「流程中段人工 To-Do / 封闭步骤词汇且仍要可分析」时，再评估 **bpf** 或 process participation——与 POEA §3.2 bpf 观察候选衔接；**不在本 RFC 入库**。

---

## 5. 划界表

| 对方 | 本边界下是 | 对方是 |
|------|------------|--------|
| 自由 `workflow` Pattern | **不入库**；图不进 BIR | 危险区（SN-31 / SF-32 / IN-13） |
| `approval` | 人审包络；可由 Target workflow **实现** | 封闭参数空间 Pattern |
| ActionRule / Capability | 伴随副作用的 BM 声明 | Escape；非审批路由 |
| bpf（观察） | 未来中间层候选 | 封闭步骤词汇；未入库 |
| 引擎产品名 | Target 绑定 | 禁止渗入 BIR（BM-SPEC §3.2） |

---

## 6. Spec impact

| 文档 | 变更 |
|------|------|
| [POEA §3.2](../../theory/POEA.md) | `workflow` 条目：图不进 BIR；人审用 approval；伴随副作用用 ActionRule；引擎属 Target |
| [`approval.md`](../patterns/approval.md) | Target 可用 workflow runtime 实现；不得扩大包络；副作用另挂 actions |
| [inventory §6](../../corpus/inventory.md) | 第 6 条与本 RFC 对齐 |
| [BM-SPEC](../../theory/BM-SPEC.md) | 流程危险区表述精细化；Level 3 不把 approval 与自由 workflow 并列为同级入库 |
| [spec/03-patterns.md](../../spec/03-patterns.md) | conformance 表 `workflow` 行指向本 RFC |

---

## 7. Non-goals

- 不实现编译器合入校验代码；
- 不入库自由 `workflow` Pattern，不入库 bpf；
- 不规定具体 BPM 产品或 BPMN schema；
- 不解决 G2 执行序魔数（仍挂 [appendix-b G2](../../spec/appendix-b-open-decisions.md)）。

---

## 8. Open questions

- 合入校验落在 Normalize / 独立 Pass / Target 合入门禁的哪一层（L3 设计项）；
- ActionRule 事件词汇是否需显式包含 `approval.*` 中段事件（与 G2 一并裁决）；
- bpf 升格门槛与「流程中段 To-Do」的第一次语料门槛。
