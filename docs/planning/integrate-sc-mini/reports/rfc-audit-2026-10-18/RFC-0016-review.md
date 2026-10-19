---
audit: rfc-audit-2026-10-18
rfc: RFC-0016
title: "RFC-0016: Endpoint Identity Key in Pattern Composition"
status_in_index: accepted（台账「双源，待收口」，docs/rfcs/README.md:30,66）
verdict: pass-with-gaps
scores: {D1: 3, D2: 3, D3: 2, D4: 2, D5: 2, D6: 3}
blocking_gaps: [GAP-0016-1, GAP-0016-3]
corpus_checked: [corpus/systems/erpnext.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/odoo.md, corpus/systems/servicenow.md, corpus/systems/workday.md]
spec_checked: [spec/03-pattern-composition.md#§3.2, spec/03-pattern-composition.md#§4.2, spec/03-pattern-composition.md#§5.6, spec/05-actions-and-capabilities.md#§2.2, conformance/level-2/crud-search/expected/capability.ir.yaml]
cross_cutting_claims:
  - with: RFC-0020
    topic: endpoint 的 path/method 由谁声明、在哪层派生
    this_rfc_says: Pattern 在 CapIR 里声明 path，`(resource, path)` 为身份键（RFC-0016:23,259）
    other_says: 「`label`、`position`、`dialog`、`overlay`、`method`、`path` 全部不进 BIR」＋L4 由 kind 派生 method/path（RFC-0020:139,147-152）；`EndpointCap.Actions` 降为派生兼容字段（RFC-0020:160）
    kind: boundary-overlap
  - with: spec/05-actions-and-capabilities.md
    topic: HTTP endpoint 泄漏上游的边界口径
    this_rfc_says: path 一度被论证为「端点唯一可由调用方观测到的物理寻址符」（RFC-0016:207）
    other_says: 「`implementations` 绑定（Laravel 类、HTTP endpoint 等）MUST NOT 出现在 BIR 中」（spec/05:79）
    kind: terminology-drift
  - with: RFC-0019
    topic: export 端点是否参与 merge 身份格
    this_rfc_says: 全文只讨论 Pattern fragment 经 merge 分格，未提投影产物
    other_says: 「L4 不为 service 生成路由；export 路由由 import-export 投影生成」（RFC-0019:276）
    kind: boundary-overlap
  - with: RFC-0013
    topic: 多 endpoint 下动作词表（actionVocabulary / PAT-003）
    this_rfc_says: 多 endpoint 使 `actionVocabulary` 变大，需确认不掩盖 PAT-003（RFC-0016:467）
    other_says: 动作名 MUST 在宿主 lifecycle 词汇表可解析，否则 PAT-003（RFC-0013:178）
    kind: boundary-overlap
  - with: spec/03-pattern-composition.md
    topic: Endpoint identity key 规范正文
    this_rfc_says: RFC §5.1/§5.4 保留完整规范文本与诊断示例（RFC-0016:248-271,324-335）
    other_says: spec/03 §3.2 表格行（:69）与说明段（:78-85）逐字吸收同一文本；§5.6 示例块（:316-322）逐字，引导句（:313-314）为 spec 自撰
    kind: duplicate-definition
owner_escalations:
  - 不推翻裁定，只提风险：已 accepted 的 `(resource, path)` 键在 RFC 内对 path 存在「物理寻址符」（:207）与「目标无关逻辑路径」（:532,565）两种读法，两者对 `invoices` vs `/invoices` 判定相反（RFC 起草期 F2 实测 :609,617-619；HEAD 两 Pattern 已同为裸 path，该分歧暂不再现）；收口时以哪种读法为准 MUST 由 owner 定，非审查者自决。
  - 不推翻裁定，只提风险：§4.2 `resource` MUST＝宿主 Entity 使嵌套子资源端点只能把父段写进 `path`（`attachment` 已如此实现：`internal/pattern/attachment.go:89-118`）；该父段无字段/规则锚定，父路径改名即静默漂移。RFC :651 提议的「受控子资源名」放宽属「新语义、需 Kernel 决策」，需 owner 排期。
  - 双源收口时机：批次 1+2 已实施（:5,11），但 RFC 状态仍为 `accepted` 而非 `implemented`；spec/08 §4.2 的收口 MUST 以 `implemented` 为触发条件（spec/08:96-99），故 README:66 仍挂「双源，待收口」与流程现状一致，待 owner 决定是否升 `implemented` 并收口。另 RFC 内 §5 前言（:245）与 §12（:662）仍自称 draft，与文件头 accepted（:5）直接矛盾，需 owner 授权清理。
evidence_confidence: high
verified: {by: verify-g9, at: "2026-10-18", baseline: "4fbfcf5", claims_checked: 32, corrected: 21, verdict_changed: false}
---

# RFC-0016 审查 · Endpoint Identity Key

## 1. 一句话结论

「把 path 纳入身份键」这一合并代数修复本身成立且已落地（回查 `internal/pattern/merge.go:67` 的 `key := Resource + "|" + Path` 与 RFC §5 一致），`crud × search` 在 CapIR 层可用（渲染层仍受 RFC §9 F1 的 6 个 action 未注册阻断）；但身份键的第二分量 `path` 的**本体地位没有收口**——RFC 同时把它论证为「物理寻址符」（:207，HTTP 词法）与「目标无关逻辑路径」（:532,565），两种读法对同一路径拼写出相反判定（F2 为 RFC 起草期实测 :609,617-619；HEAD 已不现：`crud.go:150` 与 `search.go:139` 同为裸 path，golden 仅 2 条 endpoint），且嵌套子资源（F5）只能手写父段 path 而无锚定、非 HTTP 目标（GraphQL/RPC/Table API）在当前键下仍无 path 可填；投产卡在键的锚定层，不卡键的字段组合。

## 2. 常用需求走一遍

**场景 A：同一实体多端点族共存（Invoice = crud + search）**——本 RFC 的正题。

```yaml
# BIR（示意）
entities:
  - name: Invoice
    patterns: [crud, search]
```

顺畅。落点回查：`conformance/level-2/crud-search/expected/capability.ir.yaml:12-32` 两条 endpoint（`invoices` / `invoices/search`）正确分格，检查名 `level2.endpoint_identity_key`（RFC :706）。该 golden 只有 2 条——crud 与 search 的 list 端点已同格，RFC 起草期 F2 的第 3 条 `/invoices` 在 HEAD 不复现。§4.1 三情形互斥穷尽论证（:197-201）成立。

**场景 B：自定义动作端点（发票作废 `POST /invoices/{id}/void`、审批独立端点）**

approval 给现有端点加 `approve` 动作有默认路径（spec/03:75-76）。但**独立寻址的成员动作端点**没有可依据的写法：path 里的参数段在 RFC、spec/03、registry 任何一层都无词法定义；仓内 CapIR 侧 Page 用 `:id`（`conformance/level-2/crud-search/expected/capability.ir.yaml:67` 的 `/invoices/:id/edit`，spec/03-pattern-composition.md:259 同形 `/quotes/:id/edit`），而 RFC-0020 §4.3 的 L4 派生路径用 `{id}`（RFC-0020:150）——两层各写一套、均无语法。键只保证「字符串不同即不同端点」，无法阻止 `invoices/void` 与 `invoices/{id}/void` 这类语义撞车各自成格（见 GAP-0016-4/5）。**半顺：共存可，寻址语法缺。**

**场景 C：嵌套子资源（订单→行项，`/orders/{id}/lines`）**

能拼出来，但只能手写父段。`attachment` 在 RFC 起草期曾把 `resource` 写成伪资源名，触发 `PAT-INV-001`（RFC :97-101 自述）；HEAD 已改为宿主 Entity + 子路径（`internal/pattern/attachment.go:89-118`），`crud + attachment` 可编译（`go test ./internal/compile -run TestCapabilitiesProbeCapIRProjection` 绿，testdata 含 crud + attachment）。子实体 Lines 名义上可用 `path: orders/{id}/lines` 拼出来，但该字符串里的父段 `orders` 无任何字段/规则锚定，父改名即静默漂移。→ **不顺（样板＋无锚定），GAP-0016-2（major）。**

## 3. 个性化需求走一遍

**机制 1：ServiceNow Table API——全部资源共享一条路由模板。**
SN-01（corpus/systems/servicenow.md:11）只说每张表「均可经 REST 查询」；其通用形态是平台级 `/api/now/table/{tableName}`（ServiceNow Table API 的公开形态，语料未收录该路由模板）——所有资源同一 path 模板，资源名进的是路径参数而不是路径段。当前键下 Pattern 必须为每个资源伪造专属 path（把 ServiceNow 词法写进 CapIR），或接受「两条 endpoint 在同一模板目标上根本不是两条路由」的失真。RFC 给的正确落点是 target 词汇表映射（§8.6 :539-551），但该节归属 S3b **未实施**，今天无扩展点可用。→ 落点存在（target.yaml 方向）但未落地。

**机制 2：Saleor GraphQL / Workday RaaS——无 path 的调用面。**
saleor.md:3 自述「声明式 GraphQL API」；workday.md:11（WD-01）对象统一按「对象图寻址」（Report Writer／集成／表达式），语料未记传输形态，其公开集成面是 SOAP/RAAS，无 HTTP 路径概念。RFC §4.1 第 1 条把键的第二分量论证为「端点唯一可由调用方观测到的物理寻址符」（:207-209）——该论证只在 HTTP 目标成立。对 GraphQL 目标，`path` 只能被发明成伪字符串（等同 RFC §2.3 记录为缺陷的 attachment 伪资源名手法 :93-104）。`Style` 是自由字符串（`internal/capir/types.go:816`），`rpc` 仅见于测试 fixture（`registry_merge_test.go:184`），规范未登记闭集；即便取 rpc，身份键仍要求 path，形同虚设。→ **无法用现有扩展点表达，GAP-0016-3（blocking）。**

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（证据） | 收敛方向（数据/词汇表优先） | 影响文件 |
|---|---|---|---|---|---|
| GAP-0016-1 | blocking | 同一 list 端点被两个 Pattern 以 `invoices` 与 `/invoices` 两种拼写声明 | 「物理寻址符」读法下两条各自成格→重复路由（RFC 起草期 F2 实测 :609,617-619；HEAD 的 `crud.go:150` 与 `search.go:139` 均已为裸 path，暂未触发，但 spec 无条款禁止 `/invoices`）；「逻辑路径」读法下应同格。规范对拼写归一无 MUST：spec/03:78-85 只有键定义，无规范化形态条款；RFC :565-569 写了要求但停留在 RFC 未入 spec。任一新 Pattern 写出带斜杠即复现二义 | 把「CapIR path MUST 为无前导斜杠的逻辑段序列」写入 spec/03 §3.2（一份定义收口），归一属数据/词汇层，禁止在 merge 里加 if | spec/03-pattern-composition.md §3.2；RFC-0016 §5/§8.6 |
| GAP-0016-2 | major | 订单→行项、发票附件等嵌套子资源端点 | RFC :99-101 的 PAT-INV-001 是起草期伪资源名的历史实测；HEAD 的 `attachment` 已改为宿主 Entity + 子路径（`internal/pattern/attachment.go:89-118`），`crud + attachment` 可编译（`TestCapabilitiesProbeCapIRProjection` 绿，testdata 含 crud + attachment）。剩余问题：子资源父段（如 `orders`）是自由字符串、无字段/规则锚定，父路径改名即静默漂移；§11（:651）受控子资源名放宽仍需 Kernel 决策 | 在 spec/03 为子资源路径段登记锚定规则与确定诊断（当前父段无校验）；决策方向＝受控子资源名闭集（词汇表），非改键 | spec/03 §3.2/§4.2；patterns/registry/attachment.yaml |
| GAP-0016-3 | blocking | 同一 BIR 投影到 GraphQL（Saleor）/ SOAP（Workday）/ 通用表路由（ServiceNow）目标 | 身份键第二分量被论证为 HTTP 物理寻址（:207-209），非 HTTP 协议无 path 可观测；伪 path 即复刻 RFC §2.3 记录为缺陷的 attachment 手法 | 键的第二分量应抽象为「逻辑地址锚」（资源+动作族名），HTTP path 是其在 rest 风格下的一种投影——属词汇表/键语义层演进，由 owner 结合 RFC-0020 的 kind→method/path 派生统一裁（见 escalation 1），非编译器分支 | spec/03 §3.2；RFC-0020 §4.3；S3b target.yaml |
| GAP-0016-4 | major | 成员动作端点 `POST /invoices/{id}/void` | 路径参数语法无处定义；CapIR Page 用 `:id`（`conformance/level-2/crud-search/expected/capability.ir.yaml:67`，spec/03-pattern-composition.md:259 同形），RFC-0020 §4.3 的 L4 派生路径用 `{id}`（RFC-0020:150）——两层各写一套、均无语法；`invoices/search` 与 `invoices/{id}` 在 target 路由上是否撞格无判定规则 | 在 spec/03 §3.2 或独立 spec 节定义 path 段的词法（集合段/成员段/动作段三分，示意），registry 词条化 | spec/03；spec/05 |
| GAP-0016-5 | major | 两个 Pattern 以不同 path 贡献语义同一的端点（如 lifecycle 发 `invoices/cancel`、approval 发 `invoices/{id}/cancel`） | 键是逐字符串分格，`p₁≠p₂→各自成格`（RFC :198），跨格无动作级唯一性检查；spec/03:166「每类 identity key 唯一」只约束格内 | 词汇表层加一条 validate 规则：同 action 名出现在多 endpoint MUST 报诊断码（新增码进 S2a 码表），属声明层校验非合并逻辑 | spec/03 §4.2；internal/diagnostic 码表 |
| GAP-0016-6 | major | 版本化（v1/v2 并存）与弃用标记、多租户路由前缀 | 全部无槽位；方向虽由 §8.6（:541-547）指给 target `route.prefix`，但 S3b 未实施。RFC :597-600 登记的 `/api/` 硬编码已挪出 Pattern（`grep -rn "/api/" internal/pattern` 0 命中），但 API/Menu/Page 仍以 `"/"+path` 拼装前导斜杠（`crud.go:137,157,161`）——上游仍含 HTTP 形态词法 | 批次 3 落地即消解大部分；弃用/版本属投影层，建议入 S3b 词汇表范围声明，不在本 RFC 重开 | S3b target.yaml；templates/laravel/overlays |
| GAP-0016-7 | major | 一份定义：同一 MUST 存在两份现行文本 | 见下方重复定义核查表；台账自认「双源，待收口」（README:66）；RFC :245,662 仍自称 draft，与 :5 accepted 矛盾；§5.1 的「现文本」（:253）仍是改前旧行，而 spec/03:69 已是新行 | 按 spec/08 §4.2（触发条件为 `implemented`）：先由 owner 决定是否升 `implemented`，再把 RFC §5 改为指向 spec 的指针＋差异记录，仅保留决策史 | RFC-0016 §5/§12；spec/03 |

**重复定义核查表（RFC §5 ↔ spec/03 §3.2）**

| # | 条目 | RFC 位置 | spec 位置 | 关系 |
|---|---|---|---|---|
| R1 | Endpoint 身份键表行（`(resource, path)` / 冲突面 `style、parameter`） | :259 | spec/03:69 | 逐字重复 |
| R2 | 表下说明段（二元组判定、path 移出 shape 面、`resource` 仍＝宿主、正交维度） | :264-271 | spec/03:78-85 | 逐字重复 |
| R3 | 诊断键拼写惯例 `endpoints[Invoice\|invoices]` | :271 | spec/03:84-85 | 逐字重复 |
| R4 | §5.6 冲突诊断格式示例（PAT-CONFLICT-001 五行块） | :326-332 | spec/03:316-322 | 逐字重复 |
| R5 | §4.2 不变量「Endpoint resource 等于宿主 Entity」的保留声明 | :286-295,300 | spec/03:162 | spec 有正文，RFC 重复陈述＋论证 |
| R6 | 形状冲突条件（style/parameter 不同→PAT-CONFLICT-001） | :32-33（§1 表）,190 | spec/03:69,146-151 | 同语义三处表述（RFC §1 表、§4.1 公式、spec 表） |
| R7 | §2 Terms「identity key 可多字段」 | :282-284 | spec/03:34-35 | RFC 复述 spec 并声明无需改（低风险，但保留原文即第二份解释） |

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：

- **RFC-0020**：双方对 path 的所有权口径不同——本 RFC 让 Pattern 在 CapIR 声明 path 作身份锚（RFC-0016:23），RFC-0020 让 L4 由 kind 派生 method/path 且声明 method/path 不进 BIR（RFC-0020:139,147-152）、`EndpointCap.Actions` 降为派生字段（RFC-0020:160）。统一端点 sync 半边落地后，身份键第二分量是「声明的路径」还是「派生的路径」成为真问题（对应 GAP-0016-1/3）。
- **RFC-0019**：export 端点由投影生成、不经 Pattern merge（RFC-0019:276；RFC-0020:45 F8 `GET {path}/export`），该路径与本键的分格规则如何互认（同一实体 pattern 端点与投影端点撞名）两边均无文字。
- **RFC-0013**：多 endpoint 使 actionVocabulary 变宽（RFC-0016:467 自列为回归点），与 RFC-0013:178 的动作名 lifecycle 词汇表解析（PAT-003）交界未写。
- **spec/05:79**：BIR 禁 HTTP endpoint 泄漏——本 RFC 作用在 CapIR 层不直接抵触，但「物理寻址符」论证（RFC-0016:207）与该条的「业务上游不认路由」精神存在口径差，记录于 front matter。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g9 · 基线提交 4fbfcf5 · 复核条目 32（front matter 8 / 缺口 7 / 重复定义 3 组（R1–R7）/ 抽样 14）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | C1 RFC-0020 path 所有权 | boundary-overlap | 成立 | RFC-0016:23,259；RFC-0020:139,147-152,160 原文一致 | 无改动 |
| 2 | C2 spec/05:79 BIR 禁实现绑定 | terminology-drift | 成立 | spec/05:79 原文含「`implementations` 绑定（Laravel 类、HTTP endpoint 等）MUST NOT 出现在 BIR 中」 | 无改动 |
| 3 | C3 本 RFC 未提投影产物 | boundary-overlap | 成立 | RFC-0016 全文 `投影\|export\|Export` Grep 0 命中，直读亦无 | 无改动 |
| 4 | C4 RFC-0013 PAT-003 交界 | boundary-overlap | 成立 | RFC-0016:467；RFC-0013:178 原文如述 | 无改动 |
| 5 | C5 spec/03 逐字吸收 | 已逐字吸收 | 部分成立 | spec/03:69 与 RFC:259、spec:78-85 与 RFC:264-271 逐字同；spec §5.6 仅示例块 :316-322 逐字，引导句 :313-314 为 spec 自撰 | 已改论断 |
| 6 | E1 path 两种读法 | 成立 | 成立 | RFC:207「物理寻址符」；RFC:532「目标无关的**逻辑路径**」；RFC:565「规范化逻辑路径」——三处原文均如述 | 已改措辞（F2 后果限起草期） |
| 7 | E2 子资源只能伪资源名 | 成立（blocking 前提） | 部分成立 | `internal/pattern/attachment.go:89-118` 已改宿主 Entity＋子路径；`go test ./internal/compile -run TestCapabilitiesProbeCapIRProjection` 绿（testdata 含 crud＋attachment） | 已改论断 |
| 8 | E3 双源收口时机 | 按 spec/08 §4.2 应改指 spec | 部分成立 | spec/08:96-99 收口 MUST 的触发条件是 `implemented`；RFC:5 仍 `accepted` | 已改论断 |
| 9 | GAP-1 拼写归一 | blocking | 部分成立 | spec/03:78-85 无规范化条款（`斜杠\|规范化` grep 0 命中）；RFC:565-569 有要求；HEAD 两 Pattern 已同为裸 path | 保留 blocking，改证据 |
| 10 | GAP-2 嵌套子资源 | blocking | 部分成立 | 见 #7；剩余症结是父段无锚定，非「无法表达」 | 已降 major |
| 11 | GAP-3 非 HTTP 目标 | blocking | 成立 | RFC:207-209 的论证只在 HTTP 成立；`Style` 为自由字符串（`internal/capir/types.go:816`），身份键仍强制 path | 保留 blocking，改措辞 |
| 12 | GAP-4 路径参数语法 | major | 部分成立 | `:id` 见 golden:67 与 spec/03:259；`{id}` 见 RFC-0020:150，属 L4 派生层——是两层各一套，非同层并存 | 保留 major，改措辞 |
| 13 | GAP-5 跨格动作唯一性 | major | 成立 | RFC:198 `p₁≠p₂→各自成格`；spec/03:166 只要求格内唯一 | 无改动 |
| 14 | GAP-6 版本/多租户无槽位 | major | 部分成立 | `grep -rn "/api/" internal/pattern` 0 命中（已挪出）；`"/"+path` 仍在 `crud.go:137,157,161` | 已改证据 |
| 15 | GAP-7 双源 | major | 成立 | README:66；RFC:245,662 vs :5；RFC:253 旧行 vs spec/03:69 新行 | 已补证据 |
| 16 | R1–R3 表格行/说明段/诊断键 | 逐字重复 | 成立 | 三组逐字比对一致（RFC:259／:264-271／:271 ↔ spec:69／:78-85） | 无改动 |
| 17 | R4 诊断格式块行号 | 逐字重复 | 部分成立 | RFC 围栏块实为 :326-332（:326 为开围栏），原写 :327-332 少一行 | 已改行号 |
| 18 | R5–R7 不变量/Terms | 重复/复述 | 成立 | spec/03:162、:34-35；RFC:286-295,300、:282-284 | 无改动 |
| 19 | verdict | pass-with-gaps | 成立 | GAP-2 降级后仍余 GAP-1/3 两条 blocking，结论方向不变 | 保持 |
| 20 | scores D1–D6 | 3/3/2/2/2/3 | 成立 | 无证据矛盾：D3 受 target 词表未落地、D5 受非 HTTP 目标无 path 约束 | 无改动 |
| 21 | 核心三处 :207／:532／:565 | 两种读法判定相反 | 成立 | 逐行原文：:207 物理寻址符；:532 portable／逻辑路径；:565 规范化逻辑路径 | 无改动 |
| 22 | golden 落点与 Page facet | :12-31；:67 | 部分成立 | 第二条 endpoint 止于 :32（`run_saved_view`），实为 :12-32；:67 确为 `/invoices/:id/edit` | 已改行号 |
| 23 | GAP-2 的「实测 PAT-INV-001」 | 实测 | 不成立 | HEAD 无此行为；探针测试绿；RFC:97 自述无命令/测试名 | 已改论断 |
| 24 | F2 现行性 | 两拼写并存→重复路由 | 不成立 | `crud.go:150` 与 `search.go:88,139` 均裸 path；`TestLevel2CumulativeSuite` 绿，golden 仅 2 条 endpoint | 已改论断 |
| 25 | SN-01 路由模板归属 | 语料给出 `/api/now/table/{tableName}` | 部分成立 | servicenow.md:11 仅「均可经 REST 查询」，全文无该模板 | 已改归属 |
| 26 | Workday SOAP | 语料称 SOAP/集成 | 部分成立 | workday.md:11 只记「对象图寻址」；`SOAP` 在该文件 Grep 0 命中 | 已改归属 |
| 27 | `style` 闭集含 rpc | 闭集 | 不成立 | `internal/capir/types.go:816` 为 `Style string`；`rpc` 仅 `registry_merge_test.go:184` | 已改论断 |
| 28 | merge.go:67 与 RFC §5 一致 | 实测 | 成立 | `internal/pattern/merge.go:67` `key := incoming.Resource + "\|" + incoming.Path` | 已改「实测」为回查 |
| 29 | crud × search 可用 | 可用 | 部分成立 | CapIR 层可；`search_list` 等 6 action 未在 `templates/laravel/overlays/registry.yaml:87-93` 注册 | 已加限定 |
| 30 | RFC-0020:45 export | `GET {path}/export` | 成立 | RFC-0020:45 原文含该串 | 无改动 |
| 31 | GAP-5 影响文件路径 | internal/diag | 不成立 | 实际为 `internal/diagnostic/codes.go`（PAT-INV-001:132、PAT-CONFLICT-001:129） | 已改路径 |
| 32 | front matter 可解析 | 可汇总 | 不成立 | `title` 含 `: ` 致 `Psych::SyntaxError`（第 3 行） | 已加引号，ruby 复验通过 |

本节小结：成立 15 / 部分成立 12 / 不成立 5；verdict 保持 pass-with-gaps（GAP-2 由 blocking 降为 major，仍余 GAP-1/3 两条 blocking，结论方向不变）。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
