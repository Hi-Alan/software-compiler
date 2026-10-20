# 04 — Expressions

> **Status:** Normative（Level 2 scalar subset）
> **Version:** 0.3.0-rc.1
> **Layer:** Expression — 受限谓词/计算语言
> **表达式语言：** **Google CEL**（Common Expression Language）。OCL 2.4 仅作语义参考（见 `theory/mda/01-ocl-expression.md` §3）。

---

## 1. Purpose

Expression 层提供**单一**受限语言，复用于权限谓词、校验规则、条件路由、默认值、自动化条件等场景。设计定论（语料 convergent）：一种 Expression 复用全栈，Kernel 预留挂点。

**Normative requirement（边界纪律）：** Expression MUST 非图灵完备——无循环、无副作用、无 I/O、保证终止。一旦允许循环和副作用，整个体系退化为 Low-Code。见 [theory/BM-SPEC.md §2.3](../theory/BM-SPEC.md)。

**实现决策（Decision）：** 采用 **Google CEL** 作为表达式语法与求值底座（官方 Go 实现 `github.com/google/cel-go`）。CEL 天生非图灵完备、无副作用、求值代价有界，天然满足上述边界纪律，且可被嵌入 `internal/pass` 做编译期类型检查与常量折叠。OCL 2.4 仅作集合量化语义的参考来源，不另起炉灶。

商业蓝本（informative）：Salesforce 公式语言（SF-10~15）、Workday Calculated Field（WD-10~13）——与 CEL 的"非图灵完备、无副作用"目标一致。

---

## 2. Abstract Syntax

Expression 的语法即 **CEL 表达式文法**（子集）。核心构造：

```
Expression ::= Literal
             | FieldRef                  -- 当前实体上下文字段
             | MemberAccess              -- a.b.c 沿引用路径；边界见 §3.1
             | UnaryOp    Expression     -- ! e
             | BinaryOp   Expression Expression   -- && || == != < <= > >= in + - * /
             | CallExpr                   -- 注入函数 / Declared Function：f(args)
             | Comprehension             -- 量词宏：all / exists / map / filter
             | LetExpr                    -- let name = e1; e2

FieldRef     ::= identifier
MemberAccess ::= FieldRef ('.' FieldRef)*        -- 对应 OCL 导航；多跳可达性见 §3.1
Comprehension::= '[' list ']' '.' ('all'|'exists'|'map'|'filter') '(' var ',' Expression ')'

Literal      ::= string | number | boolean | null
```

**CEL ↔ OCL 对应（语义参考，见 `theory/mda/01-ocl-expression.md` §3）：**

| OCL | CEL | 说明 |
|-----|-----|------|
| `c->forAll(x \| P)` | `c.all(x, P)` | 全称量化 |
| `c->exists(x \| P)` | `c.exists(x, P)` | 存在量化 |
| `c->select(x \| P)` | `c.filter(x, P)` | 过滤 |
| `c->collect(x \| f)` | `c.map(x, f)` | 投影 |
| `c->sum()` | `c.map(x, x.amount).sum()` | 聚合（master_detail 门控，RFC-0005） |
| `c->closure(x \| f)` | **注入函数**（见 §4） | CEL 无原生 closure |

**Unspecified in this version：**

- 完整运算符集合与优先级（以 CEL 标准文法为准，细则仍 Unspecified）；
- 聚合函数（sum/size/min/max）的增量维护与函数表（细则仍 Unspecified）；**门控谓词已定：** 沿 collection 的受限聚合仅当该边 `strength = master_detail`（[RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) / [02-kernel §2.5.1](02-kernel.md)）；
- 权限谓词的字段可达性子集（SF-22 警示）；
- 表达式绑定实体上下文规则（WD-10：选定不可改）；
- 结果字段安全性派生（WD-32）；
- 注入函数集的最终清单（§4 为草案，待 RFC 裁决）。

---

## 3. Static Semantics

### 3.1 类型规则

Expression 的静态类型检查锚定到 **CEL 的 type-checker（Declared Type）**。绑定实体的可达字段图作为 CEL 环境的声明类型来源。

| 规则 | 级别 |
|------|------|
| Expression MUST 可静态类型检查（CEL type-checker） | MUST |
| 类型不匹配 MUST 报 `EXPR-TYPE-001` | MUST |
| 引用字段 MUST 在绑定实体的可达范围内 | MUST — 多跳可达性算法 Unspecified |
| `MemberAccess` a.b.c 的每一跳 MUST 在可达字段图中存在边 | MUST — 可达性算法 Unspecified |

### 3.2 纯度与副作用

| 规则 | 级别 |
|------|------|
| Expression 内 MUST NOT 调用 Declared Service | MUST |
| 仅 `pure: true` 的 Declared Function MAY 出现在 Expression 中 | MUST |
| Expression MUST NOT 含 I/O、网络、数据库访问 | MUST |
| 注入函数（§4）MUST 声明为纯函数且无 I/O | MUST |

### 3.3 终止性

| 规则 | 级别 |
|------|------|
| Expression MUST NOT 含循环或递归 | MUST |
| 嵌套深度上限 **Unspecified in this version** — lint 判据见 SF-15 / WD-13 | — |
| 注入函数（§4）MUST 由宿主静态判定为有界（深度/节点数上限） | MUST |

### 3.4 使用挂点（Use sites）

Expression 可出现的 BIR 位置（挂点），承载 **CEL 表达式**：

| 挂点 | 本版本状态 |
|------|-----------|
| Constraint.validation / invariant | Unspecified |
| Pattern 参数（如 approval 条件） | Unspecified |
| 权限谓词 | Unspecified |
| 默认值 / 表单联动 | Unspecified |
| Declared Action 的 `when` 条件 | Unspecified |

---

## 4. Dynamic / Expansion Semantics

Expression 在编译期求值或化简（用于常量折叠、静态分析），基于 **cel-go**（`github.com/google/cel-go`）。运行时求值语义 **Unspecified in this version**。

**Decision — 求值底座：** Expression 求值器（未来新增于 `internal/pass`）以 cel-go 为运行时；当前 MVP 仅做编译期类型检查与常量折叠，不引入运行时求值。

### 4.1 注入函数注册表（Injected Functions）

CEL 环境 MAY 注册**有界的、纯的领域函数**，用以表达语言层不原生支持的能力（如传递可达）。**绝不新增通用 `closure` 原语**——复杂度收拢到宿主（Go）侧，以维持 CEL 的非图灵完备与终止保证。

| 函数（草案） | 语义 | 有界性保证 |
|--------------|------|-----------|
| `subtree(user)` | `user` 下属的整个组织/人员子树（集合） | 宿主限制最大深度 / 最大节点数 |
| `reachable(from, to)` | `to` 是否可由 `from` 经关系境传递可达 | 宿主 BFS 限制跳数上限 |
| `all_descendants(org)` | `org` 的所有后代节点集合 | 同 `subtree`，深度上限 |
| `sum(c)` | 集合聚合（同 `c.map(x, x.amount).sum()`） | 仅当 master_detail 边（RFC-0005） |

**约束（MUST）：** 注入函数 MUST 为纯函数（无副作用、无 I/O），且 MUST 可由宿主静态判定为有界。注册表清单与签名待 RFC 裁决。

示例（权限谓词，CEL 语法 + 注入函数）：

```cel
// SRA L3-P：经理可读取其下属子树内的所有客户
customer.owner in subtree(current_user)
```

### 4.2 投影规则（摘要）

| 使用场景 | 预期投影 |
|---------|---------|
| 校验规则 | 后端 MUST；前端 SHOULD；DB 层 MAY（若可静态判定） |
| 权限谓词 | 后端 MUST；查询改写 MAY（含注入函数时 MAY 预展开为受界导航） |
| 计算字段 | 后端 MUST；前端 MAY（只读展示） |

含 Declared Function 的规则：见 Projection Degradation（[05-actions-and-capabilities.md](05-actions-and-capabilities.md)）。

### 4.3 校验结构化谓词（R8，Future enforcement）

validation Pattern 需要的 **`is unique`**、**`matchesRegex`**、**箭头形跨字段规则** MUST NOT 以伪 CEL 字符串长期承载。它们 MUST 迁移到**封闭谓词词表**（由 validation Expand 产出结构化约束，经统一检查器校验）：

| 谓词 | 意图 |
|------|------|
| `field_is_unique` | 字段级唯一 |
| `field_matches_regex` | 正则 |
| `cross_field_implication` | 跨字段蕴含（原 `=>` 形） |

Level 2 的 **CEL 字符串子集**（L2-EXPR-001）不变；谓词词表与 CEL 并行，禁止用放宽 CEL 宏来「追认」伪表达式。

---

## 5. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `EXPR-TYPE-001` | error | 类型错误（CEL type-checker 失败） |
| `EXPR-REF-001` | error | 不可达字段引用（MemberAccess 超出可达图） |
| `EXPR-PURE-001` | error | 在非纯 Function 或 Service 上下文使用 |
| `EXPR-LOOP-001` | error | 检测到循环/递归（若实现） |
| `EXPR-DEPTH-001` | warning | 嵌套深度超过 lint 阈值（阈值 Unspecified） |
| `EXPR-PROJ-001` | error | 投影降级：规则无法全层投影（与 RFC-0018 及现行编译器一致；D-47 Q6） |
| `EXPR-FUNC-001` | error | 调用未注册 / 非纯 / 非有界的注入函数 |

---

## 6. Examples

**Example（Informative）— 校验规则形状（CEL 文法）：**

```yaml
constraints:
  - kind: validation
    target: OrderLine.qty
    expression: "qty > 0"
    message: 数量必须大于零
  - kind: validation
    target: SalesOrder.grand_total
    expression: "grand_total == lines.map(l, l.line_total).sum()"
    message: 合计必须等于行合计之和
  - kind: invariant
    target: SalesOrder
    expression: "lines.all(l, l.qty > 0)"
    message: 所有订单明细数量必须大于零
```

派生只读字段见 [examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml) 中 `QuoteLine.line_total`（`computed: "qty * unit_price"`, `editable: false`）；顶层 constraints 见同文件 `constraints:` 节。Conformance 见 [conformance/level-2/quote-to-cash/manifest.yaml](../conformance/level-2/quote-to-cash/manifest.yaml)。

**Example（Informative）— 权限谓词形状（CEL + 注入函数）：**

```yaml
# Unspecified: 具体语法待 Level 2 RFC，以下为 CEL 文法草案
# Quote-to-Cash 参考案例中的读权限谓词（OR 析取）：
# - ownership:  owner == current_user
# - sharing:    shared_with.exists(u, u == current_user)
# - org-scope:  sales_org in current_user.managed_orgs
# - subtree:    customer.owner in subtree(current_user)        -- 注入函数（SRA L3-P）
# - rbac:       general_manager → read all_within_tenant
```

---

## 7. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Expression 语法（CEL） | — | **MUST（Level 2 Profile 标量子集）** | 同左并可扩展 |
| 单一语言全栈复用 | — | **MUST** | MUST |
| 静态类型检查（CEL type-checker） | — | **MUST** | MUST |
| 禁止 Service 渗入 | — | MUST（一旦引入 Expression） | MUST |
| 聚合（master-detail 门控谓词） | — | **Unspecified（不属于 Level 2 Core）** | **MUST**（若实现） |
| 聚合增量维护 / 函数表 | — | **Unspecified** | **Unspecified** |
| Declared Function in Expression | — | — | MAY |
| 注入函数（subtree/reachable 等，有界纯函数） | — | — | MAY（待 RFC 裁决） |

Level 1 不包含 Expression 层。

---

## 8. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| 统一表达式语言（CEL） | SF-11, SN-11, WD-11 | pending | — | — |
| 边界（无循环/I/O） | SF-10, WD-10 | pending | — | — |
| 聚合门控谓词 | SF-13 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted | — | — |
| 聚合增量 / 函数表 | SF-13 | pending | — | — |
| 路径表达式 | SF-10, WD-12 | pending | — | — |
| 校验三元组 | SF-12 | pending | — | — |
| lint 判据 | SF-15, WD-13 | pending | — | — |
| 注入函数（传递可达） | OCL closure（参考） | pending | — | — |

需求样本表：[corpus/inventory.md §3](../corpus/inventory.md)。

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
