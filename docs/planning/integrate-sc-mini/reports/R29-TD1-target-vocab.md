# R29 — T-D1：target 词汇表 + 闭集注册（`v2.field_type.temporal`）

| Field | Value |
|-------|-------|
| **批次** | T-D1（RFC-0023 实现批之二） |
| **仓库** | `integrate/sc-mini`，起始 HEAD `42a7fd6` |
| **范围** | `templates/*/target.v2.yaml` 的词汇表 + `internal/conformance/closedset_v2_test.go` 的闭集注册 |
| **上游** | T-B（`9f2a6fe`）落 BIR 侧；RFC-0023 §7 errata 把闭集注册移交本批 |
| **未提交** | 改动全部留在工作区，未 `git add` / `git commit` |

> 证据纪律：每个 `文件:行号` 都是本次亲自打开确认过的；静态阅读支持的结论标为「倾向/推断」，不写成绝对断言。

## §0 交付状态速览（先读这一段）

| 停止条件 | 状态 |
|---|---|
| ① 目标词汇表按 RFC 依据加齐 | ✅ 5 个 target 完成（§1/§2） |
| ② 闭集注册落地且**能变红** | ✅ 注册落地；**证伪性已实测**（补齐即绿、删一处即红，双向；§3.3） |
| ③ `go test ./...` 全绿 | ✅ **全绿**（`ALL_GREEN`；含 T-C 3 个新测试、T-D2 的 registry 改动、本批 2 个闭集测试） |
| ④ 单跑/裸跑数字记录 | ✅ 109 / 50（改前＝改后，均不带 `--level`；§4） |
| ⑤ 报告完成 | ✅ 本文件 |

**一句话**：5 个 v2 target 词汇 ＋ 3 个后端的 `columns` fragment 已齐，闭集 `v2.field_type.temporal` 已注册且**被证明可证伪**，`go test ./...` 全绿，基线 109/50 未变。
中途唯一的阻塞是 `templates/<backend>.v2/overlays/**` 的**归属空档**（两份禁改域在交集上互相矛盾，见 §6 第 7 条）；lead 于收尾时**授权本批落地**该 fragment（选项 2），已按 RFC-0023 D4 完成。

---

## §1 填表（任务 1）——改前逐 target × 逐表的键集合

实测手段：`grep`/读文件逐张表数键。改前（HEAD + 本批改动之前）：

| target | `language.types` | `storage.column_types` | `action.cel_types` | `overlays/registry.yaml` |
|---|---|---|---|---|
| `templates/gin.v2` | 12 键（id/string/enum/reference/integer/boolean/principal/timestamp/decimal/money/quantity/bigint），**无 date/datetime** | 12 键，**无 date/datetime** | 12 键，**无 date/datetime** | 有，`columns` 12 键 |
| `templates/laravel.v2` | 12 键，**无 date/datetime** | 10 键（**无 money/quantity**），**无 date/datetime** | 12 键，**无 date/datetime** | 有，`columns` 10 键 |
| `templates/laravel-cap.v2` | 12 键（同 laravel.v2），**无 date/datetime** | 10 键，**无 date/datetime** | 12 键，**无 date/datetime** | 有，`columns` 10 键 |
| `templates/vue.v2` | 10 键（string/enum/reference/integer/boolean/decimal/money/quantity/address/principal），**无 date/datetime**（**连 id/timestamp/bigint 也没有**） | ⛔ **无此表** | ⛔ **无此段** | 有，`widgets`/`field_init`/`field_setup`/`field_mount` 各 10 键 |
| `templates/vue-cap.v2` | 10 键，**无 date/datetime** | ⛔ **无此表** | ⛔ **无此段** | 有（四表同 vue.v2 形状） |

**哪些 target 的哪张表需要加，哪些不需要，为什么：**

- **`language.types`：5 个 target 全部需要。** 两个前端（vue.v2 / vue-cap.v2）渲染 list 列与 form 字段时逐字段查 `TypeOf`（`internal/render/v2/context_frontend.go:557`、`:665`）；三个后端渲染 migration 时逐字段查 `TypeOf`（`internal/render/v2/context_fragments.go:20`）。缺一即 build failure。
- **`storage.column_types`：只有 3 个后端需要。** 前端 target 根本不声明 `storage:` 段（前端不产 migration），无表可加，也无需加。
- **`action.cel_types`：只有 3 个后端需要。** 前端 target 不声明 `action:` 段（前端不产 action gate view），无表可加。
- **`overlays/registry.yaml`：也是硬依赖（探针会真渲染），但它是独立于 target.v2.yaml 的另一层。** vue 四表由 T-D2 落地；后端 `columns` 由本批（经 lead 授权）落地。归属矛盾的经过见 §6 第 7 条。

> 一句话定范围：**「给三后端加两类型」不足以定范围** —— ① 两个前端各还差 `language.types` 两项；② 闭集探针还会真渲染 target，故 overlay fragment（后端 `columns` ＋ 前端四表）同为硬依赖，属**另一个域**（见 §3.2/§6 第 1、7 条）。

---

## §2 每处改动的 before/after 逐字 + `文件:行号`

以下行号均为**改后**工作区实测行号。

### 2.1 `templates/gin.v2/target.v2.yaml`

**`language.types`（`:61-62`）** — 在 `timestamp: string` 与 `decimal: int64` 之间插入：
```yaml
    date: string
    datetime: string
```

**`storage.column_types`（`:93-94`）** — 在 `timestamp: TEXT` 与 `decimal: INTEGER` 之间插入：
```yaml
    date: TEXT
    datetime: TEXT
```

**`action.cel_types`（`:210-211`）** — 在 `timestamp: string` 与 `decimal: int64` 之间插入：
```yaml
    date: string
    datetime: string
```
（三处均带本次所加注释，逐字见 `git diff`。）

### 2.2 `templates/laravel.v2/target.v2.yaml`

**`language.types`（`:53-54`）** — 在 `timestamp: datetime` 后插入：
```yaml
    date: date
    datetime: datetime
```

**`storage.column_types`（`:74-75`）** — 在 `timestamp: timestamp` 后插入：
```yaml
    date: DATE
    datetime: DATETIME
```

**`action.cel_types`（`:200-201`）** — 在 `timestamp: string` 后插入：
```yaml
    date: string
    datetime: string
```

### 2.3 `templates/laravel-cap.v2/target.v2.yaml`

同 laravel.v2：`language.types` `:60-61`（`date: date` / `datetime: datetime`）、`storage.column_types` `:81-82`（`date: DATE` / `datetime: DATETIME`）、`action.cel_types` `:192-193`（`date: string` / `datetime: string`）。

### 2.4 `templates/vue.v2/target.v2.yaml`

**`language.types`（`:55-56`）** — 在 `principal: string` 后插入：
```yaml
    date: string
    datetime: string
```
（无 `storage:` / `action:` 段，故只此一处。）

### 2.5 `templates/vue-cap.v2/target.v2.yaml`

**`language.types`（`:69-70`）** — 同上。无 `storage:` / `action:` 段。

### 2.6 `internal/render/v2/target.go`（任务 5，纯注释）

**Before（`:146-150`）：**
```go
	// CelTypes maps a declared IR type to the scalar the gate coerces a CEL
	// variable of that type to. Validated at load time against
	// Language.Types in both directions (see LoadTarget): a declared type
	// with no coercion spelling would reach the expression untyped, and a
	// spelling no declared type reaches would change no product.
```

**After（`:146-153`）：**
```go
	// CelTypes maps a declared IR type to the scalar the gate coerces a CEL
	// variable of that type to. LoadTarget checks one direction: a coercion
	// spelling no declared type reaches would change no product, so it fails
	// the load. The other direction — a declared type with no coercion — is a
	// use-time failure instead (CelScalar), because requiring a coercion for
	// every declared type at load would make a target that renders no action
	// gate (every frontend target) declare backend vocabulary it can never
	// consume.
```

### 2.7 `internal/conformance/closedset_v2_test.go`（任务 4）

在 `TestV2ValidationConstraintKindClosedSet` 之后、`TestV2RelationStrengthClosedSet` 之前，新增两个测试函数：
- `TestV2FieldTypeTemporalClosedSet`（`:199-229`）——注册 `v2.field_type.temporal`，值 `{date, datetime}`，探针打在 `/entities/1/fields/1/type`（`Item.probe`，crud action 可达面），base 版本抬到 `0.5`。
- `TestV2FieldTypeTemporalRejectsOutOfSetValue`（`:231-254`）——负半：`timestamptz` 必须在 BIR 校验期被拒。

### 2.8 后端 `columns` fragment（**经 lead 授权**，见 §6 第 7 条）

为三个后端 target 各补 `columns.date`/`columns.datetime` 注册与片段文件（RFC-0023 §11 D4）：

| 文件 | 内容 |
|---|---|
| `templates/laravel.v2/overlays/registry.yaml`（`columns` 段） | 加 `date: columns/date.php.jet`、`datetime: columns/datetime.php.jet` |
| `templates/laravel.v2/overlays/columns/date.php.jet`（新） | `            $table->date('{{ .Name }}'){{ if .Nullable }}->nullable(){{ end }};` |
| `templates/laravel.v2/overlays/columns/datetime.php.jet`（新） | `            $table->dateTime('{{ .Name }}'){{ if .Nullable }}->nullable(){{ end }};` |
| `templates/laravel-cap.v2/overlays/registry.yaml` ＋ 两个同名片段（新） | 同 laravel.v2（cap 变体与 laravel.v2 的 columns 段改前逐字节相同） |
| `templates/gin.v2/overlays/registry.yaml`（`columns` 段） | 加 `date: columns/date.jet`、`datetime: columns/datetime.jet`（带注释） |
| `templates/gin.v2/overlays/columns/date.jet` / `datetime.jet`（新） | gin 自己的范式（**非** PHP）：`,\n  {{ .Name }} TEXT{{ if .Nullable }}{{ else }} NOT NULL{{ end }}`，与既有 `columns/timestamp.jet` 逐字节相同 |

> **gin 形态差异（按要求先核后动）**：gin 是 Go/SQLite target，其 `columns/*.jet` 不是 PHP 的 `$table->...()`，而是「逗号＋两空格＋列定义」的 SQL 片段（见 `templates/gin.v2/overlays/columns/string.jet`、`timestamp.jet`）。因 SQLite 侧 `date`/`datetime` 与 `timestamp` 同为 `TEXT`（D4），两个新片段与 `timestamp.jet` 逐字节一致；沿用 gin 既有「同类各留独立文件」的 `timestamp.jet` 先例（⛔ 未照抄 PHP 写法）。

### 2.9 注释口径修正（任务 5）

- `templates/laravel.v2/target.v2.yaml:176-182`：把「LoadTarget rejects a cel_types table ... in both directions」改为与实现一致（只单向 load 校验；反向是 use-time `CelScalar` 失败）。
- `templates/laravel-cap.v2/target.v2.yaml:170-176`：同。
- `internal/render/v2/target.go:146-153`：同（任务书只点名 yaml，但同一处错误也在此 Go doc，一并改；见 §6 第 3 条）。**纯注释口径修正，未改任何校验行为。**
- `templates/gin.v2/target.v2.yaml` 的 action 注释**无**该过度声称，未动。

---

## §3 🔴 闸门活性证明（任务 4）

> **结论：闸门是活的（可证伪）——已在非侵入的 `/tmp` 模板副本上实测「补齐即绿 / 删一处即红」两个方向。**
> **仓库级正例现已转绿**：探针另需后端 `columns` fragment（最初落在禁改域，经 lead 授权后由本批落地）。过程见 §3.2/§3.4。

### 3.1 注册项落地的第一道卡点（已由本批移除）

T-B 报的失败（RFC-0023 §7 errata、R28 报告 §5）是：
```
closed set "v2.field_type.temporal": value date: action Item.create field probe:
  target laravel declares no action.cel_types entry for "date"
```
根因 `internal/render/v2/target.go:529-531` `CelScalar`：v2 管线对每个经 action 可达的字段要求 target 声明 coercion。本批给三个后端补 `action.cel_types` 后，该失败消失。

### 3.2 🔴 第二/第三道卡点（实测发现，任务书未覆盖）

移除 `cel_types` 卡点后，探针报的下一个失败**不在 target.v2.yaml**，而在 **overlay fragment**（T-D2 禁改域）：
```
closed set "v2.field_type.temporal": value date: entity Item: field probe:
  overlays/registry.yaml: columns.date is not registered;
  add a columns.date entry (registered: bigint, boolean, decimal, enum, id,
  integer, principal, reference, string, timestamp)
```
用 `/tmp` 的 templates 副本（非侵入，已删除）逐层补齐后，实测得**完整依赖链**：

1. 只补后端 `columns.date/datetime` ⇒ 下一个失败：
   ```
   closed set "v2.field_type.temporal": value date: v2 vue-tdesign render:
     page /items/create: field probe: overlays/registry.yaml: widgets.date is not registered;
     add a widgets.date entry (registered: address, boolean, decimal, enum, integer,
     money, principal, quantity, reference, string)
   ```
2. 后端 `columns` ＋ 前端四表（`widgets`/`field_init`/`field_setup`/`field_mount`）× {date,datetime} ⇒ **`DIAG result: <nil>`（转绿）**。

⇒ 必要性：后端 columns（2 条）＋ 前端四表（4 表 × 2 值）；充分性：补上这 6 处即可。
原因：`conformance.compileForCoverage` 固定 `BackendTarget=laravel` ＋ `FrontendTarget=vue-tdesign`（`internal/conformance/runner.go:986-996`），两个 target 都真渲染；后端先渲染（`internal/compile/compile.go:464` 早于 `:469`），故前端依赖被后端错误遮蔽。

### 3.3 证伪实验（在 `/tmp` 模板副本上，实测；非侵入）

构造两个 `/tmp` 模板树：
- `/tmp/td1b` = **当前仓库 templates 的完整副本** ＋ 一个后端 `columns.date/datetime` fragment（我按 RFC-0023 D4 在 `/tmp` 里补的，形状与 §3.2 要求给 T-D2 的一致）；
- `/tmp/td1b-garbage` = `/tmp/td1b` 但删掉 `laravel.v2/target.v2.yaml` `action.cel_types` 的 `date` 臂；
- `/tmp/td1b-garbage2` = `/tmp/td1b` 但删掉 `laravel.v2/target.v2.yaml` `language.types` 的 `date` 臂。

用同一套闭集定义跑 `CheckV2ClosedSetCoverage`，实测输出（逐字）：

```
COMPLETE set (backend fragment + frontend four tables): GREEN (<nil>)

GARBAGE (cel_types.date removed): RED —
  closed set "v2.field_type.temporal": value date: action Item.create field probe:
  target laravel declares no action.cel_types entry for "date"

GARBAGE (language.types.date removed): RED —
  closed set "v2.field_type.temporal": base sample: /tmp/td1b-garbage2/laravel.v2/target.v2.yaml:
  action.cel_types spells "date", which language.types does not declare
  (a coercion no declared type reaches changes no product)
```

**这两个反例同时是「cel_types 校验是单向」的实测证据**（把 §6.3 的静态判断升级为实测）：
- 删 `language.types.date`（cel_types 仍有）⇒ **load 期**报错（`cel_types spells "date", which language.types does not declare`）——即 `cel_types ⊆ language.types` 这条方向被 load 拦。
- 删 `cel_types.date`（language.types 仍有）⇒ **用期**报错（`action Item.create field probe: target laravel declares no action.cel_types entry`）——反方向不拦 load，走 `CelScalar`。

**第三个反例（授权落地前的真实仓库状态）**：缺 `overlays/registry.yaml` 的 `columns.date`（后端 fragment）⇒ 探针红（§3.2 第 1 条的失败原文）。这正是本批一度停在「差 3 行」时的仓库状态；该 fragment 落地后转绿（§3.4）。

### 3.4 仓库级状态（**已转绿**）

- `/tmp` 上「完整集 ⇒ 绿」已实测（§3.3）。
- 仓库内缺口（后端 `columns` fragment）经 lead 授权后**已落地**（§2.8）；随后实跑：
  - `go test ./internal/conformance/ -run TestV2FieldTypeTemporal -count=1` ⇒ 两条 **PASS**；
  - `go test ./...` ⇒ **ALL_GREEN**（无 FAIL）。
- T-D2 的前端部分（`vue.v2` / `vue-cap.v2` 四表 + `fields/date`、`fields/datetime` 四件套）已落地（实读确认，本批未触碰）。

### 3.5 落地记录

本批落地的后端片段内容与 §3.3 的 `/tmp/td1b` 副本**逐字相同**（`date.php.jet` / `datetime.php.jet` 即那两段），落地后探针由红转绿——即 §3.3 的「完整集 ⇒ GREEN」在**真实仓库**上复现。逐字内容见 §2.8。

> ⚠️ **触发条件**：这三处最初落地在**禁改域**（任务书写属 T-D2），未获授权前本批**未动**；lead 裁决「边界矛盾是派发失误」并授权后才落地。归属矛盾的归因见 §6 第 7 条。

---

## §4 基线三要素 + 取样全集

**口径（三要素）：**

| 项 | 值 |
|---|---|
| 单跑 | `/tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension analytics.x6` ⇒ **T0 109 passed / 0 skipped** |
| 裸跑 | `/tmp/scc-regress/integrate-sc-mini-501/scc conformance` ⇒ **T0 50 passed / 0 skipped** |
| 是否带 `--level` | **均不带** |

- 二进制：本批自行 `go build -o /tmp/scc-regress/integrate-sc-mini-501/scc ./cmd/scc`（改前改后各构建一次；未用仓库根陈旧 `./scc`）。
- **改前 = 改后 = 109 / 50**，数字未变。原因：语料中 `type: date|datetime` 声明数为 **0**，词汇表新增项对既有产物零影响。
- 取样全集：单跑只含 `analytics.x6` 一个扩展；裸跑枚举 `conformance/` 下全部默认语料（CLI 逐例打印 `✓ <case>`）。未使用 `scripts/regress.sh conformance`（其硬编码 `--level all`，非本基线）。

`go test ./...`（实测）：**最终全绿**（`ALL_GREEN`）。中间一度只有本批两个 temporal 闭集测试红，红因是后端 `columns` fragment 尚未落地（§3.4）——即「未绿 = 单一外部依赖，不是本批产物缺陷」；该依赖闭合后全绿。

---

## §5 我改了什么、我**没**改什么

**改了：**
1. `templates/{gin.v2,laravel.v2,laravel-cap.v2}/target.v2.yaml`：`language.types`＋`storage.column_types`＋`action.cel_types` 各加 `date`/`datetime`。
2. `templates/{vue.v2,vue-cap.v2}/target.v2.yaml`：`language.types` 加 `date`/`datetime`。
3. `internal/conformance/closedset_v2_test.go`：新增 `v2.field_type.temporal` 正/负两个测试。
4. 注释口径修正：`templates/laravel.v2/target.v2.yaml`、`templates/laravel-cap.v2/target.v2.yaml`、`internal/render/v2/target.go`（**纯注释**）。
5. **（经 lead 授权，§6 第 7 条）** 三个后端 target 的 `overlays/registry.yaml` 的 `columns` 段 + 6 个新 `columns/{date,datetime}.*` 片段文件（§2.8）。

**没改（显式列出 + 原因）：**
- `internal/bir/**`、`internal/pass/**`、`internal/lower/**`、`internal/render/pipeline/**` —— 禁改域 / T-C。
- `templates/vue.v2/overlays/**`、`templates/vue-cap.v2/overlays/**` —— **T-D2 已交付**（四表 + `fields/date`、`fields/datetime` 四件套）；lead 明确要求本批**不碰**，避免覆盖。
- `templates/{laravel,laravel-cap,vue,vue-cap}/**`（**v1 target**）—— lead 裁决**不在本批范围**（§7 第 2 条）。
- `duration` / `link_days` / `per` / `compare`：owner 已裁「全部另批」。
- RFC-0023 §6.7 requirement 1 的「BIR 值域拒绝」：T-B 已报无 BIR 基底，非本批。
- 未 `git add` / `git commit`。

---

## §6 与任务书不符的发现

1. **🔴 任务书 §2.1 的结论不完整（本批第 2 处阻塞发现）。** 原文：「当前 `date` 字段一旦进入 v2 管线就会炸」的根因只有 `action.cel_types`。**实测**：`cel_types` 只是第一道闸；其后还有**两道 overlay 闸**——
   - 后端 `overlays/registry.yaml` 的 `columns.date`／`datetime`（渲染 migration 时经 `buildColumnsBody`，`internal/render/v2/context_fragments.go:34`）；
   - 前端 `overlays/registry.yaml` 的四张 widget 表 `widgets`/`field_init`/`field_setup`/`field_mount`（渲染 form 字段时逐个 resolve，`internal/render/v2/context_frontend.go:668-672`）。

   **为什么后端/前端都是硬依赖**：闭集探针走 `conformance.CheckV2ClosedSetCoverage → compileForCoverage`，后者**固定** `BackendTarget=laravel` ＋ `FrontendTarget=vue-tdesign`（`internal/conformance/runner.go:986-996`），**两个 target 都真渲染**（`internal/compile/compile.go:464` 与 `:469`）；后端先渲染，故前端依赖被后端错误**遮蔽**——只补后端时会看到前端红。⇒ 任务书把闭集注册整块交给 T-D1，但该探针实际跨 **T-D1 + T-D2** 两域（再加 T-B 已收的 BIR 侧）。本条对排期有直接影响。

2. **任务书的「给三后端加两类型」范围口径不足。** 两个前端 target 各还差 `language.types` 两项（前端不声明 `storage`/`action` 段，但渲染 list/form 时查 `TypeOf`）。RFC §6.5 T8 亦只提「3 个后端 target 的 `storage.column_types`」，未点出前端 `language.types` 也是必需；T9 提到前端四表但并列在「另一项」。

3. **同一处「双向」过度声称不止 yaml。** 任务书 §2.3 只点名 `templates/laravel.v2/target.v2.yaml:165-167`；实测同一错误还存在于 `templates/laravel-cap.v2/target.v2.yaml:158-159`（现 `:170-176`）与 **`internal/render/v2/target.go:146-151` 的 Go doc**（后者与同文件 `:411-421` 的实现说明**直接矛盾**）。我在任务书点名范围外也改了 Go doc（纯注释）——若 lead 认为越权可单独 revert。**「单向」这一事实已由 §3.3 的两个反例实测确认**，不再只是静态阅读。

4. **RFC §7 「闭集覆盖注册」的落点描述在 errata 后仍不完整。** RFC §7 正文把它列为 BIR batch 的工作，errata 更正为 T-D1；但实测它还牵涉 T-D2（overlays）。建议 RFC 再补一条 errata 或在本报告承接。

5. **`action.cel_types` 的取值 RFC 未给。** RFC 只裁了 `storage.column_types`（D4）与前端控件（T9），未裁 `cel_types` 标量。我按**实现证据**取 `string`（依据：PHP `CelEvaluator::coerceVars` 的强转臂只有 `int|bool|string`，见 §8）。gin 无 CEL 运行时消费这些值（gin 不服务 action endpoint），其 `cel_types` 是「Go 术语的标量声明」，取 `string` 与既有 `timestamp: string` 同族。

6. **`language.types` 的取值 RFC 亦无逐字裁决。** 这是「model cast」而非物理列类型（`internal/render/v2/target.go:117-123` 注释 + `:171-173` yaml 注释）。我按各 target 既有 `timestamp` 锚点推定：laravel `date`/`datetime`（Eloquent cast 名，与 `timestamp: datetime` 同族）、gin `string`（与 `timestamp: string` 同族）、vue `string`（R27c E3：PHP json 往返类型为 `string`）。**此推定无 RFC 逐字依据**，见 §7。

7. **🔴 边界划分的空档：两份禁改域在交集上互相矛盾（lead 已认领为其派发失误）。**

   **事实**：任务书给 T-D1 的禁改域写「`templates/*/overlays/**` 属 T-D2」；任务书给 T-D2 的禁改域又写「`templates/gin.v2/**` · `templates/laravel.v2/**` · `templates/laravel-cap.v2/**` 属 T-D1」（T-D2 据此在 `reports/R29-TD2-frontend-registry.md:365` 点名，并只交付前端两 target）。⇒ 二者在**交集** `templates/<backend>.v2/overlays/**` 上互相矛盾 ⇒ 该交集**无人认领**，双方都**正确地**按字面拒绝动它。本批因此一度停在「差 3 行」。

   **lead 归因（逐字，收尾时裁决）**：
   > 「边界矛盾是**我的派发失误**，不是你的越界。」
   > 「多批并行的**禁改域必须构成一个『划分』**，派发前必须交叉核对『所有可能被触及的文件』，确保没有任何交集同时落在两批的禁改域里。⛔ 不得把这个空档记成『agent 未完成』或『agent 越界』。」

   ⇒ 本报告**不**把它记成「agent 未完成」，而记成**派发层面的禁改域未构成划分**。lead 随后**授权本批落地**那三个后端 target 的 `columns` overlay（选项 2），本批据 RFC-0023 §11 D4 完成（§2.8），探针转绿。

   **另一条相关证据**：T-D2 独立用 `/tmp` 副本复现了同一依赖链（其报告 §5.3），结论一致——后端是最后一块。

---

## §7 未解决 / 需 owner 或 lead 裁决的开放项

1. ~~T-D1/T-D2 边界与落地顺序~~ —— **已裁决并闭合**：lead 授权本批落地三个后端 target 的 `columns` overlay（§6 第 7 条），已落地转绿。
2. **v1 target 未覆盖（lead 裁决，登记为 fail-closed 能力缺口）**：本批**不覆盖** `templates/laravel/**` · `templates/laravel-cap/**` · `templates/vue/**` · `templates/vue-cap/**`。三条理由：
   1. owner 裁的闭环是「**三 backend + 两前端**」＝ **5 个 v2 target**；
   2. v1 管线**已计划在 B 批删除**（T-C 报告引 `runner.go:964-968`）；
   3. 现语料**零** `date` 声明 ⇒ v1 的失败是 **fail-closed 且当前不可达**，**不是静默**。
   ⇒ 如实登记为「v1 未覆盖，属 fail-closed 能力缺口，随 v1 删除批次自然闭合」。
3. **`language.types` 取值缺 RFC 依据**（见 §6 第 6 条）：`date: date` / `datetime: datetime`（laravel）、`date/datetime: string`（gin/vue）是**推定**。是否需要 owner 补一句裁决或 RFC errata？
4. **`internal/render/v2/target.go` 的 Go doc 修正**：本批一并改了（纯注释）；§6 第 3 条已列明「注释口径修正，未改任何校验行为」。

---

## §8 证据边界

**实测（可复现）：**
- §1 改前键集合：逐文件 `grep`/读文件计数。
- §2 改动 before/after 与行号：`git diff` + 逐文件打开。
- §4 单跑/裸跑 109/50：自行 `go build` 后实跑（改前改后各一次，数字未变）。
- §3.2 依赖链与 `DIAG result: <nil>`：`/tmp` templates 副本上实跑（非侵入，副本已删）。
- §3.3 证伪实验（补齐即绿 / 删两处各变红）：`/tmp` 副本两条反例实跑。
- §3.4 **仓库级转绿**：`go test ./...` ⇒ `ALL_GREEN`（退出码 0）；`TestV2FieldTypeTemporal*` 两条 `PASS`。
- §3.1 的「`cel_types` 卡点」：T-B 转录（R28 报告 §5 / RFC §7 errata）与我复现的失败链一致。

**静态阅读（结论上限为「倾向/推断」）：**
- 「`language.types` = model cast、`action.cel_types` = CEL coercion」的语义分离：读 `internal/render/v2/target.go:117-152` 注释 + yaml 注释，非实测。
- PHP CEL 运行时强转臂只有 `int|bool|string`：读 `templates/laravel.v2/skeleton/app/Services/CelEvaluator.php:78-83` 与 `templates/laravel-cap.v2/.../CelEvaluator.php:78-83`；**未**用注入日期值验证运行期行为，故 `date/datetime → string` 的**运行期正确性**属推断，不属实测。
- gin 无 CEL 运行时消费 `cel_types`：读 gin target 无 action endpoint（`SCC_UNSUPPORTED` 声明）推得。
- `LoadTarget` 对 `cel_types` 只做单向校验：读 `internal/render/v2/target.go:426-431`（单向）＋ `:411-421`（明言反向不做 load 校验）＋ use-time `CelScalar`（`:529-531`）。**此条已由 §3.3 的两个反例升级为实测**（删 `language.types.date` ⇒ load 期报错；删 `cel_types.date` ⇒ 用期报错）。
- RFC-0023 §6.7 两条 MUST 的物理后果（破序/漏行）：来自 R27c 实测，本次未复测。
- **gin 的 `date`/`datetime` columns 片段**：其「模板存在性」由 `LoadRegistry` 在 `TestGinTargetVocabularyIsACoverageContract` 中校验（该测试实跑、绿），且内容与 `columns/timestamp.jet` 逐字节相同（静态比对）；但**未**实跑 gin 的 migration 产物（闭集探针只渲染 laravel ＋ vue-tdesign）。⇒ 「gin 上 date 字段能正确建列」属**推断**，不属本次实测。

**未测（明示）：**
- CEL 运行期对 date 字符串比较的端到端行为（RFC §12 U2，仍未测）。
- MySQL / SQLite / PHP 在本批产物上的实际执行（无运行环境，R27c 已先行）。
- v1 target（`templates/laravel|laravel-cap|vue|vue-cap/`）上的 date 行为（本批范围外，§7 第 2 条）。

---

## 附：本批产品文件清单（工作区，未提交）

```
# T-D1 自身域
 M internal/conformance/closedset_v2_test.go
 M internal/render/v2/target.go
 M templates/gin.v2/target.v2.yaml
 M templates/laravel.v2/target.v2.yaml
 M templates/laravel-cap.v2/target.v2.yaml
 M templates/vue.v2/target.v2.yaml
 M templates/vue-cap.v2/target.v2.yaml

# 经 lead 授权落地的后端 columns overlay（§6 第 7 条）
 M templates/laravel.v2/overlays/registry.yaml
 M templates/laravel-cap.v2/overlays/registry.yaml
 M templates/gin.v2/overlays/registry.yaml
?? templates/laravel.v2/overlays/columns/date.php.jet
?? templates/laravel.v2/overlays/columns/datetime.php.jet
?? templates/laravel-cap.v2/overlays/columns/date.php.jet
?? templates/laravel-cap.v2/overlays/columns/datetime.php.jet
?? templates/gin.v2/overlays/columns/date.jet
?? templates/gin.v2/overlays/columns/datetime.jet
```

> `templates/vue.v2/overlays/**` 与 `templates/vue-cap.v2/overlays/**` 的改动属 **T-D2**（四表 + `fields/date`、`fields/datetime`），不在上表内。
