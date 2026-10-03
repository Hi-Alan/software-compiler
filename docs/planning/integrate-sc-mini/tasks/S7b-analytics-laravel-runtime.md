# S7b：分析运行时 PHP 包 `packages/analytics-laravel`

- **依赖**：S7a、T12（T2 的 runtime 机制）
- **性质**：先写范围报告（**写完停下等人审**），获批后写 PHP 代码
- **规模**：L

## 背景

用户的决定：分析运行时做成一个 PHP 包，形态参照父项目的 `packages/sra-laravel`。

sc-mini 的运行时是 Go 实现：

- `SC/sessionanalytics/`：在请求时编译 spec，生成 SQL；
- `SC/analyticsexec/`：执行语义，包括 bound 求值、bucket、补零、守恒。

这两部分的分析相关 Go 代码约 3900 行，其中包含编译器逻辑。

**关键成本**：会话级 spec 是在每次请求时才出现的，所以运行时必须能够"spec → SQL"。要么把这部分编译逻辑用 PHP 再实现一份，要么改变架构。必须先划定范围，不能直接开始逐行翻译。

## 必读

- `WT/packages/sra-laravel/`：包结构、`composer.json`、ServiceProvider、tests
- `WT/packages/README.md`
- `SC/sessionanalytics/*.go`、`SC/analyticsexec/*.go`
- `SC/templates/gin/overlays/session_analytics*.go.tmpl`、`analyticspub*.go.tmpl`
- `SC/docs/agent-analytics.md` 中"远程部署"一节
- `reports/S7a.md`：`catalog.json` 和 `analytics.json` 的 schema

## 阶段 A：范围报告（`reports/S7b-A.md`）

1. 把运行时的职责分成三类：
   - **编译期可以预先算好**的：词汇、字段表、方言片段，这些放进 `catalog.json`；
   - **请求时必须执行**的：spec 校验、SQL 组装、bound 求值、执行、补零；
   - **可以删除**的。
2. 方案比较，至少比较以下三种，比较维度为代码量、跨语言漂移风险、部署复杂度、安全面：
   - **PHP 重新实现请求时的部分**：靠跨语言 golden 防止漂移；
   - **运行时调用 `scc` 二进制**：部署时需要分发二进制；
   - **只支持预编译的查询**：不再支持会话级任意 spec，能力下降。
3. 给出推荐方案，以及 PHP 包的公开接口：catalog 端点、run 端点、配置项。
4. 跨语言 golden 的抽取方案：从 `SC/examples/agent-analytics/golden` 和 Go 测试中抽出一组"输入 spec + 数据 → SQL + 结果行"的用例，作为 Go 和 PHP 两边共同的验收集。

写完后**停下等人审**。

## 阶段 B：实现（按获批的方案）

1. `WT/packages/analytics-laravel`：
   - 包结构与 sra-laravel 对齐；
   - ServiceProvider 注册 `GET <prefix>/session-analytics/catalog` 和 `POST <prefix>/session-analytics/run`；
   - 查询与 SRA 的行级、字段级授权组合：主体看不到的行和字段，分析结果里也不能出现。
2. laravel v2 target：检测到 `analytics.session.yaml` 时，产物中引入这个包，并写入 `catalog.json`。
3. 跨语言 golden：PHPUnit 读取共享用例集，逐条比对 SQL（规范化之后）和结果行。
4. T2 场景：catalog 返回的字段集等于 DP 中的可见字段；run 的结果满足补零和守恒；越权字段被拒绝。

## 不做

- AG-UI 事件发射（保留在 `cmd/agui-emit`）。
- 多数据库方言：先支持 MySQL，SQLite 只用于测试。

## 验收

- 阶段 A：报告覆盖 4 点，方案比较给出可量化的估计。
- 阶段 B：
  - 跨语言 golden 在 Go 和 PHP 两边全部通过；
  - SRA 组合负例（行级、字段级）都通过；
  - `composer test` 通过；
  - T2 场景通过；
  - conformance 全绿。

## 交付物

- `reports/S7b-A.md`、PHP 包、`reports/S7b-B.md`
