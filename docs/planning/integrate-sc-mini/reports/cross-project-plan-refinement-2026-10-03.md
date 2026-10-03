# 跨项目实证后的计划完善报告（2026-10-03）

本轮只修改本目录的计划和报告，未实现编译器能力，未修改 SC/PARENT。首轮文档一致性审查之后，本轮以实际代码、测试和临时生成产物校正迁移前提。执行规格已合并到决策、README 和任务正文；本报告是处理记录，无需执行者叠加勘误推导。

## 审查范围与证据限制

- WT/PARENT HEAD：`8a08cc8593fbcf1651d5f7903b8c902f55eea66a`；SC HEAD：`9cf80afa0b55ca5d03b7afd554e0c9c19b368393`。PARENT 在途 Gin 改动冻结，未带入 WT；当前主实现验证针对 WT。
- 对照目标/理论、BIR/CapIR/TIR、Expand/Lower/Wire、Renderer/helper、模板、SRA、原 acceptance、分析运行时及输出路径。不是每个文件逐行审计，不将抽样结论标成全能力等价证明。
- 前一轮只读实测：SC 全量 Go 测试通过；WT 全量 Go 测试五个既有失败；WT conformance 42 项通过；CRM、quote-to-cash、procurement、led-erp-full 编译通过。SC mini-crm 编译通过。
- SC 临时生成后端测试停在准备阶段：缺依赖校验项且本地 replace 路径不可解析，未取得运行通过证据。PHP acceptance 和前端运行验收未执行；这些是 T12a/S3d 必需交付，不以本次编译通过替代。
- median 复现：临时样例新增 `{name: median_sort_audit, entity: CustomerSource, agg: median, field: sort_order}`，合法编译后 SQL 为 `SELECT COUNT(*)`。这是普通内嵌 metrics 路径缺陷，不泛化为所有分析 median 均错误。
- 临时证据目录 `/tmp/sc-cross-audit.l0oNo8` 可能被系统清理；正式 S3-0/T12a 必须重新执行并归档，不能永久依赖临时目录。

## 意见处理清单

| ID | 发现 | 处理 | 正文责任与验收 |
|---|---|---|---|
| C1 | CapIR 缺完整字段/关系输入，lower 仍读 BIR | 采纳；改写“全部由 Pattern 补充” | S3-0 批准输入契约；S1 最小授权部分；S3a 首批实现 Kernel 快照、schema/golden、来源定位；lower 禁止回读 BIR |
| C2 | 生命周期走 update 与父项目 transition 路由冲突，分页 envelope 不同 | 采纳 | S3-0 行为矩阵；S3a/S3b 保持既有 API；T12a 原 acceptance/HTTP；S3d 逐项闸门，不等待 S5b |
| C3 | decimal float64/REAL 与 money/quantity/address 契约冲突 | 采纳 | S3a/S3b 保留 RFC-0015，T12a 采购精度/常量/子键，S7c 禁止浮点金额与静默错误实现 |
| C4 | generic Renderer 仍含 Go/SQLite helper，单角色范围无企业等价证据 | 采纳；改写直接替换结论 | D-base 改为机制吸收；S3-0 目标差异；S3b 语言/方言模块与 unsupported，通用驱动保持无 target 分支 |
| C5 | 分析消费集合不应受 PS 页面字段上限限制 | 采纳；改写分析切片决定 | 决策 §2/§12、S7a/S7b 独立查询消费契约，共用授权规则；授权但无 PS 消费字段正例，catalog/run 越权负例和行级输入过滤 |
| C6 | PHP 运行时估算漏请求时编译依赖和部署闭包 | 采纳 | S3-0 依赖盘点；S7b 五项范围报告，比较完整闭包/语义/成本，干净部署无本地源码 replace |
| C7 | 普通 metrics median 静默退化 COUNT(*) | 采纳 | S4 按操作/方言/路径支持矩阵及真实结果；S7 共用矩阵但不自动接受未支持值；未知/未支持明确报错 |
| C8 | Receipt/SalesOrder 硬编码 hook 与 Pattern 进度文档漂移 | 采纳 | S3-0 查当前 Go/模板及专用行为；S3a 声明来源或明确批准移除；T12a 验证，S3d 不静默删除 |
| C9 | 盘点原在 S1 之后，无法指导输入契约 | 采纳 | S3-0 前移，只依赖 S0-worktree；S0-adr 等盘点获批；S3a 明确依赖 S1/S2a，图无环 |
| C10 | Wire 回写 FE 类型、默认读集/预填与新单向方案不同 | 采纳；收窄可吸收检查结论 | S3a/S3c 单向类型推导；无 PS/lookup/系统键显式契约；write-only 不要求预填读回；未证明不变量保留 CrossCheck |
| C11 | writer 之外的输出和 source-locale lock 输入写入 | 采纳 | S2b 全输出登记、staging 失败保留旧输出；S6b/S7 接入 writer；输入锁移显式初始化操作，编译/校验不隐式写输入 |
| C12 | 搜索合并失败被误记为诊断码漂移 | 采纳更正 | S0 任务明确缺 filter_operators；历史报告加失效说明；仍按测试名与失败原因核对，S2a 校准 fixture |

没有否决此次八项实证发现。保留父项目底座、Jet、双管线、Service 仅 action_effect、S3d 不等待新增能力的范围决定；改变的是未经证实的“可直接移植”前提及分析消费集合的归属。正式 ADR 和任务检查点仍待执行/审批，本次计划完善不等于这些交付已获批。

## 派发顺序和责任

1. S3-0、T0、S2b 可独立开始；S3-0 输出完整输入契约、行为矩阵、目标差异及批次报告，报告后按原要求人审。
2. S3-0 获批后写 S0-adr，ADR 获批后 S1/S2a；S3a 等 S1/S2a 完成，按获批批次实施，配对 S3b 模板与 T12a 检查。
3. 原生命周期/复合类型/权限等作为既有行为迁移；新增 Action/Service/metrics 随对应任务交付。S3d 只接受既有矩阵全部通过或有明确范围变更批准，必需检查 skipped=0。
4. SC 的单角色能力、参考实现缺陷、父项目既有缺口、新增能力分别列入报告，不把声明结构等同于运行时支持。

## 文档验证与 diff

本次仅文档修改；39 个 Markdown 本地链接全部有效，22 个派发任务 ID 唯一，依赖 DAG 为 25 节点/48 边且无环；正文/任务责任与闸门一致性已核对，`git diff --check` 通过。不重复运行与本轮文档变更无关的编译器测试。完整文档 diff 输出到 `/tmp/integrate-sc-mini-plan-refined-2026-10-03.patch`，含首轮未提交文档修订；当前报告逐条标明本轮增量。该 patch 仅供审阅，未提交。
