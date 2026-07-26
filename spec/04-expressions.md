# 04 — Expressions

> **Status:** Normative (skeleton)  
> **Version:** 0.1.0-skeleton  
> **Layer:** Expression — 受限谓词/计算语言

---

## 1. Purpose

Expression 层提供**单一**受限语言，复用于权限谓词、校验规则、条件路由、默认值、自动化条件等场景。设计定论（语料 convergent）：一种 Expression 复用全栈，Kernel 预留挂点。

**Normative requirement（边界纪律）：** Expression MUST 非图灵完备——无循环、无副作用、无 I/O、保证终止。一旦允许循环和副作用，整个体系退化为 Low-Code。见 [theory/BM-SPEC.md §2.3](../theory/BM-SPEC.md)。

商业蓝本（informative）：Salesforce 公式语言（SF-10~15）、Workday Calculated Field（WD-10~13）。

---

## 2. Abstract Syntax

```
Expression ::= Literal
             | FieldRef
             | PathExpr
             | UnaryOp Expression
             | BinaryOp Expression Expression
             | CallExpr
             | IfExpr

FieldRef     ::= identifier                    -- 当前实体上下文字段
PathExpr     ::= FieldRef ('.' FieldRef)*      -- 沿引用路径；边界 Unspecified
CallExpr     ::= identifier '(' ArgList ')'
IfExpr       ::= 'if' Expression 'then' Expression 'else' Expression

Literal      ::= string | number | boolean | null
```

**Unspecified in this version：**

- 完整运算符集合与优先级；
- 聚合函数（sum/count/min/max）的增量维护与函数表（细则仍 Unspecified）；**门控谓词已定：** 沿 collection 的受限聚合仅当该边 `strength = master_detail`（[RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) / [02-kernel §2.5.1](02-kernel.md)）；
- 权限谓词的字段可达性子集（SF-22 警示）；
- 表达式绑定实体上下文规则（WD-10：选定不可改）；
- 结果字段安全性派生（WD-32）。

---

## 3. Static Semantics

### 3.1 类型规则

| 规则 | 级别 |
|------|------|
| Expression MUST 可静态类型检查 | MUST |
| 类型不匹配 MUST 报 `EXPR-TYPE-001` | MUST |
| 引用字段 MUST 在绑定实体的可达范围内 | MUST — 可达性算法 Unspecified |

### 3.2 纯度与副作用

| 规则 | 级别 |
|------|------|
| Expression 内 MUST NOT 调用 Declared Service | MUST |
| 仅 `pure: true` 的 Declared Function MAY 出现在 Expression 中 | MUST |
| Expression MUST NOT 含 I/O、网络、数据库访问 | MUST |

### 3.3 终止性

| 规则 | 级别 |
|------|------|
| Expression MUST NOT 含循环或递归 | MUST |
| 嵌套深度上限 **Unspecified in this version** — lint 判据见 SF-15 / WD-13 | — |

### 3.4 使用挂点（Use sites）

Expression 可出现的 BIR 位置（挂点）：

| 挂点 | 本版本状态 |
|------|-----------|
| Constraint.validation | Unspecified |
| Pattern 参数（如 approval 条件） | Unspecified |
| 权限谓词 | Unspecified |
| 默认值 / 表单联动 | Unspecified |
| Declared Action 的 `when` 条件 | Unspecified |

---

## 4. Dynamic / Expansion Semantics

Expression 在编译期求值或化简（用于常量折叠、静态分析）。运行时求值语义 **Unspecified in this version**。

**Informative note：** 参考 CEL、Salesforce 公式、Workday Calculated Field 的同步求值模型。

### 4.1 投影规则（摘要）

| 使用场景 | 预期投影 |
|---------|---------|
| 校验规则 | 后端 MUST；前端 SHOULD；DB 层 MAY（若可静态判定） |
| 权限谓词 | 后端 MUST；查询改写 MAY |
| 计算字段 | 后端 MUST；前端 MAY（只读展示） |

含 Declared Function 的规则：见 Projection Degradation（[05-actions-and-capabilities.md](05-actions-and-capabilities.md)）。

---

## 5. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `EXPR-TYPE-001` | error | 类型错误 |
| `EXPR-REF-001` | error | 不可达字段引用 |
| `EXPR-PURE-001` | error | 在非纯 Function 或 Service 上下文使用 |
| `EXPR-LOOP-001` | error | 检测到循环/递归（若实现） |
| `EXPR-DEPTH-001` | warning | 嵌套深度超过 lint 阈值（阈值 Unspecified） |
| `EXPR-PROJ-001` | info | 投影降级：规则无法全层投影 |

---

## 6. Examples

**Example（Informative）— 校验规则形状（语义 Unspecified）：**

```yaml
constraints:
  - kind: validation
    target: OrderLine.qty
    expression: "qty > 0"
    message: 数量必须大于零
  - kind: validation
    target: SalesOrder.grand_total
    expression: "grand_total == sum(lines.line_total)"
    message: 合计必须等于行合计之和
```

派生只读字段见 [examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml) 中 `QuoteLine.line_total`（`computed: "qty * unit_price"`, `editable: false`）；顶层 constraints 见同文件 `constraints:` 节。Conformance 见 [conformance/level-2/quote-to-cash/manifest.yaml](../conformance/level-2/quote-to-cash/manifest.yaml)。

**Example（Informative）— 权限谓词形状：**

```yaml
# Unspecified: 具体语法待 Level 2 RFC
# Quote-to-Cash 参考案例中的读权限谓词（OR 析取）：
# - ownership: owner == current_user
# - sharing: shared_with contains current_user
# - org-scope: sales_org in current_user.managed_orgs
# - rbac: general_manager → read all_within_tenant
```

---

## 7. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Expression 语法 | — | **Unspecified** | **Unspecified** |
| 单一语言全栈复用 | — | **Unspecified** | **Unspecified** |
| 静态类型检查 | — | **Unspecified** | **Unspecified** |
| 禁止 Service 渗入 | — | MUST（一旦引入 Expression） | MUST |
| 聚合（master-detail 门控谓词） | — | **MUST**（仅 `strength=master_detail`；RFC-0005） | **MUST** |
| 聚合增量维护 / 函数表 | — | **Unspecified** | **Unspecified** |
| Declared Function in Expression | — | MAY | MAY |

Level 1 不包含 Expression 层。

---

## 8. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| 统一表达式语言 | SF-11, SN-11, WD-11 | pending | — | — |
| 边界（无循环/I/O） | SF-10, WD-10 | pending | — | — |
| 聚合门控谓词 | SF-13 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted | — | — |
| 聚合增量 / 函数表 | SF-13 | pending | — | — |
| 路径表达式 | SF-10, WD-12 | pending | — | — |
| 校验三元组 | SF-12 | pending | — | — |
| lint 判据 | SF-15, WD-13 | pending | — | — |

需求样本表：[corpus/inventory.md §3](../corpus/inventory.md)。

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
