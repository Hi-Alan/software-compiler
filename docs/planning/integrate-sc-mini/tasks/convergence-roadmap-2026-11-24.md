# 收敛路线图（2026-11-24）

> **Doc-status:** plan
> **As-of:** 2026-11-24
> **Authority:** yes（仅限本路线图的阶段顺序、入口条件与判定门；裁决依据见 [../reports/DECISION-2026-11-24-convergence.md](../reports/DECISION-2026-11-24-convergence.md)）

## 1. 目标

验证一条核心假设：对结构和规则密集的企业软件，「AI 写 Business IR 加确定性编译」在总成本和可信度上优于 AI 直接写代码。不服务于验证它的工作一律推迟。

## 2. 范围与非目标

| 保留并投入 | 冻结（owner 2026-11-24 已确认，简报 Q2 A） |
|---|---|
| 一个参考栈 | 新 Pattern、新 Target |
| AI 写 Business IR 的闭环 | Interaction Pattern、analytics、i18n 动态轨 |
| `scc diff` 审查报告 | Domain DSL、WASM、声明式 Registry |
| 逃生口机制、模型演进迁移 | BM Editor 的新编辑功能 |
| realsee 盲测与对照实验 | 规范与 RFC 的对账工作 |

另两项已裁：`spec/` 条款不动，只停掉规范对账（Q3 B）；不删模板变体，只停止向变体与 `gin` 同步新功能（Q4 B）。

**当前阶段**：P0 已完成（2026-11-24）；P1 在 W0。

AI 闭环不做成编译器内的 AI Pass。做法是给现有编码 agent 一份技能说明，让它把 `scc validate` 和 `scc diff` 当工具调用。

## 3. 批次

```mermaid
flowchart TD
    P0[P0_定案与冻结] --> P1[P1_执行realsee盲测]
    P1 --> G1{判定门1}
    G1 -->|"A或B档"| P3[P3_逃生口RFC与最小实现]
    G1 -->|"A或B档"| P4[P4_scc_diff审查报告]
    G1 -->|C档| Shrink[收缩定位]
    P3 --> P5[P5_对照实验]
    P4 --> P5
    P5 --> G2{判定门2}
    G2 -->|达标| Unfreeze[按数据解冻]
    G2 -->|不达标| Shrink
```

| 阶段 | 入口条件 | 产出 | 完成判据 |
|---|---|---|---|
| **P0 定案与冻结** | 本文件与简报落盘 | owner 对简报五问的回复（或过期按默认） | D-52 的复盘结论栏写入五问结果 |
| **P1 realsee 盲测** | P0 完成 | 按 [../../realsee-blind-audit/PLAN.md](../../realsee-blind-audit/PLAN.md) 的 W0 至 W3：权重表、手写 Business IR、判定表、三项指标 | 该计划 §7 的表填入实数并给出 A、B、C 档位 |
| **判定门 1** | P1 完成 | 分流决定 | A 或 B 档进入 P3 与 P4（B 档同时解冻声明式 Registry）；C 档收缩定位并停止 P3 至 P5 |
| **P3 逃生口** | 判定门 1 通过 | 一份 RFC 加最小实现，范围见 §4 | 盲测中判为「无落点」的点按新机制重判，模型外扩展报表可由 `scc` 输出 |
| **P4 审查工具** | 判定门 1 通过；与 P3 文件域不重叠，可并行 | `scc diff <旧> <新>`，输出 JSON 与 Markdown | 对 realsee 的三次真实变更各出一份报告，人工确认风险分级无漏报 |
| **P5 对照实验** | P3、P4 完成 | 同一组真实变更在两条路径下的 token、耗时、缺陷数、人工审查时间 | 阈值在实验开始前写入本文件并单独提交 |
| **判定门 2** | P5 完成 | 去留决定 | 达标则按数据逐项解冻；不达标则收缩为更窄的定位 |

P1 沿用盲测计划的全部红线，其中「禁止修改 `internal/**`、`templates/**`、`spec/**`、`docs/rfcs/**`」决定了 P3、P4 不能提前。简报 Q5 的增补须在权重表冻结提交之前写入盲测计划的修订节，写法是追加，不改写原文。

P4 的 `scc diff` 报告含四部分：语义 diff（实体、字段、关系、Pattern 参数，含重命名识别）；展开后的影响（动作、权限矩阵、状态机、破坏性数据库变更）；风险分级（权限放宽、删列、状态转移变更须人审）；扩展能力清单。BM Editor 只渲染该报告，现有编辑功能冻结但不删。

P5 的任务集取自 realsee 的 git 历史（569 个提交），对比「AI 写 Business IR 加 `scc`」与「AI 直接改 Laravel 与 Vue」。

## 4. 逃生口设计要点（P3 的输入，owner 已认可）

**现状**。契约、接口与实现分离、单一表驱动执行器都已存在：`capabilities:` 声明服务；编译器每次重写接口，实现文件只生成一次；所有 effect 在同一事务内按声明顺序同步执行。

**三个缺口**

| 缺口 | 现状证据 | 后果 |
|---|---|---|
| 挂载点只有一处 | `internal/capir/service.go:17` 的 `usable_in` 闭集只有 `action_effect` | 自定义校验、计算、查询、页面区块无处可挂，只能整块重写 |
| 编排很弱 | `internal/bir/types.go:224` 绑定挂在 action 上；`internal/bir/types.go:234` 只有同步模式 | 上一步输出传不到下一步；外部调用发生在数据库事务内 |
| 缺反向接口 | 实现类只收到标量参数 | 逃生代码只能直接用 ORM，绕过权限与不变量 |

**编排闭集**。允许：按序步骤；每步一个能力调用并带自己的绑定（可引用前一步输出）；可选 `when` 条件；模式为同步或事务提交后；出错策略为中止或继续。不允许：循环、任意分支、变量、人工等待。判定规则：审查者需要看到的顺序放模型；需要等待的拆成状态机的状态；需要循环或算法的放进能力内部。

**粒度靠可见，不靠禁止**。能力声明自己读写哪些实体、调哪些外部系统；实现只经受控领域接口访问数据，越界由生成的架构检查报出；`scc diff` 标出作用范围大的能力；编译输出模型外扩展报表。

**逃生阶梯**（表头对齐对象：HEAD `6f4c1ee` 的代码；As-of 2026-11-24）

| 级 | 形态 | 状态 |
|---|---|---|
| 1 | Pattern 参数、CEL 表达式 | 已实现 |
| 2 | 纯函数，用于校验、计算字段、前置条件 | 未实现（规范有形状） |
| 3 | 服务作为同步 effect | 已实现 |
| 4 | 事务提交后的 effect，可重试 | 未实现（RFC-0020 裁决 8 推迟） |
| 5 | 事件或定时触发 | 未实现（`spec/05` §2.1 标为未定义） |
| 6 | 前端插槽：字段控件、页面区块 | 未查证 |
| 7 | 整页或整端点自定义 | 最后手段，须登记 |

**实现顺序**（只建盲测数据里出现的级）：每个 effect 独立绑定、步骤输出传递、`when` 条件；事务提交后模式；受控领域接口；模型外扩展报表并接入 `scc diff`。执行器保持表驱动、每个 Target 一份运行时实现，模板只输出步骤表。

## 5. 验收

- P1：盲测计划 §7 三项指标为实数，10% 独立复判分歧率不超过 20%。
- P3、P4：全量 `go test ./...` 与 `scc conformance` 通过；新增能力各有一条会变红的负例。
- P5：阈值先于实验提交；结果只回填本文件一张表。

## 6. 回滚

P0、P1 只产生文档与数据文件，删除即回滚。P3、P4 各自在独立提交序列中，可整段 `git revert`。冻结项逐项可解冻，解冻须在 D-52 的复盘结论栏留痕。

## 7. 遗留未闭合项（归档前抽取）

归档前从各轮审查与计划中抽出，状态以 2026-11-24 为准。「取回」列的路径在标签 `docs-archive-2026-11-24` 中，取法见 [../../ARCHIVE.md](../../ARCHIVE.md)。

| # | 事项 | 处置 | 取回或出处 |
|---|---|---|---|
| 1 | 能力审计收口五问（RFC 队列、台账合并、成员槽、i18n 合规、CEL 日期）未裁 | 冻结，随简报 Q2、Q3；其中成员槽 `spec/10` 对 `spec/11` 是唯一会改产物的一项 | `reports/DECISION-2026-10-19-capability-audit-closeout-five.md` |
| 2 | 能力审计 INDEX 机制缺口 17 条决策包未裁 | 冻结，随 Q2、Q3 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` |
| 3 | 10-20 复核第 2 条：`spec/06` §5.3 状态表闸门与两份台账合并 | 冻结，随 Q3（第 1 条已由 `1a968b5` 落地） | `reports/cap-audit-impl-wave1-review-2026-10-20.md` |
| 4 | gin skeleton 单测无自动执行路径（接入会使 T1 检查数 18 变 19） | 待裁，随 Q4 | `PROGRESS.md` §3 #29 |
| 5 | `decimal` 在两层的 CEL 类型不一致 | owner 已裁「只登记不派代码」，保持 | `PROGRESS.md` §3 #23 |
| 6 | i18n 动态轨：`storage.i18n` 无任何 target 声明，运行时侧无验证 | 冻结（i18n 动态轨） | `reports/S6b-B.md` |
| 7 | analytics：visits 内层孔只声明不补 | 冻结（analytics） | `reports/S7b-C.md` |
| 8 | `OPEN-QUESTIONS.md` 的 Q2 至 Q4（Presentation Spec 声明页面）；其状态块停在 2026-10-18，而 HEAD 的 `internal/prespec/types.go:50` 已有 `path` 字段 | 仍需做：重开前先按 HEAD 复核状态块 | `OPEN-QUESTIONS.md` §2 |
| 9 | `gap.md` 未关闭条目：GAP-001（部分关闭）、GAP-007（按需启用）、GAP-008、GAP-010、GAP-014 | 保持登记；GAP-008 随 Q4 | `gap.md` |
| 10 | BM Editor 的通用壳是 skeleton 与 once 文件，不是逐文件生成 | 冻结（编辑器新功能） | `reports/webui-editor-closeout-2026-11-11.md` |
| 11 | 10-25 架构审计：管线无 Pass 接口、`EntityCapabilities` 约 140 字段、`laravel` 与 `laravel-cap` 模板约 85% 重复、registry YAML 的 `expansion` 段不被执行、约 50 个 reserved 诊断码 | 模板重复随 Q4；其余冻结，判定门 1 之后按盲测数据重评。该报告为机器生成，我未逐条复核 | `reports/architecture-audit-2026-10-25.md` |
| 12 | 11-17 Haskell 参考实现评估的三问（建议改做「规范与实现一致性探针」） | 冻结；其发现（规范与实现体量比 1 : 6.6）是简报 Q3 的依据之一 | `reports/haskell-reference-impl-value-2026-11-17.md` |
| 13 | `TODO.md` 两项未勾：CI 首次实际运行、发布 0.1.0。本工作树没有 `.github/` 目录，而 `AGENTS-01.md` §10 把 `.github/workflows/ci.yml` 列为「CI 真值」 | 仍需做：确认 CI 定义在何处，再改文档 | `TODO.md` |
| 14 | 模型演进迁移（由 Business IR diff 推导数据库迁移）在 `theory/BCT.md` §4 有描述，Go 与模板中未检索到实现 | 仍需做：判定门 1 之后排期，优先级高于新 Pattern | `theory/BCT.md` §4 |
