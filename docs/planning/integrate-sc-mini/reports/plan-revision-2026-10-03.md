# 整合计划修订交付报告

> 首轮文档一致性修订记录。跨项目实证后的补充与结论修正见[后续报告](cross-project-plan-refinement-2026-10-03.md)；执行以当前任务正文为准。

- 日期：2026-10-03
- 范围：仅 WT 的 `docs/planning/integrate-sc-mini/`；编译器能力未实现，SC/PARENT 未写入。
- 用户确认：S3d 以 v1 既有能力等价为切换条件；Service 本轮仅 `action_effect`。
- 权威入口：[总索引](../README.md)、[决策](../00-decisions.md)、各任务正文；历史审查/勘误不再叠加成执行规格。

## 变更摘要

- S1 完整收敛 Phase 1–3 的受限集、角色判定、schema 与 HTTP 验收规格；运行时过滤先接通，再保留角色条件字段。L2 保留 GetKeys，阶段性与 ListKeys 相等。
- S3a 提前确定包依赖；S3b/S3c 补模板及 writer 依赖；target 名来自 manifest name，保留 vue-tdesign。输出 backend/frontend 不变，两条管线使用独立输出目录和注册上下文。
- 新建 T12a/T12b，旧 T12 仅作链接兼容入口。T12a 为既有能力切换闸门，T12b 迁移新能力，不阻塞 S3d。
- S4/S5 RFC 可提前；代码阶段等待 T12a。S5 只声明 action_effect，真实 effect 调用由 S5b 验收。S6b 明示间接提供的 DP/SRA 上下文。
- 诊断码唯一映射归 S2a；once 写入归 S2b，ABI 提取/比较归 T12a，注册表加载归 S3b。
- 双管线已交付检查失败均阻断；测试按名称与原因核对基线；S3d 必需检查不允许 skipped。增加快照、逐字节比较及非破坏性恢复步骤。
- 历史文档只加存档说明，保留原始判断及证据；README 增加状态与检查点。

## 本轮审查意见处理

| 意见 | 处理 | 落点/理由 |
|---|---|---|
| P1-1：S1 接口过滤缺失 | 采纳 | S1-P2 授权元数据、Resource 调用、真实 HTTP 列表/详情/关联验收同批完成 |
| P1-2：v2 失败一律告警 | 改写 E11 | 已交付批次失败阻断，未迁移能力显式 pending |
| P1-3：skipped 被当作切换通过 | 采纳 | T12a/S3d 必需验证 skipped = 0 |
| P2-4：E10 target 名误判 | 否决误判，采纳目录契约 | vue/target.yaml 的 name 是 vue-tdesign；目录名不是注册名 |
| P2-5：E7 包边界论证不成立 | 改写 | 区分 BIR 隔离与 Wire 隔离；Wire 导出入口，lower 不依赖其包 |
| P2-6：E3 扩大切换范围 | 改写 | T12a 阻塞 S3d，T12b 随新增能力交付 |
| P2-7：路径和 Service 闭集冲突 | 采纳 | WT 路径统一；仅 action_effect；删除 computed/validation 死枚举 |

## 原勘误逐项处理

| ID | 处理 | 结果 |
|---|---|---|
| E1 | 改写 | S7b 规模改为 1030 行；保留三方案比较，删除从行数推导可行性的结论 |
| E2 | 采纳 | S3c 等待所需 S3b 模板；包括 vue-cap |
| E3 | 改写 | 拆 T12a/T12b，但不让新增能力迁移阻塞既有能力切换 |
| E4 | 逐项核对 | S7b 根目录路径原任务已正确，无需改；window_bounds_test 已在 S4 使用正确 pass 相对上下文；删除不存在的 SC/memory 引用；i18n_*.go 原必读已覆盖全组 |
| E5 | 否决推荐 a，采用 b 的阶段契约 | 保留完整 L2；S1 GetKeys ≡ ListKeys，S3a 再分别聚合，避免删结构再加回 |
| E6 | 改写 | 补 S2b 依赖；ABI 本身不是 S2b 产出，明确归 T12a |
| E7 | 改写 | 拆 Wire 子包提前至 S3a；不宣称 tir 依赖证明 bir 依赖，不要求 Wire 未导出 |
| E8 | 改写 | 43 个为审查快照；按符号定位两处期望及第三处 fixture 问题；两处修复剩三处、三处修复剩两处，名称/原因为闸门 |
| E9 | 采纳并收敛 | S4 第 8 议题确认 S2a 唯一映射，修改时同步该表，不另建命名空间 |
| E10 | 否决命名误判，采纳布局澄清 | v2 保持注册名 vue-tdesign，独立输出目录；不能把 --frontend vue 当作既定命令 |
| E11 | 改写 | v1 持续阻断，v2 已交付批次持续阻断，不把所有失败降告警 |
| E12 | 吸收至 S1 | 以 restrictedFieldSet 全仓无命中验收，不依赖 grep 计数 |
| E13 | 采纳 | README/S0 任务注明历史快照 40；不把数字当实时断言 |
| E14 | 历史保留 | 不改存档数字；活跃任务以接口及运行时 HTTP 行为验收，不以方法数量论证 |
| E15 | 采纳 | S3d 增不做边界；S6c 明确纯 RFC 不实施 |
| E16 | 合并 E8 | 测试按符号定位，原报告仅加历史基线注解 |
| E17 | 采纳 | golden diff 按 restricted-set/entities-section/views-section/runtime-authorization 归因 |
| G1 | 改写 | S3d 记录提交 SHA、产物及哈希快照、恢复步骤；不强制创建可能重名的 tag |
| G2 | 采纳 | README 单一当前状态/检查点表，任务交付后更新 |
| G3 | 改写 | S6b 明读 DP/SRA；S1 已为间接依赖，不误称上下文无法获取 |
| G4 | 采纳 | v2 golden 隔离，检查 ID v2. 前缀 |

## 原 DP 专项审查处理

| 意见 | 处理 |
|---|---|
| P0 per-view Cropped 不能替代实体受限集 | S1-P1 只在 projection 集中分拣，实体受限集写入 entities；包含未被视图消费的受限字段验收 |
| P0 writable-only/记录级混入 | 同一分拣入口处理，新增 writable-only 与空 Field 用例 |
| P1 跨仓 WIRE 事实与计数混用 | 原分析保留历史；活跃 S3c 明示 SC 来源，6 个码/7 条形状检查，不借用不存在的父仓 Wire 实现 |
| P2 父仓无 run.sh / vet 范围不一 / 缺 fixture | S1 用现有注入式 PHP acceptance，阶段 vet 统一，并明确新增 fixture；后续由 T12a 机制接管 |
| D1/D2/D3 | 保留语义决定，D2 warning 不占预留码；floor/ceiling/admin 不顺手透传 |

## 验证与限制

本轮只检查文档、依赖与代码事实，不重跑 Go/PHP 构建或行为测试；没有新增诊断码或刷新 golden。原 S0 测试结果是历史基线，不宣称当前能力已通过。

- 全部 37 个 Markdown 相对文件链接存在，无断链。
- README Mermaid 依赖图：25 个节点、46 条边，拓扑检查无环；22 个可派发任务 ID 唯一且任务文件标题/链接匹配。
- 检查无活跃旧 T12 派发引用、无旧 WT 必读路径、无 v2 全部失败仅告警要求；人工复核依赖阶段、Service 闭集、once/ABI 职责及切换闸门。
- `git diff --check` 通过；变更路径全部限定于本计划目录。
- 只读复核 SC sessionanalytics/analyticsexec：359 + 671 = 1030 行；DESIGN 与 pass/window_bounds_test 路径存在。

文档 diff 通过 WT 的 Git diff 查看；新增 T12a/T12b 与本报告作为新文件交付。剩余未完成项均为原整合任务实现及其人工检查点，本轮没有执行它们。
