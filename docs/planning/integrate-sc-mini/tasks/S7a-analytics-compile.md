# S7a：分析轨的编译期部分（以 reporting CapIR 和独立查询消费契约为基础）

- **依赖**：S4（reporting 的 metrics、ranges、dimensions 已落地）
- **性质**：代码（Go）
- **规模**：L

## 背景

sc-mini 的分析轨：

- 输入是 `analysis.yaml`，由 LLM 或人工编写的会话级查询 spec；
- `scc analytics` 编译出 `sql/*.sql` 和 `analytics.json`（列集、窗口参数、补零闭集）；
- 编译器不执行查询，也不发射 UI 事件；
- `cmd/agui-emit` 独立于 `scc`，负责把结果行转成 AG-UI 的 NDJSON 事件流；
- 远程部署时（检测到 `analytics.session.yaml`），在生成的后端里注册 catalog 和 run 端点，并生成 `.agents/skills/<app>-analytics/SKILL.md`。

它与应用内嵌统计（reporting 的 metrics）**词汇相同、声明位置不同**。迁移进父项目时：

- 分析词汇直接复用 S4 的 reporting 闭集，包括 agg、range、bucket、via；
- 共用字段授权分拣规则，但查询消费集合来自 analysis.yaml，不由 PS L1/L2 消费集合限定；sensitive、write_only 与当前主体无权查询的字段拒绝；
- 分析 IR 是独立读契约，与 Presentation DP 同族；catalog 来自业务可查询字段与主体授权，不从界面 ReadShape 截取。

## 必读

- `SC/docs/agent-analytics.md`、`SC/docs/analytics-user-guide.md`
- `SC/internal/analytics/`：load、validate、types、require_window
- `SC/internal/pass/analytics*.go`、`SC/internal/render/pipeline/analytics*.go`、`SC/internal/tir/analytics.go`
- `SC/internal/analyticshost/`：catalog、vocabulary、metrics_projection、bundle
- `SC/cmd/agui-emit/main.go`、`SC/cmd/analytics-host/`
- `SC/examples/agent-analytics/`：`analysis.yaml`、`acceptance/*.yaml`（24 个负例）、`golden/`、`run.sh`
- `reports/S4-B.md`、`../code-mapping.md`（S2a 交付）中 analytics 相关的 PRES 和 WIRE 码

## 目标

1. 增加 `scc analytics <app> [-o out]` 子命令：
   - 读取 BIR、CapIR 和 `analysis.yaml`；
   - 编译前半段从 BIR 形成 CapIR 语义快照；分析 lowering 只读快照、reporting 词汇、独立查询契约及授权元数据；
   - 产出分析 IR、`sql/<id>.sql`（方言由 target 决定，至少支持 SQLite 和 MySQL）、`analytics.json`。
2. `analysis.yaml` 的闭集与 S4 的 reporting 闭集**是同一份定义**，不能复制。用测试证明共用词汇，但新值必须在所选方言/执行路径已支持才可成功编译；未支持时报诊断。
3. 把 `cmd/agui-emit` 复制到 `WT/cmd/agui-emit`，保持它不依赖 `scc` 的内部包；只依赖 `analytics.json` 的 schema，schema 写成一个 JSON Schema 文件。
4. catalog 投影：编译期产出 `catalog.json`，内容是字段表、spec 闭集词汇、metrics 投影，供 S7b 的运行时和 skill 使用。
5. 生成 skill 文件 `.agents/skills/<app>-analytics/SKILL.md`。它是 once 文件，还是每次重写，在报告中给出选择及理由。
6. 迁移验证：
   - 24 个 `acceptance/*.yaml` 负例改为 T0 的 `negative_patch`，码号按 S2a 映射；
   - SQL 和 `analytics.json` 的 golden 改为 T0/T1；
   - agui-emit 的事件序列 golden 也迁入 T0。

## 不做

- 运行时执行（S7b）。
- pi、oMLX 的演示流程。
- `analytics-host` 本机演示 CLI：只在报告中说明是否需要，由人决定。

## 验收

- 24 个负例全部迁移，每个都触发期望的码。
- 分析轨与 reporting 共用闭集（附测试）。
- 对 sensitive、write_only、越权字段的查询拒绝；已授权但没有任何 PS 消费的字段可合法查询；同一查询按 finance/sales 产生不同授权结果。catalog/run 不能泄漏禁止字段，运行时补验行级过滤。
- 与 S4 共用按操作/方言/执行路径的支持矩阵；所有支持的 agg 校验 SQL 与真实结果，包含 median 非计数用例。
- 同一份 `analysis.yaml` 编译两次，结果逐字节一致。
- `go list -deps ./cmd/agui-emit` 不包含 `internal/`。
- conformance 全绿。

## 交付物

- 代码、golden、`reports/S7a.md`
