# DECISION-R65-s7b-stage-b

> 🔴 **已裁（2026-10-15，D-36）**：owner「S7b 按照你的建议，写入决策」。本简报 D4 推荐的方案 ① **未被采纳**。采纳的路线在 `DECISION-JOURNAL.md` **D-36**。下面的 D1–D7 是提问时的原文，保留不改。

> 载体（`AGENTS-02-decision-model.md` §6.0）：本文件是正文，对话框里只有索引；本简报自包含，不要求读者记得本轮历史。
> 术语首次展开：`WT` = 本工作树（父项目 SoftwareCompiler 的集成分支）；`SC` = 参考仓 `/Users/edo/Projects/sc-mini`（Go 行为参考）。**方案 ①** = 用 PHP 重实现"请求时才出现"的分析逻辑；**方案 ②** = 运行时调 `scc` 二进制做会话编译；**方案 ③** = 只支持预编译查询、放弃会话级 spec。**fail-closed** = 遇未知输入一律报错、绝不静默兜底。**schema bundle** = 编译期产出、运行时装 SQL 所需的物理 schema + 方言词汇（表名 / 列名 / join 图）的 JSON。**跨语言 golden** = Go 与 PHP 两侧共读的"输入 spec + 数据 → SQL + 结果行"验收集。**T2 场景** = conformance 的行为运行档（真跑起来断言结果）。`sra-laravel` = 父项目既有纯 PHP composer 包，是 S7b 的形态参照。

## D1 要你判什么
批准或否掉 S7b 阶段 B 的实施路线：是否按**方案 ①**（PHP 重实现请求时部分）实施，并以 H1/H2 为前置硬条件。

## D2 现在什么状态
- 【实测】阶段 A 报告已交付并**主动停审**，结论 = 推荐**方案 ①**，附两条**硬条件**：**H1** = PHP 聚合解析必须 **fail-closed**（无 `default` 兜底，未知 agg / 无法降级的 median 一律报错）；**H2** = 必须新增编译期 **schema bundle**，因现有 `catalog.json` 按设计只列主体可读字段、连列名都不出（`docs/planning/integrate-sc-mini/reports/S7b-A.md:150`、`:157-158`；泄漏规则 `internal/analytics/catalog.go:24-33`）。规模：第二份 PHP 实现 ≈2.5k–3.5k 行【推断，由 WT `internal/analytics` 非测试 4,435 行 + SC runtime 非测试 858 行裁剪，`S7b-A.md:401`/`:398`/`:412`】。
- 【实测·缺口】跨语言 golden **尚未齐备**：SQL 阳性可抽 27（SC 单方言）+ 17×2（WT 双方言）、负例 25，但**结果行实测只覆盖 3 个 query**（`S7b-A.md:322`），目标组需另补（`S7b-A.md:347-355`）⇒ 阶段 B 第一件事是补结果行源。
- 【实测】这是计划侧**最后一项未闭合的代码工作**（`docs/planning/integrate-sc-mini/PROGRESS.md:35`，第五次拆分后行号；拆分前为 `:34`）；任务书规定"写完停下等人审、**获批后**才写 PHP 代码"（`docs/planning/integrate-sc-mini/tasks/S7b-analytics-laravel-runtime.md:4`）。

## D3 各条路通向哪
| 选项 | 具体做什么 | 代价 | 可逆性 |
|---|---|---|---|
| A 方案 ① | 新增 `packages/analytics-laravel`（接口形态 `S7b-A.md:162-203`），前置 H1（`S7b-A.md:157`）+ H2（`:158`） | 第二份 PHP 实现 ≈2.5k–3.5k 行【推断】；H2 触及编译期产物与 `catalog.json` 版本协议（连带新增 schema/版本戳）；测试成本最高（目标 ≥53 用例含 2 条 fail-closed 负例，`S7b-A.md:347-355`）；**无二进制分发** | 新增目录、暂未合主线 ⇒ 单点删除 |
| B 方案 ② | 运行时调 `scc` 二进制做会话编译（策略骨架 `S7b-A.md:302-309`） | 分发二进制（实测单平台 6.84 MB，`S7b-A.md:404`；推断 4 平台，`:413`）+ 资产包 + 进程沙箱；语义零漂移，但新增 PHP↔CLI 线格式/版本缝；**运维面最大** | 新增包 + 打包脚本 ⇒ 单点 revert |
| C 方案 ③ | 只支持预编译查询，放弃会话级 spec（`S7b-A.md:126`） | 丢失"会话级任意 spec"，与任务书 §阶段 B 的 `POST {prefix}/session-analytics/run` 要求冲突（`tasks/...:48-56`）；T2 无法达成；bound/补零仍需 PHP ⇒ 小面漂移 | 零编译期改动 |
| D 暂缓 | 先补 `S7b-A.md:322` 的结果行缺口，再批准 | 放行时点推后；方向写错的风险最低 | 无改动 |

## D4 我的推荐
推荐 **A（方案 ①）** —— 与 owner 既定形态（纯 PHP composer 库，参照 `sra-laravel`）一致、不引入二进制分发，且请求时语义面已被编译期预计算压缩、有跨语言 golden 兜底。放行**以 D2 第 2 条缺口为条件**：阶段 B 先补结果行源，再落 H1/H2。

## D5 你不判会怎样
默认：你不回，我**不启动阶段 B**（不写 PHP、不新增 `packages/analytics-laravel`、不动 `schemas/`），保持"待审"现状，仅推进与 S7b 无关的可派发工作。
最迟：**你下次为本计划派发新批之前**；过了按默认走。

## D6 什么现象算我选错了
若选 A 后出现任一**可观测**现象 ⇒ 说明 ① 不可行、应回到 B（②）：① fail-closed 负例在 PHP 侧**被静默接受**（非 duration 的 median / 闭集外 agg 未报错，对照 `S7b-A.md:367-374`）⇒ PHPUnit 或 `analytics.x6` 变红；② H2 的 bundle 与 `catalog.json` 对同一字段的授权/闭集**出现分歧** ⇒ 两者 diff 非空 / hash 校验失败；③ 规范化 SQL 在 Go 与 PHP 两侧**逐条比对持续不一致**、一轮内不收敛 ⇒ 跨语言 golden 变红。

## D7 回退需要什么
回滚点：阶段 B 未开工 = 无副作用；开工后 `packages/analytics-laravel` 为**新增目录**且未合主线 ⇒ 单点 revert / 删目录即可。代价：重跑 `composer test` + T2 场景 + `analytics.x6` conformance + 跨语言 golden；若已改 `catalog.json` 投影，须重生成 golden 并重跑 artifact 闸门。

---
判级说明：本简报为 **C 级**（放行 / 排期），不含 `[自决]` 项。
