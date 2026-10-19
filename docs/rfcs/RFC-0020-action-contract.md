# RFC-0020: Canonical Action Contract（G2 声明半边：crud 子集 · 合并 · 统一端点 sync 半边）

| Field | Value |
|-------|-------|
| **Status** | `accepted`（2026-10-09 owner 审阅通过：Q1–Q6 全部裁决，其中 Q1 推翻原稿 catalog 收敛默认；审阅记录见 [00-decision-rfc0020-review-2026-10-09.md](../planning/integrate-sc-mini/00-decision-rfc0020-review-2026-10-09.md)；§5/§16 已按裁决修订，阶段 B 可派发） |
| **Created** | 2026-10-09 |
| **任务** | [S5b-action-contract.md](../planning/integrate-sc-mini/tasks/S5b-action-contract.md) 阶段 A |
| **Closes** | [appendix-b G2](../../spec/appendix-b-open-decisions.md) 的**声明半边**（Declared Action 与 Lifecycle/CRUD/Capability 的统一契约）；事件半边（Domain Event / ActionRule / async / Outbox / 重试）明确推迟，见裁决 8 |
| **依据** | [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §7/§8 · [Palantir Ontology Action 路线图](../superpowers/plans/2026-08-13-palantir-ontology-action-roadmap.md) §3/§4 Phase 1–3 · [RFC-0019](RFC-0019-declared-service-export.md)（accepted，service/export 前置） · [RFC-0004](RFC-0004-workflow-bir-boundary.md)（draft，workflow 边界） |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.6（constraint 增 `precondition` 与 `on:`，**修订**） · [05-actions-and-capabilities.md](../../spec/05-actions-and-capabilities.md) §4.2/§5（投影降级家族与 ACT 码位，**修订**） · [04-expressions.md](../../spec/04-expressions.md) 诊断表（**修订**）——全部获批后另行派发，不在 S5b-B 顺手做（[RFC-0017](RFC-0017-unit-conversion.md) 头部纪律） |
| **Conformance** | 新 extension `actions.x6`（负例 + 闭集覆盖 + 确定性 golden，S5b-B 交付）；T2 迁移 sc-mini step 5 六 kind 全链路 + 五类负例 |
| **Reference** | sc-mini `SC/internal/bir/types.go` Action/Constraint · `SC/internal/pass/availability.go` · `SC/docs/action-availability.md` · `SC/docs/action-plan.md` · `SC/examples/mini-crm/run.sh` step 5 |

> **读者注意**：本文只做裁决，不实现任何代码（任务书「阶段 A：G2 RFC……写完停下等人审」）。
> 每项裁决给出**决定 + 理由 + 拒绝的方案 + 证据位置**。判定公式与求值顺序按任务书原文
> 固定在 §11，成为阶段 B 错误码语义的唯一依据。

---

## 1. Summary

一件事：把 CRUD 动词、lifecycle transition、command（Declared Service 消费）、export（import-export
投影）统一收敛到**派生的 Canonical Action Contract**——Pattern 是书写主视图，Contract 是
Normalize 后的只读派生视图，**不新增 BIR 的「暴露声明」块**（00-decisions §7）。

本文覆盖路线图 Phase 1 清单 + S5b 任务书的 8 个裁决点 + owner 特别指示的 `usable_in`
闭集检查（§12）+ 两个案例声明样例（§13）。路线图 Phase 1 清单的逐项落点见 §3。
执行范围按任务书裁定：Phase 3 只做「统一 Action 端点 + 参数校验 + 授权 + 前置条件 +
边守卫 + 事务（sync 与本地事务同进同退）」；Outbox、异步、重试、审计、OpenAPI、Agent
Tool 全部推迟并写入路线图执行记录（裁决 8、§15）。

---

## 2. 事实基础（本 RFC 的全部证据，逐条给出位置）

| # | 事实 | 位置 |
|---|---|---|
| F1 | crud Expand 硬编码 5 动词：`var crudActions = []string{"list","create","get","update","delete"}`，无参数面 | `internal/pattern/crud.go:9,34-39` |
| F2 | **`ActionGuard` 零消费**：写入方为 pattern 层四处——`internal/pattern/interaction.go:81,138-151`（add_guard/replace_if 合取）、`lifecycle.go:165-194`（transition `guard` 折成 ActionGuard）、`approval.go:401`、`crud_behaviors.go:145`；**读取方为零**——`internal/lower/endpoint.go:46-166` 从不读 `ep.Guards`（tir2.Guard 由 `Lifecycle.TerminalState`（:144-151）与 `Permissions.OwnershipField`（:158-164）另行派生）。全仓 `.Guards` 消费 grep 仅命中 pattern 层测试与 `tir2.Endpoint.Guards`（结构化两族 `terminal_state_deny`/`ownership_deny`） | Grep 实测（本表即证据） |
| F3 | WT lifecycle transition 已带 CEL `guard`（可选、互补校验 PAT-CONFLICT-001）——路线图「transitions[] 允许可选 when」在 WT 已以 `guard` 字段交付 | `patterns/registry/lifecycle.yaml:48-57,82` |
| F4 | kernel Constraint 的 kind 闭集 = `required\|unique\|validation\|invariant`，无 `precondition`、无 `on:`；spec 明写「`precondition` / `postcondition` 待 Level 3」 | `spec/02-kernel.md:211-229`（:226） |
| F5 | validation pattern 是 kernel Constraint 的结构化声明层（五类规则投影为 Constraint），无 `on:` | `patterns/registry/validation.yaml:36-52` |
| F6 | `usable_in` 闭集现为单值 `{action_effect}`（`usableInClosedSet`）；闭集外值报 CAP-021；单值闭集无法注册 `CheckClosedSetCoverage`（协议要求 ≥2），走 blind-spot 登记 + svc.021 负例钉住 | `internal/bir/capabilities.go:30-37,72-73`；`../planning/integrate-sc-mini/reports/S5-B.md` §3/§8.1 |
| F7 | 码表现状：CAP-001..010 **未注册**（codes.go 注释「S5b's batch」）；CAP-011..022 active（S5-B）；CAP-018 **reserved**（S5b Action effects 消费）；`ACT-*` 前缀零码；`PAT-CRUD-*`、`PAT-VAL-021`、`EXPR-PROJ-002` 均未占用 | `internal/diagnostic/codes.go:229-251`；Grep 实测 |
| F8 | S5-B 交付的 export 声明**无 `scope.set`**：`ExportScope` 注释「named-slice reference deliberately absent this round — its landing spot belongs to the S5b RFC」；export 路由 `GET {path}/export` | `internal/capir/types.go:671-686`；`../planning/integrate-sc-mini/reports/S5-B.md` §B.5 |
| F9 | sc-mini `Action{Name,Label,Kind,Entity,Service,Method,Path,Filters,Sorts}`；`Constraint{Name,Kind,When,Then,Message,On,Require}`——`On` 仅 `kind: precondition` 合法 | `SC/internal/bir/types.go:218-232,432-445` |
| F10 | sc-mini 可用性是派生合取（PS 场景 ∧ 生命周期动能 ∧ 事实前置 ∧ 集合参数 ∧ 授权）；position × from 相容表；`deriveActionPreconditions` 按 `on:` 并入谓词合取 | `SC/docs/action-availability.md`；`SC/docs/action-plan.md`；`SC/internal/pass/availability.go:518-544` |
| F11 | sc-mini step 5 六 kind 全链路断言：create 201 / list 200 / get 200 / update 200 / export 200（CSV 行数 = 表头+总数）/ command 200；负例：缺参 422、selection 空数组 422、selection 标量 422、delete 被引用 409 | `SC/examples/mini-crm/run.sh:631-780` |
| F12 | sc-mini command handler 求值顺序：bind JSON → required 参数逐项 422 → 手写 impl（failRule 优先于 500） | `SC/templates/gin/overlays/command_handler.go.tmpl:16-56` |
| F13 | 映射表：sc-mini ACT-001..010 → CAP-001..010（§4.7，D-code-3）；SVC-001..010 → CAP-011..020（§4.8，已落地）；CST-011/012 → PAT-VAL-015/016（§4.4）；SCP-001..008 暂不迁移、落点归本 RFC（§4.10） | [code-mapping.md](../planning/integrate-sc-mini/code-mapping.md) |
| F14 | sc-mini mini-crm `actions:` 块：业务实体 5 动词 + command（import/flag）+ export；**catalog 实体 CustomerSource 也声明全部 5 个维护动词**（父项目「catalog 只开 list」是比 sc-mini 更收紧的新默认，见裁决 1） | `SC/examples/mini-crm/business.ir.yaml:277-299,83-91` |
| F15 | 父项目 BIR **无实体 role 字段**；「catalog 实体」= lookup 宿主（`CatalogRole=lookup_catalog`）；lookup 不自发端点，「catalog is maintained through the companion crud pattern」 | `internal/pattern/lookup.go:106-130`；Grep 实测 internal/bir 无 role |
| F16 | 判定公式与求值顺序（任务书原文，00-decisions §7）；§8「规则因场景而异」：按业务操作 → 独立 Action + constraint `on:`；「不可改 x」= x 不在入参契约 | `00-decisions.md` §7/§8 |
| F17 | v1 等价硬要求：生命周期独立 transition 路由、直接更新状态字段的拒绝；v2 侧 GAP-006 已闭合（terminal 拒绝 = 端点结构化 guard） | `00-decisions.md` §12；S3a-2 报告 |
| F18 | 闭集谓词完整词汇：`is_empty / is_not_empty / equals / not_equals / is_true / is_false / one_of / ref_is_sentinel / greater_than / less_than` | `SC/internal/bir/types.go:446-461` |
| F19 | crm 样例已有 `capabilities: sync_erp_order`（usable_in: [action_effect]，errors: ERP_UNAVAILABLE retryable）——案例 2 的服务半边已存在，缺的只是 Action 声明与统一端点 | `examples/crm/business.ir.yaml:9-20` |
| F20 | WT presentation.yaml 现无 `view.actions`（PS 引用规则是面向 S6a 的前瞻裁决）；PS 管线顺序 PS Load → Interaction Expand → DP → Lower → Wire → Render | `examples/crm/presentation.yaml`；00-decisions §8 |
| F21 | roadmap §3.2 的有效执行条件与 00-decisions §7 公式**合取项相同、列举顺序不同**；固定求值顺序以 00-decisions/任务书原文为准（authorization 在前）——验收「同时违反授权与前置条件 → 返回授权环错误码」据此成立 | 路线图 §3.2；00-decisions §7 |
| F22 | EXPR-PROJ-001 在 WT 注册为 error（RFC-0018 收窄为「整体拒绝」），spec 04 表为 info——severity 分歧已登记；precondition 的 CEL 降级需要 info 档的独立码位 | `internal/diagnostic/codes.go:68-74`；`spec/04-expressions.md:156`；code-mapping.md §4.9 注 |

---

## 3. 路线图 Phase 1 清单覆盖表

| Phase 1 项 | 本 RFC 落点 | 备注 |
|---|---|---|
| G2 RFC 覆盖 Declared Action / Domain Event / ActionRule / Capability / Lifecycle 边界（边守卫 vs preconditions） | §4（Contract 与显式 action 面）、§5（preconditions）、§10（Domain Event/ActionRule 边界：整体推迟，边界声明见裁决 8） | 边守卫 `guard` 写 Transition（F3 已交付）；跨 case 带错误码的写显式 action/Constraint |
| 固定 Contract 字段、合并规则、边守卫归一化、错误码、事务语义、投影规则 | §4（字段）、§9（码）、§11（求值顺序与错误码）、§5/§11（投影：UI 可见 = 可投影部分） | 合并规则 = 单调合取 + 非单调主张报 ACT-001/002 |
| 更新 Actions/Processing/Conformance/Versioning/Lifecycle Pattern 与追溯表 | §14 Spec impact（获批后另行派发，不顺手做） | 本轮不改规范文件 |
| `level3.actions` Profile 明确为实验规范 | §4.4：语义按 spec 05 的 Level 3 定位；conformance 走独立 `actions.x6`，**不并入 Level 2 Core Coverage Matrix** | 遵 roadmap §5 纪律 |
| BIR Schema（transitions 可选 when / transition.cases 携带归一化 when） | §4.2：WT 的 BIR `0.2` 已含 transition `guard`（F3），**不升 0.3**；`actions:` 顶层段与 Constraint `precondition/on:` 为可选增量 | 版本演进登记为 owner 待审问题 Q3 |
| Domain Event / ActionRule 伴随 Schema | 推迟（裁决 8）——事件半边整体留给后续 RFC | 不写死枚举 |
| 选定两个独立案例 | §13（订单审批后通知；含失败与重试路径的动作） | 声明样例形态 |

---

## 4. 裁决 2：Action Contract 的字段、CapIR 落点与作者面

> 裁决点顺序按任务书 1–8 展开（§5=裁决 1，§6=裁决 3，§7=裁决 4，§8=裁决 5，
> §9 前半=裁决 6，§10=裁决 7，§15=裁决 8）。本节先立契约骨架，后续裁决引用它。
>
> **非当前 Level Profile 符合性要求。** 本节 Contract 字段集与 CapIR 落点属 Future Level 3 /
> `accepted` 未吸收；当前 Level 2 Profile 不含 Action Contract（见 §11 首注）。

### 4.1 决定

**Contract 是派生的只读视图**。CapIR 新增：

```go
// internal/capir（S5b-B 落地，字段集本节固定）
EntityCapabilities.ActionContracts []ActionContract
```

字段集 = 路线图 §3.3 最小集 + sc-mini 的 `kind` + `bindings`（任务书原文），逐字段处置：

| 字段 | 形状 | 来源 | 本轮消费方 |
|---|---|---|---|
| `id` | `<app>.<entity>.<name>` 全限定可读 ID（禁随机 UUID） | 派生（crud 参数/lifecycle action 名/显式声明） | `scc actions` 视图、PS 引用（§9）、conformance golden |
| `name` | 裸符号 `^[a-z][a-z0-9_]*$` | 同上 | 同上 |
| `subject` | 宿主实体 | 各来源 | lowering、DP |
| `kind` | 闭集 **{list, get, create, update, delete, command, export, transition}**（8 值） | 派生：crud 参数→前 5；capabilities effects→command；import-export→export；lifecycle→transition | L4 method/path 约定（§4.3）、vue 动作入口、闭集覆盖检查 |
| `bindings` | 参数绑定列表 `[]{param, from, field?}`，`from` 闭集 **{path, body, subject, selection}** | command：显式声明；transition/get/update/delete：默认 `{param: id, from: path}`；create/update：L1 写投影字段，`from: body` | 统一端点参数校验环（§11） |
| `parameters` | 类型化调用契约 = bindings ×（service inputs 或 L1 写投影） | 派生 | parameters_valid 环 |
| `preconditions` | `[]`（闭集谓词或 CEL，两形态互斥，§6） | kernel Constraint `kind: precondition` + `on: [name]` | 前置环、前端 disable |
| `authorization` | **派生引用**：rbac `RoleGrant.Actions` 按名匹配，与 ownership 组成 `rbac_object_allows ∧ (ownership_grant ∨ rbac_wide_grant)`（析取 grant + 合取收紧，与 Profile 同形；见 §14.1）；field-security 写面（Profile 外）只能合取叠加 | PermissionPolicy 派生 | 授权环（§11）。显式 action 块**不设** authorization 字段——单一事实源是 rbac pattern |
| `transition.cases` | `[]{from, to, guard?}`（`guard` = lifecycle 的 CEL 边守卫，归一化进 cases） | lifecycle Normalize | case_allowed 环 |
| `guards` | 合取守卫集：CEL（现 ActionGuard，F2）+ 结构化族 `terminal_state_deny`；ownership 的**身份半边归 authorization 环**（§14.1），`ownership_deny` 降为空操作保留位置 | ActionGuard 合取 + Lifecycle 派生 | 边守卫环（§11 第 5 环） |
| `transaction` | `sync`（本地原子性；与主体变更同进同退） | 固定值 | 事务边界（裁决 8） |
| `effects` | `[]{service, mode}`，`mode` 闭集本轮 **{sync}** | 显式 action 块 | command 执行（RFC-0019 service 三件套） |
| `errors` | 服务错误码集（retryable 透传） | `ServiceCap.Errors` 派生 | 契约视图、T2 失败路径 |
| `source` | SourceRef（pattern / transition / 显式声明三来源） | 各来源 | 追溯（B.1 保留 SourceRef） |
| `idempotency` | — | — | **推迟**：async/Outbox 推迟 ⇒ 无投递幂等键；无消费方不落地（纪律：新增字段必须有消费方） |
| `returns` | — | — | **推迟**：本轮 command 统一返回 `{ok: true}`（sc-mini F11/F12 实测形状）；类型化返回留待消费方出现 |
| `status`（资源演化） | — | — | **推迟**：属路线图 Phase 6（稳定身份与演化诊断） |

### 4.2 作者面（不新增「暴露声明」块）

- **crud 动词**：crud pattern `actions` 子集参数（裁决 1，§5）。**不得**在 actions 块里声明
  `kind: list/get/create/update/delete`——那是 pattern 派生面；显式声明结构动词 → CAP-003
  （映射表 §4.7 预排号位，语义收窄）。
- **transition**：lifecycle `transitions[]`（含 `guard`）——唯拓扑事实源，隐式派生同名
  Action（`<app>.<entity>.<action>`）。
- **export**：import-export pattern 的 export 块（S5-B 已交付）派生 `kind: export` 合约。
- **command 与 enrichment**：BIR **应用级顶层 `actions:` 段**（与 `capabilities:` 同级，
  sc-mini/路线图双重先例），**仅承载 enrichment 与非 pattern 动作**：

```yaml
actions:
  - name: sync_to_erp          # 裸名；Contract id = crm.visit.sync_to_erp
    entity: Visit              # 宿主（CAP-004 校验已声明）
    kind: command              # 本轮闭集 {command}（CAP-003）
    effects:
      - service: sync_erp_order   # CAP-018（存在）→ CAP-002（usable_in）→ CAP-PROJ-001 链
        mode: sync               # 本轮仅 sync（CAP-019 形状域扩展）
    bindings:                    # service inputs 的调用侧绑定（RFC-0019 §3：from/field 归此处）
      - { param: order, from: path, field: id }
      - { param: note,  from: body }
```

  - **enrichment 条目**（给派生动作补跨 case 前置/effects）：`name` + `entity` 命中派生
    合约（如 lifecycle 的 `approve`），**省略 kind**（校验须与派生 kind 一致，不一致 → ACT-002）。
  - `label`、`position`、`dialog`、`overlay`、`method`、`path` **全部不进 BIR**（呈现/Target
    词汇；00-decisions §7「method/path 覆盖不迁移」；sc-mini F9 对照）。
- **preconditions 不写在 actions 块**：落在 kernel Constraint `kind: precondition` + `on:`
  （裁决 3，§6）——sc-mini 原生形状（F9），使前置可挂到**派生** transition 动词而无需
  enrichment。

### 4.3 L4 命名约定（不支持覆盖）

| kind | method / path | 依据 |
|---|---|---|
| list / get / create / update / delete | rest_resource 动词（`GET /{res}`、`GET /{res}/{id}`、`POST /{res}`、`PUT /{res}/{id}`、`DELETE /{res}/{id}`） | crud 现状（crud.yaml expansion） |
| transition | `POST /{res}/{id}/transitions/{action}` | **v1 等价硬要求**（F17；lower/endpoint.go:136 注释同形） |
| command | `POST /{res}/commands/{action}`（集合级；行参数经 body 注入） | sc-mini 实测（F10/F11：`/api/customers/commands/import_customers`） |
| export | `GET /{res}/export` | S5-B 已交付（F8） |

### 4.4 确定性与派生位置

- 派生 pass 位于 Pattern Expand + ApplyInteractions（guard 合取完成）之后、Lower 之前。
- 输出排序 `(subject, name)`；同一 `(subject, name)` 不得有两个合约（撞 → ACT-001）。
- 同一语义不同声明顺序 → Contract 输出**逐字节一致**（T0 确定性 golden，阶段 B 验收原文）。
- `kind` 8 值闭集注册 `CheckV2ClosedSetCoverage`（≥2 满足；每个取值改变产物：端点/线缆各不相同）。
- `EndpointCap.Actions` 降为**派生兼容字段**：真值来源是 Contract；Normalize 保证两者一致
  （不一致 = 编译器 bug，PAT-INV-001 域）；lower 等既有消费方继续读它，不强制改线。
- **`EntityCapabilities.Services` 不新增**（闭合 RFC-0019 §3 留给 S5b 的开放项）：effects[].service
  引用本身就是实体侧视图，再加字段即零消费（纪律 5）。RFC-0019 允许本 RFC 裁决此形状。

### 4.5 理由

- 「Pattern 主视图 / Contract 派生视图 / 禁双边对写」是路线图 §1–§3 锁定纪律与 00-decisions
  §7 的交集；actions 块只做 enrichment 使「CRUD 闭集装不下导入这类非 CRUD 能力」
  （sc-mini action-plan 的原始动机）不再需要第二个暴露面。
- 无消费方字段（idempotency/returns/status）不落地：闭集取值必须改变产物的反向应用
  （RFC-0019 §4 同款判据）。
- `bindings` 四来源是 sc-mini `from: input|row|selection` 的超集：`row` 按 sc-mini 实测拆为
  `path`（行寻址端点的路由参数）与 body 注入两形态；`subject`（当前主体）是父项目
  principal 类型的自然注入位，服务端注入、不可客户端伪造。

### 4.6 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| actions 块复刻 sc-mini 全形状（含 label/method/path/filters/sorts） | method/path 覆盖不迁移（00-decisions §7）；filters/sorts 归 search L3；label 是呈现词汇 |
| 显式 action 声明 `authorization` | 复制授权矩阵（路线图 §3.3 明言「不复制」）；rbac 是单一事实源 |
| EntityCapabilities.Services 派生引用视图字段 | 零消费方（F6 判据）；effects[].service 已是引用 |
| Contract 落 `idempotency/returns/status` 空字段 | 死字段；async/Phase 6 推迟后无产物变化 |
| precondition 写在 actions 块（路线图 §3.1 示例形状） | 挂不到派生 transition 动词（除非全部 enrichment 化）；sc-mini Constraint+on 是已验证形状（F10） |

---

## 5. 裁决 1：crud `actions` 子集参数与诊断码

### 决定

crud pattern 新增参数（`patterns/registry/crud.yaml` + `crud.go` Expand）：

```yaml
patterns:
  - name: crud
    params:
      actions: [list, get, create, update, delete]   # 闭集子集；缺省 = 5 个全开
```

- **默认 5 个全开**（业务实体，向后兼容：不写参数 = 现行为，golden 不动）。
- **catalog 实体（lookup 宿主，F15）默认同样 5 个全开**（owner 2026-10-09 审阅裁决：
  **不采纳原稿的 `[list]` 收敛默认——字典表需要支持后台维护**，记录见
  `../planning/integrate-sc-mini/00-decision-rfc0020-review-2026-10-09.md`）。
  需要收紧为只读时显式声明 `actions: [list]`（子集参数对所有实体一致可用）；
  sentinel/display 列保护守卫不变（lower/endpoint.go:99-108），维护端点的写保护由
  该守卫承担。与 sc-mini（F14：CustomerSource 声明全 5 动词）行为一致，零语义漂移。
- `EndpointCap.Actions` / 端点 / 页面随子集收敛；`list` 必在集合内（无 list 的 crud 无
  意义，空集/缺 list → PAT-CRUD-003）。
- **诊断码**（PAT 族新号，任务书「从 sc-mini 结构类的 ACT 码迁到 PAT」；sc-mini ACT-003/002
  的语义在此面落位）：

| 码 | 级别 | 条件 | 对应 sc-mini |
|---|---|---|---|
| `PAT-CRUD-001` | error | `actions` 参数含闭集 {list,get,create,update,delete} 之外的值 | ACT-003（kind 越界）在参数面的落点 |
| `PAT-CRUD-002` | error | `actions` 内重复项 | ACT-002（重复名）在参数面的落点 |
| `PAT-CRUD-003` | error | `actions` 为空集或不含 `list` | ACT-009 的构造化近邻（死 pattern 实例） |

### 理由

- 默认全开保持 v1/v2 既有 golden 零扰动（F1 现值即全开）；catalog 默认全开与
  sc-mini 行为一致（F14），字典维护端点的写面由 sentinel/display 守卫保护
  （lower/endpoint.go:99-108），无需在动词默认值上做安全收敛。
- 专用码（不复用 PAT-002 泛化的 params_not_well_formed）：闭集越界要有精确负例
  （负例先行纪律），且 PAT-CRUD 族与 PAT-ATT/PAT-SRCH/PAT-VAL 族命名惯例一致。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| 复用 PAT-002（params_not_well_formed） | 负例断言不精确；闭集覆盖检查需要可点名的新码 |
| catalog 强制只读（禁止显式开维护动词） | 与 lookup「maintainable catalog」意图（lookup.go:122-124）直接冲突；sentinel 保护已证明维护端点合法 |
| 空集合法（crud 只为 schema 存在） | `EmitSchema` 不需要 crud pattern 实例承载；死实例违反闭集取值必须改变产物 |

---

## 6. 裁决 3：preconditions 的两种形态

### 决定

kernel Constraint（spec 02 §2.6）扩展（**修订 spec 02**，§14）：

```yaml
constraints:
  - name: approve_requires_lines
    kind: precondition                      # 新 kind（修订 spec 02 §2.6 闭集）
    on: [approve]                           # 动作名（宿主合约词汇内，PAT-VAL-015）
    require:                                # 形态一：闭集谓词（与 interact/RuleBinding 共用闭集，F18 十算子）
      field: lines_present
      op: is_true
    message: 无行项目不可审批
  - name: vip_discount_gate
    kind: precondition
    on: [apply_discount]
    expression: "customer.level == 'vip' && total >= 1000"   # 形态二：CEL（服务端唯一）
    message: 仅 VIP 大额订单可申请折扣
```

- **形态一（闭集谓词 `require`）**：可投影——前端 disabled（谓词编译为前端守卫）+
  服务端 422（`precondition_failed`，§11 第 4 环）。
- **形态二（CEL `expression`）**：**只在服务端执行**；发 info 级投影降级诊断
  **`EXPR-PROJ-002`**（新号：EXPR-PROJ-001 已被 RFC-0018 收窄为 error「整体拒绝」，
  F22；本形态是合法声明的降级，非拒绝）。
- `require` 与 `expression` **互斥**（同条声明两者 → PAT-VAL-016 域）。
- 诊断：`on` 引用未知动作 → PAT-VAL-015（CST-011 既映射，语义扩到 §7 的 validation）；
  `require` 谓词形状非法 → PAT-VAL-016（CST-012 既映射）。

### 理由

- D-expr 判据（00-decisions §1）：需要前端可见（按钮 disabled）⇒ 闭集谓词；只在单一
  运行时求值 ⇒ CEL。两形态并存且互斥，正是判据的直接形式化。
- 形态一与 interact/RuleBinding 共用同一谓词闭集（F18），SC 已验证同一条 Constraint
  同时编译前端 disabled 与服务端 422（`SC/internal/pass/availability.go:317-359` 的
  validation→verb 派生与 `:518-544` 的 on: 合取）。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| 只留闭集谓词形态 | 任务书原文两形态并列；跨字段数值比较（greater_than/less_than）之外的复杂门在真实业务（F19 ERP 同步门槛类）存在 |
| CEL 也投影前端（编译 JS） | D-expr 红线：CEL 只在单一运行时求值；sc-mini action-plan「不新增从字符串编译 JS 的函数」 |
| EXPR-PROJ-001 复用为 info | 与 RFC-0018 注册的 error 语义（codes.go:74「rejected rather than degraded」）冲突；severity 是码语义的一部分 |

---

## 7. 裁决 4：constraint `on: [action]` 扩展到 validation 与「入参契约 = L1 写投影」

### 决定

- `on: [action_name]` 的合法 kind 闭集从 `{precondition}` 扩为 **`{precondition, validation}`**
  （00-decisions §8 原文；sc-mini 只有 precondition 支持 `on`，F9）。
- 语义：
  - `kind: precondition + on: [X]`：X 执行的**准入**判定（拒绝 → 422 `precondition_failed`）；
  - `kind: validation + on: [X]`：仅在**经动作 X 的写路径**上生效的数据校验（如「approve 时
    remark 必填」）；无 `on` 的 validation 对全部写路径生效（create/update/每个 transition）。
- **「不可改 x」的表达**（00-decisions §8 原文）：x 不在动作 X 的入参契约里——入参契约
  = **DP L1 的写投影**（create/update 全量；transition 再 ∩ lifecycle `field_rules` 的
  editable 切片，S3a-2 已交付 StateRules）。带 x 的请求体到达 → 422 `parameters_invalid`
  （§11 第 2 环），不是 guard。
- 诊断：
  - `on` 引用未知动作（两种 kind）→ PAT-VAL-015（CST-011 映射，语义按本裁决扩展）；
  - `on` 声明在不支持动作限定的 kind（required/unique/invariant）→ **`PAT-VAL-021`**
    （新号：PAT-VAL-005..020 已被 CST-001..015 + IR-002 占满，F13）。

### 理由

- 「规则因场景而异」的判据（00-decisions §8）：绕过页面直调 API 也算业务错误 ⇒ 规则进
  BIR 并按动作限定。validation+on 是「按业务操作」的另一半（precondition 管准入，
  validation 管数据形状），两者共用 `on:` 机制避免第二套限定语法。
- 「不可改 x」走 L1 写投影而非 guard：写投影是 DP 已交付机制（S1/S3c），422 语义与
  parameters_valid 环对齐；guard 表达「此刻不允许」而非「此字段不存在」。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| 新增独立 `action_rules:` 声明面 | 第二作者面；Constraint+on 是 sc-mini 已验证形状（F10） |
| 「不可改 x」用 ActionGuard 表达 | 混淆「字段缺席于契约」与「谓词拒绝」两种语义；写投影已有授权裁剪同款机制 |
| `on:` 开放给 invariant | invariant 语义是「始终成立」，按动作限定自相矛盾 |

---

## 8. 裁决 5：命名切片（scope）的落点

### 决定

**采纳候选一**：命名切片的唯一声明落点 = **search pattern 的编译期命名切片**（`saved_views`
机制改编译期声明）：

```yaml
patterns:
  - name: search
    params:
      fields: [status, channel, customer]     # L3 过滤面（切片谓词只能引用这里的字段）
      slices:                                  # 命名切片：L3 filter keys 上的闭集谓词合取
        - name: done_visits
          filter: [{ field: status, op: equals, values: [done] }]
        - name: phone_channel_this_week
          filter: [{ field: channel, op: equals, values: [phone] }]
```

**否决候选二**（lifecycle 每个 state 自动派生同名切片）：状态等值切片是「枚举字段等值
谓词」的特例——宿主把 lifecycle 字段声明进 search 过滤面即可表达；自动派生会引入第二套
「名字→谓词」规则与 SCP 平行的第二族校验，且前端的状态可见性已由 lifecycle 动能
（from 集，`lifecycleVerbEnabledWhen`）承担，不需要切片。

**实现推迟**：S5b-B 的阶段 B 清单（任务书 B.1–B.6）不含切片；本裁决只固定落点与词汇，
实现归首个消费方批次（S6a 的 PS `bind.set` 接入，或 export `scope.set` 需求出现时）。
在实现落地前：

- `ExportScope.set` 继续缺席（维持 S5-B 现状，F8 注释的另一半闭合）；
- PS `bind.set` 不可用（PRES-027 保持 reserved）；
- **SCP-001..008 改判「映射 → PAT-SRCH 族新号」**（现暂不迁移，F13 §4.10）：切片名/
  重复/形状/引用/谓词校验随实现落 PAT-SRCH 族，号位由落地批次与 S2a 确认；映射表同步
  照 RFC-0018 先例（S4-B 落地时同步）由实现批次执行。

### 理由

- 切片本质 = 命名的行集谓词；行集谓词的既有闭集 = L3 filter 面（DP L3，S3c 交付）。
  落点与 filters 同源，保证 list 请求 / export 过滤 / 切片三者共享同一形状来源
  （RFC-0019 裁决 4 的 D-expr 判据延伸：同一过滤形状编进多处 ⇒ 闭集）。
- sc-mini 实证「导出新客户 = 命名切片 × 导出投影」（action-availability.md「与指标的
  同构」节）：切片只被 PS bind 与 export scope 引用，两者都只点名、不写谓词——
  名字必须是已声明闭集。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| 都否决（切片无限期搁置） | PS bind.set（PRES-027）与 export scope.set（F8）是已登记的真实消费位；只裁决落点不花钱，搁置会让两码位悬空 |
| 实体级 `scopes:` 块（sc-mini 形状） | 与 filters 平行的第二套行集声明；加厚 BIR（00-decisions §0 否决路线的同款理由） |
| lifecycle state 自动派生 | 见上；表达力子集 + 第二命名机制 |

---

## 9. 裁决 6：PS `view.actions` / `bind` 如何引用 Action Contract

### 决定

- `view.actions[].action` **只能引用已存在的 Contract ID**（该视图实体的合约词汇内）；
  未解析 → PRES-016（sc-mini「not declared for that entity」语义重指向 Contract）。
- `bind.set` / `bind.range` 只能引用**已声明的切片名 / ranges 名**（PRES-027/028）；
  切片未实现 ⇒ `bind.set` 本轮不可用（§8）。
- PS **零新增语义**：不新增动作、不写谓词、不改 method/path；同一动作多次出现须 label
  （PRES-026）；`position/dialog/overlay` 等 command 壳词汇是 S6a Interaction Pattern 的
  呈现面（PRES-049/050/056/057 已映射），不进本 RFC 的合约语义。
- 前瞻接口（写给 S6a）：PS 只组织动作入口的呈现（点名、文案、位置、冻结 bind）；
  动作的业务语义（可用性合取、错误码、参数契约）全部来自 Contract——「UI 可见 =
  PS 场景 ∧ allowed 可投影部分」（§11）的可投影部分由合约侧派生（from 集、闭集前置、
  terminal deny），PS 不复制这些谓词。
- 现状衔接（F20）：presentation.yaml 尚无 `view.actions`；S5b-B 的 v2 vue 动作入口消费
  Contract 派生的**默认动作集**（transition 进表单/行、update/delete 进行内、command 按
  bindings 默认位置），PS 组织面留给 S6a。

### 理由

- 「Presentation 只决定动作入口的组织与显示，不改变 Action 业务语义」是路线图 Phase 4
  原文；sc-mini `buildViewActions` 的 disabled 语义（bind 未声明/重复无 label）全部来自
  BIR 事实派生（F10），PS 只点名。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| PS 可声明 advisory 前置（收紧式 when） | 那是 §8「规则因场景而异-不算业务错误」的 advisory 通道，属 S6a interact 词汇（00-decisions §8 已裁决其形态），不是 view.actions 的职责 |
| PS 引用放宽到「实体+kind」模糊匹配 | 合约 ID 是稳定身份（§4.1）；模糊匹配会造出第二套动作命名 |

---

## 10. 裁决 7：诊断码（ACT 只留合并冲突；ACT-001/002 撞号处置）

> **非当前 Level Profile 符合性要求。** 本节 CAP/ACT 码位属 Future Level 3 / `accepted` 未吸收；
> 当前码表以 [spec/05 §5](../../spec/05-actions-and-capabilities.md) 为准。

### 决定

**`ACT-*` 只留给 Action Contract 的合并冲突**（D-code-3、映射表 §1.2、任务书原文）。

**ACT-001/002 撞号处置**：sc-mini 的 ACT-001/002（name 模式/重复名）按 S2a 映射落
`CAP-001/002`（映射表 §4.7 既定）；父项目 spec 05 §5 原定义的 ACT-001（未知 EventName）/
ACT-002（Action 编排冲突）**由本 RFC 重定义为合并冲突码**（**修订 spec 05 §5**，§14）——
ActionRule/事件词汇推迟（裁决 8），其未来诊断码届时另配；重定义后 ACT 族语义自洽。

**S5b-B 落地的 ACT 码**（Phase 2 冲突诊断的号位固定）：

| 码 | 级别 | 条件 | 对应路线图 Phase 2 项 |
|---|---|---|---|
| `ACT-001` | error | Action ID 冲突：同一 `(subject, name)` 两个来源（显式×显式、显式×派生撞名） | 「重复 ID」 |
| `ACT-002` | error | 非单调合并主张：显式 action 改 transition 拓扑/`cases[].guard`、重复状态条件、声明 kind 与派生不符、直接赋值 lifecycle 状态字段 | 「冲突 transition / 状态条件与边守卫重复 / 非法状态写入 / 参数冲突」的主码 |

（`(from, action)` 条件路由分裂仍由 lifecycle 层 PAT-CONFLICT-001 承担——lifecycle.yaml
:48-57 既有语义，不进 ACT 族。）

**CAP-001..010 落位明细**（映射表 §4.7 既定号位，S5b-B 按此落地；「S5b's batch」注释
F7 兑现）：

| 码 | S5b 语义 | 对应 sc-mini | 状态 |
|---|---|---|---|
| `CAP-001` | actions[].name 不匹配 `^[a-z][a-z0-9_]*$` | ACT-001 | 落地 |
| `CAP-002` | 同宿主重复 action name | ACT-002 | 落地 |
| `CAP-003` | actions[].kind ∉ 本轮闭集 `{command}`（结构动词不可显式声明，语义收窄） | ACT-003 | 落地 |
| `CAP-004` | actions[].entity 非已声明实体 | ACT-004 | 落地 |
| `CAP-005` | command action 的 effects 缺 service 引用（语义从「无 service」修订到 effects 面） | ACT-005 | 落地 |
| `CAP-006` | enrichment 条目声明 effects（非 command 却带副作用主张） | ACT-006 | 落地 |
| `CAP-007` | 孤儿动作：显式 action 无任何 pattern/service 来源支撑 | ACT-007 | 落地 |
| `CAP-008` | list 的 filter/sort 越界 | ACT-008 | **reserved（构造消除）**：filters/sorts 归 search L3，actions 块无此字段；号位不挪用（照 PAT-RPT-006 先例） |
| `CAP-009` | 第二个 list action | ACT-009 | **reserved（构造消除）**：list 暴露由 crud 参数唯一决定 |
| `CAP-010` | action service kind mismatch | ACT-010 | **reserved（构造消除）**：RFC-0019 后 service 无 kind 二分、export 非 service；usable_in 不符走 CAP-002（spec 既有） |

**PAT 族新号汇总**：PAT-CRUD-001..003（裁决 1）、PAT-VAL-021（裁决 4）、EXPR-PROJ-002
（裁决 3）。全部先写 `negative_patch` 负例（改动前不触发、改动后触发）。

**既有码消费**（不新配）：CAP-018（effects 引用未声明 service，reserved→active）、
CAP-002/CAP-PROJ-001（usable_in 链，RFC-0019 §8 既定）、PAT-VAL-015/016（on/require，
映射表 §4.4 既定）、PRES-016/026/027/028（S6a 落地）、PAT-CONFLICT-001（guard 互补）。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| ACT-003 起排（保留 spec 05 原义给 ActionRule） | 与 D-code-3「ACT-* 留给合并冲突」直接冲突（ADR-0001 accepted）；两个死号占用族首 |
| sc-mini ACT-001..010 原号迁移 | 与父项目 spec §5 撞号（00-decisions §10 原文）；S2a 已裁决映射 CAP |
| 合并冲突码复用 PAT-CONFLICT-001 | 该码是 pattern 声明冲突（lifecycle guard 互补），非合约合并语义；负例无法精确断言 |

---

## 11. 判定公式与求值顺序（任务书原文，阶段 B 错误码语义的唯一依据）

> **非当前 Level Profile 符合性要求。** 本节的 Action Contract 与六环表属 Future Level 3 /
> `accepted` 未吸收（`spec/05` 表头仍是 Future Level 3）。当前 Level 2 Profile 的授权合取以
> [level-2-profile.md §6](../../spec/level-2-profile.md) 为准：
> `effective = lifecycle_allows ∧ rbac_object_allows ∧ (ownership_grant ∨ rbac_wide_grant)`
> ——**析取 grant + 合取收紧**。本节只锁阶段 B 的运行时错误码语义，不改 Profile 纳入范围。

```text
allowed = authorization ∧ parameters_valid ∧ case_allowed(lifecycle from + when)
        ∧ preconditions ∧ action_guards ∧ binding_complete
UI 可见 = PS 场景 ∧ allowed 可投影部分
```

服务端按固定顺序求值（roadmap §3.2 的合取项相同、列举顺序不同，F21；**求值顺序以本表
为准**），每环一个稳定拒绝码：

| 环 | 顺序 | 判定内容 | 拒绝码（runtime） | HTTP |
|---|---|---|---|---|
| authorization | 1 | `rbac_object_allows`（RoleGrant 动作名匹配）∧ `(ownership_grant ∨ rbac_wide_grant)`——**析取 grant + 合取收紧**，与 [level-2-profile §6](../../spec/level-2-profile.md) 同形；field-security 写面（Profile 外）只能合取叠加。**ownership 身份校验失败 MUST 在本环拒绝**（§14.1） | `authorization_denied` | **403** |
| parameters_valid | 2 | 请求体对入参契约（L1 写投影 / service inputs）：类型、闭集、必填形状 | `parameters_invalid` | 422 |
| case_allowed | 3 | `transition.cases` 中 `from` 匹配当前状态且 `guard` 成立（或为空） | `case_not_allowed` | 422 |
| preconditions | 4 | 闭集谓词与 CEL 全部成立（Constraint message 透传） | `precondition_failed` | 422 |
| action_guards | 5 | CEL 守卫（ActionGuard 合取）+ 结构化守卫（terminal 等；**不含** ownership 身份半边，见勘误 §14.1） | `guard_failed` | 422 |
| binding_complete | 6 | 绑定值齐全（selection 非空数组、path 参数存在、subject 已认证注入） | `binding_incomplete` | 422 |

- **UI 可见的可投影部分** = `case_allowed` 的 from 集（`lifecycleVerbEnabledWhen` 形态）∧
  闭集谓词前置 ∧ terminal deny（`rowActionEnabledWhen` 形态）；CEL 前置/CEL 守卫/
  authorization 不投影（EXPR-PROJ-002 只覆盖 CEL 前置的降级通告）。
- 阶段 B 验收原文（任务书）：构造同时违反授权与前置条件的请求，返回的错误码必须是
  **授权那一环的**（顺序 1 < 4 的直接推论）。
- sc-mini 实测锚点（F11/F12）：缺参/空选择/标量载荷 422；delete 被引用 409（关系守卫，
  属 on_delete 语义，不在六环内）；command handler 的 bind→required→impl 顺序与
  环 2→6→执行一致。
- CRUD update 直接改 lifecycle 状态字段 → `case_not_allowed`（GAP-006 v2 侧已闭合的
  拒绝规则归入本环语义，阶段 B 负例）。

---

## 12. usable_in 闭集检查（owner 特别指示）

**裁决：保持单值 `{action_effect}`，不新增合法值。** 显式登记理由：

1. 本 RFC 引入的全部新消费位——preconditions 两形态（§6）、transition 边守卫
   （`guard`，F3）、constraint `on: validation`（§7）——**都不引用 Service**：它们是
   拒绝路径（无副作用），BM-SPEC §3.1 的分层失守警告要求副作用只从 Action effect
   进入；precondition/guard 里出现 Service 由既有 `CAP-KIND-001`（spec MUST）拦截，
   不需要也不允许新的 `usable_in` 取值。
2. `computed` / `validation` 的服务引用维持 RFC-0019 裁决 2 的推迟（闭集外取值是
   error 而非 warning，CAP-021）。
3. **CheckV2ClosedSetCoverage 盲区维持现状**（F6：≥2 值协议下单值闭集无法注册）：
   blind-spot 登记列表 + svc.021 负例钉住的形态不变（S5-B §3 归并点）。
4. **转正注册要求**（写给未来扩值任务）：若后续 RFC 为 `usable_in` 增加合法值
   （如 `workflow_step`、`agent_tool`、或本 RFC 评估过的 `action_precondition` 类），
   该任务 MUST 同时：(a) 扩 `usableInClosedSet` 并接通该值的运行时与投影降级；
   (b) 闭集达到 ≥2 后将单值盲区**转正注册**进 `CheckClosedSetCoverage`；(c) 同步
   code-mapping.md 与 spec 05 §2.2 的 UseSite 词汇；缺一不得扩值。

---

## 13. 两个案例（声明样例，Informative）

### 案例 1：订单审批后通知（边守卫 + 跨 case 错误码前置 + sync effect）

```yaml
# business.ir.yaml（SalesOrder：draft → pending → approved/rejected）
entities:
  - name: SalesOrder
    label: 销售订单
    fields:
      - { name: total_amount, type: money }
      - { name: lines_present, type: boolean }
      - { name: status, type: enum, values: [draft, pending, approved, rejected] }
      - { name: remark, type: string }
    patterns:
      - name: crud
      - name: lifecycle
        params:
          field: status
          states: [draft, pending, approved, rejected]
          initial: draft
          terminal: [approved, rejected]
          transitions:
            - { from: draft,   to: pending,  action: submit }
            - { from: pending, to: approved, action: approve, guard: "total_amount <= 10000" }
            - { from: pending, to: rejected, action: reject }

# 跨 case 前置（作用于 approve 的全部 case；approve 时 remark 必填 = validation + on）
constraints:
  - name: approve_requires_lines
    kind: precondition
    on: [approve]
    require: { field: lines_present, op: is_true }
    message: 无行项目不可审批
  - name: approve_remark_required
    kind: validation
    on: [approve]
    target: remark
    expression: "remark != null && remark != ''"
    message: 审批通过必须填写备注

# enrichment：approve 派生合约补 sync effect（通知落库，与状态变更同事务）
actions:
  - name: approve
    entity: SalesOrder
    effects:
      - service: record_approval_notification   # capabilities 里已声明的 service
        mode: sync
```

派生合约（示意，`scc actions` 输出之一）：

```yaml
- id: app.salesorder.approve
  name: approve
  subject: SalesOrder
  kind: transition
  transition:
    field: status
    cases:
      - { from: pending, to: approved, guard: "total_amount <= 10000" }
  preconditions:
    - { name: approve_requires_lines, form: predicate }     # 可投影：前端 disabled
  parameters: { bindings: [{param: id, from: path}], write_projection: "L1 ∩ field_rules[pending].editable" }
  guards: []                                                  # terminal_deny 作用于 update/delete，不在本约
  effects: [ { service: record_approval_notification, mode: sync } ]
  transaction: sync
```

覆盖：命令（transition）、迁移（from 集）、边守卫（guard）、跨 case 前置（错误码 =
`precondition_failed` + message）、validation+on（approve 时 remark 必填）、副作用
（sync effect 与状态变更同进同退）。

### 案例 2：不同业务域中包含失败与重试路径的动作（crm 现成语料，F19）

```yaml
# capabilities 半边已存在（examples/crm/business.ir.yaml:9-20）：
#   sync_erp_order：inputs [order(reference Visit, required), note(string)]，
#   errors [ERP_UNAVAILABLE retryable: true]

actions:
  - name: sync_to_erp
    entity: Visit
    kind: command
    effects:
      - service: sync_erp_order
        mode: sync
    bindings:
      - { param: order, from: path, field: id }
      - { param: note,  from: body }
```

失败路径（阶段 B T2 断言）：service 返回 `ERP_UNAVAILABLE` → **本地事务回滚**（sync
语义：与主体变更同进同退，主体无变更时即无副作用落库）→ 响应携带稳定错误码
`ERP_UNAVAILABLE`（retryable: true 透传给调用方，**本轮无自动重试**——重试归裁决 8
推迟项）。失败重试的完整半边（Outbox/至少一次投递/幂等键）推迟登记见 §15。

---

## 14. 与已 accepted 规范的一致性（修订标记）

本 RFC 引入以下已 accepted 规范未定义/已变更的语义，**获批后统一派发修订**（S5b-B 不顺手做，
RFC-0017 头部「实施任务 MUST 单独派发，不得顺手实现」纪律）：

| 目标 | 修订内容 | 冲突点 |
|---|---|---|
| spec/02-kernel.md §2.6（**修订 spec 02**） | constraint_kind 闭集新增 `precondition`；新增 `on: [action]` 字段（合法 kind {precondition, validation}） | :226「precondition 待 Level 3」被本 RFC 关闭（声明半边） |
| spec/05-actions-and-capabilities.md §5（**修订 spec 05**） | ACT-001/002 重定义为合约合并冲突码；ActionRule 事件诊断未来另配号 | 现表 ACT-001（未知 EventName）/ACT-002（编排冲突 待定义） |
| spec/05 §4.2 + spec/04 诊断表（**修订 spec 04/05**） | 投影降级家族补 `EXPR-PROJ-002`（info：CEL 前置服务端唯一） | 现家族仅 EXPR-PROJ-001（info）与 RFC-0018 的 error 收窄（F22 已登记分歧） |
| patterns/registry/crud.yaml | `actions` 子集参数 + PAT-CRUD-001..003 | S5b-B 随实现 |
| patterns/registry/search.yaml | 切片落点登记（实现推迟；saved_views 编译期化的改判登记） | 首个消费批次 |
| code-mapping.md | SCP-* 改判映射 PAT-SRCH 族；ACT→CAP 落位细化（§10） | 实现批次同步（RFC-0018 先例） |
| RFC-0019 §8 | `EntityCapabilities.Services` 开放项闭合：**不加字段**（§4.4） | 非冲突：RFC-0019 明文留给 S5b 裁决 |

无冲突确认：判定公式与 roadmap §3.2 同合取项（F21）；「method/path 覆盖不迁移」
（00-decisions §7）与 L4 统一命名约定一致；export 半边完全复用 RFC-0019 accepted 语义。

### 14.1 勘误：ownership 身份半边的环归属（D-28 / Q4，2026-10-19）

> **非当前 Level Profile 符合性要求。** 本条修正 §11 环表与 §4.1 的 `authorization` / `guards`
> 行，二者属 Future Level 3 / `accepted` 未吸收。当前 Level 2 Profile 仍以
> [level-2-profile.md §6](../../spec/level-2-profile.md) 为准。

**裁决（方案 A，已由提交 `b18c741` 落地）：** ownership 轴的**存在性半边与身份半边都在 ring 1**。
`owner == current_user.id` 不成立 ⇒ `authorization_denied` / **403**；不再落到 ring 5 的
`guard_failed` / 422（422 只表示请求形状不合法）。

- **与 Profile 同形：** ring 1 的授权合取为
  `rbac_object_allows ∧ (ownership_grant ∨ rbac_wide_grant)` —— **析取 grant + 合取收紧**；
  field-security 写面等 Profile 外的收紧项（若声明）只能合取叠加。
- **不设第四 object 槽。** 不得以「新增授权槽」表达 deny / except / revoke 或按组共享；
  这些仍是「当前不可表达」（D-47 Q5，[spec/appendix-b §10](../../spec/appendix-b-open-decisions.md)）。
- **ring 5：** 结构化守卫仅 `terminal_state_deny`；`ownership_deny` 降为显式空操作（保留契约
  字段位置）。`guards` 行已按此修订（§4.1）。
- **有意变更的 conformance 场景：** `actions.x6` 的 ownership 越权用例由
  `422 / guard_failed` 改为 `403 / authorization_denied`
  （`500_ring1_authorization_denied_ownership.yaml`）；`510_ring5_guard_failed_terminal.yaml`
  与 `200_ring2_parameters_invalid.yaml` 不变。

**理由：** 「越权访问」是可观测的授权语义，必须是 403。旧 §11 把 ownership 同时列在 ring 1
与 ring 5，规范自相矛盾；实现此前把身份半边放在 ring 5，导致 `RB-02` 实测 422。裁决依据
与影响面见伴随文档 [RFC-0020-revision-ownership-ring.md](RFC-0020-revision-ownership-ring.md)
（informative；不承担 Normative）。

---

## 15. 裁决 8：本轮实现范围与推迟登记（写入路线图执行记录）

**做**（Phase 3 前半，S5b-B）：

1. Normalize/合并（Phase 2 全部清单）：lifecycle 隐式合约与 `transition.cases` 归一化、
   显式 action 单调合并、CRUD 归一化（crud `actions` 参数）、`EndpointCap.Actions` 降派生、
   ActionGuard 合取进合约（F2 的零消费就此接通——阶段 B 验收原文「`rg -n "ActionGuard"
   WT/internal` 显示有消费方」）、全部冲突诊断（ACT-001/002 + CAP/PAT 新码）、保留 SourceRef。
2. CapIR 输出 ActionContract + `scc actions <example>` 只读视图（确定性再现）。
3. DP：每个 Action 的入参契约 = L1 写投影；L4 由合约生成 method/path（§4.3 约定）。
4. v2 laravel：统一 Action 端点，按 §11 固定顺序求值，每环稳定错误码；command 经
   effects 调 S5 service 三件套，与本地事务同进同退（sync）。
5. v2 vue：动作入口消费合约；可投影前置 disable 按钮；lifecycle 按当前状态筛候选动作。
6. T2：迁移 sc-mini step 5（六 kind 全链路）+ 负例：权限拒绝、前置失败、非法迁移、
   边守卫失败、CRUD update 直改状态字段被拒；求值顺序验收（§11）。

**推迟**（Phase 3 后半 + Phase 4 后半，写入路线图 §6 执行记录）：

- Outbox、异步 effect（`mode: async` 与事件投递）、重试（指数退避/耗尽终态）、审计
  （action execution/effect attempt 记录）——Domain Event / ActionRule / 幂等键随之
  整体推迟：**边界声明**（Phase 1 义务）：本轮 actions 产生零 Domain Event，ActionRule
  无事件源可订阅；事件半边（含 BOD 应答/重投）留待后续 RFC 按 roadmap Phase 3 后半
  门禁整体裁决。
- OpenAPI / TypeScript 客户端 / Agent Tool JSON Schema（Phase 4 后半）；Contract Slice/
  Catalog/SDK（Phase 9）；稳定身份与演化诊断（Phase 6：`status` 字段）。

---

## 16. 开放议题与 owner 审阅裁决记录（2026-10-09）

> 审阅记录全文见
> `../planning/integrate-sc-mini/00-decision-rfc0020-review-2026-10-09.md`。

1. **Q1 catalog 默认——已裁决（推翻原稿）**：lookup 宿主默认 `[list]` 收敛**不采纳**；
   字典表需要支持后台维护，catalog 默认 5 动词全开，收紧走显式子集声明（§5 已按裁决
   修订）。sentinel/display 列保护不变。
2. **Q2 BIR 版本——已裁决（确认）**：`actions:` 段与 Constraint `precondition/on:` 为
   可选增量，本轮**维持 0.2 不升 0.3**（升版引发全量 golden churn 无语义收益）；
   完成后的版本统一升级留待 spec impact 批次裁决。
3. **Q3 runtime 拒绝码词汇——已按裁决条件闭合**：owner 裁决「若并入后更清晰则并入」。
   实测核查结论：**当前不存在可并入的既有运行时业务码体系**——v2 产物 403 均为裸
   `abort(403)`（controller.php.jet:70,101；derive.php.jet:16），响应体无业务码字段；
   SRA 是授权理论框架（干系人关系型授权，RFC-0001/theory/SRA.md），不是响应码登记表。
   故「并入」无对象：§11 的六个 runtime 码**独立成族落地**，作为运行时业务码体系的
   种子词汇（403：authorization_denied；422：其余五个）。
4. **Q4 CAP-021 的措辞**：usable_in 维持单值（§12），CAP-021 的消息文案是否点名
   「未来合法值清单」避免误导，随 S5b-B 文案评审（维持登记）。
5. **Q5 命名切片裁决（报告 §5 Q5）——已裁决（2026-10-09，选项 A 照本节原裁决确认）**：
   采纳 search 编译期声明、否决 lifecycle 自动派生、**实现推迟**（首个消费批次落地）；
   SCP-001..008 改判映射 PAT-SRCH 族。
6. **Q6 CAP 码映射改判（报告 §5 Q6）——已裁决（2026-10-09，接受）**：CAP-005/006
   语义修订到 effects 面、CAP-008/009/010 转 reserved（构造消除），由 S5b-B 同步
   code-mapping.md §4.7，同步时**逐码附「构造消除」理由注释**（照 PAT-RPT-006 先例
   的登记形态）。
7. **ACT-001/002 撞号重定义（报告 §5 Q4）——已裁决（确认）**：owner 确认原
   spec 05 §5 的 ACT-001/002 语义（ActionRule 事件侧）随裁决 8 推迟而不再有效，
   号位可用作合并冲突新语义（§10 既定方案照此落地）。
