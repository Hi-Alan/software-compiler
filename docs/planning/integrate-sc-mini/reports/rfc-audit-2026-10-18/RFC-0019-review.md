---
audit: rfc-audit-2026-10-18
rfc: RFC-0019
title: "RFC-0019: Declared Service（契约重写 · 实现只写一次）与 export 导出投影"
status_in_index: accepted（台账「accepted 未吸收」，docs/rfcs/README.md:33,69）
verdict: not-expressive
scores: {D1: 3, D2: 4, D3: 2, D4: 1, D5: 5, D6: 2}
blocking_gaps: [GAP-0019-1, GAP-0019-2, GAP-0019-3, GAP-0019-4]
corpus_checked: [corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/infor-epicor.md, corpus/systems/salesforce.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/shopex-oms.md, corpus/systems/erpnext.md, corpus/systems/dolibarr.md]
spec_checked: [spec/05-actions-and-capabilities.md#§2.2, spec/05-actions-and-capabilities.md#§4.1, spec/05-actions-and-capabilities.md#§5, spec/05-actions-and-capabilities.md#§7, spec/05-actions-and-capabilities.md#§8, spec/README.md#§1.1, spec/08-versioning-and-evolution.md#§4.2, spec/07-conformance.md#§2, spec/appendix-b-open-decisions.md#G2, schemas/business.ir.schema.yaml, patterns/registry/import-export.yaml, patterns/registry/webhook.yaml]
cross_cutting_claims:
  - with: spec/05-actions-and-capabilities.md
    topic: ServiceCapability 的契约字段集
    this_rfc_says: CapIR `ServiceCap = {name, title, description, usable_in, inputs, outputs, errors}`（:99）
    other_says: §2.2 定义 `params / returns / pure:false / async / idempotent / effects / usable_in / errors`（:60-73）
    kind: duplicate-definition
  - with: spec/05-actions-and-capabilities.md
    topic: "`usable_in` 取值词汇"
    this_rfc_says: 本轮闭集 = `{action_effect}`，闭集外取值是 error（:129-134）
    other_says: "`UseSite ::= expression | validation | workflow_step | entity_action | agent_tool | ...`（:75）；§6 示例 service 用 `[workflow_step, entity_action]`（:198）"
    kind: terminology-drift
  - with: RFC-0020
    topic: 引用侧校验链的 CAP-001/002 号位语义
    this_rfc_says: 服务已注册查 `CAP-001`、`usable_in` 含 `action_effect` 查 `CAP-002`（:137,317,349-350）
    other_says: "`CAP-001`=declared action name 不匹配正则、`CAP-002`=同宿主重复 action name（RFC-0020:436-437）；同表 :445 又写「usable_in 不符走 CAP-002（spec 既有）」"
    kind: duplicate-definition
  - with: RFC-0020
    topic: 异步 / 重试 / 幂等键的归属半边
    this_rfc_says: "`errors[].retryable` 进契约（:74-75），§10 开放议题（:363-368）未登记异步与重试的推迟"
    other_says: 裁决 8 把 Outbox、async effect、重试、幂等键、审计整体推迟并声明本轮零 Domain Event（RFC-0020:653-659）
    kind: boundary-overlap
  - with: patterns/registry/import-export.yaml
    topic: export `scope.range.field` 的合法字段集
    this_rfc_says: "`field` MUST 为宿主 date/datetime 字段（:255-256）"
    other_says: '"the field MUST be a host date/datetime field **or a managed timestamp**"（import-export.yaml:72-73）'
    kind: duplicate-definition
  - with: patterns/registry/webhook.yaml
    topic: 出站调用的重试/超时/失败留痕落在哪一层
    this_rfc_says: 契约只有 `errors[].retryable` 一个布尔（:74-75），§6 无 timeout/限流位
    other_says: "`delivery_strategy` 有 max_retries / backoff_strategy / base_interval_seconds / max_interval_seconds / timeout_seconds 与 DLQ retention（webhook.yaml:104-157,159-197）"
    kind: boundary-overlap
  - with: docs/planning/integrate-sc-mini/00-decisions.md
    topic: ServiceCap 的主存放
    this_rfc_says: 主存放 = CapIR 应用级顶层 `Services`，实体侧派生视图交 S5b（:100-105）
    other_says: 「CapIR 新增 `ServiceCap`（放在 `EntityCapabilities.Services`）」（00-decisions.md:75，未随本 RFC 更新）
    kind: ordering-conflict
owner_escalations:
  - 投产符合性能否声称（不推翻裁定，只提风险）：本 RFC 在台账挂「accepted 未吸收」（docs/rfcs/README.md:33,69），spec/05 §7 五行仍是 **Unspecified**（:225-229）、Level 3 整级 Unspecified（spec/07-conformance.md:50）、appendix-b G2 仍 `pending`（:20）、`schemas/business.ir.schema.yaml` 无 `capabilities:` 段（顶层仅 version/app/locales/units/currencies/actions/entities，:16-142）——而 spec/README §1.1（:30,40-41）明文「RFC accepted 未被 Profile 纳入时 MUST NOT 据此增加符合性要求」。同一时间 `examples/crm/business.ir.yaml:8-20` 与 conformance `service.x6` 已在实跑该能力。结论只能由 owner 定：(i) 按 spec/08 §4.2 派发阶段 B 把规范正文写入 spec/05，还是 (ii) 照 RFC-0020:70 先例走「实验规范 + 独立 extension」通道。审查者无权决定 Profile 纳入。
  - 「契约重写」的第二份真值判定（审查者结论，供确认）：**契约文件本身不造第二份真值**——签名派生自 CapIR `ServiceCap`、target 无关、golden 落 TIR 层（:185-187），generated 契约是纯投影，符合内核「一份定义」。真正的二义真值在**同一 service 概念有两套字段口径**（spec/05 §2.2 :60-73 / 本 RFC §3 :99；`internal/capir/service.go:13-21` 跟随本 RFC）。收敛方向：spec/05 §2.2 单点定形（含本 RFC 删除字段的取舍理由），RFC §3 在 implemented 后改 informative 摘要（spec/08 §4.2:98-100）。这需要 owner 授权规范落笔批次。
  - 'once 语法以哪份为准（不推翻裁定，只提风险）：owner 2026-10-05 认可的是「顶层 `once:` 列表 + 单层通配 `app/Services/*.php`」（00-decision-rfc0018-0019-review-2026-10-05.md:45；RFC §5:168-179），条目式 `once: true` 是本 RFC 明文**拒绝**的方案（:214）。已交付事实是条目式：`templates/laravel/overlays/registry.yaml:35` 以 `once: true, abi: {service_signature: "*"}` 落地，templates/ 与 internal/ 内无 `app/Services/*.php` 通配（grep 零命中），S5-B.md:101 把该偏离登记为「归并点」但未回改 RFC。哪一份是现行法律、通配语义是否作废，须 owner 拍板。'
  - 实现缺失时的 severity：声明了 service 而手写实现仍是骨架（抛 `\LogicException`，`templates/laravel/overlays/service_impl.php.jet:24`）时，编译零诊断、T1 才检文件缺失（`templates/laravel/target.yaml:348-351`）。这与 00-decisions.md:225「unsupported 必须报错」的口径如何对齐（error / warning / info），属规范级判定，交 owner。
evidence_confidence: high
verified: {by: verify-g11, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 28, corrected: 15, verdict_changed: false}
---
# RFC-0019 审查 · Declared Service 与 export 导出投影

## 1. 一句话结论

「手写实现在重编译中幸存」这一半（§5 once + abi 签名）论证扎实、诊断齐全、上游零技术泄漏，export 投影半边（§6）可直接投产；但 **Declared Service 的对外集成语义半边是残缺的**：本 RFC 把 spec/05 §2.2 已有的 `async / idempotent / effects / returns` 与 BM-SPEC §3.2 的 `examples` 全部删掉且未登记理由（§3:99、§9:357-362 只登记 `usable_in` 与 examples 形状），幂等只活在 `description` 自由文本里（:67），「同一契约多实现」「实现缺失」「投影降级」三处要么无落点要么落在一个未注册的码上——加上台账「accepted 未吸收 + spec/05 仍 Unspecified」，外部调用（支付/短信/ERP/AI 服务）这一生产域**当前无法完整表达**，判 `not-expressive`。

**六维评分依据（BRIEF §4，逐维给证据行号；现象只归一个主维度）**

| 维度 | 分 | 依据 |
|---|---|---|
| D1 常用需求覆盖 | 3 | export 半边有默认路径且缺省即可用（RFC:245-247,251-254）；外部调用的高频四件套（幂等/异步/限流批量/回调）无声明位（:63-76、:129，见 GAP-0019-1/5） |
| D2 表达简洁度 | 4 | service 声明 9 行、export 声明 6 行即成端点（:63-76、:229-243），无跨处重复样板；扣分在 `outputs: []` 与 `usable_in: [action_effect]` 是无选择仪式位（examples/crm/business.ir.yaml:13,17） |
| D3 个性化扩展力 | 2 | 有受控扩展点（capabilities 注册表 + once + export 投影，:59-76、:162-179、:226-243）；但多实现/租户自选与实现绑定无落点（:89-90 + GAP-0019-2），`usable_in` 单值闭集把其余载体一律判死（:129-134） |
| D4 一份定义 | 1 | 同一 service 概念两套字段口径（spec/05:60-73 / RFC:99；internal/capir/service.go:13-21 跟随 RFC）；once 语法 RFC 拒绝的形态恰是交付形态（:214 vs templates/laravel/overlays/registry.yaml:35）；range 字段合法集 RFC 与 registry 不同（:255-256 vs import-export.yaml:72-73）；主存放与 00-decisions.md:75 未对齐 |
| D5 双 IR 纯净 | 5 | 上游零框架词法：`implementation` 作陷阱字段并专码拒绝（:89-90,312；internal/bir/types.go:58-60,73 + internal/bir/capabilities.go:54-59），参数类型复用字段闭集不外造（:80-83），契约签名声明为 target 无关（:185-187） |
| D6 失败可见性 | 2 | 码表 12 条 + 负例先行是加分项（:302-330）；但降级链终点 CAP-PROJ-001 未注册、CAP-002 语义被邻份 RFC 占用（:349-350 vs internal/diagnostic/codes.go:444）、实现缺失编译期零诊断（service_impl.php.jet:24）、裁列静默无码（:245-247） |



## 2. 常用需求走一遍

**场景 A：调用短信网关发合同签署链接（要幂等 + 可重试分类）**——高频第一名（spec/05 §6 示例、BM-SPEC §3.2 示例、SF-34、MD-25）。

```yaml
# BIR（示意，照 RFC-0019 §3:63-76 形状）
capabilities:
  - kind: service
    name: send_contract_sms
    title: 发送合同签署短信
    description: 同一合同同一联系人 5 分钟内幂等      # 幂等只能在文本里
    usable_in: [action_effect]
    inputs: [{ name: contract, type: reference, target: Contract, required: true }]
    outputs: []
    errors: [{ code: GATEWAY_UNAVAILABLE, retryable: true }]
```

顺畅处：身份、类型、错误码三类信息一次写清，名称/类型/重名都有确定诊断（:306-315）。
不顺处（缺口即 GAP-0019-1）：`async`、`idempotent`、`effects`、`returns` 四个字段被 §3 删除，但 §9 的 Spec impact 未登记这次删除，spec/05:60-73 原文仍在；结果是「幂等」只有人能读、机器不可枚举——BM-SPEC §3.3:211 所说「权限审计都可以机械地枚举本系统依赖了哪些外部能力」拿不到输入，而 §3.2:187 恰恰把 `async` / `idempotent` / `effects` / `errors` 定义为「编排、重试、审计与投影降级的依据」，§3.2:169-171 的同一示例服务就带着这三个字段。`outputs: []` 虽可省略（`omitempty`，internal/bir/types.go:71），示例仍占一行空数组（examples/crm/business.ir.yaml:17）。

投产方在这一场景具体失去四件事：

- **去重键无法机械校验**：幂等只在自然语言里（:67；:74 仅有 retryable 布尔），实现换成无幂等的重试包装，编译期与 T1 都不知道（`templates/laravel/target.yaml:333-374` 的 `service_contracts` 只检文件存在与方法名/参数个数）；
- **重复扣款/重复发短信没有诊断**：全链 22 个码（:306-315、internal/diagnostic/codes.go:443-489）没有任何一条能回答「这个副作用是否幂等」；
- **审计与合规清单要靠翻代码**：spec/05 §8 资源契约位（:245 引 SF-33）与 BM-SPEC §3.3 的发现接口都取不到 `effects` 输入；
- **异步回调无落点**：短信/网关回执回填（MD-25，medusa.md:43）在契约面上无处声明，`async` 被删后连「这是异步」这句话都说不出来（对照 spec/05:129-134 的 EN-24/EP-11 二分）。

**场景 B：定时批量把订单推给 ERP（要限流、批量分片、失败回填）**——SX-14 多平台库存同步与回写（shopex-oms.md:28）、SX-27 批量审核/批量发货（shopex-oms.md:42）、MD-24 承运商 Provider（medusa.md:42）。

```yaml
# BIR（示意）
capabilities:
  - { kind: service, name: push_orders_batch, ..., usable_in: [action_effect] }
```

不顺处（GAP-0019-5）：`usable_in` 闭集 = `{action_effect}`（:129），`workflow_step / agent_tool / schedule` 一律编译错误 CAP-021（:131-134），因此**没有任何声明位能说「这个服务由定时批任务驱动、每批 500 条、QPS 上限 10、失败状态回填到源单」**；EN-24 的 sync/async 二分与「异步跑后台 Job」是定论级语料（erpnext.md:30，spec/05:129-134 已引用），本 RFC 却把它删掉了。现实落点只能是手写实现里自管一个循环——模型层看不见，也就审计不了。

理论侧对本场景早有形状（BM-SPEC §3.2:172 同一示例服务的 `usable_in: [workflow_step, entity_action, agent_tool]`，§3.4:218「Service 用于动作 / 流程 → 投影为后端 Job / API Action / Agent Tool 绑定」），本 RFC 三面都收窄为一个取值。补上这一场景所需的最小声明位（**示意，非现行语法**）：

```yaml
# 示意：GAP-0019-5 想表达而当前无法表达的四件事
execution: { mode: async, timeout_ms: 20000, batch_size: 500, rate_limit: { qps: 10 } }
usable_in: [action_effect, workflow_step]      # 载体：定时批 / 流程步
idempotency: { key: [contract, contact], window: 5m }   # 幂等键，替代 description 文本
```

`mode` / 载体 / 幂等键 / 批量限流四个语义在 §3 的条目形状里都找不到位置（:63-76），也不是「样板多」的问题——是写不出来。

**场景 C：导出对账单 CSV（列 ∩ 读授权 ∩ 字段授权 + 时间窗）**——本 RFC 写得最好的部分。

```yaml
patterns:
  - name: import-export
    params:
      directions: [export]
      export: { format: csv, columns: [code, name], filters: [state], scope: { range: { field: visited_on, from: this_week } } }
```

顺畅处：6 行说清一端点，列集三级取交（:245-247）、filters 与 list 端点共享 L3 形状（:248-250）、format 闭集且 unsupported 必报（:251-254，对齐 00-decisions.md:225）、D-expr 三条判据论证充分（:263-270）。
不顺处：`field` 的 date/datetime 门控与版本联动没写（GAP-0019-8）——date/datetime 是 BIR 0.5（RFC-0023，`schemas/business.ir.schema.yaml:263`、:26 注释），而 §6 的 F9（:48）仍把它们当「0.4 候选 Unspecified」；`examples/crm/business.ir.yaml:1` 是 version 0.2，实跑只能改用 `created_at`，registry 遂擅自放宽为「or a managed timestamp」（import-export.yaml:72-73），与本 RFC:255-256 口径相反。

**收口判断（场景 C）**：export 半边判可投产——不改 RFC 也能交付对账单导出，缺省列集/缺省 format 即可用（D1 的加分项）。两处推迟属可接受收窄而非缺口：`scope.set`（:274-275）明确留到下一轮，`filename`（F1:40 清点过、§6 条目里消失）需在下一轮补声明理由（已计入 GAP-0019-8）。

## 3. 个性化需求走一遍

**偏门机制 1：ION BOD 的属主应答 + ConfirmBOD 重投**（infor-epicor.md:24，IN-12；spec/05:244 追溯表仍列 pending）。要表达的是「调外部属主系统、拿 Acknowledge/Show、未确认则重投、超过 N 次进死信」。扩展点存在吗：本 RFC 给的受控扩展就是 capabilities 注册表本身，但契约面只有 `retryable: true` 一个布尔（:74），无应答语义、无投递次数、无死信落点。对照 `patterns/registry/webhook.yaml:104-197`——同一类出站可靠性需求在 Pattern 层已经有一整套 max_retries/backoff/timeout/DLQ 词汇。结论：能表达的路只有「塞进实现黑盒」，落点缺失，且与 webhook Pattern 形成两套出站词汇（已登记 cross_cutting_claims）。

**偏门机制 2：Dolibarr triggers 的「一个命名点 × 多模块注册钩子」**（dolibarr.md:29，DL-22：事件名清单由编译器生成、`run_trigger` 钩子实现归各模块）与 **Workday 的「实现整体外置」**（workday.md:50，WD-40：租户内零自由代码，重逻辑一律经 Studio/外部 API）。要表达的是同一契约的多个候选实现按模块/租户/渠道选择。本 RFC 把这条路封死：不设 `implementation` 字段、出现即 CAP-017（:89-90），且 once 语义是「每个 service 恰好一个文件」（F3:42 注释；:174-179 单层通配）——**一个契约对应一个实现文件**是硬约束。禁令本身对（双 IR 纯净，D5 满分），但 RFC 没有给出被禁之后那份绑定该写在哪：`docs/extension-mechanism.md:637` 仍把它列为未决项，Target 侧无声明层，交付物靠目录命名约定（`templates/laravel/target.yaml:290-292` + ServiceProvider bind 循环）。落点缺失（GAP-0019-2）。

**扩展点落点盘点（本域每一类生产诉求是否有一处可写）**

| 诉求 | 唯一落点是否给出 | 证据 | 计入 |
|---|---|---|---|
| 契约身份与错误码 | 有 | §3 条目形状 :63-76 + §7 码表 :306-315 | — |
| 参数类型 | 有（复用字段类型闭集，不外造） | :80-83 | — |
| 引用侧载体 | 有落点，但闭集只有一个取值 | :129-134（CAP-021） | GAP-0019-5 |
| 实现绑定（哪个类 / 哪个租户用哪个实现） | **无**：禁入 BIR 但未给 Target 侧替代声明层 | :89-90,312；docs/extension-mechanism.md:637 仍列未决；交付靠目录约定（templates/laravel/target.yaml:290-292） | GAP-0019-2 |
| 手写实现在重编译中幸存 | 有落点，**但语法有两份** | :168-179 通配式 vs templates/laravel/overlays/registry.yaml:35 条目式 | GAP-0019-4 |
| 执行语义（async / 超时 / 批量 / 限流） | **无**（字段被 §3 删除且 §9 未登记） | :99,357-362；spec/05:60-73 | GAP-0019-1/5 |
| 契约版本与兼容窗口 | **无**（只有 abi 比较，无版本位、无破坏性变更码） | :181-189,306-315；先例见 patterns/registry/webhook.yaml:51-60 | GAP-0019-6 |
| 含外部能力时的投影降级可见性 | 落点是一个**未注册的码** | :349-350；internal/diagnostic/codes.go:483（仅注释） | GAP-0019-3/8 |
| 导出的列 / 筛选 / 格式 | 有，且闭集与必报齐备 | :245-254 | — |

## 4. 缺口清单

| GAP-ID | 严重度 | 业务场景 | 现状为何不行（证据）| 四条内核下的收敛方向 | 影响文件 |
|---|---|---|---|---|---|
| GAP-0019-1 | blocking | 支付/短信网关调用必须声明幂等键与异步形态，供审计与能力清单机械枚举 | §3 条目形状无 `async/idempotent/effects/returns/examples`（:99），幂等只在 `description` 文本（:67；:74 仅有 retryable）；§9 Spec impact 未登记该删除（:357-362），spec/05:60-73 原文未改；已落地 `internal/capir/service.go:13-21` 同样缺字段 | **改数据/词汇表优先**：一份契约字段集以 spec/05 §2.2 定形，`idempotent/async/effects` 进 ServiceCap；确要删除的，必须在 §3 给出逐字段裁决理由并写进 §9 修订条目，禁止「实现里删了、规范没改」 | spec/05 §2.2；schemas/business.ir.schema.yaml（capabilities 段）；internal/capir/service.go |
| GAP-0019-2 | blocking | 同一 `sync_erp_order` 契约，A 客户接 SAP、B 客户接金蝶；同一契约按租户/渠道选实现 | `implementation` 禁入 BIR 并报 CAP-017（:89-90,312），但未定义 Target 侧的替代声明层；once 语义锁死「一 service 一文件」（F3:42、:174-179），多实现共存无处写；绑定实为目录命名约定（target.yaml:290-292） | 在 Target/overlay 清单层新增**声明式**绑定表（契约名 → 实现类 + 适用租户条件），走数据与模板，不在编译器加 if；BIR 侧维持禁令不变 | templates/*/target.yaml；docs/extension-mechanism.md:637；spec/05 §2.2 词法边界:79 |
| GAP-0019-3 | blocking | 声明的服务在当前 Target 无实现 / 只有骨架；含外部能力时执行层收缩必须显式诊断 | §8 把降级链定为 `CAP-018 → CAP-002 → CAP-PROJ-001`（:349-350），链头成立（CAP-018 注册语义即「effect 引用未声明 service」，internal/diagnostic/codes.go:485，已由 internal/pass/contract.go:205-213 抛出），**但链中与链尾都是空的**：CAP-002 的现行注册语义是「同一宿主两个重复 action name」（codes.go:444），CAP-PROJ-001 在 spec/05:157 只列为 info 且 :138 是 MUST 级要求，而码表里**没有这个号位**（codes.go:483 仅为注释；同族已注册的只有表达式侧 EXPR-PROJ-001/002，codes.go:78,86）；contract.go:210-212 明文「the usable_in companion is judged by the existing CAP-002 / CAP-PROJ-001 chain … intentionally not re-implemented here」——即把校验委托给两个不存在的诊断；未替换的骨架编译零诊断、运行期才抛 LogicException（templates/laravel/overlays/service_impl.php.jet:24） | 先把链上三个码一次性收口（spec/05 §5 与码表对齐，给 CAP-PROJ-001 注册号位与 severity，CAP-002 的 usable_in 语义与 RFC-0020 的重复名语义分列不同号位），再把「声明即必须有实现文件」定为编译期诊断；这是诊断词汇的**唯一落点**问题，不新增校验语义 | spec/05 §4.2/§5；internal/diagnostic/codes.go；internal/pass/contract.go；docs/rfcs/RFC-0020 §10 |
| GAP-0019-4 | blocking | 重编译后手写实现幸存，且契约变了能被发现（本 RFC 存在的唯一理由，BCT.md:164） | §5 裁决「复用顶层 `once:` 列表 + 单层通配」并明文拒绝条目式 `once: true`（:168-179、:214），owner 亦按此认可（00-decision-rfc0018-0019-review:45）；交付却是条目式 `once: true, abi: {…}`（templates/laravel/overlays/registry.yaml:35），通配路径在 templates/ 与 internal/ 零命中，S5-B.md:101 登记为归并点未回改。公平起见：§5:194-195 确有「S5-B 若先于 S3b 实施，允许以 v2 管线内最小挂载方式交付并登记归并点」的自我授权，但它同时写明「不新增第三种注册表语法」，而落地的正是 :214 拒绝的条目形态；实现文件名也另起一套——§5:167 写 `app/Services/{Service}Service.php`，交付的路径模板是 `app/Services/{{ .Class }}.php`（templates/laravel/target.yaml:291，实跑产物 `app/Services/SyncErpOrder.php`，reports/S5-B.md:127）；同时 §5 要求 v2 TIR 暴露 `ContractFile/ImplFile`（:183-184），实交付明确「无该字段」（S5-B.md:46）| 二选一收口并由 owner 确认：改 RFC §5 服从已交付事实（条目式 once + abi 绑定，废除通配段与拒绝表那一行），或改 registry 服从裁决。**禁止两套 once 语义并存**（:214 自己给的理由就是「两种声明可互相矛盾」）| RFC-0019 §5；templates/laravel/overlays/registry.yaml；internal/render/overlay_registry.go；reports/S5-B.md |
| GAP-0019-5 | major | 批量推 ERP / 多平台库存回写：限流、批量分片、超时、失败状态回填 | `usable_in` 单值闭集使 schedule/batch/workflow 载体全部报 CAP-021（:129-134），契约无 timeout/rate/batch 位（:63-76）；EN-24 的 sync/async 定论级语义被删（erpnext.md:30，spec/05:129-134）；SF-33 的「资源契约」先例（salesforce.md:47）无对应字段 | 优先在**词汇表/registry** 扩：契约加 `execution: {mode, timeout, batch_size, rate_limit}` 一族，取值闭集与它的运行时同批交付（照 :143-145 自己立的「每扩一个取值要连着运行时」纪律）；载体扩值走 `usable_in` 的≥2 转正注册要求（RFC-0020:510-514） | spec/05 §2.2/§4.1；patterns/registry（出站可靠性词汇与 webhook.yaml 对齐） |
| GAP-0019-6 | major | 契约演进：外部方按 v1 集成后，本方改签名要有弃用窗口与版本共存 | §5 只有 abi **比较**（发现断裂，:181-189），无版本字段、无兼容策略；§7 诊断表 10 个码全是形状/引用类（:306-315），无「契约破坏性变更」码；spec/08 §5 的弃用纪律（:115-119）未接到服务契约上 | 复用词汇表里已有的先例：`patterns/registry/webhook.yaml:51-60` 的 `event_version`（semver + MAJOR 需显式重注册）改写成服务契约的版本位，不新造第三套版本语义 | spec/08 §2/§5；RFC-0019 §3/§7；theory/BCT.md §4 |
| GAP-0019-7 | major | 跨记录事务边界与补偿：批处理 200 单，第 7 单外部失败 | §3 的 service 契约不含事务边界；`transaction: sync`（与主体同进同退）只存在于 RFC-0020:105/648，补偿语义在 MD-26 是记为 Gap 的（medusa.md:44）；RFC-0020 裁决 8 把 Outbox/重试推迟（:653-659），本 RFC §10 开放议题（:363-368）未登记这条接缝 | 本 RFC 应加一句边界声明（服务副作用的事务范围由 Action Contract 定义、部分失败的补偿属事件半边），把「谁负责跨记录原子性」写成一处而非两 RFC 各半句；不在编译器加补偿分支 | RFC-0019 §8/§10；RFC-0020 §15；spec/05 §4.1 |
| GAP-0019-8 | minor | 下游 BI 脚本按固定列头消费导出；时间窗要按业务日期而非系统时间戳 | 被 L1/字段授权裁掉的列「不出现在文件头和数据里」（:245-247）是**静默**降级，无诊断码；§6 无 `filename`（F1:40 有，本轮消失）；`scope.range.field` 只允许 date/datetime（:255-256）与 0.5 版本门控冲突，交付侧擅自放宽（import-export.yaml:72-73） | 加一条 info/warn 投影降级码进既有 CAP-PROJ 家族（与 GAP-0019-3 同一收口批次）；`filename` 要么归 Target 词汇要么显式声明删除理由；范围字段口径以 registry 或 RFC 单一权威写清 | spec/05 §4.2/§5；patterns/registry/import-export.yaml；RFC-0019 §6 |

| GAP-0019-9 | major | 外部调用要把交易号/状态回传业务（支付授权号、物流单号、BOD 应答体）——MD-25（medusa.md:43）、IN-12（infor-epicor.md:24） | `outputs` 有条目形状（:72）、有校验（CAP-020 在 RFC:315 只写 inputs 重名；实现同时覆盖 outputs，internal/diagnostic/codes.go:487）、跨三层传递（internal/pass/service.go:36-40、internal/lower/service.go:36-40），**却零产物**：生成的契约返回固定 `array<string, mixed>`（templates/laravel/overlays/service_contract.php.jet:30,41），abi 的 `returns` 恒为 `"array"`（conformance/goldens/targets/crm.once-abi.json:20）；结构化输出被 §3:84-86 禁止、§10:368 推迟 | 二选一，禁止留死字段：本轮把 `outputs` 从条目形状删掉（与 §3:119/§3:121 自引的「本轮无消费方 / 零消费字段 ⇒ 不进」纪律一致），或给一个最小消费方（返回键集并入 abi 签名、契约 docblock 列出）| RFC-0019 §3/§10；internal/capir/service.go；templates/laravel/overlays/service_contract.php.jet；internal/render/v2/onceabi.go |
| GAP-0019-10 | major | 后续批次（S5b/T12a）照交付报告实现码语义会错配 | 阶段 B 报告复述的码语义与 §7 码表逐条不一致：CAP-011 作「未知 kind」、CAP-013 作「参数形状」、CAP-014 作「error code 重复/保留字」、CAP-020 作「once 语义违规」、CAP-021 作「服务名保留字」（reports/S5-B.md:36-39），而 RFC:306-315 与已注册码表（internal/diagnostic/codes.go:472-489）属同一套语义（唯 CAP-020 在码表里多覆盖 outputs） | 报告不是规范落点：改报告复述以对齐 §7，或按 spec/08 §4.2 把 §7 码表写进 spec/05 §5 后由规范单点定形；不允许第三份口径存在 | reports/S5-B.md；spec/05 §5；docs/planning/integrate-sc-mini/code-mapping.md §4.8 |
| GAP-0019-11 | minor | 契约参数**类型**变更时，「实现仍能编译」这件事由谁报（BCT 缺口的第二半） | §5:186-189 把发现拆成两条路：abi golden 比全签名（方法名 + 参数名/类型/required + errors，internal/render/v2/onceabi.go:33-53）与 target 的 PHP 反射只比方法名与参数**个数**（templates/laravel/target.yaml:355-365）。阶段 B 演练改的恰是类型（string→integer，reports/S5-B.md:126-128），该漂移只被 golden 检出，PHP 检查静默通过；RFC 未声明两条路的覆盖分工 | 纯补文档：§5 一句话写明「类型漂移由 TIR abi golden 检出、方法缺席由 target 静态层检出」，并把覆盖分工登记进 conformance 义务；不改产物 | RFC-0019 §5；templates/laravel/target.yaml；reports/T12a.md §1.4 |

## 5. 与相邻 RFC 的关系

只陈述本报告 front matter 已登记的交叠，不作裁决：

- **spec/05**：契约字段集（GAP-0019-1、cross_cutting_claims 第 1 条）与 `usable_in` 词汇（第 2 条）两份口径并存；§4.2 投影降级原则（:138）与 §7 Level 3 三行 Unspecified（:225-229）是「现行法律没有这项能力」的直接证据，也是 owner_escalation 第 1 条的依据。
- **RFC-0020**：`CAP-001/002` 号位语义被两侧各写一套（第 3 条）；异步/重试/幂等/Outbox 的推迟半边只在 RFC-0020:653-659 登记，本 RFC §10 未同步（第 4 条、GAP-0019-5/7）；本 RFC §3 留给 S5b 的 `EntityCapabilities.Services` 开放项已由 RFC-0020:162-163 判「不加字段」。
- **RFC-0022**：`scope` 一名多处占用（org-scope / export `scope.range` / PS `bind.set` / `ServiceScope`）在 RFC-0022:89 已列为观察项；本 RFC §6:255-260 使用 `scope.range`，未参与该词表讨论。
- **RFC-0023**：本 RFC §6 的时间窗字段条件依赖 date/datetime 可用（:48 视其为 0.4 候选，:257 直接引用），RFC-0023 已把它定为 BIR 0.5；GAP-0019-8 的版本门控由此产生。
- **patterns/registry/webhook.yaml**：出站可靠性词汇（重试/退避/超时/DLQ/`event_version`）已在 Pattern 层有一套，本 RFC 在能力层另有 `errors[].retryable`（第 6 条、GAP-0019-5/6）；两套词汇的分工未由任何一份文件声明。
- **00-decisions.md §3**：ServiceCap 主存放与本 RFC 的「两步细化」口径不同（第 7 条）；§12:225「unsupported 必须报错」是 GAP-0019-3 与 owner_escalation 第 4 条判据来源。
- **theory/BCT.md**：本 RFC 头部（:8）声明关闭「BCT.md §5 第 164 行缺口」，而 §5 的标题在 BCT.md:145（与 Generator 的本质区别），164 行属 §6 开放问题第 3 条（§6 起于 :158；:164 原话为「命名扩展点上手写代码如何在重编译中幸存，仍待机制设计」）。引用偏移是文档项、不改结论，但 BCT §6:164 那一句话包含**两半**：契约重编半边本 RFC §5 已给，命名扩展点的多实现落点仍未闭（GAP-0019-2）。
- **docs/extension-mechanism.md**：:637 把「命名扩展点生成策略——重编译中手写代码如何保留」列为产品化差距第 6 项并回指 BCT §6，docs/rfcs/README.md:80 同时声明该扩展机制 RFC **尚未起草**。本 RFC §5 交付的是单一 Target 下的一种命名约定；GAP-0019-2 的声明式绑定表若要落笔，与未起草的扩展机制 RFC 属同一批次，否则本域将出现第三份扩展落点口径。
- **ADR-0001 / D-expr**：本 RFC §6:262-270 的三条判据按 D-expr 执行，而 D-expr 的判据原文在 ADR-0001:120 与 00-decisions.md:26 各存一份（两处文字同义）——属正向引用、无口径分歧，仅判据文本三处并存，记为文档级重复，不升级为缺口。
- **theory/BM-SPEC.md**：§3.2:169-171/187 与 §3.3:211、§3.4:218 是 GAP-0019-1/3/5 的理论侧判据来源（信息级权威，按 spec/README §1.1 不增符合性要求，故只作论证不作结论）。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g11 · 基线提交 4fbfcf5 · 复核条目 28（front matter 11 / 缺口 11 / 抽样 6；短式引用 RFC:NNN 4 处、裸 :NNN 65 处）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | FM#1 契约字段集 | spec §2.2 与本 RFC 两套 | 成立 | spec/05:60-73；RFC-0019:99 | 无改动（YAML 引号修复） |
| 2 | FM#2 usable_in 词汇 | 单值闭集 vs UseSite 全表 | 成立 | spec/05:75、:198 示例用 workflow_step/entity_action | 无改动（YAML 引号修复） |
| 3 | FM#3 CAP-001/002 号位 | 两侧各写一套 | 成立 | RFC-0020:436-437 才是 CAP-001/002 行；:445 确写「usable_in 不符走 CAP-002」；codes.go:443-444 | 已改行号 |
| 4 | FM#4 异步/重试归属 | 裁决 8 整体推迟 | 成立 | RFC-0020:653-659；RFC-0019 §10:363-368 未登记 | 无改动（YAML 引号修复） |
| 5 | FM#5 range field 合法集 | RFC 与 registry 相反 | 成立 | RFC-0019:255-256 date/datetime；import-export.yaml:72-73 增「or a managed timestamp」 | 已改行号 |
| 6 | FM#6 webhook 出站词汇 | 能力层与 Pattern 层两套 | 成立 | webhook.yaml:104-157（max_retries/backoff/timeout）、:159-197（DLQ） | 无改动（YAML 引号修复） |
| 7 | FM#7 主存放 | 00-decisions 未随 RFC 更新 | 成立 | 00-decisions.md:75「放在 EntityCapabilities.Services」 | 无改动 |
| 8 | ESC#1 符合性 | 台账未吸收、§7 三行 Unspecified | 部分成立 | spec/05:225-229 是五行 Unspecified（Registry/Function/Service/Catalog/ActionRule），其余引用成立 | 已改论断 |
| 9 | ESC#2 第二份真值 | 同一 service 三套字段口径 | 部分成立 | capir 字段集与 RFC:99 相同（service.go:13-21），实为 spec/05 与 RFC 两套 | 已改论断 |
| 10 | ESC#3 once 语法 | 顶层通配 vs 条目式，全库零命中 | 部分成立 | registry.yaml:35 条目式属实；但通配串在 docs 有命中，templates/ 与 internal/ 才是零命中 | 已改论断 |
| 11 | ESC#4 实现缺失 severity | 编译零诊断、T1 才检文件 | 成立 | service_impl.php.jet:24 抛 LogicException；target.yaml:348-351 检文件存在 | 无改动 |
| 12 | GAP-0019-1 幂等/异步 | blocking，字段被删且未登记 | 成立 | RFC:99 无 async/idempotent/effects；幂等仅在 :67 description，:74 是 retryable 布尔 | 已改行号 |
| 13 | GAP-0019-2 多实现 | blocking，禁入 BIR 无替代层 | 成立 | RFC:89-90、:312；交付靠 target.yaml:290-292 目录约定 | 无改动 |
| 14 | GAP-0019-3 降级链 | blocking，链中链尾皆空 | 成立 | codes.go:444 CAP-002=重复 action name、:483 仅注释、:485 CAP-018；spec/05:157 info | 无改动 |
| 15 | GAP-0019-4 once 收口 | blocking，RFC 拒绝形态正是交付形态 | 部分成立 | registry.yaml:35 条目式属实；实跑产物在 S5-B.md:127（125 是基线标题行） | 已改论断 |
| 16 | GAP-0019-5 批量限流 | major，载体单值闭集 | 成立 | RFC:129-134；契约无 timeout/rate/batch 位（:63-76） | 无改动 |
| 17 | GAP-0019-6 契约版本 | major，只有 abi 比较 | 成立 | RFC:181-189；webhook.yaml:51-60 event_version 先例 | 无改动 |
| 18 | GAP-0019-7 事务边界 | major，接缝两 RFC 各半句 | 成立 | RFC-0020:105、:648；medusa.md:44 MD-26 | 无改动 |
| 19 | GAP-0019-8 export 裁剪 | minor，静默无码与版本门控 | 成立 | RFC:245-247 无诊断；:255-256 与 0.5 冲突；import-export.yaml:72-73 放宽 | 已改行号 |
| 20 | GAP-0019-9 outputs 死字段 | major，有校验却零产物 | 部分成立 | 零产物属实（contract jet:30,41；golden:20）；但 RFC:315 的 CAP-020 只写 inputs，outputs 覆盖在 codes.go:487 | 已改论断 |
| 21 | GAP-0019-10 报告码语义 | major，三份口径 | 部分成立 | S5-B.md:36-39 确与 codes.go:472-489 不符；但 service.x6 manifest:30 只是 absent_codes 列表，不载语义 | 已改论断 |
| 22 | GAP-0019-11 类型漂移 | minor，两条检出路径 | 成立 | onceabi.go:33-53 比全签名；target.yaml:355-365 只比方法名与参数个数 | 无改动 |
| 23 | 抽样 §1 删除字段 | spec/05 与 BM-SPEC 的 examples 全删 | 部分成立 | examples 只在 BM-SPEC:188；spec/05 §2.2 无该字段 | 已改论断 |
| 24 | 抽样 §2-A 幂等 | 幂等只在 description（:67,74） | 部分成立 | :67 有「5 分钟内幂等」；:74 是 errors[].retryable，不支撑幂等 | 已改论断 |
| 25 | 抽样 §2-A outputs | 「必填仪式位」 | 不成立 | outputs 为 omitempty（internal/bir/types.go:71），无必填校验；示例仅占一行空数组 | 已改论断 |
| 26 | 抽样 §2-C export | 6 行可交付、registry 放宽 | 成立 | import-export.yaml:72-73；examples/crm/business.ir.yaml:81 用 created_at 绕过 | 已改行号 |
| 27 | 抽样 D2 行号 | 仪式位在 example:14,18 | 成立 | usable_in 在 :13、outputs 在 :17（引用块内下移一行） | 已改行号 |
| 28 | 抽样 abi golden | returns 恒为 array | 成立 | crm.once-abi.json:20；onceabi_crm_test.go:50 compareOnceAbiGolden 真比较 | 无改动 |

本节小结：成立 19 / 部分成立 8 / 不成立 1；verdict 保持 not-expressive，理由：纠正为行号、引文归属与「三套→两套」计数，async/idempotent/effects 缺失、CAP-PROJ-001 未注册、once 双语法三项 blocking 证据未被证伪。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
