# 01 — Expression 层：选定 Google CEL 为表达式语言

> **优先级**：P0 ｜ **关联**：`spec/04-expressions.md`、`theory/BM-SPEC.md §2.3`、`examples/quote-to-cash/business.model.yaml`
> **状态**：决策已定 — Expression 层以 **Google CEL** 为规范语言；OCL 2.4 仅作**参考语义**。
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. 决策（Decision）

**本项目 Expression 层正式采用 Google CEL（Common Expression Language）作为表达式语言与求值底座。** OCL 2.4 不另起炉灶，仅保留为集合量化语义的参考来源。

理由（源于对 OCL 2.4 与 CEL 的对比分析）：

- **安全 / 可终止是首要目标**：CEL 天生非图灵完备、无副作用、**求值代价有界**（comprehensions 受集合大小限制，无递归），天然满足 `spec/04-expressions.md` §1 的边界纪律"MUST 非图灵完备——无循环、无副作用、无 I/O、保证终止"。
- **可编译 / 可静态分析**：CEL 的 AST 与 type-checker 可被直接嵌入 `internal/pass` 做编译期类型检查与常量折叠，契合本项目的编译期化简目标。
- **Go 技术栈契合**：官方 `cel-go`（`github.com/google/cel-go`）实现与本项目的 Go 技术栈天然匹配。
- **生态已验证**：Kubernetes、Envoy、Spanner 等已在生产环境大规模使用 CEL，其"非图灵完备、无副作用、保证终止"的语义目标与 OCL 约束语言一致。

OCL 2.4 仍作为**语义参考**：其"导航 + 集合量化 + 契约"三件套已被工业界与学术界验证，CEL 的 comprehension 宏几乎一一对应 OCL 的集合库（见 §3）。**OCL 不再作为本项目的语法基准或实现目标。**

---

## 2. OCL 作为参考语义（Informative，仅供映射）

OCL（Object Constraint Language，OCL 2.4）是 UML 的附属约束语言，为模型提供经过充分验证的语义约定，核心有四块：

- **导航表达式（Navigation）**：沿关联链访问属性，如 `customer.orders.amount->sum()`。这是"遍历关系图"的形式化基础。
- **集合操作语义**：`forAll` / `exists` / `select` / `reject` / `collect` / `closure` 等闭包操作，提供精确的集合级量化与推导。
- **前后条件（Pre/Post-condition）**：`context Customer::placeOrder() pre: ... post: ...`，生命周期状态转移的守卫条件可借此类契约模式。
- **不变量（Invariant）**：`context Customer inv: orders->forAll(o | o.amount > 0)`，声明"始终成立"的性质。

OCL 的价值在于它把**导航 + 集合量化 + 契约**收敛成一套被验证的语法与类型规则——本项目的 Expression 层借其语义，但**落地为 CEL 文法**。

---

## 3. OCL ↔ CEL 语义映射

OCL 的集合库通过 CEL 的 comprehension 宏一一映射：

| OCL 2.4 | CEL 宏 / 构造 | 说明 |
|---------|--------------|------|
| `c->forAll(x \| P)` | `c.all(x, P)` | 全称量化 |
| `c->exists(x \| P)` | `c.exists(x, P)` | 存在量化 |
| `c->select(x \| P)` | `c.filter(x, P)` | 过滤 |
| `c->reject(x \| P)` | `c.filter(x, !P)` | 取反过滤 |
| `c->collect(x \| f)` | `c.map(x, f)` | 投影 |
| `c->sum()` | `c.map(x, x.amount).sum()` 或注入 `sum(c)` | 聚合（master_detail 门控） |
| `c->closure(x \| f)` | **CEL 无原生对应** → 注入有界纯函数 | 见 §4 |

CEL 语法要点（供规范对接）：

- 字段/成员访问：`a.b.c`（对应 OCL 导航表达式）。
- 逻辑/比较：`&&`, `\|\|`, `!`, `==`, `!=`, `<`, `<=`, `>`, `>=`, `in`。
- 集合成员：`x in list`、`list.exists(...)`。
- 量词宏：`list.all(x, P)`、`list.exists(x, P)`、`list.map(x, f)`、`list.filter(x, P)`。
- 聚合：`size(list)`、`list.sum()`（sum 仅当 master_detail 边，RFC-0005）。
- 绑定：`let name = expr; body`。

---

## 4. 闭包缺口：注入有界纯函数（Decision）

**问题**：CEL 原生无传递闭包 `closure`，但权限沿组织树传导（SRA L3-P"下属的所有客户"）需要传递可达。

**决策**：不往 CEL 语言层新增通用 `closure` 原语（那会破坏 CEL 的非图灵完备与终止保证）。改为向 CEL **环境注入有界的、纯的函数**，把传递可达的复杂度收拢到宿主（Go）侧：

| 注入函数（草案） | 语义 | 有界性保证 |
|------------------|------|-----------|
| `subtree(user)` | 返回 `user` 下属的整个组织/人员子树（集合） | Go 侧限制最大深度 / 最大节点数 |
| `reachable(from, to)` | `to` 是否可由 `from` 经关系境传递可达 | Go 侧 BFS 限制跳数上限 |
| `all_descendants(org)` | `org` 的所有后代节点集合 | 同 `subtree`，深度上限 |

示例（权限谓词，CEL 语法 + 注入函数）：

```cel
// SRA L3-P：经理可读取其下属子树内的所有客户
customer.owner in subtree(current_user)
```

**约束（MUST）**：所有注入函数 MUST 为纯函数（无副作用、无 I/O），且 MUST 可由宿主静态判定为有界（组织树深度/节点数上限），以维持 CEL 的终止保证与静态可分析性。

---

## 5. 可落地建议（验收）

**定位**：在 `spec/04-expressions.md` 中，以 **CEL 文法**为 Expression 的规范语法，OCL 仅作语义参考；集合量化用 CEL comprehension 宏表达，传递可达用 §4 的注入函数表达。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 以 CEL 文法定义 Expression 抽象语法 | `spec/04-expressions.md` §2 | 定义导航 / 量词宏 / let / 聚合的语法与返回类型 |
| 注入函数注册表（subtree/reachable 等） | `spec/04-expressions.md` §4 + `internal/pass`（未来） | 注入函数 MUST 声明为纯函数且有界，SRA L3-P 用例通过 golden 测试 |
| `invariant` 作为 `Constraint.kind` | `spec/02-kernel.md` §2.6 + `spec/04-expressions.md` §2 | 一个 `invariant` 例子能静态类型检查并通过 golden 测试 |
| 定义 `PathExpr` 多跳可达性算法 | `spec/04-expressions.md` §3.1 | 给出算法伪代码 + 一个跨两跳引用的 conformance 用例 |
| 门控谓词借 CEL 量词表达权限传导 | `spec/04-expressions.md` §4 + RFC-0002（accepted） | SRA L3-P 可用 `subtree`/`reachable` 表达并被 Validate Pass 捕获 |

---

## 6. 草拟片段（B：待 RFC 裁决）

### B.1 `spec/04-expressions.md` §2 抽象语法增量（草案，CEL 文法）

```text
Expression ::= Literal
             | FieldRef                 -- 当前实体上下文字段
             | MemberAccess             -- a.b.c 沿引用路径（边界待 RFC 定）
             | UnaryOp Expression
             | BinaryOp Expression Expression
             | CallExpr                 -- 注入函数 / Declared Function
             | Comprehension           -- all / exists / map / filter
             | LetExpr                  -- let name = e1; e2

Comprehension ::= '[' list ']' '.' ('all'|'exists'|'map'|'filter') '(' var ',' Expression ')'
MemberAccess  ::= FieldRef ('.' FieldRef)*     -- 对应 OCL 导航；多跳可达性算法 §3.1
```

> 说明：CEL 量词宏对应 OCL `forAll/exists/select/collect`；`closure` 不进语言层，走 §4 注入函数。

### B.2 BIR `Constraint` 用 CEL 表达式（草案，对应 `spec/02-kernel.md` §2.6）

```yaml
# 草案：Constraint.kind 扩为 required | unique | validation | invariant
# invariant 对应 OCL inv；pre/post 待 Level 3
constraints:
  - kind: invariant
    target: SalesOrder
    expression: "lines.all(l, l.qty > 0)"        # CEL 文法，对应 OCL forAll
    message: 所有订单明细数量必须大于零
  - kind: validation
    target: SalesOrder.grand_total
    expression: "grand_total == lines.map(l, l.line_total).sum()"
    message: 合计必须等于行合计之和
```

### B.3 求值入口签名草图（仅示意，`internal/pass` 未来新增，不改现有）

```go
// 草案：Expression 求值器（编译期化简 / 静态分析），基于 cel-go。
// 当前 MVP 未实现；Level 2 引入时接入 github.com/google/cel-go。
package expr

// Eval 在编译期对表达式做类型检查与常量折叠；运行时语义 Unspecified。
func TypeCheck(e Expression, ctx BindContext) (Type, Diagnostics)

// BindContext 携带当前实体可达字段图，用于 MemberAccess 可达性判定。
type BindContext struct {
    Entity    string
    Reachable map[string]FieldType // 多跳可达字段 → 类型
}

// InjectedFunc 注册到 CEL 环境的有界纯函数（见 §4）。
// MUST 无副作用、无 I/O、可静态判定有界。
type InjectedFunc struct {
    Name string // 如 subtree / reachable
    Pure bool   // MUST true
    Bounded bool // MUST true（宿主侧保证最大深度/节点数）
}
```

### B.4 conformance 用例（草案，追加到 `conformance/level-2/quote-to-cash/manifest.yaml`）

```yaml
  # --- Expression (CEL 文法对齐) ---
  - id: expr.collection.all_positive_lines
    expect_expression: "lines.all(l, l.qty > 0)"
    spec: spec/04-expressions.md#2-abstract-syntax
    notes: 不变量语义对齐 OCL inv；门控谓词仅当 master_detail 边
  - id: expr.permission.subtree_reach
    expect_predicate: "customer.owner in subtree(current_user)"
    spec: theory/mda/01-ocl-expression.md#4 注入函数
    notes: SRA L3-P 权限传导，用注入有界纯函数替代 closure
```

---

## 7. 关联 RFC / 规范章节

- `spec/04-expressions.md` §2 / §3 / §4（主要落点）
- `spec/02-kernel.md` §2.6（Constraint 形态）
- `docs/rfcs/RFC-0005-relation-ownership-strength.md`（`master_detail` 门控）
- `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`（SRA L3-P 传导，用注入函数 `subtree`/`reachable` 表达）
- 上游思想（参考语义）：`theory/MDA-Legacy.md` §1、OCL 2.4 集合库（§3 映射表）
