# 05 — Actions and Capabilities

> **Status:** Normative (Future Level 3; no current Profile capability MUST)
> **Version:** 0.2.0-rc.1
> **Layer:** 受控扩展（Controlled Extension；分类标识仍为 `Escape`）— 声明式副作用动作与能力注册表

---

## 1. Purpose

本层规范 **Declared Action**（触发-条件-动作）、**Declared Function**、**Declared Service** 及 **Capability Registry** 的抽象语义。表达力不足是常态；正确形态不是放宽 Expression，而是统一的能力注册与发现机制。

设计依据：[theory/BM-SPEC.md §3](../theory/BM-SPEC.md)。语料：G2 八系统定论级（[corpus/inventory.md §4](../corpus/inventory.md)）。

**Normative requirement：** Declared Service MUST NOT 出现在 Expression 中。编译器 MUST 按 `usable_in` 强制环节边界。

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

**Unspecified in this version：**

- 完整 EventName 词汇表；
- 方法挂点 vs 数据挂点（EP-10 vs SN-30）；
- sync/async 事务语义（EN-24 / EP-11 二分）；
- 执行序与编排（避免 SN-30 式魔数排序）。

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

**Unspecified in this version：** Catalog 的传输协议与存储格式。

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

Declared Function 与 Declared Service 均计入模型外扩展占比（[theory/BOSE.md §6](../theory/BOSE.md) 20% 警戒线）。统计方法 **Unspecified in this version**。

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

| Code | Severity | Condition |
|------|----------|-----------|
| `CAP-001` | error | 引用未注册 Capability |
| `CAP-002` | error | `usable_in` 不含当前环节 |
| `CAP-KIND-001` | error | Service 或 impure Function 渗入 Expression |
| `CAP-003` | error | 契约不完整（缺 description / 类型签名） |
| `CAP-PROJ-001` | info | Service 动作投影降级 |
| `ACT-001` | error | 未知 EventName |
| `ACT-002` | error | Action 编排冲突（待定义） |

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
    params:
      contract: Contract
      contact: Contact
    returns:
      type: object
      fields:
        - { name: message_id, type: string }
        - { name: status, type: enum, values: [queued, sent, failed] }
    async: true
    idempotent: true
    effects: [external_io, notification]
    usable_in: [workflow_step, entity_action]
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
        mode: async
        args:
          order: self
          contact: self.customer.primary_contact
```

完整 Capability Registry 与 workflows 见 [examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml)（Model 参考：[business.model.yaml](../examples/quote-to-cash/business.model.yaml)）。Conformance 见 [conformance/level-3/quote-to-cash/manifest.yaml](../conformance/level-3/quote-to-cash/manifest.yaml)。

---

## 7. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Capability Registry 语法 | — | — | **Unspecified** |
| Declared Function | — | — | **Unspecified** |
| Declared Service | — | — | **Unspecified** |
| Capability Catalog 接口 | — | — | **Unspecified** |
| ActionRule / 副作用动作 | — | — | **Unspecified** |
| Projection Degradation 诊断 | — | — | MUST（一旦引入 Capability） |
| Function/Service 环节隔离 | — | — | MUST（一旦引入 Capability） |

Level 1–2 不包含本层。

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
