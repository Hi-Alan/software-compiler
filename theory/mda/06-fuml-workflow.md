# 06 — 可执行 UML（fUML）精确语义 → Workflow 行为语义

> **优先级**：P2（Workflow 行为语义阶段）｜ **关联**：`docs/rfcs/RFC-0004-workflow-bir-boundary.md`、`theory/BM-SPEC.md §1`（危险区）、`theory/POEA.md §3.2`（workflow 不入库）
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

fUML（Foundational UML）给 UML 的子集赋予了**精确的执行语义**，使"模型可以直接执行"成为可能。其关键设计是 **Token Flow 语义**——用 token 在节点间流转来描述行为，而非用图灵完备的编程语言。

这种"受限但精确"的执行模型，恰好对应本项目的理念：**Business is Source Code → compiler → executable software**。fUML 的价值不是"用图编程"，而是证明了"受限行为描述可以精确执行"。

---

## 2. 项目现状锚点（已核实）

Workflow 的**边界**已在本项目严格定义（`docs/rfcs/RFC-0004-workflow-bir-boundary.md`，`draft`）：

- **图（节点/边/循环）不进 BIR**——危险的是把任意图编进可分析模型（`theory/BM-SPEC.md §1` 危险区）。
- **人审业务用 `approval`（+ `lifecycle`）表达包络**；不另立 `workflow` Pattern。
- **额外步骤用 `actions:` + Capability Registry**（选 A），不塞进 approval 参数。
- **引擎产品与拓扑属 Target**：可选 `realized_by: workflow_runtime`；合入校验要求可观测行为 ⊆ BM 声明。

但 RFC-0004 的 §3.2 明确指出：**合入校验（编译期 / 合入门禁）在本 RFC `accepted` 前 Unspecified**；且**行为的执行语义仍是描述性的**（"审批跑次由引擎实现"），没有 fUML 式的"受限 token-flow 精确语义"作为平台无关参考。

---

## 3. 缺口**

1. **行为语义未形式化**：`approval` / `lifecycle` 的"状态机如何精确执行"仍是文字描述，没有 token-flow 式的可判定语义。
2. **"可观测行为 ⊆ BM 声明"无判定方法**：RFC-0004 §3.2 要求引擎跑次不发明 lifecycle 没有的变迁，但缺一套可机器检查的判定（即 fUML 的 token 守恒 / 不变量）。
3. **平台无关执行参考缺失**：Target workflow runtime 各自实现，没有一份"同一份 BM 声明在任何引擎上都得到相同可观测行为"的语义基准。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：为 `approval` / `lifecycle` 行为补一份 **fUML 风格的受限 token-flow 语义**，作为平台无关执行参考；它**不进 BIR**（图不进模型），而是规范层的"行为语义附录"，供 Target workflow runtime 实现对齐 + 合入校验使用。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 定义 lifecycle/approval 的 token-flow 语义（状态=place，变迁=transition，token 守恒） | `docs/rfcs/RFC-0004` 增补附录，或 `spec/` 行为语义章节 | 一份可执行语义：给定声明，任何引擎的可观测行为可推导 |
| 定义"可观测行为 ⊆ BM 声明"的判定 | RFC-0004 §3.2 补实现机制 | 引擎多发明的变迁 / Service → 编译期或合入门禁报错 |
| 约束：行为语义 MUST 受限（无循环/无图灵完备） | 对齐 BM-SPEC §1 危险区 | 引入自由图 → 拒绝（不踩 SN-31/SF-32/IN-13 红线） |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 lifecycle 的 token-flow 语义（草案，RFC-0004 附录）

```text
# 草案：lifecycle 受限执行语义（fUML 风格，平台无关）
# 状态 = place；变迁 = transition；token 在 place 间流转

places:    [潜在, 跟进中, 成交, 流失]      # lifecycle.states
tokens:    Customer 实例在每个时刻恰有 1 个 token 于某 place
transitions:
  - from: 潜在
    to:   跟进中
    guard: "owner == current_user"        # Expression（spec/04）
    token_rule: "move 1 token 潜在→跟进中"
  - from: 跟进中
    to:   成交
    guard: "approval.approved"            # 需 approval 包络通过
    token_rule: "move 1 token 跟进中→成交"
invariants:
  - "任意时刻 token 总数 == 实例数（守恒）"
  - "无 transition 可凭空生成 token（无循环 / 无图灵完备）"
```

### B.2 "可观测行为 ⊆ BM 声明"判定（草案）

```yaml
# 草案：Target workflow runtime 合入校验
# 引擎上报的跑次行为，须 ⊆ BM 声明
check_conformance:
  - assert: "引擎 transition ⊆ lifecycle.states 的合法变迁"
    on_violation: "发明未声明变迁 → 编译错误 / 合入门禁拒绝"
  - assert: "引擎调用的 Service ⊆ actions/capabilities 且 usable_in 合法"
    on_violation: "未声明 Service 进入流程 → 错误（不旁路 rbac/SoD）"
```

### B.3 conformance 用例（草案）

```yaml
  - id: wf.token_conservation
    expect: "lifecycle 实例 token 数恒等于实例数；无循环生成"
    spec: docs/rfcs/RFC-0004-workflow-bir-boundary.md#3-behavior-semantics
  - id: wf.observable_subset_of_bm
    expect: "引擎 transition ∪ Service ⊆ BM 声明"
    spec: docs/rfcs/RFC-0004-workflow-bir-boundary.md#32-conformance
```

---

## 6. 关联 RFC / 规范章节

- `docs/rfcs/RFC-0004-workflow-bir-boundary.md`（边界已定，待补行为语义附录）
- `theory/BM-SPEC.md §1`（流程危险区：图不进 BIR）
- `theory/POEA.md §3.2`（workflow 不入库，人审用 approval）
- `spec/04-expressions.md`（guard 用 Expression，受限）
- `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`（不旁路 rbac/SoD）
- 上游思想：`theory/MDA-Legacy.md §6`
