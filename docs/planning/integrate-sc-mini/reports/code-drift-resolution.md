# 号位 drift 归零报告（code-drift 批）

- **范围**：`code-mapping.md` 声明了、`internal/diagnostic/codes.go` 未注册的真 drift，共 5 条。
- **判据**：先查映射表，后查码表。「映射表有行 + 码表零命中」= drift；「号码段留空、从未预登记」（如 `PRES-067`）不是。
- **结论**：**5 条全部处置，无一条需要新开号，无一条注册为 Active**。改动只落在 `docs/planning/integrate-sc-mini/code-mapping.md` 一个文件（纯文档）。
- **基线口径**：六扩展**聚合**口径，`T0 183 / T1 3 / T2 13 / 0 skipped`，PASS。

---

## 一、逐条处置表

| 码 | 映射行号（处置前） | sc-mini 原 raiser 路径 | 父项目现状 | 处置 | 双向证据 |
|---|---|---|---|---|---|
| `KERN-015` | §4.2 `BIR-013`（L104） | `/Users/edo/Projects/sc-mini/internal/bir/validate.go:95`（`bag.Errorf(diagnostics.BIR013, ...)`；码定义 `internal/diagnostics/diagnostics.go:64,310`） | **无声明面**。`bir.Entity` 结构体无 `role` 字段 | **B**（改「暂不映射」+ 留理由） | 垃圾用例：`entity.role: nonsense` 被父项目解析器接受，`ValidateDiagnostics` **零诊断**——条件无法表达 |
| `KERN-016` | §4.2 `BIR-021`（L112） | `sc-mini/internal/bir/validate.go:156`（`bag.Errorf(diagnostics.BIR021, ...)`；码定义 `diagnostics.go:72,318`） | **语义已表达，换号发出**。父项目 `internal/bir/validate.go:357-361` 以 `KERN-003` 发 `"reference target %q not found"` | **B′**（改指既有 `KERN-003`，不删语义） | 垃圾用例红：`KERN-003 at entities[0].fields[1].target: reference target "NoSuchEntity" not found`；断言「除 `KERN-003` 外无其他码」通过 ⇒ 无第二个码在抢这个语义 |
| `PAT-WARN-004` | §4.14 `WRN-005`（L389） | `sc-mini/internal/pass/crosscheck.go:739`（`bag.Warnf(diagnostics.WRN005, ...)`；码定义 `diagnostics.go:282,558`） | **一端不存在**。`patterns/registry/` 无 filter-bar / filter-linkage 家族；全仓 `filter.bar` 零命中 | **B**（改「暂不迁移」+ 留理由） | 静态：`00-decisions.md:146` 只把 filter-bar 记为**迁移计划**（"filter-bar 对应 filter-bar 壳 + filter-linkage"），实现未落地 ⇒ 检查缺一端 |
| `PAT-WARN-005` | §4.14 `WRN-006`（L390） | `sc-mini/internal/pass/crosscheck.go:211`（`bag.Warnf(diagnostics.WRN006, ...)`；码定义 `diagnostics.go:283,559`） | **已裁决删除**。`00-decisions.md:94`：「sc-mini 的 WIRE-002/003、WRN-006……已证明的删除或降为回归护栏」 | **B**（改「暂不迁移」+ 引用裁决） | 构造保证：`internal/projection/baseline.go:144-163` 以 list page 声明列聚合 L2 基线，键集由构造收敛；全仓 `unconsumed`/`no view consumes` 零命中 ⇒ 无独立 CrossCheck 面 |
| `KERN-026` | §4.14 `WRN-007`（L391） | `sc-mini/internal/bir/validate_link.go:331`（`bag.Warnf(diagnostics.WRN007, ...)`；码定义 `diagnostics.go:284,560`） | **前提被构造掉**。`internal/projection/requests.go:55-58` 的 `eligible()` 硬排除 `WriteOnly`/`Sensitive` | **B**（改「暂不迁移」+ 留理由） | 数据流：`eligible()` 排除 ⇒ write_only 永不进 `FilterKeys` ⇒ `internal/lower/export.go:85-90` 命中即 `WIRE-007`（**error**）。sc-mini 的 warning 前提（write_only 可进 filters 供显式决策）不存在 |

### 处置分布

- **A（可表达且需要，接通）**：0 条。
- **B（不可表达 / 已裁决不采用，改映射行）**：5 条。
  - 其中 `BIR-021` 是唯一一条**保留语义、改指既有号**（`KERN-003`）——不是删语义，因为父项目确实在检查这件事，只是号位不同。
- **C（语义仍需要、仅缺实现，注册 Reserved）**：0 条。

### 为什么 5 条全判 B、而不是注册 Reserved

判据是「有 raiser ⇒ Active；无 raiser ⇒ 保持 Reserved」（`internal/diagnostic/codes.go:26-30`）。反过来，**Reserved 的前提是语义仍需保留**。这 5 条里：

- 2 条（`KERN-015` / `PAT-WARN-004`）的**作者面本身不存在**——没有 `role:` 可校验、没有 filter-bar 可绑定。注册 Reserved 等于给一个写不出来的检查留号位。
- 2 条（`PAT-WARN-005` / `KERN-026`）已被**裁决或构造**消解：`WRN-006` 有明文裁决（`00-decisions.md:94`），`WRN-007` 的前提被 `eligible()` 构造掉且同一路径已由 `WIRE-007` 判为 error。
- 1 条（`KERN-016`）语义已由既有 `KERN-003` 承载。

先例一致：`KERN-023/024/025`（i18n 三条）此前即因「父项目不采用其前提」判为不可表达。**「删映射行」是合法处置，不是偷懒。**

---

## 二、闸门结果

| 闸门 | 结果 |
|---|---|
| `regress.sh test ./internal/diagnostic` | **PASS** |
| `regress.sh conformance reporting.x6 service.x6 wire.x6 presentation.x6 analytics.x6 actions.x6`（六扩展聚合） | **PASS** — `T0 183 / T1 3 / T2 13 / 0 skipped` |

### ⚠️ 关于 T0 数字口径（必须写明，避免造假回归）

任务书给的基线是 **T0 179**，本次实测 **T0 183**，**+4**。

**这个差值不是本批造成的。** 归因证据：

1. 本批改动**只有 `docs/planning/integrate-sc-mini/code-mapping.md` 一个纯 markdown 文件**（`git diff --stat` = 7 insertions / 7 deletions）。markdown 不进编译面，也无任何 Go 测试读它来驱动 conformance（唯一读该表的是 `internal/diagnostic/analysis_codes_test.go:54`，属 `test ./internal/diagnostic`，已 PASS）。
2. 工作区存在**其他 agent 的未提交改动**，落在 `internal/analytics/compile.go`、`internal/conformance/runner.go`，以及新增 `internal/analytics/sqlgen.go`、`internal/conformance/analytics_artifacts.go`（292 行）、`examples/led-erp-full/scenarios/terminal_deny.yaml`。
3. 其中 `internal/conformance/runner.go` 的 diff 明确新增了一次 `RunAnalyticsArtifactCases(..., "analytics.x6.artifact", ...)` 调用，注释自陈「**one recorded check per artifact**」——与 `analytics.x6` 的 T0 增量直接对应。

**结论**：183 是**含他人并行改动**的口径，179 是**不含**的口径。两者不可直接比较。本批未增删任何 conformance 检查，符合「码注册/映射行修改不改变 conformance 检查数」的预期。

### 闸门纪律说明

- 六扩展**显式列全**，未用裸跑。
- 未改 `codes_lockstep_test.go`。中途它确实撞红过一次——因为临时探针测试的**注释**里写了 `KERN-015` 字面量，扫描器判定「码未注册」。**这正是它在正常工作**，处置方式是让测试文件避开该字面量（沿用 `analysis_codes_test.go:33-37` 既有的 run-time 拼装写法），而非放松扫描器。
- 临时探针文件 `internal/diagnostic/zz_drift_probe_test.go` 仅用于取证双向证据，**已删除**，未进提交。取证结束后 `test ./internal/diagnostic` 仍 PASS。

---

## 三、附带发现（登记，不动手）

1. **`PAT-WARN-001`/`002`/`003` 同属未注册**。`code-mapping.md` L385/386/388 映射到它们，但 `codes.go` 里 `PAT-WARN` 前缀**零命中**——整个 `PAT-WARN` 号族在本项目从未注册过。本批只处置了任务书点名的 004/005，**001/002/003 是同类 drift 但未在授权范围内**，需另派。其语义分别对应 `WRN-001`/`002`/`004`，按本批同一判据，`WRN-004`（export 声明 filters 但无呈现面绑定）大概率同判 B（export filters 存在，但「呈现面」在父项目尚无对应声明面），**但未取证，不作结论**。
2. **`KERN-023`/`024`/`025`（i18n 三条）仍未处置**。`code-mapping.md:79` 原写「处置须 owner 定调」，本批已把该行的悬空引用更新为「code-drift 批已处置 BIR-013/021 两行，BIR-033/034/035 三行仍待 owner」，但**没有替 owner 做这个决定**——它超出号位 drift 的范围（那三条的映射行确实存在，只是指向的号未注册，属另一类待议）。
3. **`KERN-003` 一号承载两义**。`codes.go:52` 的 Meaning 是「reference target is missing or relation target is required」，但实际 raiser（`internal/bir/validate.go:358`）发的是「reference target **not found**」——「未声明实体」这半义不在 Meaning 文本里。本批把 `BIR-021` 改指 `KERN-003` 后，这个措辞缺口变得更显眼。**未改 Meaning**（会牵动 `analysis_codes_test.go` 的 severity 断言面与其他引用），登记待 owner。
4. **`WIRE-007` 的 Meaning 未覆盖 export filter 分支**。`lower/export.go:87` 用 `WIRE-007` 报「declares export filter %q, which the request surface cannot serve」，但 `codes.go:415` 的 Meaning 只列了 search field / stable sort key / pagination 三项，未含 export filter。未改，登记待 owner。

---

## 四、pending 清单（需 owner 或后续批次）

| # | 事项 | 阻塞在 |
|---|---|---|
| 1 | ~~`PAT-WARN-001`/`002`/`003` 三条同类 drift 处置~~ | ✅ 已由第二批完成，见 §6 |
| 2 | `BIR-033`/`034`/`035`（`KERN-023`/`024`/`025`）转 Reserved 还是改暂不迁移 | owner 定调 |
| 3 | `KERN-003` 的 Meaning 补「reference target 非已声明实体」半义 | owner（改动面大于本批） |
| 4 | `WIRE-007` 的 Meaning 补 export filter 半义 | owner |
| 5 | filter-bar 落地后重估 `WRN-005` / `PAT-WARN-004` | 等呈现层 S3b/S6b |
| 6 | ~~`WRN-003` / `PAT-RPT-WARN-002` 同类 drift（见 §6.2）~~ | ✅ 已由 impl-12 完成，见 [`cap-audit-impl-12-closeout.md`](cap-audit-impl-12-closeout.md) |

---

## 五、工作区状态

- **本批提交**：`docs/planning/integrate-sc-mini/code-mapping.md` + 本报告，`git commit -- <paths>` 逐路径限定。
- **未提交**：其他 agent 的 `internal/analytics/**`、`internal/conformance/**`、`examples/**`、`.workbuddy/memory/**` 改动**原样保留**，本批未 `git add` 任何一条。

---
---

# 六、第二批：`PAT-WARN-001`/`002`/`003` 号族归零（2026-10-11）

第一批遗留的债：整个 `PAT-WARN` 号族在本项目**从未注册过**（`codes.go` 中该前缀零命中），而映射表 §4.14 声明了 001–005 五个槽位。第一批处置了 004/005，**001/002/003 仍指向未注册号**，构成「同号族处置不一致」的新债。

**本批只做这三条，逐条独立取证**，不由 004/005 的结论类推。

## 6.1 逐条处置表

| 码 | 映射行号（处置前） | sc-mini 原 raiser 路径 | 父项目现状 | 处置 | 双向证据 |
|---|---|---|---|---|---|
| `PAT-WARN-001` | §4.14 `WRN-001`（L385） | `sc-mini/internal/pass/crosscheck.go:636`（`warnUnreferencedCatalogs`，遍历 `ent.IsCatalog()` 找无入向 reference 者；码定义 `diagnostics.go:278,554`） | **无作者声明的 catalog 角色**。`CatalogRole` 由 `lookup` pattern 派生（`internal/pattern/lookup.go:109`），非作者面 | **B**（改「暂不迁移」+ 留理由） | 垃圾用例（绿）：声明无人引用的 `lookup` 实体 `Country`，`bir.ValidateDiagnostics` **零诊断**。断言「除结构性码外无任何诊断」通过。另：全仓 `unreferenced`/`no relation references` 零命中，父项目本就无孤儿 catalog 检查 |
| `PAT-WARN-002` | §4.14 `WRN-002`（L386） | `sc-mini/internal/pass/crosscheck.go:676`（`warnUnboundConstraints`，用 PS 视图的 `PatternInteract` 壳收集 `binding` 名；码定义 `diagnostics.go:279,555`） | **检查的另一端不存在**。父项目 `internal/prespec/types.go:12-21` 的 `View` 字段仅 `id/entity/kind/columns/fields/groups/blocks/includes`——**无 `patterns`/`binding`**，bound 集恒为空 | **B**（改「暂不迁移」+ 留理由） | 垃圾用例（绿）：声明无绑定的 `precondition` 约束 `total_required`，校验**无任何 warning**（断言「无 warn 码」通过）。双手段复验：`prespec/types.go`+`presentation/spec.go` 的 `pattern\|binding\|shell\|interact` 零命中，且 `examples/**/*.yaml` 的 `patterns:` 键零命中 |
| `PAT-WARN-003` | §4.14 `WRN-004`（L388） | `sc-mini/internal/pass/crosscheck.go:763`（`warnUnpresentedExportFilters`，条件是 `act.Disabled && act.DisabledReason != ""`；码定义 `diagnostics.go:281,557`） | **依赖的降级形态不存在**。父项目全仓 `DisabledReason`/`Disabled` **零命中**；export 过滤不匹配直接判 error（`internal/lower/export.go:87` 的 `WIRE-007`） | **B**（改「暂不迁移」+ 留理由） | 静态数据流：sc-mini 的告警条件是「export 被降级为 disabled 且带原因」；父项目无 disabled 面，同一路径只走 error 分支 ⇒ 无告警面可留 |

**三条全判 B。处置分布：A 类 0 条、C 类 0 条、注册码新增 0 个。**

### 为什么三条都不能注册 Reserved

Reserved 的前提是「语义仍需保留」。三条的前提分别是：作者声明面不存在（001）、检查的另一端不存在（002）、依赖的降级形态不存在（003）。给写不出来的检查留号位，正是上一批已确立的反面做法。

### 与 004/005 的关系（结论未类推，仅形态相同）

第一批的 `PAT-WARN-004`（`WRN-005`）与本批 `PAT-WARN-002` 形态最接近——都是「检查的另一端（filter-bar / interact 壳）在父项目尚未落地」，但**取证路径不同**：004 靠 `patterns/registry/` 清单缺失 + §8 裁决的计划条目；002 靠 `prespec.View` 结构体字段缺失 + 垃圾用例。`PAT-WARN-003` 则与 005 不同，它是**依赖一种降级形态（disabled+reason），而非依赖某个组件**——父项目在该路径上只做 error，不做降级。

## 6.2 额外要求：`PAT-WARN` 号族是否还有第 6 条

**结论：没有。`PAT-WARN` 恰好 5 个槽位（001–005），全部已处置。**

三手段独立复核（规避 BSD grep `\|` 假阴性，全部用 `-E`）：

| 手段 | 命令 | 结果 |
|---|---|---|
| 1. Grep 工具 | 搜 `PAT-WARN` 全映射表 | 命中 §4.14 表头与 001–005 行，无 006 |
| 2. `grep -oE` | 映射表抽 `PAT-WARN-0[0-9][0-9]` | `001 002 003 004 005` |
| 3. `grep -rEo` | 全 `docs/` 抽 `PAT-WARN-[0-9]+` | 最大值为 `005` |

## 6.3 附带发现：`WRN-003` / `PAT-RPT-WARN-002` 是第 9 条同类 drift（**未处置，已登记**）

处置完本批三条后复核 §4.14 全表，发现 **`WRN-003` → `PAT-RPT-WARN-002` 也指向未注册号**（`grep -n '"PAT-RPT-WARN-002"' internal/diagnostic/codes.go` 零命中）。

- **不在本批授权的三条范围内**，故**未擅自处置**，登记为 pending #6。
- 已顺手取证，供后续批直接使用：sc-mini 的 raiser 在 `crosscheck.go:705`（`warnUnusedMetrics`），条件是「metric 被 `PatternLayout` 壳的 `blocks[].metrics` 引用」；父项目 `internal/prespec/`、`internal/presentation/`、`patterns/` 的 `layout` 检索**零命中**，PS 也不消费 metric（`Metric` 在 prespec/presentation 零命中）。形态与 `PAT-WARN-004` 同类（组件未落地），但**未跑垃圾用例，未作最终判定**。

## 6.4 闸门结果

| 闸门 | 结果 |
|---|---|
| `regress.sh test ./internal/diagnostic` | **PASS** |
| `regress.sh conformance reporting.x6 service.x6 wire.x6 presentation.x6 analytics.x6 actions.x6`（六扩展聚合） | **PASS** — `T0 194 / T1 3 / T2 13 / 0 skipped` |

### ⚠️ 数字口径与工作区状态

跑闸门时工作区含**其他 agent（`s7a2a-sql`）的未提交改动**，快照如下（本批一个字都没碰）：

```
 M cmd/scc/analytics.go            M internal/analytics/compile.go
 M cmd/scc/main.go                 M internal/conformance/runner.go
 M examples/led-erp-full/business.ir.yaml
 M .workbuddy/memory/2026-10-11.md M .workbuddy/memory/MEMORY.md
?? internal/analytics/sqlgen.go        ?? internal/analytics/sqlgen_test.go
?? internal/conformance/analytics_artifacts.go
?? internal/conformance/analytics_artifact_test.go
?? conformance/extensions/analytics.x6/expected/
?? examples/led-erp-full/scenarios/terminal_deny.yaml
?? docs/planning/integrate-sc-mini/reports/gap006-impl-report.md
```

**本批变更本身未增删任何 conformance 检查**——改动只有 `code-mapping.md` 一个纯 markdown 文件，不进编译面；临时探针测试文件仅用于取证双向证据，**已删除**，删除后闸门仍 PASS。

实测 `T0 194` 高于第一批的 `T0 183`，增量同样来自 `s7a2a-sql` 在途的 `analytics.x6` artifact 检查（其 `conformance/extensions/analytics.x6/expected/` 与 `internal/analytics/sqlgen*.go` 在两次跑之间继续增加）。**`T1 3` 与 `T2 13` 两批完全一致**，是可跨批比较的口径。T0 因并行使者持续变化，**不具跨批可比性**，不做「对齐某个数字」的调整。

### 闸门执行中的环境干扰（记录，不影响结论）

跑 conformance 期间，`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh` 被另一 agent 并发写入，导致 bash 在按字节偏移读取脚本时读到半截内容，报 `line 258: ./regress.sh: No such file or directory` / `unexpected EOF`。**这不是本批的失败，也不是脚本的缺陷**：该目录是未跟踪的（`?? .workbuddy/skills/`），且事后 `bash -n` 校验语法完整。第二次运行在并发写入窗口外完成，拿到完整 `PASS`。结论以那次为准。