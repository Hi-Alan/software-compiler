# S3-0：后半段移植前的盘点与工作量估算

- **依赖**：S0-worktree（不等待 S1，先于 S0-adr）
- **性质**：只调研、不改代码。**产出报告后停下等人审**
- **规模**：中

## 背景

S3 拟吸收 sc-mini 的后半段机制，并保持父项目既有行为。两仓 lowering 仍读取 BIR，当前 CapIR 不足以独立承载输入；因此必须先盘点和批准契约，不能将包移植视为已证实的替换路线。成本最大的两件事是：

1. 重写 lowering，只读 CapIR；
2. 父项目 28 个 Pattern 中会产出能力的那些，要在新 TIR 和新模板上重新落地（Policy、document-flow、multi-company 等）。

开工前先摸清实际范围，并据此把 S3a 拆成可以独立验收的小批次。

## 必读

- `WT/internal/pattern/`：每个 Pattern 的 Go 文件，以及 `registry.go`、`merge.go`、`interaction.go`
- `WT/docs/patterns/README.md`：状态索引，含 validation-only 标注
- `WT/internal/pass/lower.go`、`documentflow_lower.go`、`multicompany_lower.go`、`field_expand.go`、`naming.go`
- `WT/internal/tir/types.go`、`internal/capir/types.go`、`internal/pass/expand.go`、`relation.go`（按当前符号定位，不以历史行数估算）
- `WT/theory/DATA-PROJECTION.md`、`docs/rfcs/RFC-0015-field-type-system.md`、各样例 acceptance
- `SC/README.md`、`internal/pass/run.go`、`wire_readshape.go`、`sessionanalytics/run.go`、`internal/pass/analytics_session.go`
- `SC/internal/render/pipeline/context_guard.go`、`context_metrics.go`、`filter_sql.go`、`templates/gin/target.yaml`
- `SC/internal/tir/backend.go`、`frontend.go`、`analytics.go`、`i18n.go`（sc-mini TIR）
- `SC/internal/pass/lower_backend.go`、`lower_frontend.go`、`lower_kinetics.go`（参考实现，注意它们同时读 BIR 和 CapIR）
- `WT/templates/{laravel,laravel-cap,vue,vue-cap}/overlays/` 和各自的 `target.yaml`
- `WT/internal/render/pipeline/crud_backend.go`、`crud_backend_vm.go`、`crud_frontend.go`

## 要产出的报告：`WT/docs/planning/integrate-sc-mini/reports/S3-0-estimate.md`

1. **Pattern 表**：以 `DefaultRegistry()` 实际注册集合为准（审查快照 28 个），与 registry YAML/状态索引核对并解释差异；每行包含：
   - Pattern 名；
   - 产出的 CapIR 字段；
   - 当前是否被旧 lower 或模板消费（用 `rg` 给出证据）；
   - 状态：已落地 / 只校验 / 部分；
   - 新 TIR 中需要的承载结构：复用 sc-mini 的某个类型，或需要新增；
   - 工作量：S（小于半天）/ M（1–2 天）/ L（大于 2 天）。
2. **旧 lowering 功能清单**：旧 lower 和 render 产出的每类产物都要列出。例如 migration、model、form_request、api_resource、controller、routes、policy、soft_delete、current_subject、document-flow derive、multi-company 字段注入、field_expand 的 money/quantity/address 等。逐类写明：新 TIR 的承载位置，以及新模板对应的 overlay 名（scope 和 slot）。
3. **TIR 差异表**：父项目 `tir.BackendIR / FrontendIR` 的每个字段，对应到 sc-mini TIR 的哪个字段，或标为"新增"、"删除"。
4. **新旧并行策略**的确认或修改。默认方案（见 S3a）是新管线与旧管线并存，用 CLI 参数 `--pipeline v2` 切换；新管线达到同等功能之后再切换默认值并删除旧管线（S3d）。如果盘点后发现这个方案不可行，提出替代方案。
5. **S3a 的批次拆分建议**：建议的第一批是 crud、lookup、lifecycle 加 laravel/vue 基线。每一批写明涉及的 Pattern、产物、验收样例（`examples/crm` 等）和预计工作量。
6. **风险清单**：重点检查 `examples/crm/acceptance/GeneratedCRMTest.php` 这类注入式 PHP acceptance 在新管线下能否沿用。

## 基础契约与可批准的批次

报告必须额外交付以下内容，全部附代码符号、测试/产物证据，不能仅凭文件名、行数或无 import 下结论：

1. **CapIR 输入契约**：逐项列出实体字段、默认值、必填/唯一/约束、decimal 的 scale、money 的 currency、quantity 的 unit、address 子字段、关系基数/强度/on_delete、来源定位以及权限。区分当前已有、前半段 Kernel 规范化新增、Pattern 展开新增；不含物理表名/列名/框架词法。允许调整 CapIR/schema/golden 的范围由本报告批准，S3a 首批负责实现，S1 使用所需最小部分；不能让新 lower 回读 BIR。
2. **既有行为矩阵**：以当前可执行代码和原 PHP acceptance 为基线，覆盖 CRM、quote-to-cash、procurement、led-erp-full 及其他现有样例；逐项登记触发、路由/method、请求、分页 envelope、响应键/类型、主体权限、关系、CEL、生命周期与失败行为、四套 target 覆盖、T12a 检查 ID。未接线的 CapIR 不是既有行为；已有缺陷、已交付行为、新增能力分别登记。
3. **专用行为清单**：Receipt/SalesOrder received_cents hook、默认 PS/无 PS API、lookup、edit-prefill、关联 alias/label、系统键与复合键均列出来源。现有 hook 由可移植契约建模，或请求用户明确批准移除；不静默删除，也不复制样例硬编码到新 lower。writable-only 入参不要求出现在读侧预填。
4. **目标差异表**：Go/PHP/JS 表达式、SQLite/MySQL SQL、精确数值与 JSON 类型、生命周期接口及分页 envelope；标明可复用机制、需重新实现、unsupported 和负责人。sc-mini 是单角色基线，认证/RBAC/审计/乐观锁不由其提供等价证据。
5. **依赖与批次**：画出 PS、CapIR、L1–L3、TIR、Wire、Render 依赖图；首批包含 CapIR 输入快照和必要兼容契约，其后各批与 S3b 模板、T12a 检查配对。不把 v1 生命周期兼容延期到 S5b，也不把采购类型兼容延期到 S7c。
6. **分析与输出范围**：分析独立消费集合共用授权规则；列出请求时 RunAnalytics 的完整依赖闭包、部署资产及本地 replace；列出 i18n/analytics/skill/IR 等绕过 emit.Writer 的输出与 source-locale lock 输入写入。为 S2b/S7 明确治理责任。

批准标准：每项既有行为、输入和目标差异都有承载位置、实现任务、验证任务；范围删除与语义改变必须单列待人审，不以“预期改进”掩盖兼容性变化。

## 不做

- 修改任何代码或模板。

## 验收

- 报告包含上述 6 节及下面的基础契约；Pattern 表覆盖实际注册集合，未注册草案单列，不强行与所有 YAML 文件一一等同。
- 每个标为"已被消费"的结论都附有 `rg` 命令和命中行。

## 停止条件

报告写完后停下，等人审。用户批准之后，才能编写 S0-adr；S3a 还须 S1 和 S2a 完成。
