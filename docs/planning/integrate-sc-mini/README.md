# 把 sc-mini 整合进父项目 software-compiler：执行总索引

**As-of：** 2026-10-17（按 [PROGRESS.md](PROGRESS.md) §0 / §2 / §3，第七次拆分之后）
**状态：** 22 个正式任务的**派发单元**均已收口（尚未交付 0）。任务书验收未全过见上表 **S6b**（相 3 仅编译器侧，D-45）、**S7b**（visits 内层孔，D-41）、**T12a**（crm-gin T2 hollow，GAP-008）。全量四 target `targets.x6`：**最后一次有档全绿 = 2026-10-15 实跑报告**（[T2-targets-x6-acceptance-evidence.md](reports/T2-targets-x6-acceptance-evidence.md)，`c8d82e9` 入库；跑的是脏工作区重建二进制，**无干净提交锚**）；**最后一次以干净提交为锚的全绿 = `7a9b00a`（2026-10-13）**。2026-10-17 在 `7ee9ce3` 复跑 `targets.x6` **为红**（`t2.behavior.crm.derived.customer` 请求 404，见 [核实报告](reports/verify-review-plan-completion-quality-2026-10-17.md) §C-1）。同一时刻一个代码 subagent。D-45 已裁 #24/#27/#28。#28-⑥ 已落地为 I18N-013（D-46 / R72）。T2 通用性审计 24 条仍不排期（D-39）。
**读者：** 执行这些任务的 subagent（例如 Composer 2.5）和审阅它们的人

本目录取代 `SC/docs/archive/plans/merge-sc-into-parent.md`（历史来源）。旧文档提出的"复制包 + 改写 import"路线已被否决，原因见 [`00-decisions.md`](00-decisions.md) §0。

---

## 1. 一句话目标

以父项目为底座：**前半段保留父项目**（薄 BIR、Go Pattern、CEL、spec/theory、conformance、SRA），**后半段吸收 sc-mini 已验证的机制并按父项目契约重新落地**（TIR、含 WireContract 的数据投影 DP、CrossCheck、target 词汇表机制、码表、分析轨）。CapIR → TIR 是拟定边界，须先由 S3-0 补齐输入契约；不把 sc-mini 的单角色 Go/SQLite 实现视为企业能力或多后端等价证明。

## 2. 三个路径（所有任务都使用这些绝对路径）

| 代号 | 路径 | 用途 | 能否改动 |
|---|---|---|---|
| `SC` | `/Users/edo/Projects/sc-mini` | 参考实现（Go 模块 `github.com/edo/sc-mini`，go 1.24） | 只读，包括 S0-adr；旧计划取代说明写在 WT 的 ADR |
| `PARENT` | `/Users/edo/Projects/software-compiler` | 父项目的主工作区（Go 模块 `github.com/Alan/SoftwareCompiler`，go 1.26.3） | **冻结，禁止任何写操作**，包括 stash、commit、checkout、格式化 |
| `WT` | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` | 迁移工作区：从 PARENT 的 HEAD `8a08cc8` 拉出的 worktree，分支 `integrate/sc-mini` | 所有改动都写在这里 |

S0 报告记录 PARENT 工作区有 40 项未提交改动（历史快照，不作为实时固定断言），其中有一个尚未完成的 Gin target（`internal/render/pipeline/{crud_backend,globals,ops}.go` 和 `docs/mvp/gin-target.md`）。这些改动**暂停且不带入 WT**。

## 3. 任务清单与依赖（唯一派发索引）

> **2026-11-24**：下表 22 项已交付。表内链接的任务单与报告已移入 git 标签 `docs-archive-2026-11-24`，取法见 [../ARCHIVE.md](../ARCHIVE.md)。当前唯一打开的计划是 [tasks/convergence-roadmap-2026-11-24.md](tasks/convergence-roadmap-2026-11-24.md)。

阶段 A/B 的依赖分别列出；“获批”是人工检查点，不是已完成状态。

| ID | 文件 | 依赖 | 性质 |
|---|---|---|---|
| S0-worktree | [任务](tasks/S0-worktree-baseline.md) | — | 环境（已完成，勿重建） |
| S0-adr | [任务](tasks/S0-adr.md) | S0-worktree、S3-0 获批 | 文档，获批后继续 |
| T0 | [任务](tasks/T0-conformance-compiler-layer.md) | S0-worktree | 代码 |
| S1 | [任务](tasks/S1-dp-two-layer.md) | S0-adr 获批、T0 | DP 与真实 HTTP 权限闭环 |
| S2a | [任务](tasks/S2a-diagnostics-registry.md) | S0-adr 获批 | 码表 |
| S2b | [任务](tasks/S2b-output-staging-once.md) | S0-worktree | once writer |
| S3-0 | [任务](tasks/S3-0-pattern-relanding-estimate.md) | S0-worktree | 调研，获批后继续 |
| S3a | [任务](tasks/S3a-tir-and-lowering.md) | S3-0 获批、S1、S2a | 按批准批次实现 |
| S3b | [任务](tasks/S3b-target-vocabulary-on-jet.md) | S3a 至少第一批、S2b | 四套 target 分批 |
| S3c | [任务](tasks/S3c-dp-l3-l4-crosscheck.md) | S3a 第一批、S1、S3b 所需 laravel/vue/vue-cap 模板 | L3/L4 |
| T12a | [任务](tasks/T12a-conformance-target-layers.md) | S2b、S3b 所验收模板、S3c | 验证机制与既有能力回归 |
| S3d | [任务](tasks/S3d-pipeline-cutover.md) | S3a 全部批次、S3b 四套 target、S3c、T12a 四套验证 | 人审后切换；不依赖 T12b |
| S4 | [任务](tasks/S4-reporting-metrics-breakdown.md) | A：S0-adr；B：A 获批、S3c、T12a | reporting RFC + 代码 |
| S5 | [任务](tasks/S5-declared-service.md) | A：S0-adr；B：A 获批、S3c、S2b、T12a | Service / export |
| S5b | [任务](tasks/S5b-action-contract.md) | S5 | Action RFC + 代码 |
| T12b | [任务](tasks/T12b-new-capability-scenarios.md) | T12a、S4-B、S5b-B | 新增能力迁移覆盖 |
| S6a | [任务](tasks/S6a-presentation-interaction.md) | S3c、S5b | 理论 + 代码，使用 T12a |
| S6b | [任务](tasks/S6b-i18n.md) | A：S3b（间接含 S1）；B：A 获批、T12a | i18n RFC + 代码 |
| S6c | [任务](tasks/S6c-remaining-bir-concepts.md) | S4、S5b | 仅 RFC |
| S7a | [任务](tasks/S7a-analytics-compile.md) | S4 | 分析编译 |
| S7b | [任务](tasks/S7b-analytics-laravel-runtime.md) | S7a、T12a | PHP 运行时 |
| S7c | [任务](tasks/S7c-gin-target.md) | S3b、T12a | Gin；新增能力只在对应任务完成后覆盖 |

```mermaid
flowchart TD
  S0w[S0-worktree] --> S0a[S0-adr]
  S0w --> T0
  S0w --> S2b
  S0a --> S1
  T0 --> S1
  S0a --> S2a
  S0w --> S30[S3-0]
  S30 --> S0a
  S30 --> S3a
  S1 --> S3a
  S2a --> S3a
  S3a --> S3b
  S2b --> S3b
  S3a --> S3c
  S1 --> S3c
  S3b --> S3c
  S2b --> T12a
  S3b --> T12a
  S3c --> T12a
  S3a --> S3d
  S3b --> S3d
  S3c --> S3d
  T12a --> S3d
  S0a --> S4A[S4-A RFC]
  S4A --> S4[S4-B]
  S3c --> S4
  T12a --> S4
  S0a --> S5A[S5-A RFC]
  S5A --> S5[S5-B]
  S3c --> S5
  S2b --> S5
  T12a --> S5
  S5 --> S5b
  T12a --> T12b
  S4 --> T12b
  S5b --> T12b
  S5b --> S6a
  S3c --> S6a
  S3b --> S6bA[S6b-A RFC]
  S6bA --> S6b[S6b-B]
  T12a --> S6b
  S4 --> S6c
  S5b --> S6c
  S4 --> S7a
  S7a --> S7b
  T12a --> S7b
  S3b --> S7c
  T12a --> S7c
```

**可并行**：S3-0、T0 与 S2b；S4/S5 的 RFC 与 S3 的代码；S6b-A 与 S4/S5。阶段 B 必须等待表中所有依赖，不因 RFC 提前完成而提前派发。

**双管线规则**：S3a 后 v1 的 TIR/lower/render/templates 冻结；S4 及以后新能力只进入 v2。v1 回归持续阻断，v2 已交付批次的失败同样阻断；未迁移能力显式 pending。v2 golden 与检查 ID 独立，检查 ID 加 `v2.` 前缀。不能将 v2 所有失败降为告警。

**切换规则**：S3d 只要求 v1 既有能力等价，不等待 S4/S5b/T12b。T12a 的四套 target 必需 T1/T2、原 PHP acceptance 全部实际执行且 skipped 为零；已交付新增能力也不得回归。切换前保存提交 SHA 和 v1/v2 快照，改名删除后 v2 产物逐字节一致。

### 当前状态与人工检查点

状态依据交付报告更新，不把“任务存在”写成已交付。

| 任务/检查点 | 当前状态 | 继续条件 |
|---|---|---|
| S0-worktree | 已完成，见 [报告](reports/S0-worktree.md) | 不重建环境 |
| 计划审查修订 | 已完成，见 [首轮报告](reports/plan-revision-2026-10-03.md)及[跨项目修订报告](reports/cross-project-plan-refinement-2026-10-03.md) | 已执行 |
| T0 | 已完成，见 [报告](reports/T0.md) | 后续任务用 `negative_patch` 声明负例 |
| S2a | 已完成，见 [报告](reports/S2a.md) + [码映射表](code-mapping.md) | 72 码表 + `scc codes` + 233 码映射。**基线 5→3** |
| S2b | 已完成，见 [报告](reports/S2b.md) | 首个真实 once 文件由 S5 声明 |
| S3-0 | 已完成，见 [报告](reports/S3-0-estimate.md) + [裁决记录](reports/S3-0-decisions.md) | — |
| R2 / F3 缺陷 | 已修复，见 [R2 报告](reports/S2b-r2-soft-delete-fix.md) / [F3 报告](reports/S3-0-f3-determinism-fix.md) | 遗留见 [gap.md](../../../gap.md) |
| S0-adr | ✅ **已获批**（owner 2026-10-04），见 [ADR-0001](../../rfcs/ADR-0001-integrate-sc-mini-foundation.md)（`accepted`）+ [报告](reports/S0-adr.md) | 17 项待决已闭合 5 项；剩余 12 项均为「方向已定、执行期细化」，**不阻塞实施** |
| S1 | ✅ **已交付**（P1/P2/P3 + F5；F7 已裁决），见 [P1](reports/S1-P1.md) / [P2](reports/S1-P2.md) / [P3](reports/S1-P3.md) / [写路径修复](reports/write-path-validation-fix.md) | F7 已裁决：**嵌套关联资源默认不序列化**，验收改判 N/A，见 [裁决](00-decision-f7-nested-relation-2026-10-05.md)（owner 2026-10-05） |
| S3b | 🔄 **批次 1 / 批次 2 / laravel-cap / vue-cap 已交付**（批次 1：v2 渲染管线核心 `internal/render/v2` + laravel v2 target `templates/laravel.v2` + runV2 渲染接线 + 加载期三反例校验 + once 接通，见 [报告](reports/S3b-laravel.md)；批次 2：vue v2 target `templates/vue.v2` + runV2 前端渲染接线（显式 `--frontend` 才渲染、双端同一 staging/publish 路径）+ 前端闭集负例与加载期校验测试 + npm typecheck/build Docker 实测 + v1/v2 前端 diff 三分类回归 0，见 [报告](reports/S3b-vue.md)；laravel-cap：`templates/laravel-cap.v2` + 通用 scope/slot 驱动 + numeric 窄化七舍入 + Resource 走 SRA `visibleFields` + 真实 HTTP 11/11 与 NumericInput 18 cases，见 [报告](reports/S3b-laravel-cap.md)；vue-cap：`templates/vue-cap.v2` + keywords/分页/复合精度与六平面地址 + TDesign DialogPlugin + npm build 实测，见 [报告](reports/S3b-vue-cap.md)）；词汇表三项前史见 [报告](reports/S3b-vocabulary-fixes.md) | 四套 target 词汇已交付；**四 target 全量 T1/T2 与 T12a 行同一口径**（最后有档全绿 = 2026-10-15 实跑 `c8d82e9`；干净提交锚 = `7a9b00a`；`7ee9ce3` 复跑为红，见核实报告 §C-1；crm-gin T2 见 GAP-008）；migration 关键词索引**已于 `ceed555`（R25 批 `r25-migidx`）补齐**；PS/DP 完整呈现消费归 S3c |
| RFC-0017 | ✅ **三批次全交付**（单位表 + 整数化 + 负例 golden），见 [批次 1](reports/RFC-0017-batch1-spec.md) / [批次 2](reports/RFC-0017-batch2-impl.md) / [批次 3](reports/RFC-0017-batch3-conformance.md) | message 覆盖 **45/45** |
| S3a | ✅ **S3a-0 / S3a-1 / S3a-2 / S3a-3 / S3a-4 / S3a-5 全部交付（含收尾实现批，2026-10-09）**：S3a-0（①②反向依赖已解 · `--pipeline v1\|v2` · tir2 骨架 · CapIR 完备输入契约+契约 golden；pass→bir 方案 B 已裁决）+ S3a-1（v2 管线接线 `runV2` · `internal/lower` 首批 lowering：crud/lookup/lifecycle/soft-delete → backend.ir.v2.yaml / frontend.ir.v2.yaml · 3 样例 v2 golden · D1 走前端可见清单闭合 · v2 闭集注册入口 + Constraint.Kind 注册 · CLI v2 适配）+ S3a-2（关系与 lifecycle 完整化：master-detail/tree lowering 与删除策略叠加 · terminal 状态拒绝 = 端点结构化 guard，**GAP-006 v2 侧闭合** · FieldRules 执行语义（StateRules + 页面 lifecycle 切片）· `v2.relation_strength` 闭集注册 · v2 golden 扩到 5 样例 · v2 lowering 侧 strength/on_delete 闭集校验）+ S3a-3（权限与分区：rbac/ownership/field-security/org-scope/sharing/multi-company lowering · `ownership_deny` guard（Guard 第二族）· SoD/RequiredOwner/OwnershipTarget 载体 · 字段级授权 D1/D2 分类（裁剪 + 运行时过滤双路）· org-scope 闭集 ScopeGrant 与 sharing 结构化骨架 · 分区 PartitionPolicy · `v2.guard_kind`/`v2.org_scope_kind` 闭集注册 · v2 golden 扩到 6 样例）+ S3a-4（复合类型 lowering：address 六平面展开与卫星常量 · money/quantity bigint 整数存储与 Numeric{ToBase,UnitScale} 载体 · `tir2.Field/ReadKey/PageField` 复合载体 · numeric 加入 `v2.validation_constraint_kind` 闭集 · procurement v2 golden）+ S3a-5（14 项未消费能力盘点与处置登记：Z01–Z13 专题占位 · document-flow 批次归属遗漏转 [收尾子批](reports/S3a-documentflow.md) · **收尾实现批已交付（2026-10-09：CapIR 级探针 · pending 按子能力拆分（validation）· KERN-017 强语义"声明未执行"warning · attachment/validation 两个死路径修复，见 [S3d-prebatch 报告](reports/S3d-prebatch.md)）**）+ S3a-documentflow 收尾子批（声明式 derive：capir DeriveMapping · pass 契约快照 · lower/tir2 documentflow 载体 · 两套 Laravel 与 Vue derive 切片 · LED-full 双后端专用 HTTP 3/3 · **完整原 acceptance 失败于 seed tenant 缺参 422，修复归 T12a**），见 [S3a-0 报告](reports/S3a-0.md) / [S3a-1 报告](reports/S3a-1.md) / [S3a-2 报告](reports/S3a-2.md) / [S3a-3 报告](reports/S3a-3.md) / [S3a-4 报告](reports/S3a-4.md) / [S3a-5 报告](reports/S3a-5.md) / [documentflow 报告](reports/S3a-documentflow.md) | S3a 收尾实现批已交付（2026-10-09）；v2 渲染归 S3b；专用能力（通知/审计/审批等 14 项）保持 pending + 探针锁定，不视为运行时能力交付 |
| S5 | ✅ **A + B 全部交付**：A 已获批（owner 2026-10-05，[裁决记录](00-decision-rfc0018-0019-review-2026-10-05.md)）：[RFC-0019](../../rfcs/RFC-0019-declared-service-export.md)（`accepted`）+ [报告](reports/S5-A.md)；B 已交付（2026-10-09，11 commit `9538011→56e7da9`）：Declared Service（`capabilities:` 应用级注册表 → CapIR ServiceCap → tir2.Service → laravel v2 Contract/Impl/Provider 三件套 + once，**首个真实 once 文件**）+ export 投影（列 = L1 读投影 ∩ 字段授权、CSV 流式、`scope.range` 消费 S4 ranges）+ once ABI golden（篡改契约签名双通道检出）+ `service.x6` 66 checks 全绿；CAP-011..022 号位核对通过，见 [报告](reports/S5-B.md) | usable_in 单值闭集盲区维持 blind-spot 登记（转正条件定于 [RFC-0020](../../rfcs/RFC-0020-action-contract.md) §12）；CAP-022 校验下沉 lower 层已注释登记；报告与检查点原误置仓库根 `reports/`，2026-10-09 迁回本目录 |
| S4 | ✅ **已交付**（阶段 A 获批 owner 2026-10-05 + 阶段 B 代码 2026-10-09）：[RFC-0018](../../rfcs/RFC-0018-reporting-metrics-breakdown.md)（`accepted`）+ [报告 A](reports/S4-A.md) + [报告 B](reports/S4-B.md)：Pattern 闭集校验与 CapIR 投影（CEL 出口 EXPR-PROJ-001）、v2 lowering（tir2 metrics/ranges/dimensions/breakdowns 载体）、DP L1 授权裁剪（PAT-RPT-028）+ L4 StatsShape/BreakdownShape、laravel/vue v2 模板渲染 stats/breakdown 端点与前端读取、`storage.aggregates`（median query 形态）/`storage.buckets` 词汇表、crm 样例 Visit 实体 + 三层 golden 归因重生成、**双方言 SQL golden**（产物真实 SQL 于 SQLite + MySQL 8 实跑 26/26）、`reporting.x6` conformance（27 负例覆盖全部活跃 PAT-RPT 错误码 + EXPR-PROJ-001）、T2 metrics 场景窗口恒等式实跑全绿 + 证伪 | 实跑抓到并修复 3 个真缺陷：reporting 路由被 apiResource 遮蔽（404）、产物模型 fillable 丢 created_at、PAT-RPT-028 状态 drift（Reserved→Active + 负例）；median breakdown 为能力边界（显式 build failure）；BIR 无可声明时间字段 → bucket 维度待 BIR 0.3；CEL→SQL 归 S7a |
| S3c | ✅ **已交付**（见 [报告](reports/S3c.md)）：L3 请求面接入编译（DP 单源键集 × lower 物理列 join，`capir` 分页注释按"crud 基线 20/100 生效"归因修正）+ L4 WireContract（`internal/projection/wire`；L1–L3 留在 projection，`go list -deps` 证明无反向依赖；ReadShapes 逐字取 DP L2；产物 `data.projection.yaml` `views:/entities:/wire:` 三段）+ CrossCheck 七条逐项裁决（WIRE-001 独立保留并以 `wire.x6` 负例入 conformance，WIRE-002/003/004 构造保证 + 回归护栏，WRN-006/WIRE-014/015 延后 PS）+ 四套 v2 模板只读 L4（api.ts path 与 resource toArray 键集均来自 wire sources，`TestWireIsReadOnly` 证明不回写 frontendTIR.Types）+ G4 搜索列静默丢弃改显式 error | stats/breakdown 数据来源已由 S4-B 闭合；command/export Source 归 S5；WIRE-014/015 与 WRN-006 随 PS 接入启用 |
| S5b | ✅ **已交付**：A 阶段 [RFC-0020](../../rfcs/RFC-0020-action-contract.md)（`accepted`，owner 2026-10-09）+ B 阶段 B-1..B-6（Action 六环闸门 · command effects 单事务 · vue v2 前端动作面 · `actions.x6`），见 [报告 A](reports/S5b-A.md) / [报告 B](reports/S5b-B.md) | 见 R61 §2 |
| S6a | ✅ **已交付，三批已收口**：阶段 A 已接受（D-37）。①`1cec514`（labels 派生重构 + 行级命令/selection UI + 呈现形状断言）；②批次 3 的 `stat-bar`/`breakdown-table` **已接通**（由 **S4-B**：生产 `internal/projection/wire/wire.go:673`/`:702`；消费 `templates/vue.v2/overlays/list.vue.jet:213`/`:242`（vue-cap 同）；门控 `internal/render/v2/pipeline_frontend_realtemplate_test.go:200`/`:228`）；③批次 1 = [报告](reports/S6a-B1.md) + [收口](reports/S6a-B1-closeout.md)（`PRES-023`/`070`/`071`/`072`/`073` 五码已注册且有抛出点；`InteractionRule` 在 Go 源码 0 命中；`interact.x6` 10 负 + 1 正）；④批次 2 = [报告](reports/S6a-B2.md)；⑤批次 3 = [报告](reports/S6a-B3.md) + [收口](reports/S6a-B3-closeout.md)（`vue-cap` 分支接通 + enum 闭集前端生效；两条门控 `…DataPathIsL4` 与 `…ReadTheApiClient` 已改为遍历两目标）。`ps:interaction`/`ps:overlay` 已 doc-only 退休。⚠️ S3d 切片 C 的 `ps:blocks` = form `field-group`，与 dashboard 块不同物 | 见 [PROGRESS.md](PROGRESS.md) §0、§3（#24 已闭合，R71） |
| S6b | ✅ **已交付，阶段 B 有阻塞**：阶段 A 已接受（修订 [RFC-0007](../../rfcs/RFC-0007-i18n-localization.md)，纯文档，见 [报告](reports/S6b-A.md)）；阶段 B 已交付（[报告](reports/S6b-B.md)）：相 0 版本位 0.6 · 相 1 静态轨 · 相 2 两 target 产物 · 相 4 `scc i18n scaffold` once 均完成；🔴 相 3 仅编译器侧完成（`storage.i18n` 无任何 target 声明）。#28 已由 D-45/D-46/R72 裁完（⑥ = `I18N-013`）；其余按 D-45 不做。RFC-0007 已 `accepted`（D-35），正文是 §11。`BIR-033/034/035` 已改为暂不迁移（D-39），不注册 `KERN-023/024/025` | 见 [PROGRESS.md](PROGRESS.md) §0、§3 #28 |
| S6c | ✅ **计划任务已完成**（任务书只要求 RFC）：[RFC-0022](../../rfcs/RFC-0022-remaining-bir-concepts.md) 已 `accepted`（D-30）。不另派实现批 | 见 [PROGRESS.md](PROGRESS.md) §0 |
| S7a | ✅ **已交付（计划范围）**：S7a-1 ✅（分析轨骨架 + 共享词汇 accessor + 码注册 + `analytics.x6`，见 [报告](reports/S7a-1.md)）· S7a-2a ✅（SQL 双方言 + `analytics.json` 产物闸门，见 [报告](reports/S7a-2a.md)）· S7a-2b 切片 1 ✅（`catalog.json` 投影，`21903f4`，见 [报告](reports/R22-s7a2b-catalog.md)）；S7a-2b 已收尾（`86dbe01`，once）。O3 / WIRE-014 按 D-32 不做。不加版本戳（D-33）。计划范围已交付，无剩余批次 | 见 [PROGRESS.md](PROGRESS.md) §0 |
| S7b | ✅ **已交付**：编译器侧第一片（`c914bea`）；PHP 第一片（[S7b-B](reports/S7b-B.md)）与 GROUP BY 形状（[S7b-C](reports/S7b-C.md)）在 `1b05ee4`。visits 内层孔仍只声明、不补 | 见 [PROGRESS.md](PROGRESS.md) §0 |
| S7c | ✅ **已交付**（`b56ef72`，补 `794cb36`）：Go/gin 第二后端 target（词汇表 · overlay · once ABI · T1 检查），见 [报告](reports/S7c.md) | 见 R61 §2 |
| T12 / T12a / T12b | T12a ✅ **机制已交付**（2026-10-08，`reports/T12a.md`）：`targets.x6` 分层（T1 `verify:` + T2 `runtime:`/scenarios）+ 三样例/cap 条目历史实跑（2026-10-08/09 见下方快照行）。**四 target 全量 T1/T2**：最后有档全绿 = **2026-10-15 实跑报告**（`c8d82e9` 入库；脏工作区重建二进制，**无干净提交锚**）；最后以干净提交为锚的全绿 = **`7a9b00a`（2026-10-13）**；**`7ee9ce3`（2026-10-17）复跑为红**（T2 派生场景 404）；**crm-gin** 行为层登记 hollow（`scenarios: false`，[GAP-008](../../../gap.md)） | 排「今日证据」批重跑 `targets.x6` 前，不以 22/22 计数暗示四 target 今日仍绿 |
| T12b | ✅ **已交付**（`4a2180c`）：四个新增能力行为场景（Service effect / 事务回滚 / 授权键集 / 行级拒绝）+ 新增能力迁移矩阵登记，见 [报告](reports/T12b.md) / [selection-binding](reports/T12b-selection-binding.md) | 见 R61 §2 |
| S3d | ✅ **已完成**（owner 2026-10-14 裁定）：走「先补 v2 前端投影载体，再删 v1」；**B 批（删 v1）已合入主线**（`5a6c19b`，报告 `088fd0f`）、**C1 改名已合入主线**（`a589e9d` + `fc6c2d3`：`internal/tir2`→`internal/tir` + `*.ir.v2.yaml`→`*.ir.yaml`）；**C2 已合入**（`37c2d2b`）。切换动作已完成，v1 管线已删 | 见 [PROGRESS.md](PROGRESS.md) §0 |
| 工作区收尾 | ✅ **已完成**（2026-10-08）：在途工作按 10 个 commit 归属提交、WIRE-007 锁步修复、复验全绿，见[报告](reports/workspace-closure-2026-10-08.md) | prespec 拆包与 AGENTS.md 覆盖两处发现待 owner 确认（报告 §4.2/§4.3） |

### 进度快照（2026-10-17，按 [PROGRESS.md](PROGRESS.md) §2）

按 §3 的 22 个正式任务计数。下面 2026-10-08 / 10-09 的复验行是历史记录，不是当前断点。

| 指标 | 数值 |
|---|---|
| 正式任务总数 | 22 |
| 派发单元已收口 | 22：上表均有交付报告或 owner 裁决（含 S3d、S6a、S6b、S7a、S7b） |
| 任务书验收未全过 | S6b 相 3 动态轨（D-45）· S7b visits 孔（D-41）· T12a/crm-gin T2（GAP-008） |
| 尚未交付 | 0 |
| 按派发单元计数 | 22/22。**不代表**能力完备、验收全过或剩余工时 |
| 全量 `targets.x6` 最后绿 | 有档全绿 = 2026-10-15 实跑（`c8d82e9`；脏树重建二进制，**无干净提交锚**）· 干净提交锚 = `7a9b00a`（2026-10-13）· **`7ee9ce3`（2026-10-17）复跑为红**（`t2.behavior.crm.derived.customer` 404，见核实报告 §C-1）。距 HEAD 的提交数随 HEAD 移动，⛔ 抄死数字，复核命令见核实报告 §G |
| 当前断点 | D-45 已裁。#24/#27 已闭合。#28-⑥ 已落地为 I18N-013（D-46 / R72）。T2 审计 24 条仍不排期（D-39） |
| 2026-10-08 现场复验（工作区收尾） | `go build -o /tmp/scc-wt ./cmd/scc` 成功；`/tmp/scc-wt conformance` 50/50 全绿 exit 0；`go test -count=1 ./...` 全部通过（含新注册 WIRE-007 后的 `internal/diagnostic` 锁步与 `internal/projection`）。PHP/四套 target 最终验收未在该次复验中运行 |
| T12a 验收（2026-10-08） | `targets.x6`：T0 50/50、T1 4/4、T2 6/6、skipped 0；`go test -count=1 ./...` 全绿；`internal/conformance` 工具链字面量 grep 零命中；原 PHP acceptance v2 管线 125 条断言实际执行 |
| S4-B 验收（2026-10-09） | `reporting.x6` 27/27（T0 77/0）；`targets.x6` T0 50/0 + T1 4/0 + T2 7/0（含新 `crm_metrics_windows` 场景）；双方言 SQL golden（SQLite + MySQL 8 docker 实跑产物 SQL）26/26；`wire.x6` 51/51；conformance 50/50；`go test -count=1 ./...` 全绿 |
| S3d 前置收尾验收（2026-10-09） | `targets.x6` 最终复跑 T0 50/0 + T1 12/0 + T2 13/0（crm-cap 条目：T1 3 检查含 service_contracts + T2 5 场景 + once_abi，0 skipped，exit 0）；`wire.x6` 51/0、`reporting.x6` 77/0、`service.x6` 66/0、conformance 50/0；`go test -count=1 ./...` 全绿（含新增 capabilities_probe / onceabi_crmcap） |

2026-10-05 至 2026-10-08 的在途工作（S3a-4、S3a-5/documentflow、S3b 两套 cap、S3c L3 起步）已于收尾时按批次归属提交，见[工作区收尾报告](reports/workspace-closure-2026-10-08.md)。S3c L3/L4/CrossCheck/模板接线/G4 已于 2026-10-08 交付（[报告](reports/S3c.md)，conformance 50/50 + `wire.x6` 负例 51/51）。T12a 已于 2026-10-08 交付（[报告](reports/T12a.md)，`targets.x6` T0 50/50 + T1 4/4 + T2 6/6、skipped 0）。S3a 收尾实现批、T12a cap 对条目与 T12a 映射清尾已于 2026-10-09 随 S3d 前置收尾批交付（[报告](reports/S3d-prebatch.md)）。核心剩余工作见 [PROGRESS.md](PROGRESS.md) §2.2 与 §3：#24/#27 已闭合；#28-⑥ 已落地为 I18N-013（D-46 / R72）。T2 仍不排期。

每个任务结束时更新本表的任务状态、报告链接和当前检查点；未完成任务保持 pending，不宣称整合已落地。

### 当前依赖检查点

ADR 已于 2026-10-04 获批；S1/S2a 已交付，不再等待 ADR。S4/S5 的 RFC 已获批，其代码阶段（S4-B → S5-B）**均已交付**（见上表）。

S3c 所需 laravel/vue/vue-cap 模板已交付，S3c 本体已交付（L3/L4/CrossCheck/模板接线，stats/breakdown 消费已由 S4-B 闭合，command/export 消费归 S5）；T12a 机制已交付，**四 target 全量 T1/T2 与 README 快照同一口径**（最后有档全绿 2026-10-15 / `c8d82e9`，干净提交锚 `7a9b00a`；`7ee9ce3` 复跑为红；crm-gin T2 见 GAP-008）。S4-B 已于 2026-10-09 交付（[报告](reports/S4-B.md)，reporting.x6 27/27 + 双方言 SQL golden + T2 窗口恒等式实跑全绿）。S3d 前置收尾批已于 2026-10-09 交付（[报告](reports/S3d-prebatch.md)，targets.x6 复跑 T0 50/T1 12/T2 13 全绿 0 skipped，**非**四 target 全量终态）；当前剩余见 [PROGRESS.md](PROGRESS.md) §2.2 与 §3。

### S2a 交付时遗留（历史记录）

以下为 S2a 交付时的历史记录，之后已有修复与裁决；不能据此断言当前仍有三个失败。当前全量 Go 测试已通过，具体关闭证据见后续 cleanup/fixture 报告；仍未关闭的能力归属由 S3a-5 核对。

| # | 项 | 归属建议 |
|---|---|---|
| 1 | **`PAT-ATT-*` vs `PAT-ATTC-*` 第 4 处漂移**：`attachment.yaml:283-423` 声明 `PAT-ATTC-001~004`，`attachment.go` 发 `PAT-ATT-001~003`。锁步测试首次运行即抓到 | S3b（改任一侧都变动可观察输出） |
| 2 | **crud+search 无法合并**：`merge.go:66` 的 `endpointIndex` 只按 `Resource` 索引，加剧因素是 `crud.go:48` 用 `"/"+path` 而 `:37` 用裸 `path`。⚠️ **目前无生产样例触发**（实测所有 BIR 源无一引用 `search`），但 `search` 是 28 个已注册 Pattern 之一 | S3b（动 CapIR 形状与 goldens） |
| 3 | **`TestDefaultRegistryHasExpectedPatterns` 归属错配**：ADR §11 D-code-2 写「归 S2a」，但修正需 registry 语义裁决（28 个名字的精确集合），S2a 无法独立完成，故未动 | 改挂 S3b 或明确授权 |
| 4 | **`ACT-*` / `CAP-*` 边界尚不存在**：父项目 41 个 Pattern 码中 `CAP`/`ACT` 均为 0，映射表已给它们排 20 个号 | S5 启动时确认未被抢占 |
| 5 | **spec 条款号判据**：`L1-*`/`L2-*`/`PROC-TRACE-001` 是条款号；**`PAT-INV-001`/`PAT-CONFLICT-001` 是真诊断码**（任务书原把它列为需排除，是错的） | 已在码表报告 §5 记录判据与双向守卫测试 |

**基线变化**：5 → 3 处失败（消除 `TestExpandEntity_DuplicatePattern`、`TestExpandEntity_MultiPatternMerge`）。剩余 3 处按名称核对均属既存。`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` **仍失败，但失败原因已从「fixture 缺 filter_operators」变为准确的「crud+search 无法合并」**——S2a 没有为了变绿而改断言或删 Pattern。


### 已交付机制速查

后续任务直接复用，不必重造：

| 机制 | 位置 | 用法 |
|---|---|---|
| 补丁负例 | `internal/conformance`（`negative_patch.go`） | 在 extension manifest 写 `base` + `patches`（JSON Pointer）+ `expect_codes` + `expect_no_publish`，不再复制 fixture 目录 |
| 闭集覆盖 | `internal/conformance.CheckClosedSetCoverage` | 断言闭集每个取值都改变产物；引入新闭集时注册到自己的检查 |
| 产物归属 manifest | `.scc-manifest.json`（`internal/compile/manifest.go`） | 遍历 staging 全树生成，`mode` 为 `generated` / `written_once` / `preserved` |
| once 声明 | overlay `registry.yaml` 的 `once:` | 声明归开发者所有的产物路径；S5 声明 Laravel service impl |

### 本机 shell 陷阱（实测，跨 agent 协作须知）

本机**无 `rg` 二进制**。BSD grep 有两处会**静默返回错误结果**（不是报错）：

| 写法 | 期望 | 实测 | 结论 |
|---|---|---|---|
| `grep -c 'alpha\|beta'` | 3 | **0** | BRE 不支持 `\|` 交替，须用 `grep -E` |
| `grep -c '\bbeta'` | 1 | **0** | **BSD grep 也不支持 `\b` 词边界**（原纪律只警告了 `\|`） |

后果：凡需要「应为空」或「应命中」的校验，用 shell `grep` 会得到**假阴性**——明明存在的行被判定为不存在，进而误导后续判断。**跨 agent 派发时不得假设 `rg` 可用**；优先用 Grep 工具，否则用 `grep -E` 并对关键结论改用其他手段二次验证。



## 4. 每个任务通用的执行纪律（任务文件不再重复）

1. **先读后写**：先读完任务文件"必读"一节列出的文件，再动手。必读里的行号可能因格式化而漂移，以符号名为准。
2. **只在 WT 里改**；SC 和 PARENT 始终只读（S0-worktree 的已完成环境操作见历史报告，不重复执行）。
3. **改动范围紧贴任务**：任务文件"不做"一节列出的内容，即使看起来顺手也不要做。发现任务以外的问题，记到交付报告的"发现"一节。
4. **负例先行**：每个新诊断码都先写一个触发它的测试，确认改动前不触发、改动后触发。
5. **新增的闭集取值必须改变产物**：如果加了一个枚举值，产物却不变，说明这个值是死的，要么接通，要么删掉。
6. **golden 不直接全量刷新**：先生成新产物，与旧 golden 逐行 diff，每条增删都能归因于本任务的语义；裁剪、重命名或 IR 替换允许必要删除，不用“删除约为零”掩盖正确变更，然后再落盘。
7. **硬闸门**：在 WT 里先 `go build -o /tmp/scc-wt ./cmd/scc`，再跑 `/tmp/scc-wt conformance`。v1 与已交付 v2 检查必须全绿，未迁移能力显式 pending。`go test ./...` 按 S0 的测试名称和失败原因逐项核对：不得新增失败或改变既有失败原因，修复项单独登记；总失败数下降不能抵消新增回归。
8. **验证陷阱**：
   - macOS 的 BSD grep 不支持 `\|` 作交替，"或"检索必须用 `grep -E` 或 `rg`，否则会静默返回空。
   - zsh 下 `--include=*.yaml` 必须加引号。
   - 仓库根目录下的 `scc` 二进制可能已过期，一律现编到 `/tmp`。
   - 只对自己改过的文件跑 `gofmt`，不要格式化整个仓库。
9. **文档不超前于代码**：文档里写"已接线"的，代码必须已经接通。
10. **停止条件**：遇到以下情况立即停下，把现状和问题写进交付报告，不要绕过：
    - 任务文件里写着"停下等人审"；
    - 必读文件里的事实与任务描述矛盾；
    - 需要改动"不做"清单里的内容；
    - 同一个失败尝试了两次都没有新进展。
11. **交付报告**：每个任务结束时，在 `WT/docs/planning/integrate-sc-mini/reports/<任务ID>.md` 写一份报告，包含：改了哪些文件、验收命令和输出摘要、golden diff 摘要、新增或变更的诊断码、"发现"（任务外的问题）、未完成项。

## 5. 术语（全程统一）

| 术语 | 含义 |
|---|---|
| BIR | 业务 IR，作者写的业务模型。保持"薄"，语义由 Pattern 展开 |
| CapIR | 能力 IR，承载 Kernel 语义快照及 Pattern 展开后的可移植能力，不含物理表名或框架词法 |
| TIR | 目标 IR（backend / frontend），可移植的技术形状，不含语言拼写 |
| PS | Presentation Spec，`presentation.yaml`，决定"呈现什么、什么形状"，不能引入业务规则 |
| DP | Data Projection，数据投影：页面要呈现什么数据，编译器就编出供给它的 API。分四层：L1 每个视图的读写投影；L2 每个实体的聚合（ReadShape）；L3 请求限定（过滤、排序、分页）；L4 线缆形状（WireContract） |
| WireContract | DP 的 L4：线上的 method、path、JSON 键集、统计格子。**不要**叫 projection |
| projection | 只指数据投影 DP |
| CrossCheck | 跨阶段一致性校验，归入 DP 的校验部分 |
| 闭集谓词 | sc-mini 的结构化 Predicate/Consequent，可以同时编译到前端、SQL、后端 guard |
| CEL | 父项目的表达式语言（cel-go），只在单一运行时求值 |
| once | 编译器只在文件不存在时写一次，之后归开发者所有 |
| T0 / T1 / T2 | 验证分层：T0 编译器层，与 target 无关；T1 target 静态层；T2 行为层，场景与 target 无关、按 target 执行 |

## 6. 派发任务时的提示词模板

```text
你在执行 sc-mini → software-compiler 整合计划中的一个任务。
先完整阅读以下 WT 权威文档：
1. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/README.md
2. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/00-decisions.md
3. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/tasks/<任务文件>.md
只在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 中修改文件。
原 DP 计划、审查和勘误均为历史背景，不叠加成执行规格；按任务正文执行。
按验收逐条自证；遇到停止条件就停下并写交付报告。报告之后更新总索引的状态与检查点。
```

本文仅提供派发模板，不自动授权创建 subagent。旧 T12 文件仅为链接兼容入口，不在任务清单中派发。
