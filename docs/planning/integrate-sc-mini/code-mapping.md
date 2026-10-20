# S2a 诊断码映射表

- **范围**：[`/Users/edo/Projects/sc-mini`](/Users/edo/Projects/sc-mini) `internal/diagnostics/diagnostics.go` 的全部 **233** 个诊断码
- **所有者**：本表由 S2a 维护，是 sc-mini 233 个码到父项目命名空间的**唯一映射**（`00-decisions.md` §11 第 8 条）
- **状态**：只写不实现。每一行在引入对应语义的任务里才落地；落地前码号已锁定，不得另选命名空间
- **状态真值**：`active`/`reserved` 的现行真值以 `internal/diagnostic/codes.go` 为准，语义纪律见 `spec/06` §5.3.2；本表不复制该节条文
- **核对命令**（必须用这一条，`[A-Z]+-[0-9]{3}` 会把 `PRES-WIRE-*` 截断而漏码）：

  ```bash
  grep -oE 'Code = "[^"]+"' internal/diagnostics/diagnostics.go | sort -u | wc -l   # => 233
  ```

## 1. 判定规则

每个码取以下三者之一，不允许留空：

| 处置 | 含义 |
|---|---|
| **映射** | 父项目侧有对应码号。可能是父项目**已有**的码（多个 sc-mini 码语义并入一个父项目码），也可能是本表**新分配**的码（新分配之间无碰撞，已校验） |
| **由构造保证，删除** | 父项目的闭集/类型系统使该条件**不可表达**，检查代码没有存在意义 |
| **暂不迁移** | 本轮不迁移，标注归属任务；该任务落地时按此表编号 |

**命名空间原则**（`ADR-0001` §11 D-code-4、`00-decisions.md` §10）：

1. 父项目命名空间是 `spec/06` §5.3.1 族登记表定义的闭集：`KERN / EXPR / PAT / CAP / ACT / PROC / PRES / PRES-PROJ / WIRE / I18N`（`WIRE` 另见 `ADR-0001` §15.1，`I18N` 另见 RFC-0007 §11.9）。本表不引入 `SCM`/`BIR`/`MET`/`REG`/`REL`/`SVC`/`SCP`/`WRN`/`REN`/`CST`/`IR` 前缀。
2. **`ACT-*` 不接收 sc-mini 的结构类码**（D-code-3）。sc-mini 的 `ACT-001..010` 全部落到 `CAP-*`；`ACT-*` 留给 Action Contract 的合并冲突。
3. **`WIRE-*` 保留 sc-mini 原编号**（§15.1），不改成 `PROJ-WIRE-*`。
4. **`MET-*` 全部落到 `PAT-RPT-*`**（父项目已有 `PAT-RPT-001/002/003`）。这是唯一映射，S4 RFC 引用并确认本表；变更须同步本表。
5. sc-mini `BIR-028`/`BIR-030`（V1 裁决的两层可见性）按父项目 `KERN-*` 字段属性段重新编号为 `KERN-013`/`KERN-014`。

## 2. 统计

| 处置 | 数量 |
|---|---|
| 映射 | 206 |
| 暂不迁移 | 25 |
| 由构造保证，删除 | 2 |
| **合计** | **233** |

其中 32 个落到父项目**已有**码（语义并入），174 个为**新分配**码（新分配之间零碰撞）。D-39 把 `BIR-033/034/035` 从「映射到未注册的 `KERN-023/024/025`」改为暂不迁移，故映射 214→211、暂不迁移 17→20、新分配 183→180；impl-21（STALE-KERN-TYPES-3）再把 `BIR-022/023/024/025/031/032` 六行改为暂不迁移，故映射 211→205、暂不迁移 20→26、新分配 180→174。impl-39（GAP-KERN-TYPES-4）将 `BIR-025` 改为映射既有 `KERN-002`，故映射 205→206、暂不迁移 26→25、新分配 174 不变。合计仍是 233。

⚠️ **上表只数 sc-mini 的 233 个码。** 父项目侧**新增号**不在表内，也不改这四个数字（206+25+2=233 是恒等式，且「新分配 174」是「映射 206」的子集）：§3.1 的 `KERN-017`、§3.2 的 `I18N-008..012`、§3.3 的 `PRES-070..073` 均为单列登记。

## 3. V1 裁决新增的两个码

`reports/S3-0-decisions.md` §3.3 裁决采用 sc-mini 的两层可见性模型（`write_only` / `sensitive`），沿用其三条配套规则。ADR §11 与 `00-decisions.md` §10 只登记了 `PRES-PROJ-005/006` 的预留，**未给这两个码分配号**，本表补齐：

| sc-mini 码 | 语义 | 父项目码 | 状态 |
|---|---|---|---|
| `BIR-028` | `write_only` 与 `sensitive` 互斥 | `KERN-013` | reserved |
| `BIR-030` | `sensitive` 字段却 `required`，写入路径永不满足 | `KERN-014` | reserved |

选 `KERN-013/014` 而非新建前缀的理由：BIR 字段属性校验在父项目由 kernel 承担（现有 `KERN-001..012` 全部是字段/实体属性），这两个条件与 `BIR-016`（类型越出闭集）同类。已在 `internal/diagnostic/codes.go` 以 `reserved` 登记。

## 3.1 S3a 收尾批新增的码

S3a-5 §4 第 3 条（[报告](reports/S3a-5.md)）要求已声明但未执行的强语义以有编号的「不支持」诊断呈现，不能只列 pending。sc-mini 无对应码（该机制为本项目新增），按新增登记：

| 父项目码 | 级别 | 含义 | 状态 |
|---|---|---|---|
| `KERN-017` | warning | 声明的能力参数指名一个 v2 管线不执行的运行时行为（审批冻结规则、field-security 存储加密、attachment 文件限制） | active |

判据（写在 `internal/lower/lower.go` 的 `DeclaredButUnexecuted`）：参数级强语义——作者声明了具体的运行时行为期望——区别于整 pattern pending（由 pending 列表登记）。触发面当前为 S3a-5 §4.3 点名的三族；其余参数级候选（notification 投递规则、sequence 掩码、snapshot 捕获、ledger 桶、webhook 投递）在探针锁定下按需扩展，不预留死号。

**STALE-KERN-TYPES-3 号位台账（impl-21，2026-10-19）**：§4.2 的 `BIR-022`/`023`/`024`/`025`/`031`/`032` 曾分别映射到 `KERN-017`~`KERN-022`。其中 `KERN-017` **已注册**，但语义是「capability 参数指向 v2 不执行的运行期行为」，与 `reveal_field` 无关；`KERN-018`/`019`/`020`/`021`/`022` **从未注册，显式声明为未占用**，不得因本表曾出现而视为已分配。六行已全部改为「暂不迁移」（`BIR-022` 为切断 silent 双义），本批不新增任何注册项。逐行理由见 §4.2。

**号位 drift 已归零（code-drift 批，2026-10-11）**：本表 §4.2 曾把 `BIR-013`/`BIR-021` 映射到 `KERN-015`/`KERN-016`，`§4.14` 曾把 `WRN-001`/`002`/`004`/`005`/`006`/`007` 映射到 `PAT-WARN-001`~`005` 与 `KERN-026`，而 `internal/diagnostic/codes.go` 从未注册其中任何一个号——「映射表有、码表无」的真 drift。**`PAT-WARN` 号族（001–005）经三手段复核确认只有这 5 个槽位，无第 6 条。** 逐条处置见 `reports/code-drift-resolution.md`，摘要：`BIR-021` 改指既有 `KERN-003`（语义已由 `internal/bir/validate.go` 表达，垃圾用例实测红在该码）；其余各条的前提在父项目被构造掉、被既有裁决消解、或作者面尚未落地，映射行改为「暂不迁移」并注明理由。**八个号位均未注册**，故两批均不新增任何注册项，§3.1 新增仍直接取 `KERN-017`。

## 3.2 S6b 阶段 A 新增的码（RFC-0007 §11.9）

新增前缀 `I18N-*`（§4.15 已随 S6b 引入），号位自 `I18N-008` 起——`I18N-001..007` 已由 §4.15 登记，未占用号位不抢占。

| 父项目码 | 级别 | 含义 | 出处 | 状态 |
|---|---|---|---|---|
| `I18N-008` | error | 字段级 `localized_string.locales` 含应用级 `locales:` 之外的 locale | RFC-0007 §11.3 / 契约 C1 | reserved（B 落地前） |
| `I18N-009` | error | `localized_string.fallback` 不在该字段的 `locales` 内 | RFC-0007 §11.3 / 契约 C1 | reserved |
| `I18N-010` | error | BIR 声明了 `localized_string`，但 target 的 `storage.i18n` 未声明或策略不在支持闭集内 | RFC-0007 §11.6 覆盖契约 | reserved |
| `I18N-011` | error | 声明的 locale 相关能力（查询/过滤/排序/搜索）超出 target 策略可支撑面 | RFC-0007 §11.6（待审 D1），禁止静默降级 | reserved |
| `I18N-012` | error | 应用级 `locales:` 声明非法（空表、重复项、locale tag 形态非法） | RFC-0007 §11.3 | reserved |

**不预留死号**：D2（并发更新粒度）/ D3（locale 增删的迁移语义）/ D4（导入导出列键名）/ D5–D7（菜单、枚举标签、视图动效标签的 key 坐标）在闭合时才登记号位。

**号位 drift（D-39 已闭合，2026-10-15）**
§4.2 的 `BIR-033`/`BIR-034`/`BIR-035` 曾指向 `KERN-023`/`KERN-024`/`KERN-025`，分别对应「字段名 `i18n` 为系统保留」「`i18n: true` 只允许 string/text」「`default_i18n` 不得含源 locale」。三者都以 sc-mini 的 `i18n: true` 作者面与「每实体一列名为 `i18n` 的 JSON」为前提，而 RFC-0007 §11.0 与 `docs/patterns/i18n.md` §3.2 裁决父项目不采用该作者面、不声明 JSON 列名——这三个条件在父项目不可表达。owner 裁定改为「暂不迁移」，不注册这三个号。与 `BIR-013`（原指向未注册的 `KERN-015`）同一处置。

## 3.3 S6a 批次 1 新增的码（D-44）

本组是**父项目侧新增号**，**无 sc-mini 来源**——与 §3.1 的 `KERN-017`、§3.2 的 `I18N-*` 同类，故**不计入 §2 统计**。§2 的 206 / 25 / 2 与合计 233 四个数字**都只数「sc-mini 的 233 个码」**；把这四个号加进任何一行都会与合计 233 冲突（206+25+2 是恒等式，且「新分配 174」是 206 的子集）。因此 §2 不改，本组单列于此。

D-44 允许且只允许四个新号，外加**注册映射表已有的 `PRES-023`**（见 §4.12 该行）。⛔ 不填 `PRES-014`/`PRES-021`/`PRES-067` 的空号；⛔ 不注册 `KERN-023/024/025`。

| 父项目码 | 级别 | 含义 | 出处 | 状态（抛出点） |
|---|---|---|---|---|
| `PRES-070` | info | advisory 关系「仅前端生效」：服务端不生成对应校验，绕过页面直调 API 不被拒。**每条被接受的 advisory 发一条** | D-44 §2（Q1）· `theory/INTERACTION.md` §2.3.3 限制 4 | active · `internal/presentation/interact.go` `ExpandInteractions` |
| `PRES-071` | error | advisory 的 effect 越出「只能收紧」闭集（`require`/`readonly`/`disable`/`confirm`），会放宽或解除一条 BIR 约束 | D-44 §3 · §2.3.3 限制 1 | active · `validateAdvisoryRelation` |
| `PRES-072` | error | advisory 会让 BIR `required` 字段无法填写（把该字段渲染成只读 / 失效） | D-44 §3 · §2.3.3 限制 2 | active · `validateAdvisoryRelation` |
| `PRES-073` | error | advisory 的 `when` 缺失、不是闭集谓词、或引用了视图未声明的字段（限制 3 的两半合用一号） | D-44 §3 · §2.3.3 限制 3 | active · `validateAdvisoryRelation` + `checkSlotsAndCondition` |

**四条限制 → 四个号，一一对应**（`conformance/extensions/interact.x6/manifest.yaml` 各一个 `negative_patch`）：限制 1 → `PRES-071`，限制 2 → `PRES-072`，限制 3 → `PRES-073`（三个反例：when 缺失 / op 越界 / 字段在视图外）。限制 4 是 **info**，不是拒绝，因此**无法**用 `negative_patch` 断言（该类型要求编译失败、且按 error 级别计数），**改用 `PRES-070`**。

⛔ **不复用 `EXPR-PROJ-002`**：该号语义是「服务端规则投不到客户端」，与 advisory 的「客户端规则服务端不校验」方向相反、条件不同（D-44 §2 明令禁止挪用）。

**与纯呈现类的分工**：纯呈现类的 `when` 违规仍用原有一对（谓词形态 `PAT-VAL-020`、字段在视图外 `PRES-002`）；advisory 通道的限制 3 **整体**归 `PRES-073`——「`when` 必须是闭集谓词且只引用视图内字段」是作者在一处修完的一条规则。

## 3.4 R72 新增的码（D-46）

本号是**父项目侧新增号**，**无 sc-mini 来源**——与 §3.1 的 `KERN-017`、§3.2 的 `I18N-*`、§3.3 的 `PRES-070..073` 同类，故**不计入 §2 统计**。§2 的 206 / 25 / 2 与合计 233 四个数字**不变**。

D-46 允许且只允许这一个新号。⛔ 不填 `I18N-001`/`007`（两者 reserved，语义不可表达）；⛔ 不复用 `I18N-010`——该号前置是「声明了 `localized_string` 而 target 无 `storage.i18n`」，本号前置是「声明了 `locales:` 而 target 无 `paths.i18n_catalog`」，混用会让只有 `locales:` 的应用继续静默成功。

| 父项目码 | 级别 | 含义 | 出处 | 状态（抛出点） |
|---|---|---|---|---|
| `I18N-013` | error | 应用声明了 `locales:`，但所选 target 没有 `paths.i18n_catalog`（每个不合格的已请求 target 一条；`laravel-cap`/`vue-cap` 声明了该 slot，故豁免） | D-46 · `reports/S6b-B.md` §9.6 | active · `internal/compile/i18n_target.go` `checkI18NTargetCatalog` |

RFC-0007 §11.9 的码表停在 `I18N-012`；本号**不在 RFC 正文内**（与 `PRES-070..073` 同一处置：父项目侧登记，不改 RFC 正文）。

## 4. 逐码映射

列含义：**处置**取上表三者之一；**父项目码**为 `—` 表示不产生父项目码；**说明**给出理由或归属任务。

### 4.1 `SCM-*` — 输入装载（4 个）→ `PROC-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `SCM-001` | error | YAML or JSON decode failed | 映射 | `PROC-004` | YAML/JSON 解码失败 |
| `SCM-002` | error | input declares a key the schema does not know (strict decoding) | 映射 | `PROC-004` | strict decoding 遇到未知键 |
| `SCM-003` | error | required input file is missing | 映射 | `PROC-005` | 缺少必需的输入文件 |
| `SCM-004` | error | spec version is not supported by this compiler | 映射 | `PROC-001` | spec 版本不受支持 |

### 4.2 `BIR-*` — Business IR 结构（29 个）→ `KERN-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `BIR-001` | error | app.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `KERN-006` | app.name 标识符合法性 |
| `BIR-002` | error | app.title is empty | 映射 | `KERN-007` | app.title 缺失/为空 |
| `BIR-003` | error | app.module is empty (generated Go module path is required) | 暂不迁移 | `—` | S3a：app.module 是 sc-mini 生成 Go module 的要求；父项目不产出 Go module，无对应字段 |
| `BIR-010` | error | entity name does not match ^[A-Z][A-Za-z0-9]*$ | 映射 | `KERN-006` | entity name 标识符合法性 |
| `BIR-011` | error | duplicate entity name | 映射 | `KERN-001` | 重复 entity 名 |
| `BIR-012` | error | entity declares no fields | 映射 | `KERN-007` | entity 无字段 |
| `BIR-013` | error | entity role is not one of business|catalog | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `KERN-015`。父项目 `bir.Entity` 结构体无 `role` 字段（`internal/bir/types.go`），`role:` 在 IR 中无声明面，闭集校验不可表达（`BIR-033/034/035` 已按 D-39 同样改为暂不迁移） |
| `BIR-014` | error | duplicate field name within an entity | 映射 | `KERN-002` | 实体内重复字段名 |
| `BIR-015` | error | field name does not match ^[a-z][a-z0-9_]*$ | 映射 | `KERN-006` | field name 标识符合法性 |
| `BIR-016` | error | field type is outside the closed type set | 映射 | `KERN-009` | 字段类型越出闭集 |
| `BIR-017` | error | enum field declares no values | 映射 | `KERN-004` | enum 无取值 |
| `BIR-018` | error | non-enum field declares values | 映射 | `KERN-004` | 非 enum 却声明取值 |
| `BIR-019` | error | reference field declares no target | 映射 | `KERN-003` | reference 缺 target |
| `BIR-020` | error | non-reference field declares a target | 映射 | `KERN-009` | 非 reference 却声明 target |
| `BIR-021` | error | reference target is not a declared entity | 映射 | `KERN-003` | reference target 非已声明实体（code-drift 归零：原指向未注册的 `KERN-016`；父项目由 `internal/bir/validate.go` 的 `KERN-003` "reference target not found" 发出，语义已表达，故改指既有号而非新开号） |
| `BIR-022` | error | reveal_field is not a sibling string field on the same entity | 暂不迁移 | `—` | STALE-KERN-TYPES-3：原指向的 `KERN-017` **已注册**，但语义是「capability 参数指向 v2 不执行的运行期行为」（`internal/diagnostic/codes.go:265`），与 `reveal_field` 无关——照原样保留即 silent 双义。专属号位未分配，本单禁止注册新号；当前实现以 `KERN-009` 兜底（`internal/bir/validate.go:961-983`），故不映射到任何已注册号。待 GAP-KERN-TYPES-3/5 的号位裁决后按本表编号 |
| `BIR-023` | error | max_length set on a non-text field | 暂不迁移 | `—` | STALE-KERN-TYPES-3：原指向未注册的 `KERN-018`。父项目作者面无 `max_length` 键——`bir.Field`（`internal/bir/types.go:145-193`）与 Field schema（`schemas/business.ir.schema.yaml:259-300`）均不允许该属性，strict decoding 在到达「非文本字段」判断前即以 `PROC-004` 拒绝。不注册该号 |
| `BIR-024` | error | default value does not belong to the field's enum values | 暂不迁移 | `—` | STALE-KERN-TYPES-3：原指向未注册的 `KERN-019`。父项目 `bir.Field`（`internal/bir/types.go:145-193`）与 Field schema（`schemas/business.ir.schema.yaml:259-300`）均无字段级 `default` 键，`default` 不可声明 ⇒「不属 enum 取值」的条件不可表达。不注册该号 |
| `BIR-025` | error | field name shadows a system field (id/created_at/updated_at) | 映射 | `KERN-002` | GAP-KERN-TYPES-4 收口（impl-39）：`internal/bir/validate.go` 对 `id`/`created_at`/`updated_at` 报 `KERN-002`（复用「实体内字段名冲突」语义，不新开 `KERN-015`/`KERN-020` 槽位）；`spec/02-kernel.md` §3.1 立 MUST、§5 同步 `KERN-002` 条件。`deleted_at` 非无条件注入，不在本次保留集内 |
| `BIR-026` | error | entity declares no patterns | 映射 | `KERN-007` | entity 未声明 pattern |
| `BIR-027` | error | document declares no entities | 映射 | `KERN-007` | 文档未声明 entity |
| `BIR-028` | error | field declares both write_only and sensitive (mutually exclusive) | 映射 | `KERN-013` | write_only 与 sensitive 互斥（V1 裁决新增） |
| `BIR-029` | error | field declares readable_by, which is reserved for R3 and not implemented | 暂不迁移 | `—` | S1：readable_by 保留给 R3；父项目以运行时授权过滤替代，见 00-decisions §11 |
| `BIR-030` | error | sensitive field is required, but the write path can never supply it | 映射 | `KERN-014` | sensitive 字段却 required（V1 裁决新增） |
| `BIR-031` | error | a service export column names a write_only/sensitive field | 暂不迁移 | `—` | STALE-KERN-TYPES-3：原指向未注册的 `KERN-021`。父项目 declared service（`capir.ServiceCap`，`internal/capir/service.go:13-21`）只有 name/title/usable_in/inputs/outputs/errors，无导出列作者面；export 归 import-export pattern，隐藏字段已在 DP L1 读闭包被裁剪（`internal/lower/fields.go:41`、`internal/lower/export.go:61`），表现为「列被静默剔除」而非诊断。不注册该号 |
| `BIR-032` | error | a service filter targets a sensitive field | 暂不迁移 | `—` | STALE-KERN-TYPES-3：原指向未注册的 `KERN-022`。`capir.ServiceCap` 无 filters 作者面；import-export 的 `ExportDeclaration.Filters` 指向隐藏字段时不在 `FilterKeys`（`internal/projection/requests.go:55-58` 的 `eligible()` 排除 `WriteOnly`/`Sensitive`），由既有 `WIRE-007` 判 error（`internal/lower/export.go:86-90`）。不注册该号 |
| `BIR-033` | error | field name i18n is reserved for the entity JSON payload column | 暂不迁移 | `—` | D-39：条件依赖已否决的 `i18n: true` 作者面与名为 `i18n` 的 JSON 列，父项目不可表达。原指向未注册的 `KERN-023`。不注册该号 |
| `BIR-034` | error | i18n: true is only allowed on string or text fields | 暂不迁移 | `—` | D-39：同上，原指向未注册的 `KERN-024`。不注册该号 |
| `BIR-035` | error | default_i18n must not include the source locale | 暂不迁移 | `—` | D-39：同上，原指向未注册的 `KERN-025`。不注册该号 |

### 4.3 `REL-*` — 关系声明（11 个）→ `KERN-REL-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `REL-001` | error | relation.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `KERN-006` | relation name 标识符合法性 |
| `REL-002` | error | duplicate relation name | 映射 | `KERN-REL-002` | 重复 relation 名 |
| `REL-003` | error | relation.via does not resolve to <Entity>.<field> | 映射 | `KERN-REL-003` | relation.via 不解析为 <Entity>.<field> |
| `REL-004` | error | relation.via points at a field that is not of type reference | 映射 | `KERN-REL-004` | relation.via 指向非 reference 字段 |
| `REL-005` | error | relation strength is not one of lookup|master_detail | 映射 | `KERN-REL-005` | relation strength 不在闭集 |
| `REL-006` | error | relation on_delete is not one of restrict|set_null|cascade | 映射 | `KERN-REL-006` | relation on_delete 不在闭集 |
| `REL-007` | error | relation on_delete is not legal for the declared strength | 映射 | `KERN-REL-001` | on_delete 与 strength 不合法组合（父项目已有） |
| `REL-008` | error | two relations anchor the same field | 映射 | `KERN-REL-007` | 两个 relation 锚定同一字段 |
| `REL-009` | error | relation inverse name collides with another relation | 映射 | `KERN-REL-008` | inverse 名与另一 relation 冲突 |
| `REL-010` | error | relation.inverse.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `KERN-006` | inverse name 标识符合法性 |
| `REL-011` | error | on_delete: set_null requires an optional (non-required) field | 映射 | `KERN-REL-009` | set_null 要求 optional 字段 |

### 4.4 `CST-*` — 约束规则（15 个）→ `PAT-VAL-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `CST-001` | error | constraint.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `PAT-VAL-005` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-002` | error | duplicate constraint name within an entity | 映射 | `PAT-VAL-006` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-003` | error | constraint.kind is not one of validation|invariant|precondition | 映射 | `PAT-VAL-007` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-004` | error | constraint.when.field does not resolve on the entity | 映射 | `PAT-VAL-008` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-005` | error | constraint.then.field does not resolve on the entity | 映射 | `PAT-VAL-009` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-006` | error | constraint.when.op is outside the closed predicate set | 映射 | `PAT-VAL-010` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-007` | error | constraint.then.op is outside the closed consequence set | 映射 | `PAT-VAL-011` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-008` | error | constraint.when/then refer to the same field (self-referential rule) | 映射 | `PAT-VAL-012` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-009` | error | constraint.message is empty | 映射 | `PAT-VAL-013` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-010` | error | equals/one_of predicate declares no values | 映射 | `PAT-VAL-014` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-011` | error | precondition.on references unknown action | 映射 | `PAT-VAL-015` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-012` | error | precondition.require is invalid | 映射 | `PAT-VAL-016` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-013` | error | an ordering then.op needs other_field, but it is missing or names then.field itself | 映射 | `PAT-VAL-017` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-014` | error | constraint.then.other_field does not resolve on the entity | 映射 | `PAT-VAL-018` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |
| `CST-015` | error | a field-vs-field ordering's two operands differ in declared type, or that type is not orderable | 映射 | `PAT-VAL-019` | 约束声明校验，前置/后置谓词按 00-decisions §8 归 validation Pattern |

### 4.5 `PAT-*` — Pattern 装载（7 个）→ `PAT-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `PAT-001` | error | pattern name is not present in the pattern registry | 映射 | `PAT-001` | pattern 未注册（父项目同义） |
| `PAT-002` | error | pattern params are not well formed for that pattern | 映射 | `PAT-002` | params 格式错（父项目同义） |
| `PAT-003` | error | pattern host requirements are not satisfied | 映射 | `PAT-003` | 宿主前置不满足（父项目同义） |
| `PAT-004` | error | the same pattern is instantiated twice on one host | 映射 | `PAT-005` | 同一 host 重复实例化 → 父项目 PAT-005=duplicate |
| `PAT-005` | error | a required companion pattern is missing on the host | 映射 | `PAT-004` | 缺少必需的配套 pattern → 父项目 PAT-004 |
| `PAT-006` | error | a presentation-layer pattern cannot be applied to a business entity | 映射 | `PAT-021` | 业务层 pattern 不得作用于呈现视图 |
| `PAT-007` | warning | lookup display_field is missing; the display column is being guessed | 映射 | `PAT-022` | lookup display_field 缺失（warning） |

### 4.6 `REG-*` — registry 自校验（12 个）→ `PAT-REG-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `REG-001` | error | registry file name does not match the pattern name it declares | 映射 | `PAT-REG-001` | pattern registry 声明自校验 |
| `REG-002` | error | pattern layer is not one of business|presentation | 映射 | `PAT-REG-002` | pattern registry 声明自校验 |
| `REG-003` | error | pattern anchor is not one of entity|view | 映射 | `PAT-REG-003` | pattern registry 声明自校验 |
| `REG-004` | error | param spec type is outside the closed set | 映射 | `PAT-REG-004` | pattern registry 声明自校验 |
| `REG-005` | error | param default does not match its declared type or enum | 映射 | `PAT-REG-005` | pattern registry 声明自校验 |
| `REG-006` | error | render_touches.actions names an action outside the closed set | 映射 | `PAT-REG-006` | pattern registry 声明自校验 |
| `REG-007` | error | render_touches.endpoint_style is not one of rest_resource|aggregate|service | 映射 | `PAT-REG-007` | pattern registry 声明自校验 |
| `REG-008` | error | duplicate pattern name | 映射 | `PAT-REG-008` | pattern registry 声明自校验 |
| `REG-009` | error | pattern layer and anchor disagree | 映射 | `PAT-REG-009` | pattern registry 声明自校验 |
| `REG-010` | error | requirement op is outside the closed set | 映射 | `PAT-REG-010` | pattern registry 声明自校验 |
| `REG-011` | error | requirement op needs context (document/entity/view) the invocation does not carry | 映射 | `PAT-REG-011` | pattern registry 声明自校验 |
| `REG-012` | error | render_touches.frontend_blocks names a block kind that has no block spec | 映射 | `PAT-REG-012` | pattern registry 声明自校验 |

### 4.7 `ACT-*` — action 声明（10 个）→ `CAP-*`

> **RFC-0020 改判（2026-10-09，S5b-B 落地时同步）**：经 owner 二裁接受 5 行改判——CAP-005/006 语义修订到 effects 面（原语义绑在「action 带 service」旧形态上，RFC-0019 后副作用只从 effects 进入）；CAP-008/009/010 转 reserved（构造消除，号位按 PAT-RPT-006 先例保留不挪用）；CAP-003 的 kind 闭集收窄为 `{command}`（结构动词禁止显式声明）。依据：docs/planning/integrate-sc-mini/00-decision-rfc0020-review-2026-10-09.md §3。

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `ACT-001` | error | action.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `CAP-001` | 结构类 action 归 CAP；ACT-* 留给 Action Contract 合并冲突 |
| `ACT-002` | error | duplicate action name | 映射 | `CAP-002` | 结构类 action 归 CAP；ACT-* 留给 Action Contract 合并冲突 |
| `ACT-003` | error | action.kind is outside the closed set list\|get\|create\|update\|delete\|export\|command | 映射（闭集收窄） | `CAP-003` | RFC-0020 §4.2 后可声明 kind 闭集收窄为 `{command}`：结构动词（list/get/create/update/delete/transition/export）是 Pattern 派生面，显式声明即 CAP-003 |
| `ACT-004` | error | action.entity is not a declared entity | 映射 | `CAP-004` | 结构类 action 归 CAP；ACT-* 留给 Action Contract 合并冲突 |
| `ACT-005` | error | export or command action declares no service | 映射（语义修订） | `CAP-005` | 修订到 effects 面：command action 的 effects 缺 service 引用（RFC-0020 Q6；副作用只从 effects 进入） |
| `ACT-006` | error | non-export/command action declares a service | 映射（语义修订） | `CAP-006` | 修订到 effects 面：enrichment 条目声明了 effects——副作用只允许落在 command 与 transition 上（RFC-0020 Q6） |
| `ACT-007` | error | action is not covered by any pattern or service on its entity | 映射 | `CAP-007` | 结构类 action 归 CAP；ACT-* 留给 Action Contract 合并冲突 |
| `ACT-008` | error | a list action's filter/sort field does not resolve, or its type is outside the filter whitelist | 转 reserved（构造消除） | `CAP-008` | filters/sorts 归 search-L3 词汇（S3c 交付），actions 块没有这两个字段——该错误在声明面上无法写出 |
| `ACT-009` | error | an entity declares a second list action | 转 reserved（构造消除） | `CAP-009` | list 暴露由 crud `actions` 参数唯一决定，第二个 list 无处声明——无法构造 |
| `ACT-010` | error | action service kind mismatch | 转 reserved（构造消除） | `CAP-010` | RFC-0019 取消了 service kind 二分，无声明能携带 kind 不匹配；usable_in 违例由 spec 的 usable_in 码承担 |

注：sc-mini 的 `ACT-001..010` 在父项目代码中仅以注释形式引用（映射记录），`ACT-001/002` 号位预留给 Action Contract 的合并冲突码（RFC-0020 §10/Q4，S5b-B 第 2 批落地）。

**新增号（2026-10-10，T12b-selection-binding 修复批）**：`CAP-023` — action 绑定以 `selection` 为来源、且该绑定名正是某个 effect service 声明的入参。selection 携带的是一个行集，service 入参携带的是单值，二者势不同；声明层没有「值集」这一形态，故**显式拒绝**而不是在运行时静默取首元素（后者会把建模错误变成不可观测的运行时数据错误）。**该绑定不投喂任何 service 入参时仍然合法**：binding_complete 环需要 selection（批量命令未选中任何行即为不完整），门与调用是两个不同的消费者。号位 `CAP-023` 经查重为空号（CAP-008/009/010 为 reserved，不可挪用）。

**新增号（2026-10-11，RFC-0021 声明式累计 effect 批）**：`CAP-024` — accumulate effect 的**声明引用解析**失败：`target.entity`/`target.field` 未声明、`via` 不是宿主上指向 `target.entity` 的 reference、或 `value.field` 不在宿主上。号位 `CAP-024` 经映射表查重为空号（CAP-008/009/010 为 reserved 不可挪用）；刻意不复用 `CAP-019`（shape 域）或 `CAP-018`（service 引用链），否则负例无法精确断言是引用错还是形状错（RFC-0021 §7 拒绝单码方案）。同批对既有码的语义修订：`CAP-005` 由「command 的 effects 缺 service 引用」修订为「command 的 effects 为空，**或**某条 effect 条目无可识别变体（既无 service 也无 accumulate）」——旧判据 `Service == ""` 会误伤合法的 accumulate 声明；`CAP-019` 的 shape 域扩至 accumulate（op 超出 `{add}`、同一 effect 同时带两变体、数值操作数类型非数值）；`CAP-006` 复用为「accumulate 只允许挂 lifecycle transition（本轮）」，挂 command 报 CAP-006（RFC-0021 §13 Q1，owner 裁 A）。参见 `docs/rfcs/RFC-0021-accumulating-effect.md`。

### 4.8 `SVC-*` — declared service（10 个）→ `CAP-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `SVC-001` | error | service.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `CAP-011` | declared service 声明校验 |
| `SVC-002` | error | duplicate service name | 映射 | `CAP-012` | declared service 声明校验 |
| `SVC-003` | error | service.kind is not supported | 映射 | `CAP-013` | declared service 声明校验 |
| `SVC-004` | error | service.entity is not a declared entity | 映射 | `CAP-014` | declared service 声明校验 |
| `SVC-005` | error | service column does not resolve to a field on its entity | 映射 | `CAP-015` | declared service 声明校验 |
| `SVC-006` | error | service filter does not resolve to a field on its entity | 映射 | `CAP-016` | declared service 声明校验 |
| `SVC-007` | error | service.implementation must be handwritten | 映射 | `CAP-017` | declared service 声明校验 |
| `SVC-008` | error | action references an undeclared service | 映射 | `CAP-018` | declared service 声明校验 |
| `SVC-009` | error | command service param or export-only field is invalid | 映射 | `CAP-019` | declared service 声明校验 |
| `SVC-010` | error | duplicate command param name | 映射 | `CAP-020` | declared service 声明校验 |

### 4.9 `MET-*` — 指标与维度（26 个）→ `PAT-RPT-*`

> **RFC-0018 改判（2026-10-08，S4-B 落地时同步）**：原判「暂不迁移 → S7a」的 `MET-001..007`（ranges 族）因 RFC-0018 决定 ranges 归 S4 落地而改判「映射」，分配 `PAT-RPT-020..026` 号段（段内逐码指派见下表）；原判「由构造保证，删除」的 `MET-017/018` 因父项目引入 range 声明后重新可表达而改判「映射」，分配 `PAT-RPT-018/019`。新增三个号：跨宿主同名 range 不一致 `PAT-RPT-027`、L1 授权裁剪 `PAT-RPT-028`（S4-B 阶段 B3 已接线，码表 active；负例 `conformance/extensions/reporting.x6`）、CEL→SQL pending 出口 `EXPR-PROJ-001`（见本节末新增表）。依据：docs/rfcs/RFC-0018-reporting-metrics-breakdown.md §9。

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `MET-001` | error | metrics.ranges is empty while metrics.items is declared | 映射（RFC-0018 改判） | `PAT-RPT-022` | 有 metric 无 range，声明不完整 |
| `MET-002` | error | metrics.items is empty while metrics.ranges is declared | 映射（RFC-0018 改判） | `PAT-RPT-023` | 有 range 无 metric，死词汇 |
| `MET-003` | error | range.name does not match ^[a-z][a-z0-9_]*$ | 映射（RFC-0018 改判） | `PAT-RPT-020` | range name 标识符合法性 |
| `MET-004` | error | duplicate range name | 映射（RFC-0018 改判） | `PAT-RPT-021` | 重复 range 名 |
| `MET-005` | error | range.period is outside the closed set day|week|month|year|all | 映射（RFC-0018 改判） | `PAT-RPT-024` | period 闭集校验 |
| `MET-006` | error | range.kind is not one of calendar|rolling | 映射（RFC-0018 改判） | `PAT-RPT-025` | kind 闭集校验 |
| `MET-007` | error | rolling range declares a non-positive window_days | 映射（RFC-0018 改判） | `PAT-RPT-026` | rolling 必须声明正 window_days |
| `MET-008` | error | metric.name does not match ^[a-z][a-z0-9_]*$ | 映射 | `PAT-RPT-004` | metric name 标识符合法性 |
| `MET-009` | error | duplicate metric name | 映射 | `PAT-RPT-005` | 重复 metric 名 |
| `MET-010` | error | metric.entity is not a declared entity | 映射 | `PAT-RPT-006` | RFC-0018 删除 per-metric entity 参数（实体由宿主承担），条件不可写 → 父项目码登记为 reserved，号位不挪用 |
| `MET-011` | error | metric.agg is outside the closed set count|count_distinct|sum|avg|min|max | 映射 | `PAT-RPT-003` | agg 越出闭集（RFC-0018 闭集新增 median；另承载 agg/field 与 expression 双形态互斥这一新条件） |
| `MET-012` | error | aggregating metric declares no field | 映射 | `PAT-RPT-007` | 聚合型 metric 未声明 field（含 count 命名 field） |
| `MET-013` | error | metric.field does not resolve to a field on its entity | 映射 | `PAT-RPT-001` | metric.field 不解析 |
| `MET-014` | error | metric.date_field does not resolve to a date/datetime field | 映射 | `PAT-RPT-008` | date_field 不解析到日期字段（缺省 created_at） |
| `MET-015` | error | count_distinct is only meaningful on reference or enum fields | 映射 | `PAT-RPT-009` | count_distinct 仅对 reference/enum 有意义 |
| `MET-016` | error | sum/avg require a numeric field | 映射 | `PAT-RPT-010` | sum/avg/median 要求数值字段 |
| `MET-017` | error | range.offset is declared on period all, which has no edge to shift | 映射（RFC-0018 改判） | `PAT-RPT-018` | 父项目引入 range 声明后 `offset` × `period: all` 重新可表达 |
| `MET-018` | error | kind rolling is combined with range.offset | 映射（RFC-0018 改判） | `PAT-RPT-019` | 同上：`kind: rolling` × `offset` 重新可表达 |
| `MET-019` | error | metric.filter declaration is invalid (op outside the allowed subset, field not resolvable, or values missing) | 映射 | `PAT-RPT-011` | metric.filter 声明非法（ref_is_sentinel 排除照旧；另承载请求侧 reporting filters 的同形失效） |
| `MET-020` | error | dimension or breakdown name does not match ^[a-z][a-z0-9_]*$ or duplicates another | 映射 | `PAT-RPT-012` | dimension/breakdown 名非法或重复 |
| `MET-021` | error | dimension.entity is not a declared entity, or dimension.field/via does not resolve | 映射 | `PAT-RPT-002` | dimension 字段/via 不解析（RFC-0018：via+bucket 冲突、via 非宿主 reference、深度 >4 也归本码，消息单独点名） |
| `MET-022` | error | dimension.bucket is invalid or used on a non-temporal field | 映射 | `PAT-RPT-013` | dimension.bucket 非法或用于非时间字段 |
| `MET-023` | error | breakdown.metric is not declared in metrics.items | 映射 | `PAT-RPT-014` | breakdown.metric 未声明 |
| `MET-024` | error | breakdown.group_by is not declared in metrics.dimensions | 映射 | `PAT-RPT-015` | breakdown.group_by 未声明 |
| `MET-025` | error | a breakdown's dimension and metric are declared on different entities | 映射 | `PAT-RPT-016` | RFC-0018 声明模型下 metric/dimension/breakdown 同宿主声明，条件被构造消除 → 父项目码登记为 reserved，号位不挪用 |
| `MET-026` | error | dimension field type is not supported for grouping without via or bucket | 映射 | `PAT-RPT-017` | dimension 字段类型不支持无 via/bucket 的分组 |

**RFC-0018 新增检查（sc-mini 无对应码）**：

| 父项目码 | 级别 | 含义 | 出处 |
|---|---|---|---|
| `PAT-RPT-027` | error | 跨宿主同名 range 的 kind/period/window_days/offset 逐字段不一致 | RFC-0018 §5.2，Expand 后、Lower 前的编译器层检查（internal/pass/reporting.go） |
| `PAT-RPT-028` | error | L1 授权裁剪：reporting 消费的聚合/分组字段在 DP 第 1 层不可读，metric 无法投影 | RFC-0018 §10；`codes.go` 为 active，抛出点 `internal/projection/reporting.go` |
| `EXPR-PROJ-001` | error | 表达式无法全层投影即整体拒绝：CEL→SQL pending（S7a）期间声明 expression metric 显式编译错误，禁止静默/fallback | RFC-0018 §8 owner 裁决；severity 按 RFC 取 error（spec 04 表的 info 档在本场景被 RFC 覆盖，差异登记于 reports/S4-B.md） |

### 4.10 `SCP-*` — 命名切片（8 个）→ 暂不迁移

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `SCP-001` | error | scope.name does not match ^[a-z][a-z0-9_]*$ | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-002` | error | duplicate scope name within an entity | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-003` | error | scope declares neither all nor range | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-004` | error | service scope references unknown scope | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-005` | error | scope range field is invalid | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-006` | error | scope range.from must reference metrics.ranges | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-007` | error | scope predicate is invalid | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |
| `SCP-008` | error | entity scope declares only a time range; put windows on services[].scope.range and row filters in scope.all | 暂不迁移 | `—` | S3d：命名切片（scope）放 search saved_views 还是 lifecycle state 由 RFC 决定，见 00-decisions §7 |

### 4.11 `WIRE-*` — 线缆形状（13 个）→ `WIRE-*`（保留前缀）

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `WIRE-001` | error | wire contract source has no matching backend route | 映射 | `WIRE-001` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-002` | error | list view row_fields missing required carry or column wire key | 映射 | `WIRE-002` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-003` | error | a read-shape key is not on the backend entity JSON shape (key-set closure) | 映射 | `WIRE-003` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-004` | error | form view input_fields disagree with the page or GET response shape | 映射 | `WIRE-004` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-005` | error | one view's stat-bar blocks disagree on endpoint, ranges or metrics | 映射 | `WIRE-005` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-006` | error | wire contract source response type is not a generated shape | 映射 | `WIRE-006` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-007` | error | a wire contract list source's query keys fall outside the declared BIR whitelist | 映射 | `WIRE-007` | 号位已启用：S3c L3 请求投影起步（internal/projection/requests.go）用它发"请求投影无法从能力输入契约派生"诊断（实体缺输入契约，或声明的 search/stable-sort/分页键对不上）；sc-mini 原 CrossCheck 语义由 L3 白名单构造承接，形状闭合复核归 CrossCheck |
| `WIRE-008` | error | one view declares more than one stat-bar | 映射 | `WIRE-008` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-009` | error | a projected breakdown has no generated route/response, or disagrees with the backend | 映射 | `WIRE-009` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-010` | error | a block's breakdown is missing from the wire contract, or it carries an orphaned one | 映射 | `WIRE-010` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-011` | error | a block kind declared in render_touches has no frontend lowering case (compiler bug) | 映射 | `WIRE-011` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-012` | error | rendered SQL shape disagrees with QueryPlan / analytics.json (compiler bug) | 映射 | `WIRE-012` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |
| `WIRE-013` | error | rendered SQL JOIN / GROUP BY disagrees with QueryPlan (compiler bug) | 映射 | `WIRE-013` | HTTP 词法/线缆形状检查，保留 WIRE-* 前缀 |

### 4.12 `PRES-*` — 呈现层（66 个）→ `PRES-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `PRES-001` | error | presentation spec declares an unknown key (strict decoding) | 映射 | `PRES-001` | 呈现 spec 未知键（父项目同义） |
| `PRES-002` | error | view.id is duplicated | 映射 | `PRES-001` | view.id 重复 → 父项目 PRES-001 已覆盖 duplicate-view |
| `PRES-003` | error | view.entity is not a declared entity | 映射 | `PRES-002` | view.entity 非已声明实体 → 父项目 PRES-002 已覆盖 wrong-entity |
| `PRES-004` | error | view.kind is not one of list|form | 映射 | `PRES-004` | 呈现层检查，S6a 落地 |
| `PRES-005` | error | an entity declares two list views | 映射 | `PRES-005` | 呈现层检查，S6a 落地 |
| `PRES-006` | error | a form view is missing its mode (create|edit) | 映射 | `PRES-006` | 呈现层检查，S6a 落地 |
| `PRES-007` | error | view column/field does not resolve on the entity | 映射 | `PRES-007` | 呈现层检查，S6a 落地 |
| `PRES-008` | error | compose column quotes a field that does not resolve | 映射 | `PRES-008` | 呈现层检查，S6a 落地 |
| `PRES-009` | error | layout block kind is not registered | 映射 | `PRES-009` | 呈现层检查，S4 落地 |
| `PRES-010` | error | layout block references an undeclared metric range | 映射 | `PRES-010` | 呈现层检查，S4 落地 |
| `PRES-011` | error | layout block references an undeclared metric | 映射 | `PRES-011` | 呈现层检查，S4 落地 |
| `PRES-012` | error | layout block source is not a declared metric source | 映射 | `PRES-012` | 呈现层检查，S4 落地 |
| `PRES-013` | error | interaction binding references an undeclared constraint | 映射 | `PRES-013` | 呈现层检查，S6a 落地 |
| `PRES-015` | error | interaction binding is not hosted by a form view | 映射 | `PRES-015` | 呈现层检查，S6a 落地 |
| `PRES-016` | error | view action is not declared for that entity in the BIR actions block | 映射 | `PRES-016` | 呈现层检查，S6a 落地 |
| `PRES-017` | error | view path is empty or not absolute | 映射 | `PRES-017` | 呈现层检查，S6a 落地 |
| `PRES-018` | error | layout block position is not one of top|bottom|sidebar | 映射 | `PRES-018` | 呈现层检查，S6a 落地 |
| `PRES-019` | error | layout may only be applied to a list view | 映射 | `PRES-019` | 呈现层检查，S6a 落地 |
| `PRES-020` | error | entity hosts no pattern contributing the view page kind | 映射 | `PRES-020` | 呈现层检查，S6a 落地 |
| `PRES-022` | error | column emphasis is outside the closed set | 映射 | `PRES-022` | 呈现层检查，S6a 落地 |
| `PRES-023` | error | a business-layer pattern cannot be applied to a presentation view | 映射 | `PRES-023` | 呈现层检查，**S6a 批次 1 落地**（D-44）：PS 视图声明归业务层的 Kind（`derived`/`cascading-select`/`default-value`）时抛此码，消息给出正确写法（CEL computed / lookup filter / BIR `default`）。抛出点 `internal/presentation/interact.go` `validateRelation`；`internal/diagnostic/codes.go` 已注册为 active |
| `PRES-024` | error | an interaction shell cannot project a non-validation rule | 映射 | `PRES-024` | 呈现层检查，S6a 落地 |
| `PRES-025` | error | view action mapping missing action name | 映射 | `PRES-025` | 呈现层检查，S6a 落地 |
| `PRES-026` | error | duplicate action appearance or missing label | 映射 | `PRES-026` | 呈现层检查，S6a 落地 |
| `PRES-027` | error | bind.set references unknown scope | 映射 | `PRES-027` | 呈现层检查，S6a 落地 |
| `PRES-028` | error | bind.range references unknown metrics range | 映射 | `PRES-028` | 呈现层检查，S6a 落地 |
| `PRES-029` | error | a detail view declares an action that is not the list action | 映射 | `PRES-029` | 呈现层检查，S3a 落地 |
| `PRES-030` | error | a block does not match its registered kind spec (unknown key, missing required parameter, or wrongly typed value) | 映射 | `PRES-030` | 呈现层检查，S4 落地 |
| `PRES-031` | error | show_share is set on a block whose breakdown aggregates a non-additive metric | 映射 | `PRES-031` | 呈现层检查，S4 落地 |
| `PRES-032` | error | a filter-bar names a field the entity's list action does not declare as a filter | 映射 | `PRES-032` | 呈现层检查，S4 落地 |
| `PRES-033` | error | analysis query id / measure name / dimension name is illegal or duplicated | 映射 | `PRES-033` | 呈现层检查，S7a 落地 |
| `PRES-034` | error | analysis query.entity is not a declared entity | 映射 | `PRES-034` | 呈现层检查，S7a 落地 |
| `PRES-035` | error | analysis dimension or measure field does not resolve on the query entity | 映射 | `PRES-035` | 呈现层检查，S7a 落地 |
| `PRES-036` | error | analysis agg is outside the closed set or illegal for the field type | 映射 | `PRES-036` | 呈现层检查，S7a 落地 |
| `PRES-037` | error | analysis measure filter op/predicate is invalid | 映射 | `PRES-037` | 呈现层检查，S7a 落地 |
| `PRES-038` | error | analysis window combination is illegal (period all×offset or rolling×offset) | 映射 | `PRES-038` | 呈现层检查，S7a 落地 |
| `PRES-039` | error | analysis date_field does not resolve to a date/datetime field | 映射 | `PRES-039` | 呈现层检查，S7a 落地 |
| `PRES-040` | error | analysis order key is not in the result columns, or limit < 1 | 映射 | `PRES-040` | 呈现层检查，S7a 落地 |
| `PRES-041` | error | analysis spec declares no queries | 映射 | `PRES-041` | 呈现层检查，S7a 落地 |
| `PRES-042` | error | analysis via is not a resolvable reference field on the query entity | 映射 | `PRES-042` | 呈现层检查，S7a 落地 |
| `PRES-043` | error | analysis via target field does not resolve or is not groupable | 映射 | `PRES-043` | 呈现层检查，S7a 落地 |
| `PRES-044` | error | analysis bucket is invalid or used on a non-temporal field | 映射 | `PRES-044` | 呈现层检查，S7a 落地 |
| `PRES-045` | error | analysis bucket requires a bounded window | 映射 | `PRES-045` | 呈现层检查，S7a 落地 |
| `PRES-046` | error | analysis compare or dimension combination is illegal | 映射 | `PRES-046` | 呈现层检查，S7a 落地 |
| `PRES-047` | error | analysis via chain declares more hops than the depth cap allows | 映射 | `PRES-047` | 呈现层检查，S7a 落地 |
| `PRES-048` | error | an interaction shell binds a field-vs-field ordering rule, which no control state can present | 映射 | `PRES-048` | 呈现层检查，S6a 批次 1 落地（D-37；本轮不派）。原「S7a 落地」过期 |
| `PRES-049` | error | command position is incompatible with param from | 映射 | `PRES-049` | 呈现层检查，S7a 落地 |
| `PRES-050` | error | command position is outside row|toolbar|page | 映射 | `PRES-050` | 呈现层检查，S6a 落地 |
| `PRES-051` | error | layout mode or arrange is outside the closed set | 映射 | `PRES-051` | 呈现层检查，S6a 落地 |
| `PRES-052` | error | layout slot name is invalid for the chosen mode | 映射 | `PRES-052` | 呈现层检查，S6a 落地 |
| `PRES-053` | error | layout must declare exactly one $main marker | 映射 | `PRES-053` | 呈现层检查，S6a 落地 |
| `PRES-054` | error | layout tree exceeds max depth or uses a non-nestable mode | 映射 | `PRES-054` | 呈现层检查，S6a 落地 |
| `PRES-055` | error | layout mixes mode+slots with legacy blocks | 映射 | `PRES-055` | 呈现层检查，S6a 落地 |
| `PRES-056` | error | command overlay.kind is outside modal|drawer | 映射 | `PRES-056` | 呈现层检查，S6a 落地 |
| `PRES-057` | error | command overlay.side is invalid or used on modal | 映射 | `PRES-057` | 呈现层检查，S6a 落地 |
| `PRES-058` | error | related-list relation is not an inverse on this entity or lacks inverse declaration | 映射 | `PRES-058` | 呈现层检查，S6a 落地 |
| `PRES-059` | error | a dashboard view declares columns, fields, search, or mode | 映射 | `PRES-059` | 呈现层检查，S3a 落地 |
| `PRES-060` | error | presentation pattern validates but has no frontend lowering path | 映射 | `PRES-060` | 呈现层检查，S6a 落地 |
| `PRES-061` | error | analysis requires correlate fields do not match | 映射 | `PRES-061` | 呈现层检查，S7a 落地 |
| `PRES-062` | error | analysis requires date_field is not temporal | 映射 | `PRES-062` | 呈现层检查，S7a 落地 |
| `PRES-063` | error | analysis requires window is illegal or needs a bounded query window | 映射 | `PRES-063` | 呈现层检查，S7a 落地 |
| `PRES-064` | error | analysis measure per is illegal for this query shape | 映射 | `PRES-064` | 呈现层检查，S7a 落地 |
| `PRES-065` | error | analysis requires link is illegal or conflicts with window inherit | 映射 | `PRES-065` | 呈现层检查，S7a 落地 |
| `PRES-066` | error | analysis measure duration is illegal | 映射 | `PRES-066` | 呈现层检查，S7a 落地 |
| `PRES-068` | error | analysis measure duration conflicts with per or filter | 映射 | `PRES-068` | 呈现层检查，S7a 落地 |
| `PRES-069` | error | analytics publish query is missing, duplicate, generated, or not in contract | 映射 | `PRES-069` | 呈现层检查，S7a 落地 |

### 4.13 `PRES-WIRE-*` — 呈现消费隐藏字段（2 个）→ `WIRE-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `PRES-WIRE-001` | error | presentation consumes a write_only/sensitive field | 映射 | `WIRE-014` | 呈现消费 write_only/sensitive 字段；归 WIRE 段并在 S2b 落地 |
| `PRES-WIRE-002` | error | an interaction shell's rule reads or writes a hidden field | 映射 | `WIRE-015` | 交互壳读写隐藏字段 |

### 4.14 `WRN-*` — 警告（7 个）→ `PAT-WARN-*` / `PAT-RPT-WARN-*` / `KERN-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `WRN-001` | warning | catalog entity exposes a list view but is unreferenced by any relation | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `PAT-WARN-001`。父项目无作者声明的 catalog 角色——`CatalogRole` 由 `lookup` pattern 派生（`internal/pattern/lookup.go:109`），故「catalog 实体」无独立声明面可枚举；且父项目无孤儿 catalog 检查（全仓 `unreferenced` 零命中）。垃圾用例：声明无人引用的 lookup 实体，校验零诊断 |
| `WRN-002` | warning | constraint is declared but no presentation interaction binds it | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `PAT-WARN-002`。检查的另一端是 PS 的 interact 壳，而父项目 `internal/prespec/types.go` 的 `View` 无 `patterns`/`binding` 字段（仅 columns/fields/groups/blocks/includes），bound 集恒为空；`patterns/registry/` 亦无 interaction 家族。垃圾用例：声明无绑定的 precondition 约束，校验无任何 warning |
| `WRN-003` | warning | metric is declared but referenced by no layout block | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `PAT-RPT-WARN-002`（`internal/diagnostic/codes.go` 零命中；同族 `PAT-RPT-WARN-001` 在 `internal/pattern/reporting.go:239` 有 raiser）。该检查依赖 PS layout 的 block→metric 引用面，而本仓 block 按设计不命名度量——`schemas/presentation.spec.schema.yaml:608` 明示 stat-bar / breakdown-table「name NOTHING」，度量归 reporting pattern，故无消费面可枚举，暂不迁移 |
| `WRN-004` | warning | export declares filters but no presentation surface binds them | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `PAT-WARN-003`。该检查依赖「export 动作被降级为 disabled 并带 DisabledReason」这一形态（sc-mini `crosscheck.go:763`），父项目无该形态——全仓 `DisabledReason`/`Disabled` 零命中，export 过滤不匹配直接判 error（`internal/lower/export.go:87` 的 `WIRE-007`）。无降级面即无告警面 |
| `WRN-005` | warning | a list action declares filters but no filter-bar binds them | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `PAT-WARN-004`。filter-bar 在父项目尚无实现（`patterns/registry/` 无 filter-bar/filter-linkage 家族），§8 裁决只登记「filter-bar 对应 filter-bar 壳 + filter-linkage」的迁移计划；检查的一端（filter-bar）不存在，暂不可表达，留待呈现层落地后再议 |
| `WRN-006` | warning | a read response carries a key no view consumes | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `PAT-WARN-005`。§6 裁决（`00-decisions.md` §6）已定「sc-mini 的 WIRE-002/003、WRN-006……逐项验证能否由 DP 构造保证；已证明的删除或降为回归护栏」；父项目 `internal/projection/baseline.go` 以 list page 声明列聚合 L2 基线，键集由构造保证，无独立 CrossCheck 面，故不注册独立码 |
| `WRN-007` | warning | a service filter targets a write_only field | 暂不迁移 | `—` | code-drift 归零：原指向未注册的 `KERN-026`。sc-mini 把 write_only 进 filters 当「显式决策」放行并告警；父项目 `internal/projection/requests.go` 的 `eligible()` 直接排除 `WriteOnly`/`Sensitive`，write_only 永不进 `FilterKeys`，同一路径在 `internal/lower/export.go` 已由 `WIRE-007` 判为 error——前提被构造掉，无告警面可留 |

### 4.15 `I18N-*` — 国际化（7 个）→ `I18N-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `I18N-001` | error | locales declared in both Business IR and i18n/locales.yaml | 映射 | `I18N-001` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |
| `I18N-002` | warning | declared locale has no corpus file | 映射 | `I18N-002` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |
| `I18N-003` | error | corpus inline locale disagrees with the filename | 映射 | `I18N-003` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |
| `I18N-004` | error | corpus locale equals the source locale | 映射 | `I18N-004` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |
| `I18N-005` | error | corpus key is unknown but its parent coordinate exists in the IR | 映射 | `I18N-005` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |
| `I18N-006` | warning | corpus key's top-level coordinate is not in the IR | 映射 | `I18N-006` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |
| `I18N-007` | warning | BIR source locale differs from i18n/.source lock file | 映射 | `I18N-007` | i18n 语料/锁文件校验，随 S6b 引入 I18N 命名空间 |

### 4.16 `REN-*` — render target（5 个）→ `PROC-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `REN-001` | error | render target directory or target.yaml is missing | 映射 | `PROC-006` | render target / overlay 机制，随 S3b target 词汇表落地 |
| `REN-002` | error | target declares a template that does not exist in overlays/ | 映射 | `PROC-007` | render target / overlay 机制，随 S3b target 词汇表落地 |
| `REN-003` | error | template execution failed | 映射 | `PROC-008` | render target / overlay 机制，随 S3b target 词汇表落地 |
| `REN-004` | error | overlay registry references an unregistered overlay group | 映射 | `PROC-009` | render target / overlay 机制，随 S3b target 词汇表落地 |
| `REN-005` | error | target kind is not one of backend|frontend|analytics | 映射 | `PROC-010` | render target / overlay 机制，随 S3b target 词汇表落地 |

### 4.17 `IR-*` — 中间表示（1 个）→ `PAT-VAL-*`

| sc-mini 码 | 级别 | 含义 | 处置 | 父项目码 | 说明 |
|---|---|---|---|---|---|
| `IR-002` | error | predicate op has no server or client compilation | 映射 | `PAT-VAL-020` | 闭集谓词必须有服务端或客户端编译路径 |

## 5. 使用规则

1. **本表是唯一映射。** S4 RFC 引用并确认本表；任何变更必须先改本表，再改代码（`00-decisions.md` §11 第 8 条）。
2. **不得并行另定命名空间。** 引入某个码的那次改动，只能落地本表给它分配的号。
3. **未落地不等于不存在。** 标 `映射` 的码在对应任务完成前不会被任何 Go 代码发出；父项目码表已按 `active` / `reserved` 登记，二者不得混淆。
4. **spec 条款号不是诊断码。** `L1-*` / `L2-*` / `PROC-TRACE-001` 是 BM Spec 的规范条款号，格式相似但不是诊断码，锁步测试已显式排除，判据见 `reports/S2a.md`。
