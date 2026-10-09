# RFC-0020 审阅裁决记录（2026-10-09）

- **审阅人**：owner
- **对象**：`docs/rfcs/RFC-0020-action-contract.md`（proposed）+ `reports/S5b-A.md` §5 待审问题 Q1–Q6
- **记录人**：team-lead
- **状态**：Q1–Q6 **全部已裁决**（Q5/Q6 于 2026-10-09 二裁：owner 指示「按建议执行」）。
  RFC-0020 已转 `accepted`，S5b-B 按报告 §6 六批切分派发。

---

## 1. 已裁决项（Q1–Q4）

| # | 问题 | owner 裁决（原文要点） | 落地 |
|---|---|---|---|
| Q1 | catalog（lookup 宿主）默认收敛 `[list]` | **不采纳收紧**——字典表需要支持后台维护 | RFC §5 已修订：catalog 默认 5 动词全开，收紧走显式子集声明；sentinel/display 列保护不变。**注意：本裁决推翻了任务书/00-decisions §7 的「catalog 实体只开 list」原文**，S5b-B 派发时须同步该处措辞 |
| Q2 | BIR 版本维持 0.2 不升 0.3 | **确认**；完成后的版本统一升级留待后续 | RFC §16.2 已标注裁决 |
| Q3 | 六个 runtime 拒绝码是否并入既有运行时码体系（如 SRA 403 词汇） | **「若并入后更清晰，则应并入」**。team-lead 实测核查：当前**不存在可并入对象**——v2 产物 403 均为裸 `abort(403)`（controller.php.jet:70,101），响应体无业务码字段；SRA 是授权理论框架（RFC-0001），不是响应码登记表。故六码独立成族落地，即为更清晰选项 | RFC §16.3 已闭合 |
| Q4 | ACT-001/002 重定义（原 ActionRule 语义不再有效） | **确认**——原错误码不再有效，可用作新的错误 | RFC §10/§16.7：ACT-001（ID 冲突）/ACT-002（非单调合并主张）照既定方案落地；spec 05 §5 修订随 spec impact 批派发 |

### Q1 的连带影响（S5b-B 派发时执行）

- `patterns/registry/crud.yaml` + `internal/pattern/crud.go`：catalog 分支的默认值与
  业务实体统一（5 全开）；PAT-CRUD-001..003 负例不变；
- lookup「maintainable catalog」语义不因默认值改变（显式收紧仍可用 `[list]` 声明）；
- 00-decisions §7「catalog 实体只开 list」措辞随 S5b-B 同步修订，避免规范与 RFC 分叉。

---

## 2. Q5 补充信息：命名切片（scope）落点

**背景**：切片 = 命名的行集谓词（「done_visits」= {status = done} 这样一个起好名字的
过滤器）。sc-mini 有两个来源（SC/docs/action-availability.md:16-20）：
① lifecycle 每个 state 自动派生可绑切片（`bind.set: planned`）；
② 实体 `scopes:` 块手写复合口径（如 `closed_customers`）。
整合任务书给了两个候选落点，RFC-0020 §8 裁决**采纳候选一、否决候选二、实现推迟**。

**候选一（采纳）——search pattern 编译期命名切片**：

```yaml
patterns:
  - name: search
    params:
      fields: [status, channel, customer]   # 切片谓词只能引用这里的字段
      slices:
        - name: done_visits
          filter: [{ field: status, op: equals, values: [done] }]
```

**候选二（否决）——lifecycle state 自动派生**：拒绝理由是「状态等值切片」只是
「枚举字段等值谓词」的特例——业务上想要就把它声明进 search 过滤面即可；自动派生会造出
第二套「名字→谓词」规则，而前端按状态显隐已由 lifecycle 动能（from 集）承担，不需要切片。

**owner 需确认的三个点**：

1. **saved_views 的语义改编译期**：原任务书候选一的原文是「search 的 `saved_views`
   改为编译期声明」——即切片从「运行时用户保存的视图」变为「开发者写进 business.ir.yaml
   的声明」。若你预期终端用户能在运行时自存筛选视图（CRM 常见功能），那属于业务层
   功能、不进编译器——本裁决只管编译器认识的闭集切片。
2. **实现推迟**：S5b-B 不写切片代码，只固定词汇与落点；首次实现归首个消费方批次
   （S6a 的 PS `bind.set` 接入，或 export `scope.set` 需求出现时）。落地前
   `ExportScope.set` 继续缺席、PRES-027 保持 reserved。
3. **SCP-001..008 改判**：sc-mini 的 SCP 码族不按原号迁移，改映射到 PAT-SRCH 族新号
   （实现落地时与 S2a 确认号位）。

**三个选项**：A 照 RFC 裁决确认；B 改为也实现（进 S5b-B 范围，加批次）；C 切片无限期
搁置（RFC 已论证会让 PRES-027/ExportScope.set 两个已登记消费位悬空）。

**裁决（2026-10-09 二裁）**：**选项 A**——owner 指示「按建议执行」，照 RFC §8 原裁决
确认：采纳 search 编译期声明、否决 lifecycle 自动派生、实现推迟、SCP-001..008 改判
映射 PAT-SRCH 族。

---

## 3. Q6 补充信息：CAP 码映射改判（5/10 行重写）

**背景**：sc-mini 的 ACT-001..010（action 结构校验码）经 S2a 裁决映射到 CAP-001..010
（code-mapping.md §4.7，`ACT-*` 留给合并冲突）。RFC-0020 §10 审阅后提出**改判其中 5 行**：

| 码 | sc-mini 原语义 | RFC 提议 | 为什么 |
|---|---|---|---|
| CAP-005 | action 声明缺 service | **语义修订**：command action 的 effects 缺 service 引用 | 原语义绑在「action 带 service」旧形态上；RFC-0019 后副作用只从 effects 进入 |
| CAP-006 | 非 export/command 却声明 service | **语义修订**：enrichment 条目声明了 effects（非 command 却带副作用主张） | 同上，主语从 service 换成 effects |
| CAP-008 | list 的 filter/sort 字段越界 | **转 reserved（构造消除）** | 新结构里 filters/sorts 归 search L3（S3c 交付），actions 块根本没有这两个字段——这类错误**无法发生**，不需要诊断码 |
| CAP-009 | 声明了第二个 list action | **转 reserved（构造消除）** | list 暴露由 crud `actions` 参数唯一决定，第二个 list 无处声明——无法发生 |
| CAP-010 | action service kind 不匹配 | **转 reserved（构造消除）** | RFC-0019 取消了 service kind 二分；不符场景由既有 CAP-002 承担 |

其余 5 行（CAP-001..004、CAP-007）照原映射落地，CAP-003 的 kind 闭集收窄为 `{command}`
（结构动词禁止显式声明，属裁决 2 的连带）。

**「构造消除」的含义**：不是删检查，而是新结构让这类错误**在声明面上就不可能写出**
（写法不存在了），诊断码自然无用武之地。号位按 PAT-RPT-006 先例保留 reserved 不挪用。

**owner 需确认**：接受 5 行改判（两处语义修订到 effects 面 + 三处转 reserved），
由 S5b-B 同步 code-mapping.md §4.7（RFC-0018 由 S4-B 落地时同步映射表的先例）。
若你希望 CAP-008/009/010 在 reserved 前先以负例证明「确实无法构造」，S5b-B 可加
三条「不可构造」的说明性负例文档（不产生活码）。

**裁决（2026-10-09 二裁）**：**接受 5 行改判**——owner 指示「按建议执行」。S5b-B 同步
code-mapping.md §4.7 时**逐码附「构造消除」理由注释**（等价承担上述说明性验证，
不单独产文档批）。

---

## 4. 派发记录

Q5/Q6 已裁决（2026-10-09，均按 team-lead 建议确认）：RFC-0020 转 `accepted`
→ S5b-B 按报告 §6 六批切分派发（B-1 声明面 → B-2 Normalize/合约 → B-3 DP/L4 →
B-4 laravel → B-5 vue → B-6 conformance），Q1 的连带修订（catalog 默认统一 +
00-decisions §7 措辞）并入 B-1，Q6 的映射表同步（含构造消除理由注释）并入 B-1/B-6。
spec 05 §4.2/§5、spec 02 §2.6、spec 04 诊断表的修订按 RFC §14 登记为**独立 spec impact
批**，不随 S5b-B 顺手做。
