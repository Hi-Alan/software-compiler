# lifecycle-fixture-rebuild —修复并激活 `conformance/level-2/lifecycle`

> **性质**：fixture / golden / runner 登记 / 文档。不改编译器代码。
> **日期**：2026-10-04
> **动机**：`TestPositiveSamplesValidate/lifecycle`（`PROC-004`）是 `go test ./...` 唯一失败。
> **成果**：`go test ./...` 从 1 处失败降到 **0 处**；conformance 从 43/43 升到 **44/44**（exit 0）。

前置阅读：`reports/RESOURCES-field-probe.md`（判定该样例来自一套与本仓库不相容的方言，
8 项偏差清单由该报告实测确立）。本报告不重复其结论，只记录**修法**与**新增实测**。

---

## 1. 原样例想表达什么

先读懂了才动。原文件（85 行）是一份**采购订单状态机**的意图声明，8 个状态、7 个 action、
2 组多源迁移。它的表达意图有四层，逐层映射到现行 BIR：

| 原意图 | 原写法 | 现行 BIR 落法|
|---|---|---|
| 一个采购订单实体 | `resources.ProcurementOrder` | `entities[0]`（`name: ProcurementOrder`, `label: 采购订单`） |
| 订单有标题、金额、状态 | `fields.{title,total_amount,status}` | `fields` 三项，列表形状 |
| 状态机 8 态、初始 `draft` | `behaviors.lifecycle.states` + `initial: true` | `patterns: [lifecycle]` 的 `params.states` / `params.initial: draft` |
| 7 个 action 的迁移表 | `behaviors.lifecycle.transitions`（map，key=action） | `params.transitions` 列表，**拆成 11 条** |

**原样例真正想cover、而 quote-to-cash 不cover 的三件事**（这是它作为独立 case 的存在价值，
也是我保留全部状态与 transition 的理由）：

1. **8 态长链 + 3 个终态**。`quote-to-cash` 的 lifecycle 只有 5 态短链
   （`draft→pending_approval→sent→won|lost`）且无终态声明。原样例的
   `received`/`rejected`/`cancelled` 三态没有任何迁出 transition，隐含「终态不可再迁出」。
   我把它**显式化**为 `params.terminal`——这样它才进CapIR 的 `terminal_state` /
   `terminal_states` 字段被golden 钉住（见§6突变测试B：删掉它CapIR golden 立刻失败）。
2. **同目标态的两个 action**。`under_review → approved` 同时有 `approve` 与 `escalate`。
   二者`(from, action)` 各自唯一，**不构成歧义**——这正是
   `negative/duplicate-transition` 所测违规的**正向镜像**。
3. **同 action 的多源态**。`reject` 从 2 态、`cancel` 从 3 态出发。这是唯一真正需要改写的地方。

原样例的 `escalate` 与 `approve` 同目标态，我一度怀疑是「冗余重复」，但读
`acceptance/TestLifecycle.php:97-107`（`test_escalate_same_as_approve`，断言
`escalate()` 返回 true 且落到 `approved`）确认：**它是刻意的业务分流**
（审批员直接批准 vs 上级升级后批准），必须保留。**未删减任何状态或transition。**

---

## 2. 8 项偏差的逐项修法

| # | 原写法 | 修法 | 依据 |
|---|---|---|---|
| 1 | `resources:` 顶层键 | `entities:` | `bir.Document`（`internal/bir/types.go:8-12`）；probe 报告证据 1–4 |
| 2 | map 形状（`ProcurementOrder:` 作键） | 列表形状 `- name: ProcurementOrder` | `Entities []Entity`；spec `02-kernel.md:28` 的 `entities: Entity+` |
| 3 | `metadata.brief` | 删除；实体说明改写为文件头注释 | `bir.Entity` 无 `metadata` 字段。**注意**：`metadata.brief` 的信息（"Lifecycle FSM conformance test entity"）不是丢弃而是**移到了 YAML 注释**——BIR 里承载这个信息的位置是注释，不是字段 |
| 4 | `behaviors.lifecycle.{states,transitions}` | `patterns: [{name: lifecycle, params: {...}}]` | lifecycle 在本仓库是 **pattern** 不是 behavior：`internal/pattern/lifecycle.go:13`，且 `bir.Entity.Patterns` 是唯一挂载点。**未新增任何 Pattern 依赖**——`lifecycle` 早已在 `DefaultRegistry` 中 |
| 5 | `key: true` / `autoIncrement: true` | **删除该字段**（见§3） | BIR 无 `key`/`autoIncrement`；Lower 无条件注入 surrogate `id` 列 |
| 6 | `length: 128` | 删除 | `bir.Field` 无 `max`/`length`。BIR 0.3 的 `max` 只存在于 **Backend IR 列**（`total_amount_currency` 的 `max: 3` 可见于 golden），不是 BIR 输入字段 |
| 7 | `type: bigInteger` / `type: currency` | `bigInteger` →见 §3；`currency` → `money` + `currency: CNY, scale: 2` | `allowedFieldTypes` 11 值白名单（`validate.go:15-27`）；`money` 要求 version `0.3`（`field_types.go:89-93`） |
| 8 | 缺 `app:` | 补 `app: {name: lifecycle, title: 采购订单状态机}` | `app.name` 须snake_case（`validate.go:83`）；`app.title` 必填（`validate.go:85`） |
| — | `version: "^0.2.0-skeleton"` | `version: "0.3"` | caret range 非法（`validate.go:76` 只接受 `0.1`/`0.2`/`0.3`）。**改0.3 的原因不是偏好**：`total_amount` 落`money`（`currency` 的唯一合法替身），而 `money` 硬性要求 0.3 |

### 拆 transition：`(from, action)` MUST unique

原样例 `reject: from: [submitted, under_review]`、`cancel: from: [draft, submitted, under_review]`
是多源单条。`internal/pattern/lifecycle.go:76-121` 按 `(from, action)` 分组，重复且无 guard
即报 `PAT-CONFLICT-001`。按 `spec/level-2-profile.md` 的 MUST 拆开：

```
reject ×2 : (submitted,reject) (under_review,reject)
cancel ×3 : (draft,cancel) (submitted,cancel) (under_review,cancel)
```

7 个 action → **11 条 transition**。拆分后 `(from, action)` 全唯一，且**每条都保留了原意图**
（同一个 action 仍可从所有原源态抵达）。生成产物已验证 11 条全部落进 Laravel 的
`match ($locked->status . ':' . $action)` 分支（`ProcurementOrderController::transition`）。

---

## 3. `bigInteger` 的落法与理由

### 结论：**既不落 `integer` 也不落 `decimal`——整个字段删除**

这不是第三个选项的偏好，是一个**实测发现的硬约束**：

**证据 1（决定性）**：若按`integer` 声明 `id` 字段，产出的 migration 出现**重复列**：

```php
$table->id();                      // Lower 无条件注入（lower.go:248）
$table->integer('id')->nullable(); // 我声明的字段
```

**证据 2**：BIR 的 surrogate 主键是 Lower 的**无条件行为**，不由作者声明
（`internal/pass/lower.go:248`）：
```go
t.Columns = append(t.Columns, tir.Column{Name: "id", Type: "id", Nullable: false, Field: "id", ...})
```
同一行在 `buildResource`（`:308`）再出现一次，所以 `resources[].fields` 也有 `id`。
渲染为 Laravel `$table->id()` = `BIGINT UNSIGNED AUTO_INCREMENT`。

**证据 3**：**全仓 38 个 `business.ir.yaml` 无一声明 `id` 字段**（实测遍历确认）。
声明 `id` 是违反既有约定的。

**因此业务语义的正确落点是**：原样例的 `id: bigInteger + key + autoIncrement` 描述的
就是 BIR 隐式 surrogate 主键本身。`bigInteger` 的语义（64 位整型自增主键）**已由
Lower 隐式列完整承载**，`key` / `autoIncrement` 也随之由渲染器承担。作者不需要写、
写了反而重复。**信息无损，coverage 无损。**

### 若必须在 `integer` / `decimal` 间选（假设主键可声明）

会选 **`integer`**，理由是业务语义而非偏好：

- `bigInteger` 是**计数/标识**语义——整数量、无小数位。`integer` 恰好是「无标度整数」。
- `decimal` 按 RFC-0015 是「带精度的数值基座」，缺省 `scale: 2`，Lower 展开为
  `decimal(19, scale)`。给一个主键标 2 位小数是**语义错误**：主键没有小数部分，
  且 `FieldScale` 的缺省 2 会静默改变物理列形态。
- 交叉验证：`internal/pattern/crud_behaviors.go:107` 校验乐观锁字段类型时，
  `integer` 与 `bigint`/`bigInteger` 并列视为同一族，而 `decimal` 不在其中——
  仓库自身也把「宽整数」归入 integer 族。

**但本样例不落任何一个**，因为落任何一个都会产出重复列（证据 1）。

---

## 4. golden 的生成方式与 diff 归因

### 目录结构（沿用 `crud-search` / `quote-to-cash` 既有惯例）

```
conformance/level-2/lifecycle/
├── input/business.ir.yaml          ← 原 business.ir.yaml 迁到这里（git mv 语义）
├── expected/
│   ├── business.ir.normalized.yaml90 行
│   ├── capability.ir.yaml          114 行
│   ├── backend.ir.yaml             239 行
│   ├── frontend.ir.yaml            271 行
│   └── diagnostics.json            1 行（`[]`）
├── manifest.yaml
└── acceptance/TestLifecycle.php    ← 未动（见 §7）
```

原文件从 `lifecycle/business.ir.yaml` 移到 `lifecycle/input/business.ir.yaml`，
因为 `runEndpointIdentityKeyGolden`（`runner.go:240-258`）读的是 `<case>/input`，
且 `manifest.yaml` 原本就声明 `manifest: business.ir.yaml` → 现改为 `input/business.ir.yaml`
（见 §5）。旧路径若保留会成为**第二个** `business.ir.yaml`，被
`TestPositiveSamplesValidate` 的 `WalkDir` 重复收集（`schema_consistency_test.go:62-80`）。

### 产出哪几个 golden：`crud-search` 的先例**不适用**，故产出全套 5 个

`runEndpointIdentityKeyGolden` 只断言 CapIR，注释给的理由是
「`search` 的 6 个 action 未在 `templates/laravel/overlays/registry.yaml` 注册，
Lower/Render 硬失败，加backend/frontend golden 等于把缺口编码成期望行为」。

**本 case 不受此约束**：`crud` + `lifecycle` 全部已注册，完整 chain 跑通
（`scc compile` 成功产出 backend/frontend 树）。故按 `quote-to-cash` 的惯例产出**全套**，
并断言 5 个文件。这是**更强的**保护，不是更弱的。

### diff 归因（README §4.6「golden 不直接全量刷新」）

本case 的 `expected/` 目录**此前不存在**（probe 报告 §4：manifest 声明了
`expected: expected/` 但目录缺失），所以**没有旧 golden 可diff**。
归因因此采取**「从零生成 + 逐项突变验证」**的方式：每一段 golden 内容都必须能被
本次重写的某一行input 单独触发变化，否则就是无归因的死内容。

**归因映射表**（每条 golden 段→ 触发的 input 行）：

| golden 段 | 由哪行 input 决定 |
|---|---|
| `capability.entities[].lifecycle.transitions`（11 条） | `params.transitions` 逐条 |
| `capability...lifecycle.terminal_state/terminal_states` | `params.terminal` |
| `capability...lifecycle.states` / `initial` | `params.states` / `params.initial` |
| `capability...endpoints/apis/menus/pages` | `patterns: [crud]` + `list_columns`/`form_fields` |
| `backend.schema.tables[].columns[].total_amount*` | `type: money, currency: CNY, scale: 2` |
| `backend.endpoints[].lifecycle` | 同CapIR |
| `frontend.pages[].fields[].currency/scale/keys` | 同上 |
| `frontend.pages[].fields[].status.readonly: true` | `lifecycle` 存在（状态只能经transition 改） |
| `business.ir.normalized.yaml` 全文 | 全部 input（规范化后） |

### 突变测试（证明 golden 非空转）

每个突变都在 `/tmp` 副本上做，仓库零改动。**5 组突变全部被至少一个 golden 抓到**：

| 突变 | 结果 |
|---|---|
| **A.** 删`escalate` transition | **CAUGHT** — capability + backend + frontend 三份全抓 |
| **B.** 删 `terminal:` 整行 | **CAUGHT** — capability + normalized 抓；**backend/frontend MISSED**（见 §7 发现 1） |
| **C.** `currency: CNY` → `USD` | **CAUGHT** — normalized + backend + frontend 抓；capability MISSED（CapIR 不投影字段类型） |
| **D.** 删一个状态（同步改 enum 与 states） | **编译即失败** `PAT-003`（迁出端点失效）——更早被拦 |
| **E.** 给 `approve` 加 `guard` | **编译即失败** `PAT-INV-002: interaction lifecycle.guard-approve targets undefined action approve` |

A与 B 的具体 diff 已逐行核对，例如 B：

```
107a108,112
>         terminal_state: true
>         terminal_states:
>             - received
>             - rejected
>             - cancelled
```

**结论：5 组突变全部有检出，无一段 golden 是无归因死内容。**

---

## 5. manifest.yaml / COVERAGE.md 同步

### `conformance/level-2/lifecycle/manifest.yaml`

原文件的 `version: "0.2.0-skeleton"` 是全仓孤例（probe §2）。重写为
`version: "0.3.0-rc.1"`（与 `conformance.yaml` 的 `spec_version`一致）。
`build.expected: expected/` 的声明**现在才首次与实际一致**（目录此前不存在）。
`build.manifest` 由 `business.ir.yaml` 改为 `input/business.ir.yaml` 以匹配新路径。

同时把原manifest 缺失的 case 元数据补齐为 `quote-to-cash` 的形状
（`level` / `case` / `spec_version` / `status: executable` / `profile`），
并把 5 个 test id 逐条对应到实际保护的不变量。`gate` 在原 `L2-STATE-G1` 之外
补 `L2-LIFE-001`——原 manifest 的 `gate` 引用了一个**在 COVERAGE.md 中不存在**的
gate 名（`L2-STATE-G1` 全文无此串），而 COVERAGE.md 里 lifecycle 那一行恰恰叫
`L2-LIFE-001`。两个都保留，不删原有的。

### `conformance/level-2/COVERAGE.md`

`L2-LIFE-001` 行原文：

```
| `L2-LIFE-001` | Lifecycle validation and projection | lifecycle goldens; invalid/duplicate transition cases |
```

**问题**：它声称由 "lifecycle goldens" 覆盖，而全仓**无任何 lifecycle golden**
（probe §4 已证）。本次补上后改为指向具体路径与检查名：

```
| `L2-LIFE-001` | Lifecycle validation and projection | `conformance/level-2/lifecycle` goldens
(normalized / CapIR / backend / frontend / diagnostics) via the `level2.lifecycle` check,
plus `quote-to-cash` lifecycle goldens and the invalid/duplicate-transition negative cases |
```

### `internal/conformance/runner.go`

在 `runLevel2()` 末尾 `runEndpointIdentityKeyGolden` 之后追加 `runLifecycleGolden`，
新增 `recordPass("level2.lifecycle")`。函数体沿用既有四步惯例
（`compile.Normalize` / `compile.Check` / `compile.LowerOnly` /
`compareDiagnosticsFile`），照抄 `runEndpointIdentityKeyGolden` 的诊断断言写法
（`len(checked.Diagnostics) != 0` 即失败）。

`gofmt -l internal/conformance/runner.go` → 无输出（仅对我改过的这个文件跑）。

---

## 6. 检查数改前改后

| 位置 | 改前 | 改后 |
|---|---|---|
| `internal/conformance/runner_test.go:40` `TestLevel2CumulativeSuite` | `43` | **`44`** |
| `internal/conformance/runner_test.go:56` `TestPresentationExtensionSuite` | `61` | **`62`** |

第二处的期望值消息文本也同步改了（`"expected 43 core + 18 extension checks"`
→ `"expected 44 core + 18 extension checks"`）——`61 = 43 + 18`，新增 1 项后
`62 = 44 + 18`。**两处都改了**（任务书要求核对，此处确认**确实需要改**）。
`TestLevel1Suite` 的 `25` 不受影响（Level 1 不含 Level 2 检查）。

---

## 7. 硬闸门结果

```
$ go build -o /tmp/scc-lc ./cmd/scc# OK
$ /tmp/scc-lc conformance
conformant: BM Spec 0.3.0-rc.1 Level 2
  checks: 44
  ✓ ...（43 项原有全绿）
  ✓ level2.endpoint_identity_key
  ✓ level2.lifecycle                              ← 新增
EXIT=0

$ go test ./...
ok  github.com/Alan/SoftwareCompiler/cmd/scc
ok  github.com/Alan/SoftwareCompiler/internal/bir              ← 修复前 FAIL
ok  github.com/Alan/SoftwareCompiler/internal/compile
ok  github.com/Alan/SoftwareCompiler/internal/conformance
ok  ...（共 14 个包 ok + 5 个 no-test-files，0 处 FAIL）
```

✅ **`go test ./...` 从 1 处失败降到 0 处失败。** 这是本任务的核心价值。
✅ conformance **44/44，exit 0**。
✅ **未放宽任何断言**：新增的 5 组突变测试证明新 golden 会真实失败。

---

## 8. 发现（范围外，仅记录）

### 发现 1：`terminal` / `terminal_states` **不进入 Backend IR 与 Frontend IR**（真实投影缺口）

突变测试 B 的实测：删掉 `params.terminal` 后，`capability.ir.yaml` 与
`business.ir.normalized.yaml` golden 报错，但 `backend.ir.yaml` 与
`frontend.ir.yaml` **逐字节不变**。

追源码确认：`capir.Lifecycle.TerminalState` / `TerminalStates`
（`internal/capir/types.go:386-387`）在 Lower 阶段**无任何读取点**
（`TerminalState` 全仓命中只有 `capir/types.go` 定义处与 `pattern/lifecycle.go:131-132`
的写入处，`internal/pass/` 下零命中）。而
`internal/pattern/lifecycle.go:136-138` 的注释明确写着
「when terminal states are declared, project a constraint that update/delete on the host
are denied in terminal states」——**这段注释描述的投影尚未实现**（其下只有一句
「This is an interaction rule — rendered by the Target as guards」，无代码）。

**影响**：`terminal` 目前是**只声明不生效**的。业务侧写了 `terminal: [received,
rejected, cancelled]` 以为终态会被拒绝 update/delete，实际生成物里没有任何
终态护栏。`COVERAGE.md` 的 `L2-LIFE-001` 声称覆盖
"Lifecycle validation and projection」，但 projection 侧对终态是空的。

**建议**（**不在本任务范围**，未实施）：或在 Lower 补终态约束的投影，
或在 spec/COVERAGE 中把该承诺降级为「validation only」。现状是文档承诺 > 实现。

### 发现 2：`metadata.brief` 的信息只能进注释

BIR 没有 entity 级的自由文本描述字段（`bir.Entity` 只有 `label`，且 `label` 是
必填的 UI 标签）。原样例的 `brief` 是一段**说明性**文字，与 UI 标签语义不同，
硬塞进 `label` 会污染前端菜单/页面标题（golden 里 `label: 采购订单` 会出现在
`menus[].title` 与 3 个 `pages[].label`）。故写入文件头注释。
**如需正式的 entity 描述能力，需 RFC。**

### 发现 3：声明 `id` 字段不会被拒，但会产出重复列

`bir.validateDiagnostics` **不检查**字段名与 Lower 注入的 surrogate `id` 冲突。
实测产出 `$table->id(); $table->integer('id')->nullable();` —— migration 在
MySQL 上会直接报错（`Duplicate column name 'id'`），但错误出现在**运行期**而非编译期。
全仓 38 个样例均未声明 `id`，故从未触发。

**建议**（未实施）：`validate.go` 加一条 KERN 级检查拒绝名为 `id` 的字段。
本任务已通过不声明该字段规避。

### 发现 4：`L2-STATE-G1` 是悬空 gate 名

原 `manifest.yaml` 的 `gate: [L2-STATE-G1]` 在 `spec/` 与 `COVERAGE.md` 全文无对应串
（`COVERAGE.md` 的 clause 是 `L2-LIFE-001`）。疑为外来方言的残留。
本次**保留**该 gate（不删他人声明，另补 `L2-LIFE-001`），仅记录。

### 发现 5：`acceptance/TestLifecycle.php` 期望的 API 与生成物不一致（既有状态，未改）

该 PHP 文件调用 `$order->submit()`、`$order->getAvailableStatuses()` 等**模型方法**，
而生成的 Laravel 侧是**控制器方法** `transition($model, string $action)`
+ 路由 `POST /procurement_orders/{id}/transitions/{action}`。**没有任何
`submit()` 之类的方法被生成**。该文件从未被任何 Go 代码或 CI 引用
（全仓 `TestLifecycle` 命中只有 `internal/pattern/lifecycle_test.go` 里无关的
同名前缀测试函数）。

按任务书「不删 `acceptance/`」的要求**原样保留**。它是一份** aspirational 的
验收意图声明**：其 13 个 test case 的语义（8 态枚举、11 条可达迁移、
`escalate` 分流、终态不可迁出）我已全部保留在新样例中，
所以这份 PHP 文件的**业务意图被 BIR 样例完整吸收**了——只是断言的调用形式
（模型方法 vs 控制器 transition 端点）与当前渲染器的输出不同。
若未来要让它可执行，需渲染器生成 per-action 模型方法，那是一道独立的渲染器任务。

---

## 9. 未完成项

- **发现 1 的修复**（`terminal` → Backend/Frontend投影）**未做**：需改
  `internal/pass/lower.go`，任务书明令禁止改编译器代码。已记录为真实缺口。
- **发现 3 的修复**（拒绝 `id` 字段名）**未做**：同上，需改 `internal/bir/validate.go`。
- **`acceptance/TestLifecycle.php` 未改**：见发现 5，按任务书要求保留。
- **未改 `docs/planning/integrate-sc-mini/` 下的计划文档**：按任务书要求，
  由主 agent 统一维护。本报告是该目录下我唯一的产出。

---

## 10. 自评：实测 vs 推断

### 实测得出（可复现）

| 结论 | 手段 |
|---|---|
| 声明 `id` 字段产出重复列（migration 级） | **命令** 编译后 `cat` migration，见 §3 证据 1 |
| 全仓 38 个样例无一声明 `id` | **命令** 遍历全部 `business.ir.yaml` + `grep -q 'name: id'`，零命中 |
| Lower 无条件注入 surrogate `id` | **Read** `internal/pass/lower.go:248, 308`（源码直读） |
| `money` 要求 version 0.3 | **Read** `internal/bir/field_types.go:89-93` |
| `(from, action)` 重复判定逻辑 | **Read** `internal/pattern/lifecycle.go:76-121` |
| `terminal` 在 Lower 零读取点 | **Grep 工具** `TerminalState` 全仓 → 仅定义处 + 写入处 + 测试；`internal/pass/` 零命中 |
| 5 个 golden 均可确定性重现 | **命令** 二次编译后 `diff -q` 五个文件 → 全 IDENTICAL |
| 5 组突变全部被检出 | **命令** 突变测试，见 §4 表 |
| 11 条 transition 全部落到控制器 `match` 分支 | **命令** `sed -n` 生成物 `ProcurementOrderController::transition` |
| `go test ./...` 0 失败 | **命令** 见 §7 |
| conformance 44/44 exit 0 | **命令** 见 §7 |
| `go test ./...` 修复前唯一失败是本样例 | **命令** probe 报告 §5 实验 0 + 本次修复后转绿 |

### 推断（非直接实测）

- 「`resources` 是作者把 Backend IR 的下游产物误写进上游输入」——沿用 probe 报告的推断，
  本任务未重新验证（不属本任务范围）。
- 「原样例的 `escalate` 是刻意的业务分流而非冗余」——依据是
  `acceptance/TestLifecycle.php:97-107` 有一个**专门命名为
  `test_escalate_same_as_approve`** 的 test case 断言它成立。**推断**：该 PHP 文件与
  yaml 同批提交（probe §4），故可信；但**未实测**（该 PHP 从未运行过，见发现 5）。

### 遇到的工具问题

- `Bash` 在 zsh 下对 `--include=*.yaml` 等 glob 报 `no matches found`（zsh 默认
  nomatch行为，与 bash 不同）→ 改用 Grep 工具的 `glob` 参数达成同一目的。
  凡结论依赖此类检索的，均已用第二手段（Read 或 Grep 工具）复验。