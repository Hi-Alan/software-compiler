# RFC-0021: Accumulating Effect（声明式跨记录累计）

| Field | Value |
|-------|-------|
| **Status** | `draft`（待 owner 审阅；本 RFC 只做设计，不改任何产品代码） |
| **Created** | 2026-10-10 |
| **任务** | S3d 裁决点 3 → S5/S5b「声明式累计 effect」（`S3D-PROGRESS.md` 派发） |
| **Closes** | `capability-matrix.md` 的 `transition_hooks`（窄槽）——`docs/examples/led-erp-full/capability-matrix.md:41` |
| **依据** | [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §3/§7/§12 · [RFC-0020](RFC-0020-action-contract.md)（accepted，effect 形态与 sync 事务） · [RFC-0019](RFC-0019-declared-service-export.md)（accepted，capabilities 先例） · [RFC-0017](RFC-0017-unit-conversion.md)（舍入裁决） · [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §D-mig-8 D5 |
| **Spec impact** | `spec/02-kernel.md`、`spec/05-actions-and-capabilities.md`、`codes.go`/`code-mapping.md`——**获批后另行派发**，本 RFC 不顺手做（RFC-0017 头部纪律） |
| **Conformance** | 新 extension（正例 = RC-02 全链路；负例 = 回滚不残留 + 引用解析失败 + op 闭集） |
| **Reference** | `internal/pass/documentflow_lower.go:126-164`（v1 硬编码 hook，行为参照，**不复制**）· `templates/laravel-cap/overlays/controller.php.jet:132-138`（v1 增量发射）· `shared/acceptance/led-erp-otc.yaml:47-61`（RC-02） |

> **读者注意**：本文只做设计裁决，不实现任何代码。所有「事实」逐条附 `文件:行号`，
> 未实查的点显式标记「待查证」。提案给 2 个方案 + 推荐 + 拒绝清单。
> 按项目先例（RFC-0017 单位换算、RFC-0020 action contract），**新增语言能力必须先立 RFC
> 修订规范，再实现**——否则规范与实现分叉（`MEMORY.md` 「owner 裁决速记」同款教训，已登记 ADR-0001 §14bis Q15）。

---

## 1. Summary

acceptance 场景 `RC-02` 在 v2 产物上失败：一张 sales-order 派生出的多张 receipt，每张收款确认时要把
金额**累加**到 sales-order 的 `received_cents` 上（跨记录写入）。期望 3000，实得 **NULL**。

现状：effect 词汇表只有 `{service, mode}`（`mode` 闭集当前仅 `sync`），**没有累加算子，也没有
「写回哪张记录的哪个字段」的声明位**。`S5b-B6.md §8` 已判定该能力 pending，并指出三项必需件
（① 事务基底已交付；② 声明式累计语义、③ effect 挂 transition 并跨记录写 —— 均缺）。

本文裁决：**把 `effects[]` 元素扩为判别式 union，新增 `accumulate` 变体**，与既有
`{service, mode}` 并列（§3 方案 A）。累计与主体变更在**同一 `DB::transaction`** 内提交
（§4）；并发丢更新由**原子增量**解决，幂等本轮不引入（§5）；类型相容编译期检查、舍入归
target（§6）；violation 复用 `CAP-019`/`CAP-006` 并新造 `CAP-024`（§7）；影响面见 §8；
拒绝的方案见 §9；本轮边界见 §10。**RC-02 需要的正是 transition 宿主上的累计**（§11 样例）。

---

## 2. 事实基础（本 RFC 的全部证据，逐条给出位置）

| # | 事实 | 位置 |
|---|---|---|
| F1 | RC-02 断言：Receipt create(amount_cents: 3000) → transition `complete`（finance）→ `on: order, path: received_cents, eq: 3000` | `shared/acceptance/led-erp-otc.yaml:47-61`（断言在 :61） |
| F2 | SalesOrder 有 `received_cents`（`type: integer`）、`receipts` collection 关系、lifecycle（draft→approved/cancelled，动作 `approve`/`cancel`） | `examples/led-erp-full/business.ir.yaml:232,243,256-259` |
| F3 | Receipt 有 `sales_order`（`reference → SalesOrder`, required）、`amount_cents`（`integer`, required）、lifecycle `complete`（pending→completed） | `examples/led-erp-full/business.ir.yaml:424,426,441` |
| F4 | `ActionEffect{Service, Mode}`；`mode` 是闭集 `{sync}`（`"" = sync`）；结构动词不得显式声明，`Kind` 只 `{command}`，空 = enrichment | `internal/bir/types.go:193-208`（:205-208 Effect，:196 Kind） |
| F5 | `ActionEffectCap{Service, Mode}`；`ActionContract.Transaction` 固定 `sync`，`Effects []ActionEffectCap` | `internal/capir/action.go:53-57,133-138` |
| F6 | L4 线缆形状 `ActionEffectWire{Service, Mode}`；投影时 `shape.Effects = append(..., ActionEffectWire{Service: e.Service, Mode: e.Mode})` | `internal/projection/wire/actions.go:61,64-69,142-147` |
| F7 | 渲染 VM 携带 `Effects []wire.ActionEffectWire`，映射自 app-shape 的 `shape.Effects` | `internal/render/v2/context_actions.go:66,183` |
| F8 | v2 **command** 路径：ring 全通过后，effects 在 **`DB::transaction`** 内逐个执行；`mode` 非空且非 `sync` 直接 `continue`（声明层已拒） | `templates/laravel.v2/overlays/action_controller.php.jet:119-147`（:124 transaction，:126 mode 判定） |
| F9 | v2 **transition** 路径：`controller.php.jet` 的 `transition()` 跑 `DB::transaction` + `lockForUpdate()`（锁主体行）+ 六环 gate + 更新状态字段，**全程不执行任何 effects** | `templates/laravel.v2/overlays/controller.php.jet:126-165` |
| F10 | 路由分派：transition → 实体控制器的 `transition`；command → `ActionController::run`（`.Kind == "command"` 才挂统一端点） | `templates/laravel.v2/overlays/scc_api.php.jet:30-33,42-48` |
| F11 | v1 的行为参照：`attachReceiptTransitionHooks` **硬编码** Receipt/SalesOrder/received_cents/amount_cents/`complete`/`increment_reference`，产出 `tir.TransitionHook`；实体名、字段名、动作名**全部写死**，**无声明来源** | `internal/pass/documentflow_lower.go:126-164`（hook 构造 :148-158） |
| F12 | v1 发射：`->whereKey($locked->ref)->increment('TargetField', (int) $locked->AmountColumn)`，位于 `DB::transaction` 内；`TransitionHook` 仅存在于 `laravel-cap`（v1）模板 | `templates/laravel-cap/overlays/controller.php.jet:132-138`；Grep `TransitionHook templates/` 仅命中 laravel-cap |
| F13 | `tir.TransitionHook{Action,Kind,RefField,RefColumn,TargetEntity,TargetField,AmountField,AmountColumn,Source}`（窄槽载体） | `internal/tir/types.go:154,193-205` |
| F14 | ledger 已有 `OnTransition *LedgerTransitionCap{Kind,Name,Events}` + `AdjustSemantics`，但 **ledger 当前零消费**（`S3-0-estimate.md` §1.3 第 16 行） | `internal/capir/types.go:200-217` |
| F15 | 诊断码现状：CAP-005=command 的 effects 缺 service 引用；CAP-006=effect 落在既非 command 又非派生 transition 的 action 上；CAP-018=effect 引用未声明的 service；CAP-019=effect `mode` 超出 `{sync}` 或 binding 来源超出闭集（**形状域**）；CAP-023=selection 绑定投喂 service 单值入参。CAP 族当前最大号 = CAP-023，CAP-008/009/010 = reserved 不可挪用 | `internal/diagnostic/codes.go:356,357,394,395,399`；`code-mapping.md:212` |
| F16 | `usable_in` 闭集当前单值 `{action_effect}`，闭集外报 CAP-021 | `internal/bir/capabilities.go:37,71-73` |
| F17 | RFC-0020：`effects` = `[]{service, mode}`、`mode` 本轮仅 `sync`、`transaction: sync`（与主体变更同进退）；`idempotency`/`returns`/`status` **本轮推迟**（无消费方）；enrichment 条目可给派生 transition 补 effects | RFC-0020 §4.1/§4.2/§11/§15 |
| F18 | S5b-B6 §8：RC-02 保持 pending；三项必需件 ① 事务基底（已交付）② 声明式累计（目标字段+累加算子+来源表达式，**缺**）③ effect 挂 transition 并跨记录写（**缺**）；并登记待补负例「Receipt 回滚后 `received_cents` 不得残留增量」 | `docs/planning/integrate-sc-mini/reports/S5b-B6.md:272-293` |
| F19 | 舍入裁决：MySQL / PHP 对同一 decimal 的整型化**不一致** ⇒ 舍入必须按 target 声明，CelEvaluator 不做静态舍入 | `MEMORY.md:270-272`（RFC-0017 实测） |
| F20 | ADR D5：编译器本轮义务仅三项——① 累计字段必须**可表达**；② 累加必须**类型正确**（金额 int 存储，不得引入浮点）；③ **不实现**退款/负数/多币种（业务决策）。承接载体候选是 `ledger.on_transition`，但**这是新建落线不是接线** | `ADR-0001...md:1171-1194` |
| F21 | capability-matrix 把 RC-02 归 `transition_hooks`（窄槽），标注 M2 Track A/B | `docs/examples/led-erp-full/capability-matrix.md:41` |

**待查证**（同问题查两次无进展，据实登记）：
- 目标行解析在 multi-company 下是否自动施加 tenant 全局 scope（v1 `whereKey` 是否泄漏跨租户写）——实现批以 T2 跨角色场景验证。
- transition 路径补 effects 执行后，是否与 command 路径共用同一 helper（避免两份 effect 执行实现）——实现批设计。

---

## 3. 提案：累计 effect 的声明形状

### 3.1 两个方案

**方案 A（推荐）：`effects[]` 元素扩为判别式 union，新增 `accumulate` 变体。**

一个 effect 条目**恰好携带一个变体键**：`service:`（既有 service+mode 变体）或 `accumulate:`（新增）。
不带显式 `kind` 判别字段（保持 BIR 薄）。

```yaml
# business.ir.yaml —— enrichment：给 Receipt 的派生 transition `complete` 补一个累计 effect
actions:
  - name: complete                  # 命中 Receipt 的派生 transition（Kind 省略 = enrichment）
    entity: Receipt
    effects:
      - accumulate:
          target: { entity: SalesOrder, field: received_cents }  # 目标记录字段
          via: sales_order          # 宿主上指向 target.entity 的 reference 字段（寻址目标行）
          op: add                   # 本轮闭集 {add}
          value: { field: amount_cents }   # 宿主字段 = 增量来源
```

各字段语义：

| 字段 | 形状 | 含义 |
|---|---|---|
| `target.entity` | 已声明实体名 | 被写记录的实体；MUST 经引用解析，不得写死（对比 F11 的 v1 硬编码） |
| `target.field` | 该实体上的数值字段 | 累加落点 |
| `via` | 宿主上的 `reference` 字段，`target == target.entity` | 从宿主行寻址目标行的外键 |
| `op` | 闭集 `{add}`（本轮） | 累加算子 |
| `value.field` | 宿主字段（数值） | 增量来源（本轮仅字段引用，见 §10） |

**方案 B（备选）：新增应用级顶层 `accumulations:` 段，用 `on: [action]` 挂载**
（照 kernel Constraint `kind: precondition` + `on:` 的先例，RFC-0020 §6）。

```yaml
accumulations:
  - name: receipt_complete_accrual
    on: [complete]                  # 挂到宿主实体的 transition/command 名
    entity: Receipt
    target: { entity: SalesOrder, field: received_cents }
    via: sales_order
    op: add
    value: { field: amount_cents }
```

### 3.2 推荐：方案 A

1. **单一副作用通道**：RFC-0020 §11/§15 已把「副作用只从 Action effect 进入」定为纪律，
   §13 案例 1 已展示 enrichment 给派生 transition 补 `sync` effect。累计**本质是副作用**，
   归 `effects` 才能复用现成的事务边界与求值顺序。
2. **复用现成的执行点**：不引入并行通道，就不必为 `accumulations:` 再造一套求值时机、
   回滚语义与负例口径。
3. **避免双轨漂移**：方案 B 的 `on:` 挂载点与 `actions:` enrichment 是两套挂载位，
   同一 transition 的两个副作用声明位会漂移；且 B 新增顶层段，**加厚 BIR**，与 D-bir 薄 BIR 反向。

### 3.3 与 RFC-0020 的兼容性

- **兼容**：service 变体形状不变（`{service, mode}` 仍是合法条目）；`accumulate` 是**并列**变体。
- **挂载点不变**：累计 effect 走 RFC-0020 §4.2 的 enrichment 条目（`name` + `entity` 命中派生
  transition）或 command 条目；不新增作者面块。
  > **勘误（D-27 Q1 / D-47 收口，2026-10-19）：** 本轮**只开 transition**；command 宿主
  > 登记推迟，`accumulate` 落 command → `CAP-006`。本句「或 command 条目」以 **§14** 为准。
- **L4 命名不变**：累计不改端点形状（§8），transition 仍是 `POST /{res}/{id}/transitions/{action}`。

---

## 4. 求值时机与事务边界

**裁决：累计与主体变更 MUST 同进同退，落在同一个 `DB::transaction` 内。**

- 与 RFC-0020 `transaction: sync` 语义一致（`ActionContract.Transaction` 固定 `sync`，F5）。
- 顺序：六环 gate 全通过后执行 effect；**gate 失败即不执行任何 effect**（与 v2 command 路径
  `action_controller.php.jet:109-115,124` 一致，F8）。
- 多个 effect 之间按**声明顺序**执行（确定性）。
- 依据负例（S5b-B6 §8，F18）：服务/后续步骤报错 → 事务回滚 → `received_cents` **不得**残留增量。

**实现批硬约束**：v2 的 **transition 路径当前不执行 effects**（F9：`controller.php.jet`
的 `transition()` 只跑 gate + 改状态；只有 command 走 `ActionController::run` 执行 effects，
F8/F10）。因此实现批 MUST 让 transition 路径也执行 effects，否则 RC-02 的声明是**死声明**。

> 顺带发现（登记，非本 RFC 范围）：RFC-0020 §13 案例 1（approve transition 补 `record_approval_notification`
> 的 sync effect）在 v2 当前**同样不执行**——同一缺口。「transition 上的 effects 是否已有人消费」
> 建议实现批一并核查。

---

## 5. 并发与幂等

### 5.1 并发丢更新：用原子增量解决

- 主体行锁**不覆盖**目标行：v2 `transition()` 只 `lockForUpdate()` 主体（Receipt）行（F9），
  SalesOrder 行不在锁内。若 lowering 用「PHP 读-改-写」就会丢更新。
- **裁决**：lowering MUST 编译成**原子增量** `UPDATE ... SET received_cents = received_cents + :delta`
  （Laravel `increment`，v1 已用此法，F12）。原子 UPDATE 由数据库对目标行串行化，
  即便不锁目标行也不丢更新。
- 同一 action 有多个 `accumulate` 指向同一目标行时，逐个原子增量，仍不丢更新。

### 5.2 幂等：本轮不引入 `idempotency`，但区分两种宿主

- **transition 宿主**：lifecycle 的 `case_allowed` 环要求 `from` 匹配当前状态（RFC-0020 §11）。
  Receipt 一旦 `completed`，重复 `complete` 得 `case_not_allowed`（422）⇒ **同一主体的
  重复 transition 不重复累加**，生命周期状态机天然提供重放保护。
  不同主体的多次 `complete`（两张 Receipt → 同一 SalesOrder）是合法多次累加（即需求本身）。
- **command 宿主**：无生命周期门，客户端超时重试同一请求会**重复累加**（sync effect 无重放键）。
- **裁决**：**本轮不引入 `idempotency`**——与 RFC-0020 §4.1/§15 一致（无异步/无重试投递 ⇒
  无投递幂等键的消费方）。但须在 §13 登记开放问题：command 宿主累加的重放保护是否本轮处理。

---

## 6. 类型与舍入

- **编译期类型相容检查（MUST）**：`target.field`、`value.field` 的类型与 `op` 必须相容。
  `add` 要求两侧为**数值类型**（`integer` / `decimal` / `money` / `quantity`）；`via` 必须是
  `reference` 且 `target` 指向 `target.entity`。不相容 → 诊断码（§7）。
- **舍入归 target（owner 已裁决）**：**BIR/CapIR 不得声明舍入**。若 `value` 为 decimal 而
  `target` 为 integer，小数如何整型化由 **`target.yaml`** 决定（F19：MySQL/PHP 对同一 decimal
  的整型化不一致，故舍入必须按 target 声明，CelEvaluator 不做静态舍入）。RFC 只保证类型相容
  检查与「不得引入浮点」（ADR D5 / F20：金额 int 存储，累加不得引入浮点）。
- **RC-02 本身不触发舍入路径**：两侧都是 `integer`（F2/F3）。但 RFC 必须写明规则，否则将来
  decimal 源会引入未定义行为。
- **溢出**：整数溢出不在本轮（登记 §13）。

---

## 7. 诊断码

**原则**：既有号位优先；号位先查**映射表**（`code-mapping.md`），不查码表（`MEMORY.md:161-168`）。

| violation | 码 | 处置 |
|---|---|---|
| effect 条目同时带 `service` 与 `accumulate`，或都不带（无可识别变体） | `CAP-019`（形状域再扩） | CAP-019 已有「effect mode 超出闭集 / binding 来源超出闭集」的**形状域**先例（F15），扩其 shape domain |
| `accumulate.op` 超出闭集 `{add}`、`target`/`via`/`value` 形状非法（缺字段、多字段） | `CAP-019`（同上） | 同上 |
| `accumulate` effect 落在既非 command 又非派生 transition 的 action 上 | `CAP-006`（复用） | F15 原文即「副作用只允许落在 command 与 transition 上」 |
| `target.entity` 未声明 / `target.field` 不在该实体上 / `via` 非指向 `target.entity` 的 reference / `value.field` 不在宿主上 | **新号 `CAP-024`（待 S2a 查重后注册）** | 这是**声明引用解析**，与 CAP-018（service 引用）语义不同，不宜复用；CAP 族最大号为 CAP-023（F15），CAP-008/009/010 reserved 不可挪用。号位 MUST 先经映射表查重 |
| **spec 冲突（必须登记修订）**：CAP-005 现为「command action 的 effects **缺 service 引用**」（判定在 `internal/bir/actions.go:78-81`，另在 `:89-92` 判「command 无 effects」）。引入 accumulate 后，一个只声明 `accumulate`（无 service）的 command 会**误触** `:78-81` 那半 | `CAP-005`（**语义修订**） | 修订为「一个 command/transition 声明的 effects 为空，**或**其中的效果条目无可识别变体」。否则合法声明被误判 |

> **勘误（D-27 Q1 / D-31，2026-10-19，追加标记）：** `accumulate` 挂在 **command**（非派生
> transition）上 ⇒ **`CAP-006`**。本轮挂载点闭集 = **只含 transition**；command 宿主登记推迟，
> 开放前 MUST 先有重放保护。上表「落在既非 command 又非派生 transition」一行保留原述；
> 挂载面的最终裁决以 **§14** 为准。

**备选（供 owner 取舍）**：若倾向单码，可把「引用解析失败」并入 CAP-019 的 shape domain；
但那样负例无法精确断言「是引用错还是形状错」，与「稳定错误码」纪律相悖，故**不推荐**。

---

## 8. 影响面（文件级）

| 层 | 文件 | 改动 |
|---|---|---|
| BIR 结构 | `internal/bir/types.go` | `ActionEffect` 加 `accumulate` 变体（或并列 struct）；变体互斥 |
| BIR 校验（结构面） | `internal/bir/actions.go:76-102` | 变体互斥、`op` 闭集、引用解析（CAP-005/019/024）；现有 effect 变体/`mode`/binding 校验即在此处 |
| BIR 校验（挂载面） | `internal/pass/actions.go:118` | 挂载点限制（CAP-006：副作用只允许落 command 与派生 transition） |
| CapIR | `internal/capir/action.go` | `ActionEffectCap` 加 accumulate 半 |
| L4 线缆 | `internal/projection/wire/actions.go` | `ActionEffectWire` 加 accumulate 半（:64-69 附近）；投影映射（:142-147） |
| 渲染 VM | `internal/render/v2/context_actions.go` | Effects 映射携带 accumulate（:66,183） |
| 模板（v2） | `templates/laravel.v2/overlays/action_controller.php.jet` | effect 执行循环加 accumulate 分支（:124-138） |
| 模板（v2） | `templates/laravel.v2/overlays/controller.php.jet` | **transition() 补 effect 执行**（:126-165）——当前无 |
| 模板（v2） | `templates/laravel.v2/overlays/`（可能新增共享片段） | 若 effect 执行在 command/transition 两处需要同一 helper，抽公共片段，避免两份实现 |
| 诊断 | `internal/diagnostic/codes.go` + `code-mapping.md` | CAP-024 新号（查重后）、CAP-005 语义修订、CAP-019 文案扩展 |
| v1（冻结） | `internal/pass/documentflow_lower.go:126-164` | **不得复制硬编码**；迁移完成后由声明编译，删除该 hook 属**实现批**（本 RFC 不改码） |
| 样例 | `examples/led-erp-full/business.ir.yaml`（Receipt `complete`） | 加 enrichment 声明（§3.1）——**会 churn golden**，是否本批改见 §13 |
| 验收 | `shared/acceptance/led-erp-otc.yaml`（RC-02 :47-61） | 翻转 pass；新增回滚负例场景 |
| Conformance | 新 extension（`actions.x6` 侧或新建） | T0 确定性 golden + 闭集覆盖 + 负例；T1 target 静态；T2 行为（RC-02 正例 + 回滚负例） |

**不动的层**：L4 端点命名（transition 路径不变）、PS/DP 投影（累计不产生新读面）、
`usable_in` 闭集（累计不引用 service，F16 不受影响）。

---

## 9. 拒绝的方案（附理由）

| 方案 | 拒绝理由 |
|---|---|
| C：把 `target`/`op`/`value` 直接**平铺**进现有 `{service, mode}` 同层 struct | 产生「`service` 为空 + `target` 有值」的歧义态；CAP-005（effects 缺 service 引用）语义同时崩坏；非法态可表达 |
| D：**不改语言**，要求项目手写一个 Declared Service 实现累加 | 违反 ADR D5「累计字段必须**可表达**」（F20）；把编译器应表达的通用机械逻辑下沉为每项目手写，与 RFC-0019「实现只写一次」相反。登记为逃生舱（非本轮） |
| E：**复用 ledger pattern 的 `on_transition`** 承载 | ledger 语义是 balance/bucket/event matrix（复式记账）且当前**零消费**（F14）；用它承载单一标量累加会把记账语义强加给不需要账本的项目（语义错配 + YAGNI） |
| F：新增顶层 `accumulations:` 段（即方案 B） | 与 `effects` 双轨（同一 transition 两个副作用声明位）；事务/顺序/诊断须重复规定；加厚 BIR（见 §3.2） |
| G：本轮支持一般算术/CEL 表达式作增量来源 | CEL→SQL 降级族（D-expr）复杂度与本需求无关；`op: add` + 字段引用已满足 RC-02；其余属过度设计 |

---

## 10. 本轮做什么 / 明确不做什么

**做**（实现批，RFC 获批后单独派发）：

1. BIR/CapIR/L4 的 `accumulate` 变体与变体互斥校验；
2. transition 路径执行 effects（补齐 F9 缺口）+ 原子增量 lowering；
3. 诊断码（CAP-019 扩展、CAP-006 复用、CAP-024 注册、CAP-005 语义修订）；
4. RC-02 全链路 T2 正例 + 「回滚不残留增量」负例（S5b-B6 §8）；
5. 删除 v1 硬编码 `attachReceiptTransitionHooks`（有声明来源替代后）。

**明确不做**：

- 不实现退款 / 负数 / 多币种（ADR D5，**业务决策**，编译器不代决，F20）；
- 不引入 async effect / Outbox / 重试 / `idempotency`（RFC-0020 §15 推迟延续）；
- 不做一般算术表达式（只 `op: add` 闭集；无 `set`/`sub`/`mul`）；
- 不改 RFC-0020 正文（只在本文引用与说明）；不改 `00-decisions.md`。

### 10.1 与 ledger 的划界（D-47 Q7）

- **ledger 桶 MUST 可重放**：已声明为 ledger 桶的量（余额、账户余额等）MUST 可从流水重放/对账，
  不得改用 `accumulate` 维护；账务语义归 [ledger 模式](../patterns/ledger.md) 与
  [RFC-0003](RFC-0003-ledger-multi-bucket-balance.md)。
- **`accumulate` 只限非账务标量**：用于跨记录汇总量（如 `received_cents`）等非账务标量；
  不得借此承载复式记账、桶余额或多币种账务。
- 同一实体同一量同时存在 ledger 桶与 `accumulate` 声明，属声明冲突，须在实现/校验批给出
  诊断（本 RFC 不新开号位，按既有 PAT/CAP 号位规则另行登记）。

---

## 11. 声明样例（Informative）：RC-02

```yaml
# examples/led-erp-full/business.ir.yaml —— Receipt complete 时累计进 SalesOrder.received_cents
actions:
  - name: complete                 # 命中 Receipt 派生 transition（Kind 省略 = enrichment）
    entity: Receipt
    effects:
      - accumulate:
          target: { entity: SalesOrder, field: received_cents }
          via: sales_order         # Receipt.sales_order: reference → SalesOrder
          op: add
          value: { field: amount_cents }
```

**期望编译产物（示意）**：

```php
// controller.php.jet 的 transition() 内，gate 通过、更新 state 之后：
$locked->update(['state' => $next]);
foreach ($effects as $effect) {
    if ($effect['kind'] === 'accumulate') {
        SalesOrder::query()
            ->whereKey($locked->{$effect['via_column']})   // + tenant/分区 scope（见 §2 待查证）
            ->increment($effect['target_field'], (int) $locked->{$effect['value_column']});
    }
}
```

**覆盖**：跨记录写（Receipt → SalesOrder）、累计算子（`add`）、来源表达式（宿主字段）、
与主体变更同事务（回滚不残留）。

---

## 12. 与已 accepted 规范的一致性（修订标记）

获批后统一派发修订，本 RFC 不顺手做：

| 目标 | 修订内容 | 冲突点 |
|---|---|---|
| `spec/05-actions-and-capabilities.md` | effect 词汇新增 `accumulate` 变体；`mode` 闭集说明不变 | 现 effect 形状仅 `{service, mode}` |
| `spec/02-kernel.md` | 登记 effect 变体互斥与跨记录写的类型相容约束 | 现 kernel 无跨记录副作用声明 |
| `internal/diagnostic/codes.go` + `code-mapping.md` | 新增 CAP-024；CAP-005 语义修订；CAP-019 文案扩展 | CAP-005 现语义会被合法声明误触 |
| RFC-0020 §4.1 | 本 RFC 引用的 effect 形状扩展（**只在本文说明，不改 RFC-0020 正文**） | 非冲突：RFC-0020 未禁止后续 RFC 扩 effects 变体 |

无冲突确认：`transaction: sync`（F5/RFC-0020 §11）与本文 §4 一致；`usable_in` 单值闭集
（F16）不受影响（累计不引用 service）。

---

## 13. 待 owner 裁决的开放问题

1. **命令宿主**：`accumulate` 是否允许挂在 **command**（非 transition）上？RC-02 只需
   transition，且 command 无生命周期门保护重复投递（§5.2）。**建议本轮只开 transition**，
   command 宿主登记推迟。
2. **重放保护**：客户端超时重试同一请求在 command 宿主会重复累加（sync effect 无幂等键）。
   RFC-0020 已推迟 `idempotency`。是否接受「重试即重复累加」并一并推迟？
3. **算子闭集**：`op` 是否只 `{add}`？如需 `sub`（冲正）/`set` 是否本轮纳入？ADR D5 明说
   退款/负数属**业务决策**，建议只 `add`。
4. **目标行锁**：本轮只靠原子增量；若将来引入「读当前值再判断」的前置（如防超收），是否需
   对目标行 `lockForUpdate`？属后续。
5. **decimal→integer 舍入**：确认沿用 owner「舍入归 target」裁决，由 `target.yaml` 承载
   舍入规则（RFC-0017）；RFC-0021 只保证类型相容检查与「不引入浮点」。
6. **样例改动时机**：`examples/led-erp-full/business.ir.yaml` 加声明会 churn golden。是否在
   实现批同批改，还是先只改 RFC + 实现 + conformance fixture？
7. **整数溢出**：`received_cents` 累加溢出是否本轮处理（声明层限制 / 运行时检测 / 不处理）？
8. **跨租户安全**：目标行解析是否自动施加 multi-company 分区 scope（防止按主键跨租户写）？
   建议 MUST 施加并经 T2 跨角色场景验证（§2 待查证项）。

---

## 14. owner 裁决记录（2026-10-15）

> 本节为**追加载决记录**（`AGENTS-02-decision-model.md` §5 S2：理由/内容被推进或被推翻 ⇒ **保留原述 + 追加标记**，⛔ 不删除原述）。§13 原文**未被修改**。

**owner 原话（逐字）**：

> RFC-0021:Q8 必须加分区 scope;Q1 只开 transition;Q3–Q7 按简报默认。本轮不实现。

| Q# | 问题一句话 | 裁决 | 依据（owner 原话） | 落实前提 |
|---|---|---|---|---|
| Q1 | `accumulate` 是否允许挂在 **command**（非 transition）上？ | **只开 transition**（command 宿主**登记推迟**） | 「Q1 只开 transition」 | 挂载面收窄：command 落 `accumulate` → `CAP-006`；transition 重放由状态机 `case_allowed` 天然保护（§5.2） |
| Q2 | 客户端超时重试同一请求在 command 宿主**重复累加**，是否接受并推迟？ | **接受并推迟**（简报 A）。开放 command 宿主前必须先有重放保护。本轮不实现 | 2026-10-15 补裁，D-31。早先话术未点名 Q2，当时记为未明示 | Q1 已收窄至 transition ⇒ 本轮无暴露面。硬前置：重放保护落地之前不得开放 command 宿主 |
| Q3 | `op` 是否只 `{add}`？ | 按简报默认：只 `{add}` | 「Q3–Q7 按简报默认」 | `sub`/`set` 登记推迟；声明越界 → `CAP-019` |
| Q4 | 是否对目标行 `lockForUpdate`？ | 按简报默认：本轮**只原子增量**，不加目标行锁 | 同上 | 随「防超收 / 读-判-写」需求到来时再引入（YAGNI） |
| Q5 | 是否沿用 owner「舍入归 target」裁决？ | 按简报默认：**确认沿用**（舍入归 target） | 同上 | RFC-0021 只保证**类型相容 + 禁浮点**；舍入规则由 `target.yaml` 承载（RFC-0017） |
| Q6 | 何时改 `examples/led-erp-full/business.ir.yaml`？ | 按简报默认：**实现批同批改**样例 | 同上 | RC-02 验收绑定该样例；会 churn 3 个 golden（按确定性规则重生成） |
| Q7 | `received_cents` 累加溢出是否本轮处理？ | 按简报默认：**不处理并登记** | 同上 | 依赖 DB 整数语义；溢出行为由列类型/DB 决定 |
| Q8 | 目标行解析是否自动施加 multi-company 分区 scope？ | **必须加（MUST）**，须经 **T2 跨角色场景**验证 | 「Q8 必须加分区 scope」 | target 解析编译为 `whereKey(...)->where(<分区列>, subject.tenantId())`（非分区实体不加）；新增 T2 跨角色负例（如 TN-05：租户 A 的 receipt 指向租户 B 的 order ⇒ 不得改写 B 的行） |

> ⚠️ **Q2 单列说明（历史，已被同日补裁取代）**：早先 owner 话术仅点名 **Q1、Q8、Q3–Q7**，**未点名 Q2**，故当时**不静默归入「按简报默认」**。
>
> **Q2 补裁（2026-10-15，D-31）**：接受「重试即重复累加」并推迟（简报 A，`RFC-0021-decision-brief.md:56-79`）。**硬前置**：开放 command 宿主之前必须先有重放保护。本轮不实现。上表 Q2 行已按此改写。

**状态说明**：本 RFC 的 `front-matter` **status 保持不变**（`draft`，见本文第 5 行）—— 依据 = owner 明示「**本轮不实现**」；⛔ 未改为 accepted/proposed。

**§13 完整性**：§13「待 owner 裁决的开放问题」**原文未被修改**（⛔ 未回填勾选、未删问题）；本 §14 为**追加**记录。
