# S3-0：后半段移植前的盘点与工作量估算

- **依赖**：S1 完成
- **性质**：只调研、不改代码。**产出报告后停下等人审**
- **规模**：中

## 背景

S3 要把父项目"CapIR → TIR → render"这一段替换成 sc-mini 的实现。成本最大的两件事是：

1. 重写 lowering，只读 CapIR；
2. 父项目 28 个 Pattern 中会产出能力的那些，要在新 TIR 和新模板上重新落地（Policy、document-flow、multi-company 等）。

开工前先摸清实际范围，并据此把 S3a 拆成可以独立验收的小批次。

## 必读

- `WT/internal/pattern/`：每个 Pattern 的 Go 文件，以及 `registry.go`、`merge.go`、`interaction.go`
- `WT/docs/patterns/README.md`：状态索引，含 validation-only 标注
- `WT/internal/pass/lower.go`、`documentflow_lower.go`、`multicompany_lower.go`、`field_expand.go`、`naming.go`
- `WT/internal/tir/types.go`（父项目 TIR，355 行）
- `SC/internal/tir/backend.go`、`frontend.go`、`analytics.go`、`i18n.go`（sc-mini TIR）
- `SC/internal/pass/lower_backend.go`、`lower_frontend.go`、`lower_kinetics.go`（参考实现，注意它们同时读 BIR 和 CapIR）
- `WT/templates/{laravel,laravel-cap,vue,vue-cap}/overlays/` 和各自的 `target.yaml`
- `WT/internal/render/pipeline/crud_backend.go`、`crud_backend_vm.go`、`crud_frontend.go`

## 要产出的报告：`WT/docs/planning/integrate-sc-mini/reports/S3-0-estimate.md`

1. **Pattern 表**：28 行，每行包含：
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

## 不做

- 修改任何代码或模板。

## 验收

- 报告包含上述 6 节；Pattern 表正好 28 行，名单与 `WT/patterns/registry/*.yaml` 的文件列表一致。
- 每个标为"已被消费"的结论都附有 `rg` 命令和命中行。

## 停止条件

报告写完后停下，等人审。用户批准之后，才能开始 S3a。
