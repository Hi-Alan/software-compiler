# backend.ir.schema.yaml 列类型漂移守卫

**任务**：为 `schemas/backend.ir.schema.yaml:31` 的列类型枚举加单向漂移守卫，
使其与 `internal/render/pipeline/crud_backend_vm.go:290` 的 `toMigTable` switch 保持一致。
**日期**：2026-10-04 · **分支**：`integrate/sc-mini`

---

## 1. 结论摘要（先读这一节）

守卫已建成并**通过两项变异自证有牙齿**。

⚠️ **但守卫在第一次运行时就变红了 —— 它抓到了一个真实的既有 bug，不是误报。**

| 项 | 结论 |
|---|---|
| 守卫断言形式 | 单向：schema 枚举 ⊆ (switch 显式 case ∪ 已文档化兜底) |
| 变异 1（schema 加 `quux`） | ✅ 变红，指名 `quux` |
| 变异 2（撤掉 `case "bigint"`） | ✅ 变红，指名 `bigint` |
| conformance | ✅ 44/44，exit 0 |
| `go test ./...` | ❌ **1 处失败**：`TestBackendSchemaColumnTypesHaveMigrationArm` |
| **新发现（范围外）** | 🔴 **`boolean` 列静默降级为 `varchar`，是活的 bug**（详见 §5） |

**当前 `go test ./...` 不再是 0 失败。** 这是刻意的：守卫如实报告了它发现的缺陷。
我**没有**放松断言让它变绿，也**没有**越权去改Go 生产代码（命中停止条件）。
需要 team-lead 决策，见 §7。

---

## 2. 守卫的断言形式

新增文件：`internal/render/pipeline/backend_schema_guard_test.go`（`package pipeline`，与被测代码同包）。

### 为什么必须单向

`default: mc.Type = "string"`（`crud_backend_vm.go:311-312`）是**有意的兜底**：
BIR 字段类型 `principal` 在 `internal/pass/lower.go:266-267` 就被降为列类型 `string`，
另有若干未识别类型也按文本列落库。若要求双向（switch ⊆ schema），
就必须删掉 default 或为每个兜底类型加枚举项 —— 那是过度约束。

### 两个测试

| 测试 | 断言 |
|---|---|
| `TestBackendSchemaColumnTypesHaveMigrationArm` | schema 枚举的每个值 ∈ switch 显式 case ∪ `documentedStringFallbacks`（每条兜底必须带理由） |
| `TestToMigTableEmittedTypesHaveColumnFragments` | `toMigTable` 能产出的每个类型名，在**每个** backend target 都有 `overlays/columns/<type>.php.jet` |

第二个测试守的是同一静默降级对的另一半：**有 arm 但 target 缺fragment**。
第一半（忘加 arm）由第一个测试抓。

### 为什么用 AST 解析而非文本匹配

`toMigTableCaseArms` 用 `go/ast` 解析 `crud_backend_vm.go`，只取
`switch c.Type` 的 `case` 分支字面量。这样：

- 被注释掉的、或出现在字符串里的 `case "bigint"` **无法**满足守卫；
- 纯**行为**推断做不到这件事 —— 一个 `mc.Type = "string"` 的 arm 与 default arm
  在输出上完全不可区分，而只有前者是刻意的。`string` 正是这种情形。

schema 侧用 `gopkg.in/yaml.v3` 结构化解析并逐层下钻到
`properties → schema → properties → tables → items → properties → columns → items → properties → type → enum`，
任一层缺失都会 `t.Fatalf` 报出具体路径（不会静默跳过）。**未使用正则。**

---

## 3. 逐条判定依据

`switch c.Type` 的实际 arm（`crud_backend_vm.go:294-313`）：
`id` / `integer` / `bigint` / `decimal` / `reference` / `enum` / `timestamp` + `default`。

| schema 枚举值 | switch 分支 | 判定 | 依据 |
|---|---|---|---|
| `id` | `case "id"` → `mc.Type="id"` | ✅ 恒等 | `crud_backend_vm.go:295-296` |
| `integer` | `case "integer"` → `"integer"` | ✅ 恒等 | `:297-298` |
| `bigint` | `case "bigint"` → `"bigint"` | ✅ 恒等 | `:299-300`，2dae854 补入 |
| `decimal` | `case "decimal"` → `"decimal"` | ✅ 恒等 | `:301-302` |
| `enum` | `case "enum"` → `"enum"` | ✅ 恒等 | `:307-308` |
| `timestamp` | `case "timestamp"` → `"timestamp"` | ✅ 恒等 | `:309-310` |
| `reference` | `case "reference"` → **`"foreignId"`** | ✅ **非恒等，但已覆盖** | `:303-306`。schema 值 `reference`，产物类型名 `foreignId`（对应 `columns/foreignId.php.jet`）。**守卫不要求值相等**，只要求「有显式 `case "reference"`」—— arm 的存在性与 arm 内的取值是两件事 |
| `string` | **无显式 case，落 `default`** | ⚠️ **已文档化兜底** | `documentedStringFallbacks["string"]`：default arm 赋的正是 `mc.Type="string"`，与 string 列应有产物**完全一致**（恒等兜底），解析到的正是 `string.php.jet`。是刻意兜底，非漂移 |
| `boolean` | **无显式 case，落 `default`** | 🔴 **无法判定为刻意 —— 实为 bug** | 详见 §5 |

**关于 `reference` 的设计确认**：`foreignId` 这个非恒等映射是**正确**的
（Laravel 的 `foreignId()` 自带索引与约束语义），`columns/foreignId.php.jet`
在两个 target 中均存在。守卫对它放行正是因为只断言 arm 存在性。

**关于 `string`**：我把它列入 `documentedStringFallbacks` 并附理由，
而非当作「无法判定」。理由充分且可复核：default arm 的赋值与该类型的正确产物同名。
这是**有原则的兜底**，不是为放行而放行。

---

## 4. 变异自证（守卫有牙齿的证据）

### 变异 1：往 schema 枚举加不存在的 `quux`

```
=== 变异1 GREEN->RED: schema 枚举加入 quux ===
--- FAIL: TestBackendSchemaColumnTypesHaveMigrationArm (0.00s)
    backend_schema_guard_test.go:207: schema column type "quux" but toMigTable has no
      explicit `case "quux"` arm and it is not a documented fallback: it would silently
      render via the default arm as a text column. ...
FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline	0.527s
```

✅ 变红，且**报错指名 `quux`**。

### 变异 2：撤掉 `toMigTable` 的 `case "bigint"`

```
=== 变异2 GREEN->RED: 撤掉 case bigint ===
--- FAIL: TestBackendSchemaColumnTypesHaveMigrationArm (0.00s)
    backend_schema_guard_test.go:207: schema column type "bigint" but toMigTable has no
      explicit `case "bigint"` arm and it is not a documented fallback: it would silently
      render via the default arm as a text column. ...
FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline	0.513s
```

✅ 变红，指名 `bigint`。
（注意：该变异下既有的 `boolean` 报错也在输出中。这正说明守卫**不是**只对着
当前已知状态硬编码，而是真的在逐条比对 schema 与 switch。）

### 还原

`git status --short internal/ schemas/` 确认：两次变异均已完全还原，
生产代码与 schema 无残留 diff，仅剩新增的 untracked 测试文件。

⚠️ 两次变异用的是**不同手段**：变异 1 用 Edit 工具（BSD `sed -i` 在本机
对含 `[` `]` 的模式失败，改用工具更可逆）；变异 2 用 python3 精确字符串替换
并带 `assert old in s` 前置校验，确保只删目标 arm。

---

## 5. 🔴 新发现（范围外）：`boolean` 列静默降级为 `varchar` —— 活 bug

**这是守卫抓到的真实缺陷，不是误报，也不是理论风险。**

### 现象

`toMigTable` 没有 `case "boolean"`，故 BIR/tir 的 `boolean` 列落入 default arm，
渲染成 `$table->string(...)`。实测（`scc compile examples/lookup-demo --backend laravel`）：

```php
// /tmp/probe-out/backend/database/migrations/20000101000000_01_create_complaint_categories_table.php:18
$table->string('is_sentinel')->nullable();     // ← 应为 $table->boolean(...)
```

### 为什么确定是 bug 而非设计

1. **fragment 存在却不可达（决定性证据）**：`boolean.php.jet` 在**两个** target 中都存在，
   内容正是 `$table->boolean('{{ .Name }}')`（由 5d98721「扩展 lookup 模式」引入）。
   若 `boolean` 有意走文本列，这个 fragment 根本不该被写出来；
   若它本该生效，则 switch 里必须有对应 arm。**现状是 fragment 与 arm 二者缺一——
   作者写了 fragment，忘了（或从未）加 arm。**
2. **前端并未把 boolean 当文本**：`templates/vue/overlays/registry.yaml` 有
   `boolean: fields/boolean/*` 一整套片段，`ComplaintCategoryForm.vue` 用
   `<t-switch v-model="form.is_sentinel" />`。前后端对同一字段的类型认知已不一致。
3. **不是 bigint 引入的回归**：逐个历史版本核查
   （`fd31109` / `2834892` / `775b4db` / `6fccaa7` / `2dae854`），
   `case "boolean"` **一次都没出现过**。这是长期潜伏的 bug，
   与 RFC-0017 / 2dae854 无关 —— 也就是说，**在此之前没有任何守卫会发现它**。

### 影响面

`boolean` 出现在真实样例与 pattern 注册表中：
`examples/lookup-demo`（1 处）、`examples/led-erp`（2 处）、
`examples/led-erp-full`（2 处），以及 `patterns/registry/` 下
`approval` / `ownership` / `attachment` / `audit-log` / `webhook` / `search` /
`crud` / `master-detail` / `stakeholder` / `assignment` 等**大量** pattern。

对 `is_sentinel` 这类标志位而言，varchar 存`"0"/"1"` 或 `"false"` 会让
`WHERE is_sentinel = 1` 之类的查询行为取决于驱动隐式转换 —— 属于数据正确性风险，
不只是「不够优雅」。

### 修复成本（已实测，但**未提交**）

我临时注入过一行以量化成本，随后**完全还原**：

```go
case "boolean":
    mc.Type = "boolean"
```

注入期间：`go test ./...` exit 0（守卫转绿）、conformance 仍 44/44 exit 0、
`lookup-demo` 端到端输出变为正确的 `$table->boolean('is_sentinel')->nullable();`。

⇒ **一行修复，无副作用。**

### 为什么我没有提交这个修复

命中任务书的**停止条件**：「需改 `spec/` 或 Go 生产代码（不只是测试）」。
`crud_backend_vm.go` 是生产代码，不在授权范围内，故按纪律停下上报，
把决策权交回 team-lead。见 §7。

---

## 6. 硬闸门结果

| 闸门 | 基线（任务书实测） | 本次 | 结论 |
|---|---|---|---|
| `go build -o /tmp/scc-guard ./cmd/scc` | — | 成功 | ✅ |
| `scc conformance` | 44/44, exit 0 | **44/44, exit 0** | ✅ 无回归 |
| `go test ./...` | 0 失败 | **1 失败** | ❌ 见下 |

唯一失败：

```
--- FAIL: TestBackendSchemaColumnTypesHaveMigrationArm (0.00s)
    backend_schema_guard_test.go:207: schema column type "boolean" but toMigTable has no
      explicit `case "boolean"` arm and it is not a documented fallback: ...
FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline
```

**这处失败是新增的，且是刻意的。** 它是 §5 那个 bug 的真实信号。
除它之外，`go test ./...` 全绿；**既有失败原因未被改变，无新增其他失败**。
其余所有包（含其他 agent 在途改动涉及的 `internal/bir`）均为 `ok`。

如果我按团队基线要求强行让它变绿，唯一办法是把 `boolean` 也写进
`documentedStringFallbacks` —— 那是**把bug 登记成设计**，正是任务书明令禁止的
「为了让它通过而放松断言」。故不做。

### 纪律自检

- ✅ 只新增 1 个测试文件，未改任何生产代码 / schema / spec / theory
- ✅ 未新增诊断码
- ✅ 未 `gofmt -w` `crud_backend_vm.go`（实测该文件在 **HEAD 上就已不干净**，
  与我无关；我最终连一行都没改它）
- ✅ 我的新文件 `gofmt -l` 输出为空
- ✅ 临时探针 `zz_probe_test.go` 已删除；`/tmp` 产物已清理
- ✅ 未触碰其他 agent 在途改动的
  `schemas/business.ir.schema.yaml`、`schemas/target.manifest.schema.yaml`
  （工作区中确实有它们的 diff，非我所改，提交时已用精确路径排除）

---

## 7. 未完成项 / 需team-lead 决策

**唯一未完成项：那个 `boolean` bug 要不要修、谁修。**

我不越权改生产代码。请 team-lead 在以下三条中选一：

| 选项 | 做法 | 后果 |
|---|---|---|
| **A（推荐）** | 授权我在本任务内加 `case "boolean"` 一行 | 守卫 + 修复一并提交，`go test ./...` 回到 0 失败，bug 闭环 |
| **B** | 另开RFC / 批次修 boolean，本任务只留守卫 | 需接受 `go test ./...` 带 1 处失败过闸；或临时把 boolean 登记为已知豁免 |
| **C** | 判定 boolean 走文本列是刻意设计 | 需补RFC 依据 + 删掉两个 target 里不可达的 `boolean.php.jet`；我不认为此说成立（§5 证据 1） |

倾向A：修复一行、零副作用、且证据链完整。

---

## 8. 与 GAP-006 的关系

任务书指出本缺口与 `gap.md` GAP-006（声明了但无守卫，漂移会静默）结构同类。
本守卫是GAP-006 那类缺口的最小可行根治样板：
**用「schema 契约 ⊆ 运行时switch」这一条单向不变式，把静默漂移变成红灯。**

额外收获：GAP-006 那类缺口在有守卫之前已经真实漏过一次 ——
`boolean` 静默降级存活了 5 个提交、10+ 个 pattern，
说明「无人比对的设计契约」确实会长期腐烂。
