# S3b：在 Jet 引擎上实现 target 词汇表和 overlay 注册表，让模板适配 v2 TIR

- **依赖**：S3a（至少第一批）、S2b（manifest / once writer）
- **性质**：代码（Go）+ 模板（Jet）
- **规模**：L。按 target 分批：laravel → vue → laravel-cap → vue-cap

## 背景

父项目 v1 的渲染驱动带有 Laravel 形状：

- 文件种类写死在 `WT/internal/render/pipeline/crud_backend.go` 的 `resolveBackendTemplates` 里（migration、model、form_request、api_resource、controller、routes、policy 等）；
- PHP 字面量在 Go 里拼接（`crud_backend_vm.go` 的 `phpParamMap`、`phpAssocMap`，`globals.go` 的 `phpBool`、`phpStr`）。

按 D-target 和 D-engine 决策，改成 sc-mini 的机制，引擎仍用 Jet：

- `target.yaml` 声明 `language.types`、`storage.*`、`paths`（slot 到路径模板）和 `static`；
- `overlays/registry.yaml` 声明每个模板的 `scope`（`app|entity|page|service|metrics|...`）、`slot`、`once`、`optional`；
- Go 侧只按 scope 遍历 TIR 并调用模板，不知道任何 target 有哪些文件。
- target ID 取 `target.yaml` 的 `name`，不取目录名；v2 保持 `vue-tdesign` 注册名。v1/v2 分开发现与注册，避免同名 target 相互覆盖。输出布局保持 `backend/`、`frontend/`，比较时使用独立输出目录。

## 必读

- `SC/templates/gin/target.yaml`、`SC/templates/gin/overlays/registry.yaml`、`SC/templates/vue3/target.yaml`
- `SC/internal/render/pipeline/pipeline.go`、`SC/internal/render/lang.go`
- `SC/internal/render/pipeline/context*.go`：上下文构建，只读 TIR
- `WT/internal/render/engine.go`（Jet）、`overlay_registry.go`、`pipeline/discover.go`
- `WT/templates/laravel/`、`laravel-cap/`、`vue/`、`vue-cap/`
- `SC/docs/DESIGN.md` 与 `../00-decisions.md` D-target 的拼写判据：
  - 能用一张表穷举、且不含语义决策的拼写 → 进 `target.yaml`；
  - 涉及跨拼写一致性（例如 today 在三方要一致）、结构前奏或三值逻辑的 → 留在编译器的闭集函数里，用测试钉死。

## 目标

1. 新的 v2 渲染管线（建议放在 `internal/render/v2` 或 `pipeline2`）：
   - 加载 `target.yaml` 和 overlay 注册表；
   - 按 scope 遍历 v2 TIR，用 Jet 渲染；
   - 通过 S2b 的 writer 写 manifest，并支持 once；注册表加载为 T12a 的 `abi` 声明保留兼容扩展点，ABI 提取/比较不在本任务实现。
2. 加载期校验：
   - overlay 引用的模板文件不存在 → 构建失败；
   - slot 未在 `paths` 中声明 → 构建失败；
   - 类型在 `language.types` 或 `storage.column_types` 中缺失 → 构建失败，不得输出空串。
3. 为 laravel、vue、laravel-cap、vue-cap 各写一份 v2 版的 `target.yaml` 和 overlay 注册表，模板改为读 v2 上下文。旧模板目录保留给 v1。v2 模板放在新目录，例如 `templates/laravel.v2/`，切换时（S3d）再改名。
4. 拼写闭集函数（PHP/JS/SQL 字面量）放在 v2 渲染包里，并为每个函数写测试：只要输入闭集里新增一个值、而函数没有处理，测试就失败。

## 语言与方言边界

- 依据 S3-0 目标差异表分类所有 context helper：语言表达式、SQL 方言、共同语义。不得把 sc-mini 的 Go 时间表达式或 SQLite SQL直接用于 Laravel/MySQL。
- 语言/方言实现可在 Renderer 的独立模块或 target 模板中，但通用驱动不按 target 名分支；原验收中的禁止 target 名命中针对通用驱动，语言专属模块可使用 PHP/Go 词法并须标明边界。
- 类型词汇表只负责拼写；精度、NULL、时间窗口、转义、三值逻辑、分页及 JSON envelope 必须有语义用例。未支持操作/类型明确诊断，禁止默认回退为其他操作或浮点金额。
- Laravel/v2 先保持原 API 契约；Gin 后续按 S7c 的明确兼容合同实现。与 v1 的行为差异不能仅标为“预期改进”而免验收。

## 不做

- 修改 v1 渲染和 v1 模板。
- gin target（S7c）。
- 新增业务能力：模板只表达 S3a 已经放进 v2 TIR 的内容。

## 验收

- `rg -n "laravel|php|Eloquent" WT/internal/render/v2 --type go -i` 的命中在通用驱动中只能出现在测试数据或注释里；独立语言模块按上述边界登记。驱动代码中不能出现任何 target 名称。
- 加载期校验有三个反例单测：缺模板、缺 slot、缺类型。
- `scc compile examples/crm --pipeline v2 --backend laravel --frontend vue-tdesign -o /tmp/sc-mini-v2-crm` 能产出 Laravel 和 Vue 应用。T1 层的构建检查（T12a 交付前，可以先在报告里手动执行并记录）：`composer install && php artisan route:list`、`npm ci && npm run build` 都成功。
- v1 对照命令：`scc compile examples/crm --pipeline v1 --backend laravel --frontend vue-tdesign -o /tmp/sc-mini-v1-crm`。用 v1 和 v2 各编译一次 `examples/crm`，把两份产物做目录级 diff，结果写进报告。每处差异标为三类之一：预期的改进 / 待补的缺口 / 回归。"回归"必须为 0，否则不能交付。

## 交付物

- 代码、v2 模板目录
- `reports/S3b-<target>.md`
