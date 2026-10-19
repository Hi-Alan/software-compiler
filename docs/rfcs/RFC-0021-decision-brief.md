# RFC-0021 决策材料 —— 8 个开放问题的选项与影响

| Field | Value |
|-------|-------|
| **用途** | 供 owner 一次阅读裁决 `RFC-0021-accumulating-effect.md` §13 的 8 个开放问题 |
| **性质** | 决策辅助，**不修改** RFC-0021 正文，**不实现** 任何代码 |
| **对象** | [`RFC-0021` §13](./RFC-0021-accumulating-effect.md) 第 317–332 行 |
| **Created** | 2026-10-11 |
| **读法** | 每个问题 5 行：问题 / 事实（带 `文件:行号`）/ 选项 / 影响面 / 建议 |

> 本文所有「事实」逐条附 `文件:行号`；推断一律标「待查证」。号位规则遵循
> `MEMORY.md`「号位：先查映射表」节（`.workbuddy/memory/MEMORY.md:161-168`）。

---

## 0. 总计：哪些不决定也能开工，哪些是真阻塞

验收目标只有一条硬要求：`RC-02` 从红翻绿（`shared/acceptance/led-erp-otc.yaml:47-61`），
并补上「回滚不残留」负例（`docs/planning/integrate-sc-mini/reports/S5b-B6.md:292-293`）。

| 分类 | 问题 | 说明 |
|---|---|---|
| **真阻塞（无条件）** | **Q8 跨租户安全** | 不裁决就会引入「按主键写别的租户的行」越权缺陷（证据见 Q8）。安全项，不可默认放过 |
| **真阻塞（有安全默认）** | **Q1 命令宿主** | 决定 `accumulate` 的合法挂载点闭集（影响 CAP-006 校验面）。RFC 已给安全默认「本轮只开 transition」；只要 owner 点头即可开工 |
| **条件阻塞** | **Q2 重放保护** | **仅当 Q1 开放 command 宿主时**才阻塞。若 Q1 = 只开 transition，transition 的状态机天然提供重放保护（`RFC-0020 §11` case_allowed），Q2 自动消解 |
| **不决定也能开工（有安全默认）** | Q3 算子闭集 / Q4 目标行锁 / Q5 舍入 / Q6 样例时机 / Q7 整数溢出 | 各有安全默认，按默认即可实现；建议随实现批一并确认即可 |

**结论**：8 个问题里，**只有 Q8 是必须无条件裁决的真阻塞**；Q1 是「点头确认安全默认」
即可；Q2 是 Q1 的下游（Q1 收窄后消解）。其余 5 个都有安全默认，不阻碍开工。

**最小可裁决集（若 owner 只想做最少决定）**：**定 Q8，并确认 Q1 默认（只开 transition）**。
这两条一定，Q2 随之消解，其余按本文建议的默认执行即可推进实现批。

> **追认标记（2026-10-19，D-47 Q1 收口）：** 下表「阻塞」列为裁决时点状态，非当前状态。
> Q1–Q8 的选定选项均已按本体 §14 落地于提交 `92fce5c`；各问「追认项」行给出对应结论。

---

## 1. Q1 命令宿主：`accumulate` 是否允许挂在 command（非 transition）上？

**问题**（RFC-0021:317-319）：`accumulate` 是否允许挂在 command（非 transition）上？RC-02 只需 transition，且 command 无生命周期门保护重复投递。

**事实**
- `effects[]` 的挂载点闭集是「command 与派生 transition」（`internal/diagnostic/codes.go:357`，CAP-006 文案）。若 `accumulate` 只允许落 transition，则挂载面校验需**收窄**，落 command 要报 CAP-006。
- v2 两条路径的 effect 执行现状不同：command 走 `ActionController::run` 并在 `DB::transaction` 内执行 effects（`templates/laravel.v2/overlays/action_controller.php.jet:118-147`）；**transition 当前完全不执行 effects**（`templates/laravel.v2/overlays/controller.php.jet:126-165`，只跑 gate + 改状态）——实现批无论 Q1 如何都必须补 transition 的 effect 执行。
- command 宿主无生命周期门：重放保护只靠 transition 的 `case_allowed` 环（`RFC-0020 §11` 环 3，`docs/rfcs/RFC-0020-action-contract.md:479`）。
- RFC-0021 §5.2 已裁决区分两种宿主（`docs/rfcs/RFC-0021-accumulating-effect.md:166-174`）。

**选项**
- A) 本轮只开 transition。直接后果：command 落 `accumulate` → CAP-006；Q2 自动消解；实现面最小（补齐 transition effect 执行 + 原子增量即可）。
- B) 同时开 command。直接后果：挂载面校验不放宽，但必须同时回答 Q2（重放），实现在两处补 accumulate 分支，且需要额外 T2 负例覆盖 command 重放。

**影响面**：选 A 只动 `templates/laravel.v2/overlays/controller.php.jet` + CAP-006 文案确认；选 B 额外动 `action_controller.php.jet:124-138` 并把 Q2 一并拖入。两者都改 `examples/led-erp-full/business.ir.yaml` → 会 churn golden（见 Q6）。选 B 会新增 command-重放 T2 场景。

**建议 + 理由**：**A（只开 transition）**。RC-02 只需 transition；transition 有状态机重放保护，command 没有——本轮开 command 等于同时背上 Q2 的未决风险，收益为零。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——command 落 `accumulate` 报 `CAP-006`，挂载点闭集只含 transition。

---

## 2. Q2 重放保护：客户端超时重试导致重复累加，是否接受并推迟？

**问题**（RFC-0021:320-321）：command 宿主上客户端超时重试同一请求会重复累加（sync effect 无幂等键）。RFC-0020 已推迟 `idempotency`。是否接受「重试即重复累加」并一并推迟？

**事实**
- RFC-0020 **明确推迟 `idempotency`**：`docs/rfcs/RFC-0020-action-contract.md:109`（"**推迟**：async/Outbox 推迟 ⇒ 无投递幂等键；无消费方不落地"）；`transaction: sync` 固定于 `:105`；effects 形状 `{service, mode}` 于 `:106`。
- effect 是 **sync 语义、无幂等键**：command 路径在一个 `DB::transaction` 内逐个执行 effect（`templates/laravel.v2/overlays/action_controller.php.jet:118-147`），无请求去重键。
- **transition 宿主自带重放保护**：`case_allowed` 环要求 `from` 匹配当前状态（`RFC-0020 §11` 环 3，`docs/rfcs/RFC-0020-action-contract.md:479`）；实现批的 transition 已 `lockForUpdate()` 主体行（`templates/laravel.v2/overlays/controller.php.jet:129-132`），重复 `complete` 会因状态已 `completed` 得 `case_not_allowed`（422），**不会二次累加**（`docs/rfcs/RFC-0021-accumulating-effect.md:168-171`）。
- **command 宿主无此门**（同上 RFC:172）。

**选项**
- A) 接受重复累加并推迟（与 RFC-0020 一致）。直接后果：**transition 宿主无风险**（状态机保护）；**command 宿主重复累加**——但本轮默认不开 command（Q1=A），暴露面≈0；代价为零，不动任何持久化面。
- B) 本轮引入幂等键。直接后果：需要新增幂等键来源（header/body）+ 存储（表或缓存）+ 去重窗口 + 与 sync effect 的交互语义 + 新 T2 场景；**与 RFC-0020「无消费方不落地」纪律直接冲突**，且需另立 RFC 才能扩规范（`MEMORY.md` owner 裁决先例）。

**若不做的真实业务场景会出什么事**（owner 最关心）：
1. **command 宿主累加**（如「批量导入收款后累加」）——网关/客户端超时重试 → 同一批被累加两次 → `received_cents` 超出应收。**本轮默认不开 command，此场景不成立**；一旦未来开放 command 宿主，此风险立即兑现。
2. **create 路径重试**（`Receipt.create` 超时重试两次）——产生两张 receipt，各自 `complete` 各累加一次 → 金额翻倍。这**不是 accumulate 引入的**（create 本就无幂等），但 accumulate 把「数据重复」升级为「金额错误」，财务对账更难发现。属 create 幂等的独立缺口，**不应由 RFC-0021 承担**。
3. transition 宿主本身：**不会出事**（状态机保护）。

**影响面**：选 A 无文件改动；选 B 新增强等持久化面 + 诊断/T2，并需修订 `spec/05`，代价远大于本轮收益。**是否引入 golden churn**：A 无，B 有。

**建议 + 理由**：**A（接受并推迟）**，与 RFC-0020 §4.1/§15 一致；并在 RFC 里把「未来开放 command 宿主前必须先解决重放」登记为**硬前置条件**（gate），把风险锁在 Q1 的入口上。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——本轮不引入 `idempotency`；「开放 command 宿主前必须先有重放保护」写入本体 §14（D-31）。

---

## 3. Q3 算子闭集：`op` 是否只 `{add}`？

**问题**（RFC-0021:322-323）：`op` 是否只 `{add}`？如需 `sub`（冲正）/`set` 是否本轮纳入？

**事实**
- 提案已定 `op` 为闭集 `{add}`（`docs/rfcs/RFC-0021-accumulating-effect.md:99`），§10 明写「只 `op: add` 闭集；无 `set`/`sub`/`mul`」（`:260`）。
- §9 拒绝方案 G「一般算术/CEL 表达式作增量来源」，理由为过度设计（`:242`）。
- **退款/负数/多币种属业务决策**，编译器不代决：ADR D5（`docs/rfcs/RFC-0021-accumulating-effect.md:61`，承 `ADR-0001...md:1171-1194`）。
- RC-02 只需要 `add`（`shared/acceptance/led-erp-otc.yaml:58-61`，amount 3000 → received_cents = 3000）。

**选项**
- A) 只 `{add}`。直接后果：RC-02 满足；`sub`/`set` 声明 → 形状域报错（`CAP-019`）；零业务语义代决。
- B) 纳入 `{sub, set}`。直接后果：扩 op 闭集 + 类型检查 + 模板分支 + 新负例；且 `sub`/负数=退款语义、`set`=覆盖语义，都是 ADR D5 明确留给 owner 的**业务决策**，编译器代决越界。

**影响面**：A 无额外改动；B 触及 `internal/bir/actions.go`（op 闭集）、模板 effect 分支、CAP-019 文案、conformance 负例——并有 golden churn。

**建议 + 理由**：**A（只 `add`）**；`sub`/`set` 登记推迟，待出现的业务需求再单独立裁决（退款/负数需 owner 先定业务口径）。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——`op` 闭集 `{add}`，越界报 `CAP-019`。

---

## 4. Q4 目标行锁：是否需要对目标行 `lockForUpdate`？

**问题**（RFC-0021:324-325）：本轮只靠原子增量；若将来引入「读当前值再判断」的前置（如防超收），是否需对目标行 `lockForUpdate`？属后续。

**事实**
- 主体行锁**不覆盖**目标行：v2 `transition()` 只 `lockForUpdate()` 主体（Receipt）行（`templates/laravel.v2/overlays/controller.php.jet:129-132`），SalesOrder 行不在锁内（`docs/rfcs/RFC-0021-accumulating-effect.md:159-160`）。
- 裁决用**原子增量**解决丢更新：`UPDATE ... SET x = x + :delta`（Laravel `increment`），由 DB 对目标行串行化；v1 已用此法（`templates/laravel-cap/overlays/controller.php.jet:132-138`）。
- 本需求只做「累加」，不做「读当前值再判断」，故不需要目标行锁（`docs/rfcs/RFC-0021-accumulating-effect.md:161-164`）。

**选项**
- A) 本轮只用原子增量，不加目标行锁。直接后果：无丢更新；无锁顺序/死锁面；无法实现「防超收」这类读-判-写。
- B) 对目标行 `lockForUpdate`。直接后果：必须放弃纯原子增量（改读-改-写），引入目标行与主体行的**锁获取顺序**问题（死锁面），收益只有将来「防超收」才用得上。

**影响面**：A 无额外改动；B 需在 lowering 增加读-判-写路径 + 目标行锁，属未来能力的预埋，会加厚实现与测试面。

**建议 + 理由**：**A（本轮只原子增量）**；目标行锁随「防超收/前置判断」需求到来时再引入（YAGNI）。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——lowering 编译为原子增量，未加目标行锁。

---

## 5. Q5 舍入：是否沿用 owner「舍入归 target」裁决？

**问题**（RFC-0021:326-327）：确认沿用 owner「舍入归 target」裁决，由 `target.yaml` 承载舍入规则（RFC-0017）；RFC-0021 只保证类型相容检查与「不引入浮点」。

**事实**
- **实测分歧已入库**：MySQL `CAST(2.5)` 与 PHP `(int)2.5` 结果不一致 ⇒ **舍入必须按 target 声明**，CelEvaluator 不做静态舍入（`.workbuddy/memory/MEMORY.md:278-279`；RFC-0021 记作 F19，`:60`）。
- RFC-0021 §6 已裁：**BIR/CapIR 不得声明舍入**；若 `value` 为 decimal 而 `target` 为 integer，整型化由 `target.yaml` 决定（`docs/rfcs/RFC-0021-accumulating-effect.md:183-186`）。
- **RC-02 本身不触发舍入**：`amount_cents` 与 `received_cents` 两侧皆 `integer`（`examples/led-erp-full/business.ir.yaml:426` 与 F2）。

**选项**
- A) 沿用「舍入归 target」。直接后果：与 RFC-0017 裁决一致；RFC-0021 只写类型相容 + 禁浮点；decimal 源不会出现 MySQL/PHP 分叉的未定义行为。
- B) 在 BIR/CapIR 声明舍入。直接后果：与 RFC-0017 已 accepted 的裁决冲突；把语言无关的舍入语义钉在编译期，反而与 target 实际整型化规则分叉。

**影响面**：A 无额外改动（只需在 `spec/02-kernel.md` 登记类型相容约束）；B 需修订 spec + 触及 RFC-0017 边界。

**建议 + 理由**：**A（确认现有裁决）**。这是**确认题而非开放题**——owner 已就 RFC-0017 裁决过，此处只需点头，不需要重新权衡。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——BIR/CapIR 不声明舍入，舍入由 `target.yaml` 承载（RFC-0017）。

---

## 6. Q6 样例改动时机：何时改 `examples/led-erp-full/business.ir.yaml`？

**问题**（RFC-0021:328-329）：样例加声明会 churn golden。是否在实现批同批改，还是先只改 RFC + 实现 + conformance fixture？

**事实**
- 改样例会 churn golden（`docs/rfcs/RFC-0021-accumulating-effect.md:225`）。golden 实体是
  `internal/compile/testdata/v2ir/led-erp-full/{backend.ir.v2.yaml,data.projection.yaml,frontend.ir.v2.yaml}`，
  由 `internal/compile/v2_ir_test.go:54` 比对。
- **RC-02 的验收正是跑这个样例**：`examples/led-erp-full/acceptance/AcceptanceOtcTest.php:16` 加载
  `led-erp-otc.yaml`；`shared/acceptance/led-erp-otc.yaml:5-6` 的注释指明该验收绑定
  `examples/led-erp-full/business.ir.yaml` 的多实体。
- **结论**：不改样例，RC-02 就无法翻绿——验收不打 RFC 的示意样例（§11），只打真样例。

**选项**
- A) 实现批同批改样例。直接后果：RC-02 可在真样例上端到端跑；代价是 churn 3 个 golden 文件（需按确定性规则重生成）。
- B) 先只改 RFC + 实现 + fixture，样例后置。直接后果：避免 churn，但**RC-02 仍红**——不满足验收目标；且 §11 的示意声明与真样例长期脱节。

**影响面**：A 触及 `examples/led-erp-full/business.ir.yaml` + 3 个 golden；B 无 churn 但验收不达标。两者都不改 v1 baseline（v1 是硬编码 hook，`shared/acceptance` v1 副本无需同步）。

**建议 + 理由**：**A（同批改）**。这不是真正的开放问题——**RC-02 的验收绑定了该样例**，不改就达不到本条 RFC 唯一硬目标；把它当「可选」反而会把验收拖到下一批。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——`examples/led-erp-full/business.ir.yaml` 已加 `complete` 累计声明，RC-02 转绿。

---

## 7. Q7 整数溢出：`received_cents` 累加溢出是否本轮处理？

**问题**（RFC-0021:330）：`received_cents` 累加溢出是否本轮处理（声明层限制 / 运行时检测 / 不处理）？

**事实**
- RFC-0021 §6 已登记「整数溢出不在本轮」（`docs/rfcs/RFC-0021-accumulating-effect.md:189`），§13 Q7 复述。
- 累加下降为**数据库原子增量**（`increment`，`templates/laravel-cap/overlays/controller.php.jet:132-138`），溢出行为由列类型/DB 决定。
- 源金额列 `amount_cents` 为 `integer`（`examples/led-erp-full/business.ir.yaml:426`）；RC-02 只加 3000（`shared/acceptance/led-erp-otc.yaml:58`），无溢出。

**选项**
- A) 不处理。直接后果：依赖 DB 整数语义（BIGINT 下实际业务量级几乎不可能溢出）；零新增面。
- B) 声明层限制 / 运行时检测。直接后果：需要新声明位或运行时检查面 + 新负例，属为极不可能事件扩语言。

**影响面**：A 无改动；B 触及 BIR 校验/模板/诊断与 conformance，收益极低。

**建议 + 理由**：**A（不处理并登记）**；若 owner 在意，作为 ADR D5 的后续 tick 单独立项，不塞进本轮。

**追认项（已落地，`92fce5c`）：** 选 A 已兑现——未加溢出限制/运行时检测，溢出行为交由列类型与 DB。

---

## 8. Q8 跨租户安全：目标行解析是否自动施加 multi-company 分区 scope？（**安全项，真阻塞**）

**问题**（RFC-0021:331-332）：目标行解析是否自动施加 multi-company 分区 scope，防止按主键跨租户写？

**事实**（此项已查清，与 RFC §2 的「待查证」相反——**结论：不施加，存在越权写**）
- v1 参照实现**按主键解析且无租户 scope**：`templates/laravel-cap/overlays/controller.php.jet:132-138`
  的增量是 `TargetEntity::query()->whereKey($locked->{RefColumn})->increment(...)`——只有 `whereKey`，无 tenant 过滤。
- v2 的 `scopePartition` **存在但只被读路径调用**：`templates/laravel-cap.v2/overlays/controller.php.jet:62-70` 定义，
  仅 `scopeRead()` 在 `:80` 调用；`transition()`（`:100-124`）解析主体/目标时**不施加**。
- **另一个 v2 target 根本没有分区校验**：`templates/laravel.v2/overlays/controller.php.jet` 无 `scopePartition`；
  `Partition` 字段在其模板里**零引用**（`docs/planning/integrate-sc-mini/reports/RB-02-diagnosis.md:295`：`partitioned()` 只置 `HasPartition` 标志 ⇒ 无运行时分区校验）。
- 分区实体确实存在：`SalesOrder` 与 `Receipt` 都有 `tenant` reference + `dimensions: [tenant]`
  （`examples/led-erp-full/business.ir.yaml:227,266`（SalesOrder）、`:422,448`（Receipt））。
- **引用创建不校验同租户**：create 只把**自身**行注入当前租户（`templates/laravel-cap.v2/overlays/methods/create.php.jet:25-35`）；
  引用字段（如 `sales_order`）采用 Laravel `exists:table,column` 规则（`templates/laravel-cap.v2/overlays/constraints/exists.rule.jet:1`），
  **只校验行存在，不校验 tenant**。
- **会怎样（越权写路径）**：租户 A 用户构造 `receipt{ sales_order: <租户 B 的订单 id> }` → `exists` 通过 → `complete`
  → accumulate 按主键 `whereKey` 命中租户 B 的订单 → **改写别的租户的金额字段**。这是跨租户写，非只读泄漏。

**选项**
- A) **MUST 施加**：target 解析编译为 `whereKey(...)->where(PrimaryPartitionColumn, subject.tenantId())`（非分区实体不加）；并新增 T2 跨角色负例（如 `TN-05`：租户 A 的 receipt 指向租户 B 的 order → 不得改写 B 的行；参考 `shared/acceptance/led-erp-tenant.yaml` 现有 TN-01..TN-04）。
- B) 不施加：依赖「引用创建时同租户约束」——**该约束当前不存在**（见上 `create.php.jet` / `exists.rule.jet`），等于保留漏洞。

**影响面**：A 需在 lowering/模板注入 partition scope（VM 需携带 target 实体的分区列）；新增 1 个 T2 负例；可能触及 golden（若目标实体上下文新增分区信息）。**不改** L4 端点。B 无改动但保留安全缺陷。附带建议：把「引用字段跨租户校验缺失」作为**独立缺口登记**（当前 create 即可引用他租户行，不只影响 accumulate）。

**建议 + 理由**：**A（MUST 施加并经 T2 验证）**。这是本批**唯一无条件真阻塞**：不加就是新增一条跨租户写路径，安全上不可接受；且 target 行按主键解析是本能力的新代码路径，必须自带分区 scope，不能指望创建期约束（当前不存在）。

**追认项（已落地，`92fce5c`）：** 选 A 的编译侧已兑现——target 行解析携带 `partition_column` / `host_partition_column`，未分区实体不追加、两锚皆空时 `whereRaw('1=0')` 兜底（证据：`docs/planning/integrate-sc-mini/reports/RC-02-impl-report.md` §③）。

**与本体 §14 对齐：** 本条「结论：不施加，存在越权写」是对 v1/v2 **取证时点**的现状描述，不是未裁结论；owner 已裁 **Q8 必须加分区 scope**（`RFC-0021-accumulating-effect.md` §14），实现按裁决落地。T2 跨角色负例（如 TN-05）**待查证/待补**——现有 `actions.x6` 未见登记，不得据本条视为已在验收层闭环。

---

## 9. 最小可裁决集（若 owner 只做最少决定）

**必答**
1. **Q8 —— 施加分区 scope（MUST）**：不答就带越权写缺陷上线。
2. **Q1 —— 确认「本轮只开 transition」**：点头确认安全默认。

**答完 1、2 后自动消解**
- **Q2**：Q1 收窄到 transition 后，状态机提供重放保护，Q2 本轮无暴露面（登记为「开放 command 宿主前的前置条件」即可）。

**按本文默认执行、无需 owner 逐个裁定**
- **Q3** 只 `{add}`；**Q4** 只原子增量；**Q5** 沿用「舍入归 target」（确认题）；**Q6** 实现批同批改样例（RC-02 验收绑定该样例）；**Q7** 不处理并登记。

---

*本文只做决策辅助；2026-10-19 轮仅追加「追认项」与勘误指针，不改代码/模板。所有行号以基线 `07188d8` 为准。*
