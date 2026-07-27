# 01 — OCL 约束表达范式 → Expression 层

> **优先级**：P0 ｜ **关联**：`spec/04-expressions.md`、`theory/BM-SPEC.md §2.3`、`examples/quote-to-cash/business.model.yaml`
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

OCL（Object Constraint Language，OCL 2.4）是 UML 的附属约束语言，为模型提供了经过充分验证的语义约定，核心有四块：

- **导航表达式（Navigation）**：沿关联链访问属性，如 `customer.orders.amount->sum()`。这是"遍历关系图"的形式化基础。
- **集合操作语义**：`forAll` / `exists` / `select` / `reject` / `collect` / `closure` 等闭包操作，提供精确的集合级量化与推导。
- **前后条件（Pre/Post-condition）**：`context Customer::placeOrder() pre: ... post: ...`，生命周期状态转移的守卫条件可借此类契约模式。
- **不变量（Invariant）**：`context Customer inv: orders->forAll(o | o.amount > 0)`，声明"始终成立"的性质。

OCL 的价值不在于"发明了约束"，而在于它把**导航 + 集合量化 + 契约**三件事收敛成一套被工业界与学术界共同验证的语法与类型规则。

---

## 2. 项目现状锚点（已核实）

Expression 层在本项目**已经存在骨架**，且方向正确：

- `spec/04-expressions.md` §2 抽象语法已定义 `PathExpr`（沿引用路径）、`CallExpr`、`IfExpr`，并明确边界纪律："MUST 非图灵完备——无循环、无副作用、无 I/O、保证终止"。
- `examples/quote-to-cash/business.model.yaml` 已经在用集合聚合：`grand_total == sum(lines.line_total)`、`credit_score(customer) >= 60`——即 MDA-Legacy 所说的"导航表达式 + 集合操作"已部分落地。
- `spec/04-expressions.md` §2 已把 `sum/count/min/max` 列为"聚合函数（细则仍 Unspecified）"，且门控谓词仅当边 `strength = master_detail`（RFC-0005）。
- "不变量"概念已在 POEA 的 Pattern 六元组 `Invariants` 中出现（`theory/POEA.md` §2）。

**但存在明确缺口（见下节）。**

---

## 3. 缺口

1. **集合库未对齐 OCL**：`spec/04-expressions.md` §2 只提了 `sum`，未显式定义 `select` / `forAll` / `exists` / `reject` / `collect` / `closure` 的语义与类型规则。权限传导（如 SRA L3 关系境"下属的所有客户"）需要 `forAll` / `closure` 这类量化/闭包操作，目前 Unspecified。
2. **不变量/契约无 BIR 挂点**：`spec/02-kernel.md` §2.6 的 `Constraint` 仅有 `required | unique | validation` 形态，且整体 Unspecified；OCL 的 `invariant` / `precondition` / `postcondition` 没有对应物。
3. **路径表达式边界未定**：`PathExpr` 在 `spec/04-expressions.md` §2 标注为"边界 Unspecified"；沿 reference 的多跳可达性算法未定义（§3.1 标注"可达性算法 Unspecified"）。
4. **聚合增量维护未定义**：`spec/04-expressions.md` §7 把"聚合增量维护 / 函数表"列为 Unspecified——这正是 OCL `sum` 投影到 DB 约束层时的工程难点。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：在 `spec/04-expressions.md` 中，以 **OCL 2.4 导航表达式 + 集合操作库**为参考语义，补齐 §2 抽象语法与 §3 静态语义。不另起炉灶，而是"认祖归宗"到已被验证的 OCL 语义。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 把 OCL 集合库列为 Expression 的标准运算符集 | `spec/04-expressions.md` §2 | 定义 `select/reject/forAll/exists/collect/closure` 的语法、优先级、返回类型 |
| 增加 `invariant`/`precondition`/`postcondition` 为 `Constraint.kind` | `spec/02-kernel.md` §2.6 + `spec/04-expressions.md` §2 | 一个 `invariant` 例子能静态类型检查并通过 golden 测试 |
| 定义 `PathExpr` 多跳可达性算法 | `spec/04-expressions.md` §3.1 | 给出算法伪代码 + 一个跨两跳引用的 conformance 用例 |
| 门控谓词显式借 OCL `forAll` 语义表达权限传导 | `spec/04-expressions.md` §4 + RFC-0002（已 accepted） | SRA L3-P 的"下属所有客户"可用 `forAll` 表达并被 Validate Pass 捕获 |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 `spec/04-expressions.md` §2 抽象语法增量（草案）

```text
Expression ::= Literal
             | FieldRef
             | PathExpr
             | UnaryOp Expression
             | BinaryOp Expression Expression
             | CallExpr
             | IfExpr
             | CollectionExpr          -- 新增：对齐 OCL 集合库

CollectionExpr ::= CollectionOp '(' [iterator ':'] Expression ')'
CollectionOp   ::= 'select' | 'reject' | 'forAll' | 'exists'
                  | 'collect' | 'closure'     -- 集合量化与闭包（OCL 2.4 §7.5/.6）

PathExpr     ::= FieldRef ('.' FieldRef)*        -- 沿引用路径；边界待 RFC 定
```

> 说明：`closure` 用于权限沿组织树的传导（SRA L3-P）；`forAll` 用于"所有明细金额 > 0"这类不变量。语法细节与优先级待 Level 2 RFC 裁决。

### B.2 BIR `Constraint` 用 OCL 风格不变量（草案，对应 `spec/02-kernel.md` §2.6）

```yaml
# 草案：Constraint.kind 扩为 required | unique | validation | invariant
# invariant 对应 OCL inv；pre/post 待 Level 3
constraints:
  - kind: invariant
    target: SalesOrder
    expression: "lines->forAll(l | l.qty > 0)"
    message: 所有订单明细数量必须大于零
  - kind: validation
    target: SalesOrder.grand_total
    expression: "grand_total == sum(lines.line_total)"
    message: 合计必须等于行合计之和
```

### B.3 求值入口签名草图（仅示意，`internal/pass` 未来新增，不改现有）

```go
// 草案：Expression 求值器（编译期化简 / 静态分析）。
// 当前 MVP 未实现；Level 2 引入时参考 CEL / Salesforce 公式。
package expr

// Eval 在编译期对表达式做类型检查与常量折叠；运行时语义 Unspecified。
func TypeCheck(e Expression, ctx BindContext) (Type, Diagnostics)

// BindContext 携带当前实体可达字段图，用于 PathExpr 可达性判定。
type BindContext struct {
    Entity    string
    Reachable map[string]FieldType // 多跳可达字段 → 类型
}
```

### B.4 conformance 用例（草案，追加到 `conformance/level-2/quote-to-cash/manifest.yaml`）

```yaml
  # --- Expression (OCL 集合库对齐) ---
  - id: expr.collection.forAll_positive_lines
    expect_expression: "lines->forAll(l | l.qty > 0)"
    spec: spec/04-expressions.md#2-abstract-syntax
    notes: 不变量语义对齐 OCL inv；门控谓词仅当 master_detail 边
```

---

## 6. 关联 RFC / 规范章节

- `spec/04-expressions.md` §2 / §3 / §7（主要落点）
- `spec/02-kernel.md` §2.6（Constraint 形态）
- `docs/rfcs/RFC-0005-relation-ownership-strength.md`（`master_detail` 门控）
- `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`（SRA L3-P 传导，用 `forAll`/`closure` 表达）
- 上游思想：`theory/MDA-Legacy.md` §1
