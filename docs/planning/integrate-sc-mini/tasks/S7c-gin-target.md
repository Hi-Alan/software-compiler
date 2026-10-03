# S7c：Gin target（用 Jet 重写，作为第二个后端 target）

- **依赖**：S3b（v2 渲染机制）、T12a（T1/T2 机制）。最好在 S4、S5、S5b 之后做，这样能覆盖更多能力。
- **性质**：模板（Jet）+ `target.yaml`
- **规模**：M–L

## 背景

按 D-target 决策，编译器不绑定任何特定 target。第二个后端 target 是验证这一点的"试金石"：

- 新增 gin 时，如果需要修改 `internal/` 下与 target 无关的代码，说明 v2 的抽象有漏洞。这种改动要在报告中单独列出，并说明原因。

PARENT 工作区里有一个未完成的 Gin target。它是按 v1 方式写的：在 Go 中硬编码文件种类。它已被冻结，**不得参考它的结构**。

参考实现是 sc-mini 的 `templates/gin`（`text/template`）：

- `target.yaml` 词汇：`language.types`、`storage.column_types/buckets/literals`、`paths`；
- `overlays/registry.yaml`：22 个模板。

## 必读

- `SC/templates/gin/target.yaml`、`SC/templates/gin/overlays/registry.yaml`，以及全部 `*.tmpl`
- `SC/templates/sql/`：SQL 方言词汇
- `WT/templates/laravel/`（v2 版本）：对照 Jet 写法
- `WT/internal/render/v2/`：上下文结构和可用函数
- `reports/S3b-*`：v2 的机制说明

## 目标

1. 新建 `WT/templates/gin/`：
   - `target.yaml`：包含词汇、`verify`（`go mod tidy`、`go build`、`go vet`）、`runtime`（start、ready、reset、stop，数据库用 SQLite）；
   - overlay 注册表；
   - Jet 模板。
2. 能力覆盖与 laravel v2 对齐：CRUD、L3 查询面、L4 路由与键集、字段授权裁剪；若 S4/S5/S5b 已完成，再覆盖 metrics/breakdown、service（once 实现）、Action 端点。
3. 拼写闭集函数（Go 字面量）放在 v2 渲染包的闭集里，并附覆盖测试。不要在模板里自行拼接 Go 字面量。
4. T2：复用 T12a 的**同一批**场景文件（与 target 无关），在 gin 产物上跑通。

## 第二后端的真实等价范围

依据 S3-0 目标差异与 T12a 行为矩阵公布支持范围。保持 transition 接口、分页 envelope 和权限语义；精确 decimal/money/quantity 不得直接映射 float64/REAL，选择可精确存储/计算方案并验证边界值。每项暂不支持的父项目能力显式报 unsupported，不生成貌似可用的错误实现，也不宣称 Gin 已全等价。同一行为场景的差异需修复或获用户明确批准，解释本身不能作为通过。部署与源码目录解耦，T1 在独立输出目录执行，禁止沿用开发机本地源码 replace。

## 不做

- 修改 PARENT 中冻结的 Gin 改动，或从中合并。
- 分析运行时的 Go 版本。在报告中说明 sc-mini 的 sessionanalytics 是否适合直接作为 gin 的运行时，由人决定。

## 验收

- 在 `internal/` 下与 target 无关的代码里，为 gin 做的改动数为 0；如果不为 0，逐条列出原因，并作为 v2 抽象的缺陷登记。
- T1 的 `verify` 在 `examples/crm` 上通过。
- 同一批 T2 场景在 laravel 和 gin 上都通过；有差异的场景逐条解释。
- once 用例：S5 已交付时使用真实 Service 实现，未交付时使用最小测试 overlay；手写内容重新编译后不变，不为本任务隐式新增 S5 依赖。
- conformance 全绿。

## 交付物

- 模板、`reports/S7c.md`
