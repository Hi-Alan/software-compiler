# 06 — Processing and Diagnostics

> **Status:** Normative  
> **Version:** 0.3.0-rc.1

---

## 1. Purpose

本章规定 Business Model 的抽象处理阶段、Pass 分类、确定性要求与诊断聚合规则。规范不要求特定实现语言或 Pass 数量，但 MUST 支持等价的语义行为。

编译管线上下文：[theory/BCT.md §2.2](../theory/BCT.md)。MVP 实现：[docs/mvp/ir-mvp.md](../docs/mvp/ir-mvp.md)。

---

## 2. Processing Phases

### 2.1 规范内处理（BM Spec 范围）

以下阶段在 Validate 输出之前 MUST 可等价实现：

```mermaid
flowchart TD
    IN["Input"]
    N["Normalize"]
    E["Expand"]
    V["Validate"]
    OUT["Well-formed BIR + Diagnostics"]

    IN --> N --> E --> V --> OUT
```

| 阶段 | Pass 类型 | 职责 |
|------|----------|------|
| **Normalize** | Normalize | 补全缺省、统一形态；MUST NOT 改变已显式指定的语义 |
| **Expand** | Expand | Pattern 展开为 IR 构造；MUST 确定性 |
| **Validate** | Validate | 良构性 + 不变量；产出 Diagnostics |

### 2.2 规范外处理（BCT 范围，informative）

| 阶段 | 职责 | 规范引用 |
|------|------|---------|
| **Lower** | BIR → Target IR（Backend + Frontend 初稿） | BCT §2 |
| **Presentation Lower** | Presentation Spec + BIR 符号表 → overlay Frontend Target IR | [PRESENTATION.md](../theory/PRESENTATION.md) §3 |
| **Render** | Target IR → Code | BCT §2.4 |

Lower / Render 的输入 MUST 是通过 Validate 的 BIR（或有明确 documented 的 warning 容忍策略）。Presentation Lower 的输入另须为通过校验的 Presentation Spec（若存在）；PS 作者面契约见 [spec/11](11-presentation-authoring.md)（X6 扩展），**不在** Level 1/2 Profile 的符合性范围内。参考实现接线状态见 [appendix-b X6](appendix-b-open-decisions.md#7-x6--presentation-spec-接线与-conformance)。

---

## 3. Pass 纪律

| 规则 | 级别 |
|------|------|
| 每个 Pass MUST 单一职责 | MUST |
| Pass 之间 MUST 仅通过 IR 通信，禁止旁路全局可变状态 | MUST |
| Pass MUST 可独立启用/禁用（用于调试） | SHOULD |
| Expand Pass MUST 可重复执行且结果等价（幂等） | MUST |
| AI 驱动的 Pass（若有）输出 MUST 经确定性 Validate | MUST — 见 AAC |

Pass 类型形式化：[theory/BCT.md §2.2](../theory/BCT.md)。

---

## 4. Determinism

**Normative requirement：**

> 对同一输入 BIR、同一 BM Spec 版本、同一 PatternRegistry 与 CapabilityRegistry 快照，`Normalize → Expand → Validate` 的输出 MUST 确定性等价。

「确定性等价」定义：

1. 输出 BIR 的语义内容相同（序列化顺序 MAY 不同，但 canonical 序列化 MUST 一致——canonical 格式 **Unspecified in this version**）；
2. Diagnostics 集合相同（同一 `code` + `severity` + location 语义；**conformance golden MAY 要求稳定顺序**以实现确定性回归，这不与「语义相等为集合」矛盾）。

**Informative note：** 参考实现使用 golden file 回归（[testdata/crm/](../testdata/crm/)）。

---

## 5. Diagnostics

### 5.1 格式

诊断 MUST 符合 [00-conventions.md §6](00-conventions.md)。

### 5.2 聚合规则

| 规则 | 级别 |
|------|------|
| 存在 `severity: error` 时，编译 MUST NOT 产出声称 valid 的 BIR | MUST |
| `warning` 存在时，编译 MAY 继续；实现 MUST 在文档中声明行为 | MUST |
| 同一 location 上多条 diagnostic SHOULD 合并展示 | SHOULD |

### 5.3 诊断码命名空间

**命名空间是闭集。** 本节是命名空间集合、子段词表与状态语义的唯一规范来源。逐码登记
（`code` / `severity` / `meaning` / `status`）由实现以机器可读码表承载，并经机器产物
（参考实现：`scc codes`）输出。机器码表是本节的**执行产物**，不是本节的替代：任何码位
MUST 同时满足本节与机器码表的登记。

#### 5.3.1 族登记表

`PRES`、`PRES-PROJ`、`WIRE`、`I18N` 的命名空间授权**以本表为准**（`WIRE` 另见
ADR-0001 §15.1，`I18N` 另见 RFC-0007 §11.9）。`CAP` 与 `ACT` 的分工：
`CAP-*` 承载结构、声明、服务与导出校验；`ACT-*` 只承载 Action Contract 合并冲突
（D-code-3，RFC-0020 §10）。

| 前缀 | 子段词表 | 语义归属 | active | reserved |
|------|----------|----------|--------|----------|
| `KERN` | `REL` | [02-kernel.md](02-kernel.md) | 20 | 4 |
| `EXPR` | `TYPE`、`REF`、`PROJ` | [04-expressions.md](04-expressions.md) | 4 | — |
| `PAT` | `CRUD`、`ATT`、`ATTC`、`CONFLICT`、`DEPTH`、`DG`、`INV`、`PERM`、`RPT`、`SRCH`、`VAL`、`WB` | [03-patterns.md](03-patterns.md) | 61 | 12 |
| `CAP` | — | [05-actions-and-capabilities.md](05-actions-and-capabilities.md) | 21 | 3 |
| `ACT` | — | [05-actions-and-capabilities.md](05-actions-and-capabilities.md) | 2 | — |
| `PROC` | — | 本章 §5.3.5 | 4 | 1 |
| `PRES` | — | [11-presentation-authoring.md §5](11-presentation-authoring.md)（X6 作者契约）；`PRES-030/058` 与 `PRES-032` 的 filter-bar 半边仍以 RFC-0025 §7.5 为准（未吸收）；`PRES-032` 的 filter-linkage 查询面半边归 11 §2.3（N4 见 11 §5），分析族 `PRES-033…069` 属 [12-analytics-track.md §7](12-analytics-track.md)；`PRES-PROJ` 除外 | 45 | 1 |
| `PRES-PROJ` | （`PRES` 的子段） | [09-data-projection.md §5](09-data-projection.md#5-diagnostics) | 5 | 3 |
| `WIRE` | — | [09-data-projection.md §5](09-data-projection.md#5-diagnostics)（`WIRE-007`）；`WIRE-001` 的 Condition 以机器码表为准，规范义务见 `spec/09` §4.8 | 2 | 1 |
| `I18N` | — | RFC-0007 §11.9 | 11 | 2 |

表中计数是本版快照。D6 的机器产物是逐码事实源；计数差异 MUST 视为本节勘误项，不得据以
推断码位新增或删除。

**reserved 码位**（不得依赖）：

| 前缀 | 码位 |
|------|------|
| `KERN` | `KERN-REL-003/004/007/008` |
| `PAT` | `PAT-ATTC-001`…`004`、`PAT-DEPTH-001`、`PAT-RPT-006`、`PAT-RPT-016`、`PAT-SRCH-002`、`PAT-VAL-002`…`004`、`PAT-WB-005` |
| `PRES` | `PRES-040` |
| `PRES-PROJ` | `PRES-PROJ-005/006/007` |
| `CAP` | `CAP-008/009/010` |
| `PROC` | `PROC-003` |
| `WIRE` | `WIRE-014` |
| `I18N` | `I18N-001/007` |

Pattern Expand 已提供 warning 通道（§5.3.4）；可编译期判定的 PAT warning 码 MAY 为
`active` 并 MUST 经该通道发布。仍登记为 `reserved` 的 PAT warning 码 MUST 在码表注明
原因（运行期条件、target 侧检查，或拼写待收敛）。

#### 5.3.2 状态与抛出点

`status` 只有两种取值：`active` 表示实现**可以**抛出该码；`reserved` 表示号位与 Condition
已固定、实现**不**抛出。

| # | 义务 | 级别 |
|---|------|------|
| D1 | 机器码表 MUST 为每个码登记 `namespace`、`severity`、`meaning`、`status` 四元组；缺一 MUST 判为码表错误 | MUST |
| D2 | 每个 `active` 码 MUST 存在至少一个可定位的抛出点，且该抛出点 MUST 经结构化诊断载体（§5.1）发布 | MUST |
| D3 | `reserved` 码 MUST NOT 被抛出；MUST NOT 成为任何 Conformance Level 的符合性要求 | MUST |
| D4 | D2 与 D3 SHOULD 由**双向机器闸门**校验：扫描非测试源，`active` ⇒ 至少一个站点，`reserved` ⇒ 零站点 | SHOULD |
| D5 | 状态翻转 MUST NOT 改变码位与 Condition；`active` → `reserved` MUST 在码表注明原因（条件被构造消除、发布通道缺失，或拼写待收敛） | MUST |
| D6 | 机器产物（如 `scc codes`）MUST 覆盖机器码表全集、逐码标出 `status`，MUST NOT 按命名空间白名单过滤 | MUST |
| D7 | 每个码的 Condition MUST 有一个规范落点（归属章节、pattern registry 的 `diagnostics:` 块，或 §5.3.1 指定的族文档），且 MUST 可从「语义归属」列定位；多处陈述并存时 MUST NOT 语义冲突，冲突 MUST 以归属章节为准 | MUST |

**Informative（闸门现状）：** D6 由 `TestCodeTableListsEveryRegisteredCode`
守护：`CodeTable()` 的数据行与 `AllCodes()` 逐码对齐，覆盖 `I18N` 等全部命名空间并逐行
标出 `status`。参考实现另有字面量登记闸门
（`TestEveryCodeLiteralIsRegistered` / `TestNoSpecClauseIsRegistered`）以及
`PAT`、`KERN`、`PROC`、`EXPR`、`CAP`、`ACT`、`I18N`、`WIRE` 与 `PRES`（全族，含
`PRES-PROJ-*`）的双向状态闸门（§5.3.4.1）——即上述码族均已双向。`PRES` 分析码另有
mapping-table lockstep（`analysis_codes_test.go`）。闸门缺位不放宽 D2/D3 的规范效力。

#### 5.3.3 号位与拼写纪律

| # | 规则 | 级别 |
|---|------|------|
| N1 | 码形 MUST 为 `<NAMESPACE>[-<SUBSEGMENT>…]-<NNN>`；子段 MUST 取自 §5.3.1 词表，未列子段 MUST 判为码表错误 | MUST |
| N2 | `<NNN>` MUST 三位零填充，同一子段内 MUST 单调分配 | MUST |
| N3 | 已分配号位 MUST NOT 重编号、回收或复用；条件被构造消除的号位 MUST 保持 `reserved` 并保留原含义 | MUST |
| N4 | 一个码 MUST 对应一个可判定的 Condition；一个码承载多个 Condition MUST 在本节或归属章节显式许可，并说明作者如何区分（先例：`PRES-073` 的三态合用一号） | MUST |
| N5 | severity MUST NOT 编入码位；`WARN` 只是 warning 级码的历史中缀位置，带该中缀的码 MUST 为 `warning`，MUST NOT 新增该中缀 | MUST |
| N6 | 新增命名空间或子段 MUST 走 RFC 并回写 §5.3.1；未回写者 MUST NOT 进入机器码表 | MUST |
| N7 | 每个码族的 Condition 表 SHOULD 只保留一份；多份并存时（本节、归属章节、Level Profile）MUST NOT 语义冲突，冲突 MUST 以归属章节为准并限期收口 | SHOULD / MUST |

#### 5.3.4 严重级与发布通道

| # | 规则 | 级别 |
|---|------|------|
| S1 | 某个 Condition 只能以 `warning` 表达（合法声明、不使产物失效），而该 Pass 没有 warning 通道时，该码 MUST 登记为 `reserved` | MUST |
| S2 | 实现 MUST NOT 把合法声明报成 `error`，以替代缺失的 warning 通道 | MUST |
| S3 | Pass 管线 SHOULD 提供 warning 通道；通道落地前，相关 warning 码 MUST 保持 `reserved` | SHOULD / MUST |
| S4 | 诊断 MUST 经结构化载体发布（§5.1）；MUST NOT 新增依赖 message 文本中码形 token 的发布路径 | MUST |
| S5 | 已存在的文本通道 SHOULD 逐条收敛为结构化诊断 | SHOULD |
| S6 | `info` 级诊断 MUST NOT 使编译失败；`info` 级能否作为符合性证据，MUST 由断言条款逐条声明（本版未指定） | MUST |

`info` 级只用于「已接受但不生效」的通知（如 `PRES-070`）与投影降级；`error` 级 MUST NOT
用于合法声明。

#### 5.3.4.1 severity × 符合性

本节细化 §5.2 的聚合规则；severity 的符合性判据只有这一处，不另设 Profile 级开关。

| # | 规则 | 级别 |
|---|------|------|
| S7 | 存在 `severity: error` 时，compile 与 check MUST 以失败结束 | MUST |
| S8 | `severity: warning` 单独存在时 MUST NOT 使 compile 或 check 失败 | MUST |
| S9 | warning 与 error 并存时，失败 MUST 归因于 error；warning MUST NOT 升级为 error，也 MUST NOT 被静默丢弃 | MUST |

判定只依据诊断的 `severity` 字段，MUST NOT 依据码形、message 文本或进程退出码反推级别。
参考实现中 [`compile.Check`](../internal/compile/compile.go) 将 error 经 `diagnostic.Error` 返回，
并将 Expand 的 warning 并入 `CheckResult.Diagnostics` 后继续；该接线与 S7–S9 一致（informative）。

**闸门示例（informative，SHOULD）：** PAT、KERN、PROC、EXPR、CAP、ACT、I18N、WIRE 与
PRES（全族，含 `PRES-PROJ-*`）已有「`active` ⇒ 至少一个抛出点、`reserved`
⇒ 零抛出点」的双向机器闸门，见 [`internal/diagnostic/status_consumer_test.go`](../internal/diagnostic/status_consumer_test.go)；
PRES 分析码另有 mapping-table lockstep，见 [`internal/diagnostic/analysis_codes_test.go`](../internal/diagnostic/analysis_codes_test.go)。
新增码族 SHOULD 按同一形状补闸门；闸门缺位不放宽 S7–S9（见 §5.3.2 D4）。

#### 5.3.5 PROC 码表

| Code | Severity | Condition |
|------|----------|-----------|
| `PROC-001` | error | 输入 IR 版本不受支持 |
| `PROC-002` | error | Pass 管线配置无效 |
| `PROC-003` | warning | Normalize 补全了缺省值（informative；**reserved**，Normalize 尚未申报） |
| `PROC-004` | error | 输入序列化非法、包含未知字段或多个 YAML document |
| `PROC-005` | error | 必需的输入文件缺失或不可读 |

> **2026-10-19 实现波次 2：** `PROC-003` 已改 `reserved`（无 Normalize 申报路径）；若未来申报补全再 flip active。

#### 5.3.6 非诊断码形

下列形式形似诊断码，但**不是**命名空间成员，MUST NOT 进入机器码表：

| 形式 | 性质 | 出处 |
|------|------|------|
| `L1-*`、`L2-*`、`PROC-TRACE-*` | BM Spec 条款号（requirement ID），不是诊断 | Level Profile；本章 §7.1 |
| `CONF-*` | conformance runner 的结果码：Condition 由 [07-conformance.md §7](07-conformance.md) 定义，以 runner 退出消息发布，不按 §5.1 的结构化诊断字段承载 | [07-conformance.md §7](07-conformance.md) |
| `DEPR-*` | 弃用建议的占位记号，未分配码位；登记前 MUST NOT 被实现引用 | [08-versioning-and-evolution.md §5](08-versioning-and-evolution.md) |

条款号与诊断码 MUST 用不同的首段：条款号以 Level 前缀或章名开头，诊断码以 §5.3.1 的
命名空间开头。

---

## 6. Examples

**Example（Informative）— MVP 管线：**

```
Business IR (YAML)
  → NormalizePass
  → RelationPass
  → ExpandPass            # Pattern Registry → Capability IR（参考实现已实现 crud）
  → LowerToTargetPass     # BIR + Enrichment + Capability IR → Target IR
  → Renderer
```

参考实现（MVP）已提供独立 Expand Pass（[`internal/pass/expand.go`](../internal/pass/expand.go)）与 Capability IR（[`internal/capir/`](../internal/capir/)）；Level 1 conformance golden 仍仲裁 Lower 投影（Target IR），Expand 输出 golden 见 [`testdata/crm/capability.ir.yaml`](../testdata/crm/capability.ir.yaml)。

**Level 1 要求：** 实现 MUST 提供与 `Normalize → Validate → Expand` 等价的阶段，
并通过 [Level 1 Profile](level-1-profile.md) 的 diagnostics、Capability IR golden 与
确定性门槛。实现内部函数边界可以不同，但不得省略任何可观察语义。

---

## 7. Conformance

### 7.1 Traceability and provenance（条款号 `PROC-TRACE-001`）

> **Informative：** `PROC-TRACE-001` 是本节的**条款号**（requirement ID），不是诊断码。
> 它不属于 §5.3.1 的命名空间，按 §5.3.6 的非诊断码形排除规则 MUST NOT 进入机器码表。

**Observable traceability** for Level 1 and Level 2 MUST be established on
**Capability IR and diagnostics** (and any side structures the implementation
documents), not by embedding source references inside every v2 Target IR node.
Target IR MAY omit inline provenance; claiming conformance MUST NOT require
non-empty source refs on each TIR table/column/endpoint when the reference
implementation stores trace on CapIR instead.

Diagnostics MUST carry a source reference whenever the originating Business IR
element is known. Missing diagnostic provenance when the origin is known is a
conformance failure. Appendix A indexes evidence; it MUST NOT contradict this
section.

> **R5（能力审计重裁）：** 废止「每个 TIR 节点 MUST 内嵌 source ref」的旧读法；side-car TIR trace 未立项前 MUST NOT 写成 MUST。

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Normalize + 良构诊断（Validate 等价） | MUST（可为内嵌，见上豁免） | MUST（独立或等价） | MUST |
| Expand（crud） | MUST（可等价分阶段） | MUST | MUST |
| 确定性 | MUST | MUST | MUST |
| 完整 Pattern Expand | — | **Unspecified** | **Unspecified** |
| Capability 加载与校验 | — | — | **Unspecified** |

---

## 8. Traceability

| 主题 | 链接 |
|------|------|
| Pass 架构 | [theory/BCT.md §2.2](../theory/BCT.md) |
| 确定性 / golden | [theory/BCT.md §3](../theory/BCT.md), testdata/crm/ |
| MVP 管线 | [docs/mvp/ir-mvp.md](../docs/mvp/ir-mvp.md) |
| 执行序反面教训 | SN-30, appendix-b G2 |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
