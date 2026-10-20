# 裁：INDEX 机制 GAP / STALE（2026-10-19）

> **状态：17 条施工完成（2026-10-19 impl-21…31）**；owner 两枚章仍待（治理）。  
> **范围**：[`INDEX.md`](sc-mini-capability-audit-2026-10-19/INDEX.md) §4.2 中 **GAP-INFRA-2…-10** 与 **STALE-INFRA-1…4 / STALE-KERN-TYPES-3 / STALE-RPT-1…3**（17 条）。  
> **已施工、勿重复**：文本批 **4.7**（`spec/06` §5.3 立法）· impl **9**（PAT Active/Reserved 双向闸门）· impl **8**（`auth_trimmed` lower 对齐）。

## 0. 怎么用本表

| 列 | 含义 |
|----|------|
| **事实** | 审计取证一句话 |
| **选项** | 2–3 条路；**推荐默认**标注「非 binding」 |
| **面** | S / M / L（单仓估计） |
| **依赖** | 须先裁或先合入的前项 |

---

## 1. GAP-INFRA（机制）

| ID | 事实 | 选项 A | 选项 B | 选项 C | 推荐默认（非 binding） | 面 | 依赖 |
|----|------|--------|--------|--------|------------------------|----|------|
| **GAP-INFRA-2** | 号位纪律已由 §5.3.3 N1–N7 立法；Profile 条件表已去重改指针（impl-26） | **A** 以 §5.3 为唯一 normative，删/改 Profile 重复表（4.7 已起步，补 diff 收口） | **B** 新开 RFC 专章号位代数 | **C** defer 至下一大版本 | **A** | M | 4.7 已合入；impl-26 收口 |
| **GAP-INFRA-3** | §5.3.2 已立法；PAT/PRES/KERN/PROC + status 闸门已施工 | **A** §5.3 增「机器闸门」小节 + 逐族补测试（先 PAT✅、PRES✅，再 KERN✅、PROC✅） | **B** 仅文档 SHOUL D，不扩测试 | **C** 代码生成码表 from registry YAML | **A**（impl-11 可只写 spec 句；测试另批） | M | impl-9 |
| **GAP-INFRA-5** | extension manifest 字段与断言语义在 `spec/07` 与仓库 manifest 形态不一致 | **A** 按 RFC-0032 + 现存 `conformance/extensions` 重写 §4.2 示例 | **B** 改 runner 迁就旧 §4.2 文字 | **C** defer | **A** | M | 4.8 |
| **GAP-INFRA-6** | severity × 符合性（warning 是否 fail compile）无统一 MUST | **A** 在 §5.3/§7 写清：error fail、warning 不 fail（与 `compile.Check` 一致） | **B** 引入新 Profile 级开关 | **C** defer | **A**（spec 句已落地 `spec/06` §5.3.4.1；测试另批） | S | 4.7 |
| **GAP-INFRA-7** | 闭集覆盖闸门（registry 承诺 ⊆ 实现）无通用测试 | **A** 按族加 lockstep（PAT/KERN/PROC/EXPR/CAP/ACT/I18N 已双向；D6 由 impl-31 测试守护） | **B** 只维护 planning 层 `code-mapping` | **C** defer | **A** 分族滚动 | L | INFRA-3 |
| **GAP-INFRA-8** | once 写入 / staging / once-ABI golden 纪律未成文 | **A** RFC-0032 § + `spec/07` §4.4 对齐 impl-5 行为 | **B** 仅注释代码 | **C** defer | **A** | M | impl-5 |
| **GAP-INFRA-9** | T2 scenario 与 derived smoke 断言闭集未立法 | **A** `spec/07` 列 MUST 断言族 + 指向 `conformance/` 目录 | **B** 只扩 golden 不写 spec | **C** defer | **A** | M | 4.8 |
| **GAP-INFRA-10** | 作者面 CLI 集合（`scc` 子命令闭集）无 spec | **A** `spec/07` 或 MVP 文档列命令闭集 + smoke | **B** 仅 README | **C** defer | **B** | S | — |

> **机制包默认 A 已收口（impl-9/15/16/25）**：§5.3.2 D2–D5 已立法；`PAT`（impl-9）、`KERN`（impl-15）、`PROC`（impl-16）与 `PRES` 分析码的双向状态闸门均已施工。PAT/KERN/PROC 见 `internal/diagnostic/status_consumer_test.go` 并复用同一对 helper，PRES 见 `analysis_codes_test.go`；`PROC-003` 保持 `reserved` 且零抛出点，KERN 当日无 reserved 码（reserved 半显式 skip）。本单（impl-25）仅做文档收口，未改 Go、未改 `spec/06`（Informative 已于 impl-20 对齐）。见 [`cap-audit-impl-9-closeout.md`](cap-audit-impl-9-closeout.md)、[`cap-audit-impl-15-closeout.md`](cap-audit-impl-15-closeout.md)、[`cap-audit-impl-16-closeout.md`](cap-audit-impl-16-closeout.md)、[`cap-audit-impl-25-closeout.md`](cap-audit-impl-25-closeout.md)。

> **GAP-INFRA-7 EXPR 双向闸门已收口（impl-17，2026-10-19）**：`status_consumer_test.go` 增 `TestActiveExpressionCodesHaveARaisingSite` / `TestReservedExpressionCodesHaveNoRaisingSite`，与 PAT/KERN/PROC 同形并复用同一对 helper；EXPR 4 码当日全为 `active` 且均有抛出点，`reserved` 半按 KERN 先例以显式理由 skip。见 [`cap-audit-impl-17-closeout.md`](cap-audit-impl-17-closeout.md)。

> **GAP-INFRA-7 CAP 双向闸门已收口（impl-18，2026-10-19）**：`status_consumer_test.go` 增 `TestActiveCapabilityCodesHaveARaisingSite` / `TestReservedCapabilityCodesHaveNoRaisingSite`，与 PAT/KERN/PROC/EXPR 同形并复用同一对 helper；CAP 24 码当日为 21 `active`（均有抛出点）+ 3 `reserved`（`CAP-008/009/010`，零抛出点），`reserved` 半实际执行 D3，不 skip，并以空集 `t.Fatal` 守卫。无码表 flip。**下一族为 ACT**。见 [`cap-audit-impl-18-closeout.md`](cap-audit-impl-18-closeout.md)。

> **GAP-INFRA-7 ACT 双向闸门已收口（impl-19，2026-10-19）**：`status_consumer_test.go` 增 `TestActiveActionCodesHaveARaisingSite` / `TestReservedActionCodesHaveNoRaisingSite`，与 CAP 同形并复用同一对 helper；ACT 2 码当日全为 `active`（`ACT-001` 抛于 `internal/pass/actions.go`，`ACT-002` 抛于 `internal/pass/contract.go`），`reserved` 半按 KERN/EXPR 先例以显式理由 skip（当日无 reserved ACT 码），不以 vacuous pass 代替。无码表 flip。**下一族为 I18N**。见 [`cap-audit-impl-19-closeout.md`](cap-audit-impl-19-closeout.md)。

> **GAP-INFRA-7 I18N 双向闸门已收口（impl-20，2026-10-19）**：`status_consumer_test.go` 增 `TestActiveI18NCodesHaveARaisingSite` / `TestReservedI18NCodesHaveNoRaisingSite`，与 PAT/KERN/PROC/EXPR/CAP/ACT 同形并复用同一对 helper；I18N 13 码当日为 11 `active`（均有抛出点）+ 2 `reserved`（`I18N-001/007`，零抛出点），`reserved` 半实际执行 D3，不 skip，并以空集 `t.Fatal` 与 `I18N-001/007` 显式成员断言守卫。无码表 flip。**status 闸门滚动完成**；下一批指向 **GAP-INFRA-2**（Profile 与 §5.3 收口）或 **STALE-KERN-TYPES-3**（mapping hygiene）。见 [`cap-audit-impl-20-closeout.md`](cap-audit-impl-20-closeout.md)。

> **GAP-INFRA-7 收官（impl-31，2026-10-19）**：增 `TestCodeTableListsEveryRegisteredCode`（`internal/diagnostic/registry_test.go`），校验 `CodeTable()` 数据行与 `AllCodes()` 等量逐码对齐、`severity`/`namespace`/`status` 一致，并覆盖 `I18N` 等全部命名空间；`spec/06` §5.3.2 Informative 注明 D6 由该测试 Enforcement。无码表 flip、未改生产代码。**status 滚动 + D6 测试已收口**。见 [`cap-audit-impl-31-closeout.md`](cap-audit-impl-31-closeout.md)。

> **GAP-INFRA-2 已收口（impl-26，2026-10-19，选项 A）**：`spec/level-1-profile.md` §7 删除与归属章节重复的 16 行条件表，改为指向 `spec/06` §5.3/§5.3.1/§5.3.5 与 `spec/02`/`spec/03` §5 的指针（N7 单点）；仅保留 Level 1 特有的 `KERN-010`、`PAT-003` 两条补充。漂移随表消失：Profile 未列 `PROC-002/003`、`PROC-004` 缺「多个 YAML document」、`KERN-005` 多出「或重复」。Profile 既有 MUST（`L1-DIAG-001`、severity 指针、`ir/diagnostics.json` 义务）未动；未改 Go、未改 `spec/06`。见 [`cap-audit-impl-26-closeout.md`](cap-audit-impl-26-closeout.md)。

> **GAP-INFRA-5 已收口（impl-27，2026-10-19，选项 A）**：`spec/07` §4.2 按 `conformance/extensions/*/manifest.yaml` 实际形态重写——目录布局（`input/` / `expected/` / `negative/` / `scenarios/` 均可选）、顶层 `version` / `extension` / `tests`、条目 `id` / `type` / `status` / `description` / `pipeline` / `base` / `patches[]`（`file` / `op` / `path` / `value`）与 8 个执行器支持的断言键（其中 6 个有现行用例）。断言语义成文：`expect_codes` 包含、`absent_codes` 排除、`exactly_codes` 计数；负例按 error 级，正例的 codes 断言按任意 severity。`status` / `description` 明标 informative 且无消费点；`type` / `op` / `pipeline` 闭集与 `op` / `pipeline` 未知值错误成文。计分口径指针 RFC-0032 §5，清单最小 MUST 指针 §8（draft）。未改 runner Go、未改 `conformance/**`、未 regen golden。见 [`cap-audit-impl-27-closeout.md`](cap-audit-impl-27-closeout.md)。

> **GAP-INFRA-8 已收口（impl-29，2026-10-19，选项 A）**：`spec/07` §4.4 新增 **§4.4.3（informative）**——staging 原子发布与失败不触碰旧输出；`.scc-manifest.json` 三模式所有权（`generated` / `written_once` / `preserved`）、相对路径与排序；once 的三条写入路径（存在则 `preserved`、缺失则 seed 为 `written_once`、声明未产出则 stderr 报 `declared once but not produced by any template: …`）；once-ABI golden 纪律（`abi` 仅限 `once: true`、kind 闭集 `read_shape` / `service_signature`、期望从 TIR 提取而非 once 文件、缺 golden 判失败、漂移判 `t1.once_abi.<entry>` 失败），并注明 `once_abi: false` 当前不记为 `not_run`、与 impl-5 的 `not_run` 并列但未合流。**不新增 MUST**，正式条款仍以 RFC-0032 §7（`draft`）为候选。未改 Go、未改 golden、未改 `conformance/**`。见 [`cap-audit-impl-29-closeout.md`](cap-audit-impl-29-closeout.md)。

> **GAP-INFRA-9 已收口（impl-30，2026-10-19，选项 A）**：`spec/07` §4.4 之后新增 **§4.5（断言族）**——§4.5.1（Normative）以 9 行表列出 T0（normalize/expand/projection golden、diagnostics、`negative_patch` / `positive_patch`、产物 golden、闭集覆盖）、T1（`verify:`、once-ABI）、T2（`scenarios`、derived smoke）的资产载体与判定语义，并以 A1–A10 成文 T2 场景 MUST：target 无关、`expect.json` 四形态闭集（字面量 / `regex` / `exists` / `absent`）、期望来自 wire contract/TIR/`smoke.yaml`、缺参拒绝在授权之后、未产出 target 记 skip、`smoke.yaml` 是矩阵不是场景、文件名稳定排序、每步须有 `status`/`status_in`、`keyset` 须引用 wire contract、`verify_targets` 只指名本轮产出。§4.5.2（informative）给出 `conformance/extensions/`、`conformance/targets.yaml`、`conformance/goldens/targets/`、target manifest 与样例 `scenarios/` 的落点表。表内 `crm-gin` 的 `scenarios: false` 指回 §4.4.3 的 `not_run`，不复制原因。未改 Go、未改 `conformance/**`、未 regen golden。见 [`cap-audit-impl-30-closeout.md`](cap-audit-impl-30-closeout.md)。

## 2. STALE-INFRA / KERN / RPT（映射与规范陈旧）

| ID | 事实 | 选项 A | 选项 B | 选项 C | 推荐默认（非 binding） | 面 | 依赖 |
|----|------|--------|--------|--------|------------------------|----|------|
| **STALE-INFRA-1** | `spec/07` §4.2 manifest 形态与仓库 extension 不一致 | **A** 随 INFRA-5 一并改 §4.2 | **B** 标 §4.2 deprecated | **C** defer | **A** | S | INFRA-5 |
| **STALE-INFRA-2** | `spec/07` §5.3 三处授权与 RFC-0032 错位 | **A** 4.8 closeout 清单逐处改 | **B** 整节重写 | **C** defer | **A** | S | 4.8 |
| **STALE-INFRA-3** | `DEPR-001` 码位在码表不存在 | **A** 删映射行或注册 Reserved | **B** 实现 DEPR-001 | **C** defer | **A** 删/改 mapping | S | — |
| **STALE-INFRA-4** | appendix-a provenance 证据缩窄后正文未跟 | **A** 缩 appendix 或补证据 | **B** 标 informative | **C** defer | **B** | S | — |
| **STALE-KERN-TYPES-3** | `code-mapping.md` §4.2 五行映射到不存在的作者面/号位 | **A** code-drift 批：改「暂不迁移」+ 理由 | **B** 注册号位 | **C** defer | **A** | S | — |
| **STALE-RPT-1** | `PAT-RPT-WARN-002` 映射行无码表无 raiser | **A** 删映射行（同 WRN-003 登记） | **B** 注册 002 + 实现 | **C** defer | **A** | S | — |
| **STALE-RPT-2** | RFC-0018 §9.1 承诺 `PRES-PROJ-005/006` active 未发生 | **A** RFC 勘误改 Reserved/删除承诺 | **B** 实现投影检查 | **C** defer | **A** 文本勘误 | S | — |
| **STALE-RPT-3** | `code-mapping.md` 前言状态注记过期 | **A** 与 §5.3 同步一句 | **B** 删前言 | **C** defer | **A** | S | 4.7 |

> **STALE-RPT-1 已收口（impl-12，2026-10-19）**：映射已 hygiene——`code-mapping.md` §4.14 `WRN-003` 行改为「暂不迁移」并附理由；行保留（不删）以与原映射可追溯，处置档位与同节其余 WRN 行一致。见 [`cap-audit-impl-12-closeout.md`](cap-audit-impl-12-closeout.md)。

> **STALE-RPT-2 已收口（impl-13，2026-10-19）**：RFC 勘误已落地——RFC-0018 §9.1 与 §13 第 6 行改为「005/006 保持 Reserved；目标语义不变；实现与转 active 归阶段 B」，删除「落地即已 active」的误读句；`reporting.yaml` cross_references 同步。`spec/09` §5 原文即「已被其他语义占用或保留」，与勘误一致，未改。见 [`cap-audit-impl-13-closeout.md`](cap-audit-impl-13-closeout.md)。

> **STALE-RPT-3 映射前言已 hygiene（impl-14，2026-10-19）**：`code-mapping.md` §4.9 删除 PAT-RPT-028 的过期 reserved 注记，改为 S4-B B3 已接线、码表 active、负例 `conformance/extensions/reporting.x6`；文首增「状态真值以 `internal/diagnostic/codes.go` 为准、纪律见 `spec/06` §5.3.2」指针。见 [`cap-audit-impl-14-closeout.md`](cap-audit-impl-14-closeout.md)。

> **STALE-KERN-TYPES-3 映射已 hygiene（impl-21，2026-10-19）**：`code-mapping.md` §4.2 的 `BIR-022/023/024/025/031/032` 六行改为「暂不迁移」+ `—` 并注明理由；`KERN-018`~`KERN-022` 显式声明为未占用（零注册），`BIR-022` 切断与已注册但异义的 `KERN-017` 的映射。本批不注册新号、不改 Go。见 [`cap-audit-impl-21-closeout.md`](cap-audit-impl-21-closeout.md)。

> **STALE-INFRA-3 已收口（impl-22，2026-10-19）**：`spec/08` §5:123 的 `DEPR-001` 建议句改为规范句——弃用提示 MUST 使用已注册码族或条款号，MUST NOT 引用未登记码位，`DEPR-*` 指回 `spec/06` §5.3.6 的占位声明。未注册 `DEPR-001`、未改 Go；`DEPR-001` 字面量此后仅存于 planning 审计/决策档。见 [`cap-audit-impl-22-closeout.md`](cap-audit-impl-22-closeout.md)。

> **STALE-INFRA-4 已收口（impl-23，2026-10-19）**：`spec/appendix-a-traceability.md` §6 的 `meta.ir_traceability` 行与 §9 改为 **Informative** 措辞——仅索引**诊断支路**，明确不构成符合性证据链、不表示 `PROC-TRACE-001` 已全量覆盖；v2 Target IR provenance 不在该测试范围。未扩新证据、未改 Go。见 [`cap-audit-impl-23-closeout.md`](cap-audit-impl-23-closeout.md)。

> **STALE-INFRA-1 已收口（impl-27，2026-10-19，随 GAP-INFRA-5）**：`spec/07` §4.2 的 level 清单字段改为实际形态——共同字段 `version / level / case / spec_version / status / profile / tests`，用例另可加 `excluded` / `description` / `tags` / `categories` / `build` / `gate` 等登记字段；并声明 `level ∈ {1,2,3}`、`status ∈ {executable, pending}`。脚注指出 `source_model` / `source_ir` 只存在于 `conformance/level-3/quote-to-cash/manifest.yaml`（`status: pending`），level-2 清单无此二字段。未改 `conformance/**`。见 [`cap-audit-impl-27-closeout.md`](cap-audit-impl-27-closeout.md)。

> **STALE-INFRA-2 授权错位已 hygiene（impl-28，2026-10-19，选项 A）**：按审计实体逐处修，不新建 `spec/07` §5.3——(1) `code-mapping.md` §1 命名空间闭集改以 `spec/06` §5.3.1 族登记表为唯一授权源，重列 `KERN / EXPR / PAT / CAP / ACT / PROC / PRES / PRES-PROJ / WIRE / I18N`（补 `PRES-PROJ`、`I18N`，`WIRE` 保留 ADR-0001 §15.1 例外）；(2) `spec/06` §7.1 标题就地标注 `PROC-TRACE-001` 为**条款号**（requirement ID），并以 informative 句指针 §5.3.6 的非诊断码形排除规则；(3) `spec/07` §7 `CONF-*` 补 RFC-0032 §5 的计分/报告指针，并说明参考实现经 `confError` 以 `CONF-001 <check>: <err>` 随进程错误发布、不入结构化诊断流（informative），与 §5.3.6 定性不冲突。未改 Go。见 [`cap-audit-impl-28-closeout.md`](cap-audit-impl-28-closeout.md)。

> **GAP-INFRA-10 已收口（impl-24，2026-10-19，选项 B）**：`README.md` 快速开始下增 **「作者面 CLI 闭集（informative）」** 表，列出 `scc` 当前 10 个子命令（`compile/validate/normalize/actions/analytics/i18n scaffold/conformance/codes/version/help`）及一句用途，并明确 `scc conformance` 是 Profile 引用的符合性入口、其余为参考实现便利入口；normative 指针指向 `spec/07` §4/§5。未改 `spec/07`、未新增 MUST、未改 Go。见 [`cap-audit-impl-24-closeout.md`](cap-audit-impl-24-closeout.md)。

---

## 3. 建议 owner 一次裁什么

不必 17 条逐条开会。建议 **两枚章**：

1. **机制包**：INFRA-2/3/6 是否按默认走 **spec + 测试分波**（2→3→7 顺序）。  
2. **陈旧包**：STALE-* 是否默认 **映射/勘误删行**（A），实现留到表达力批。

**施工完成，无下一实现批**：17/17 已收口；**仅余 owner 两枚章仍待**（治理，非施工）。**已收口**：GAP-INFRA-6（impl-11）· STALE-RPT-1…3（impl-12…14）· GAP-INFRA-3 机制包默认 A（impl-9/15/16/25）· GAP-INFRA-7 EXPR（impl-17）· GAP-INFRA-7 CAP（impl-18）· GAP-INFRA-7 ACT（impl-19）· GAP-INFRA-7 I18N（impl-20，status 闸门滚动完成）· STALE-KERN-TYPES-3（impl-21，mapping hygiene）· STALE-INFRA-3（impl-22，`DEPR-001` 建议句改规范句）· STALE-INFRA-4（impl-23，appendix-a provenance 证据标 Informative）· GAP-INFRA-10（impl-24，README 作者面 CLI 闭集 informative）· **GAP-INFRA-2（impl-26，Profile 码位表去重改指针）** · **GAP-INFRA-5 + STALE-INFRA-1（impl-27，`spec/07` §4.2 按实际清单形态重写）** · **STALE-INFRA-2（impl-28，mapping 闭集 / §7.1 条款号 / `CONF-*` 指针 hygiene）** · **GAP-INFRA-8（impl-29，`spec/07` §4.4.3 once/staging/once-ABI informative）** · **GAP-INFRA-9（impl-30，`spec/07` §4.5 断言族与 T2 场景 MUST）** · **GAP-INFRA-7 D6（impl-31，`CodeTable()` 全命名空间测试）**。

---

## 4. 验收 grep

```bash
rg -n 'GAP-INFRA|STALE-INFRA|STALE-KERN-TYPES-3|STALE-RPT' docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md | wc -l
# expect ≥ 17 ID 行
```
