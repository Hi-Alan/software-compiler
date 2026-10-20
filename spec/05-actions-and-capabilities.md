# 05 — Actions and Capabilities

> **Status:** Normative (Future Level 3; no current Profile capability MUST)
> **Version:** 0.3.0-rc.1
> **Layer:** 受控扩展（Controlled Extension；分类标识仍为 `Escape`）— 声明式副作用动作与能力注册表

---

## 1. Purpose

本层规范 **Declared Action**（触发-条件-动作）、**Declared Function**、**Declared Service** 及 **Capability Registry** 的抽象语义。表达力不足是常态；正确形态不是放宽 Expression，而是统一的能力注册与发现机制。

设计依据：[theory/BM-SPEC.md §3](../theory/BM-SPEC.md)。语料：G2 八系统定论级（[corpus/inventory.md §4](../corpus/inventory.md)）。

**Normative requirement：** Declared Service MUST NOT 出现在 Expression 中。编译器 MUST 按 `usable_in` 强制环节边界。

**Future Level 3 / 非现行 Profile MUST：** 本章整章为 Future Level 3；本章任何条款（含 §5 的 CAP/ACT 码义）**均不构成当前 Level Profile 的符合性要求**。

### 1.1 声明与执行（能力审计 R4）

| 现象 | 处置 | 级别 |
|------|------|------|
| **假执行** — 规范或 registry 声称已检查/已聚合/码为 `active`，实现无抛出或产物与 MUST 相反（例：空集 median 读成 0、active 零抛出、伪 CEL 冒充已校验表达式） | MUST 报 **error**（除非 spec 明文 info） | error |
| **声明未执行** — 作者声明了本代尚未 enforcement 的能力（字段安全各轴、`encrypt_at_rest`、`constraints[].kind: precondition` 等） | MUST 允许声明；语义写入 spec/Pattern；本代以 **warning**（如 `KERN-017`）可见，**MUST NOT 静默丢弃** | warning |
| 两者 MUST NOT 混为一谈：禁止用「一律 error」阻止尚未落地的安全/前置条件句子 | — | — |

---

## 2. Abstract Syntax

### 2.1 事件与动作（Action）

```
ActionRule ::= {
  on: EventName,                -- e.g. entity.created, entity.updated, schedule.tick
  when?: Expression,            -- 见 04-expressions.md
  do: ActionSpec+
}

ActionSpec ::= CapabilityCall | AssignField | EmitEvent | ...
CapabilityCall ::= { call: CapabilityName, args: ArgMap }
```

**本 Level Profile 不要求事件面符合性（Future Level 3）。** 下列四项在本版**未定义**；实现 MUST NOT 以它们声称符合本 Profile（[spec/00 §3](00-conventions.md) 的 `Unspecified` 语义仍然适用，本节只把落点写明）：

| 未定义项 | 落点 |
|---------|------|
| 完整 EventName 词汇表 | [appendix-b](appendix-b-open-decisions.md) G2 / G4（`pending`）；未来事件半边 RFC 的输入要求见 [07-conformance.md §9.2](07-conformance.md) |
| 方法挂点 vs 数据挂点（EP-10 vs SN-30） | appendix-b G2 语料（`pending`） |
| sync/async 事务语义（EN-24 / EP-11 二分） | §4.1（本版未定义）；已裁边界见 [RFC-0020](../docs/rfcs/RFC-0020-action-contract.md) 裁决 8——本轮 effect 仅 `mode: sync`，async / Outbox / 重试 / 事件投递整体推迟 |
| 执行序与编排（避免 SN-30 式魔数排序） | appendix-b G2：「编排语义 MUST 显式，不得转嫁给用户」（`pending`） |

候选构造：`on <event> when <expr> do <declared-action>` — 见 appendix-b G2。

### 2.2 Capability 定义

```
Capability ::= FunctionCapability | ServiceCapability

FunctionCapability ::= {
  kind: function,
  name: CapabilityName,
  title: String,
  description: String,
  params: ParamTypeMap,
  returns: Type,
  pure: Boolean,                -- MUST true to enter Expression
  deterministic: Boolean,
  usable_in: UseSite+
}

ServiceCapability ::= {
  kind: service,
  name: CapabilityName,
  title: String,
  description: String,
  params: ParamTypeMap,
  returns: Type,
  pure: false,                  -- MUST false
  async: Boolean,
  idempotent: Boolean,
  effects: EffectTag*,
  usable_in: UseSite*,
  errors: ErrorSpec*
}

UseSite ::= expression | validation | workflow_step | entity_action | agent_tool | ...
EffectTag ::= external_io | notification | database_write | ...
```

**`kind: service` 字段闭集（Future Level 3 / Informative 形状；D-47 审计 D-10）：**

> **非当前 Level Profile 符合性要求。** 与 `internal/capir/service.go` 的 `ServiceCap` 对齐，本轮唯一 service 条目形状：
>
> `{name, title, description?, usable_in, inputs?, outputs?, errors?}`
> - `name`：`^[a-z][a-z0-9_]*$`（`CAP-011`）；`title` 必填；`description` 选填。
> - `usable_in`：**闭集 `{action_effect}`**；闭集外取值编译错误（`CAP-021`），不得降级为 warning。
> - `inputs[]` / `outputs[]`：`{name, type, target?, required?}`；`type` MUST ∈ BIR 字段类型闭集；`reference` MUST 带 `target`（已声明实体，`CAP-014`）。禁止 `object` / 嵌套结构类型。
> - `errors[]`：`{code, retryable?}`。
> - `kind` 固定 `service`（其他取值 → `CAP-013`）；`implementation`、`entity`、`from`、`field` **不进 BIR**（`CAP-017`）。
>
> 上方 `FunctionCapability` / `UseSite` 词表仅为 Future Level 3 概念示意，**不适用于本轮 service 声明**。

词法边界：**Normative requirement：** `implementations` 绑定（Laravel 类、HTTP endpoint 等）MUST NOT 出现在 BIR 中。属于 Target / 运行时配置。

### 2.3 Capability Registry 与 Catalog

```
CapabilityRegistry ::= Capability+

CapabilityCatalog ::= {
  list(filter?) → CapabilitySummary[],
  get(name) → CapabilityDetail,
  resolve(usable_in) → CapabilitySummary[],
  search(query) → CapabilitySummary[]
}
```

Catalog 接口语义：[theory/BM-SPEC.md §3.3](../theory/BM-SPEC.md)。

**本 Level Profile 不要求 Catalog 接口符合性（Future Level 3）。** 传输协议与存储格式在本版未定义：

- 语义以 [theory/BM-SPEC.md §3.3](../theory/BM-SPEC.md) 为准：编译期目录是唯一真相；「运行时可选二次发现」只补「已绑定 / 未绑定」状态，不改变契约。
- 传输绑定（进程内调用 / HTTP / gRPC）与目录持久化形态属 **target / service 扩展面**，不是编译器 core 的 MUST；`implementations` 同属 Target 配置（§2.2 词法边界）。
- Catalog / SDK 的落地排在 [RFC-0020](../docs/rfcs/RFC-0020-action-contract.md) 裁决 8 的推迟清单（Phase 9）。

---

## 3. Static Semantics

### 3.1 契约完整性

| 规则 | 级别 |
|------|------|
| 引用的 Capability MUST 存在于 Registry | MUST |
| Capability MUST 有 `name`, `kind`, `description`, 类型签名 | MUST |
| 缺少 `usable_in` 的 Capability MUST 被拒绝注册 | MUST |
| ActionRule 中 `call` 的目标 MUST 满足 `usable_in` 含当前环节 | MUST |

### 3.2 Function vs Service 隔离

| 规则 | 级别 |
|------|------|
| `kind: function` 且 `pure: false` MUST NOT 用于 Expression | MUST |
| `kind: service` MUST NOT 用于 Expression | MUST |
| 将 Service 伪装为 Function MUST 报 `CAP-KIND-001` | MUST |

### 3.3 模型外扩展统计

Declared Function 与 Declared Service 均计入模型外扩展占比（[theory/BOSE.md §5–§6](../theory/BOSE.md)：加权点数比公式见 §5、20% 警戒线见 §6；亦见 [theory/BM-SPEC.md §3.6](../theory/BM-SPEC.md) 防空心化纪律第 1 条）。终态口径以 [theory/VALIDATION.md](../theory/VALIDATION.md) 为准。

本 Level Profile **不定义**该统计的采集与计算方法：编译器 MAY 输出 informative 计数（能力条数、引用次数等），**MUST NOT** 把该统计作为 Level 2 符合性门禁。

---

## 4. Dynamic / Expansion Semantics

### 4.1 事务语义（待 RFC）

**Unspecified in this version.** 定论级参照：

| 模式 | 语义 | 语料 |
|------|------|------|
| sync / in-transaction | 失败回滚触发方变迁 | EN-24, EP-11 |
| async / post-transaction | 失败不影响变迁，后台重试 | EN-24, EP-11 |

### 4.2 Projection Degradation

**Normative requirement（原则）：** 含自定义 Function 的规则无法全层投影时，编译器 MUST 发出 `EXPR-PROJ-001` 或 `CAP-PROJ-001` 诊断，显式声明收缩层——禁止各层悄悄不一致。

| 引用类型 | 典型投影 |
|---------|---------|
| Function in validation | 后端 MUST；前端 MAY「提交后校验」 |
| Service in action/workflow | 后端 Job/API/Agent 绑定；前端仅触发入口 |

详见 [theory/BM-SPEC.md §3.4](../theory/BM-SPEC.md)。

---

## 5. Diagnostics

> **D-47 Q6 / 非现行 Profile MUST：** `CAP-001..007` 与 `ACT-001/002` 的语义**逐字**对齐 `internal/diagnostic/codes.go`；`CAP-KIND-001` / `CAP-PROJ-001` 为 spec 位（Go 码表未注册）。本表供 Future Level 3 与实现对照；**当前 Level Profile 不得据此增加符合性要求**（本章 §1 仍为 Future Level 3）。

| Code | Severity | Condition（逐字取自 codes.go Meaning） |
|------|----------|--------------------------------------|
| `CAP-001` | error | declared action name does not match ^[a-z][a-z0-9_]*$ |
| `CAP-002` | error | two declared actions share one (entity, name) |
| `CAP-003` | error | declared action kind is outside {command}: structural verbs are pattern-derived and cannot be declared (narrowed by RFC-0020 §4.2) |
| `CAP-004` | error | declared action names an entity that is not declared |
| `CAP-005` | error | a command action's effects are empty, or an effect entry carries no recognizable variant (neither `service` nor `accumulate`) — the effect-face revision of the old "declares no service reference" (re-judged by RFC-0020 Q6 and RFC-0021 §7 row 5, so a legal accumulate declaration is not misjudged) |
| `CAP-006` | error | effects are claimed for an action that is neither a declared command nor a derived transition; a command-mount or a structural-verb mounting of an effect (extended by RFC-0021 §7/§13 Q1: an accumulate effect may ride only a transition this round, never a command) |
| `CAP-007` | error | a declared action has no backing: no pattern-derived contract on the host and no service effect |
| `CAP-008`–`010` | — | **Reserved**（RFC-0020 Q6；constructed away） |
| `CAP-KIND-001` | error | Service 或 impure Function 渗入 Expression |
| `CAP-PROJ-001` | error | 投影降级（与 `EXPR-PROJ-001` 同族；D-47 Q6） |
| `ACT-001` | error | action id conflict: two sources declare the same (subject, name) contract (a command declaration colliding with a pattern-derived contract, or two explicit commands) |
| `ACT-002` | error | non-monotonic merge claim: an explicit action tries to override derived transition topology or guards, restates a state condition, or rebinds a derived default binding |

> **ACT 号义勘误：** `ACT-*` 仅为 Action Contract 合并冲突族（D-code-3）；历史 spec-05 中「未知 EventName / Action 编排冲突」的 ACT 号义已废止。事件半边不在本版定义（Future Level 3；落点见 §2.1、输入要求见 [07-conformance.md §9.2](07-conformance.md)），其未来诊断码届时另配。

---

## 6. Examples

**Example（Informative）— Function 契约形状：**

```yaml
capabilities:
  - kind: function
    name: credit_score
    title: 信用评分
    description: 返回客户信用分 0-100
    params:
      customer: Customer
    returns: number
    pure: true
    usable_in: [expression, validation]
```

**Example（Informative）— Service 契约形状：**

```yaml
  - kind: service
    name: send_contract_sms
    title: 发送合同签署短信
    description: 向联系人发送签署链接；5 分钟内幂等
    usable_in: [action_effect]
    inputs:
      - { name: contract, type: reference, target: Contract, required: true }
      - { name: contact, type: reference, target: Contact, required: true }
    outputs: []
    errors:
      - { code: GATEWAY_UNAVAILABLE, retryable: true }
```

**Example（Informative）— ActionRule 形状（Unspecified）：**

```yaml
actions:
  - on: entity.state_changed
    when: "entity == SalesOrder && new_state == confirmed"
    do:
      - call: send_contract_sms
        args:
          order: self
          contact: self.customer.primary_contact
```

完整 Capability Registry 与 workflows 见 [examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml)（Model 参考：[business.model.yaml](../examples/quote-to-cash/business.model.yaml)）。Conformance 见 [conformance/level-3/quote-to-cash/manifest.yaml](../conformance/level-3/quote-to-cash/manifest.yaml)。

---

## 7. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Capability Registry 语法 | — | — | 语义见 §2.3、§5；[RFC-0019](../docs/rfcs/RFC-0019-declared-service-export.md) |
| Declared Function | — | — | 语义见 §2.2、§5；产物见 [`internal/capir/`](../internal/capir/) |
| Declared Service | — | — | 语义见 §2.2、§5；[RFC-0019](../docs/rfcs/RFC-0019-declared-service-export.md)、`capir.ServiceCap` |
| Capability Catalog 接口 | — | — | 语义见 §2.3；[RFC-0020](../docs/rfcs/RFC-0020-action-contract.md) §4.1 |
| ActionRule / 副作用动作 | — | — | 语义见 §2.1、§4.2；[RFC-0020](../docs/rfcs/RFC-0020-action-contract.md)–[RFC-0022](../docs/rfcs/RFC-0022-remaining-bir-concepts.md)；产物见 `capir` 的 `action_contracts` |
| Projection Degradation 诊断 | — | — | MUST（一旦引入 Capability） |
| Function/Service 环节隔离 | — | — | MUST（一旦引入 Capability） |

Level 1–2 不包含本层。上表指针仅指向语义正文与现行产物，**不改变符合性状态**：本章仍为 Future Level 3，五行无现行 Level Profile MUST。

---

## 8. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| Capability Registry | BM-SPEC §3 | — | — | — |
| G2 副作用动作 | OD-25, SF-31, EP-11 | pending | — | — |
| sync/async 事务 | EN-24, EP-11 | pending | — | — |
| BOD 应答/重投 | IN-12 | pending | — | — |
| 资源契约 | SF-33 | pending | — | — |
| 防空心化 | BM-SPEC §3.6 | — | — | — |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
