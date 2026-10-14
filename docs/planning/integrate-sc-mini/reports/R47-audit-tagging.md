# R47 只读取证：Target 通用性审计 42 处违例的逐条 v1/v2 打标（批次代号 `r47-audit-tagging`）

> 目的：销掉 `R44-s3d-gate-dossier.md` §4.1 的 **「≈26 条仍需修」算术推论**——该句自述「本 dossier **未逐条枚举核对**（未把 42 条逐条打上 v1/v2 标签）」（`R44-s3d-gate-dossier.md:231`）。
> 交付物：本文件（唯一写入物）。**纯只读，无任何 git 写操作。**
> 版本锚点：所有 `文件:行号` 以 **`git show HEAD:<file>`** 实测为准（⛔ 不用工作区行号——同 worktree 有兄弟会话在途改 `internal/conformance/targetlayer.go`）。

---

## §0 结论速览

| 项 | 结论 | 证据强度 |
|---|---|---|
| **42 条口径** | 三份分报告标记「违例」共 **43** 个代码点（A:4 / B:8 / C:31）；按「**target 通用性轴**」剔除 A-F5（A 报告自述「非 target 通用性违例」）、并把 A-F4 与 C-R-11 去重（同一发现的两侧，计入 C-R-11）⇒ **42**。严重度 **6/18/18**，与总报告 §1.2 完全吻合。 | 已确证（逐条实测 + 严重度反算校验） |
| **T1 属 v1 资产** | **18** 条（随 S3d 消失） | 已确证（D1/D2/D4 逐文件归属 + `git show` 行号实测） |
| **T2 v2 仍需修** | **24** 条 | 已确证 |
| **T3 已闭合** | **0** 条 | 已确证（`ddd4fef..HEAD` 触及审计路径的文件仅 7 个，逐条复核违例仍在） |
| **T4 不可判定** | **0** 条 | —— |
| **与 R44「≈26」对照** | **不吻合**：本批实测 **24**。差 2 条，成因＝R44 把 **A-F3**（`internal/pass/lower.go`，属 D2 v1 附属）与 **R-30**（v1 模板目录 D4）误计入「v2 仍需修」；二者实为 v1 资产（随 S3d 消失）。 | 已确证 |

> **⚠️ 一句话对 owner**：删 v1 只消掉 **18/42**（阻塞 3 / 重要 6 / 次要 9），**剩 24 条在 v2 与共享层仍在**——其中 **3 条阻塞**（A-F1 `/api`·B-P-01 `/api` 发射源·B-P-02 `:id`）全部落在**共享/ v2 层**，不会因 S3d 消失。

---

## §1 42 条的权威清单与口径

### 1.1 三条来源

| 来源文件 | 角色 | 本批用途 |
|---|---|---|
| `reports/target-genericity-audit-2026-10-13.md` | 总报告（总口径 + `:19`/`:21` 的 16 条 v1 明写） | 口径、严重度分母、去重声明（`:23`/`:40`） |
| `...-A-core.md` | 分报告 A（core 层） | A-F1..F5 逐条 |
| `...-B-pattern.md` | 分报告 B（pattern/schemas/registry 层） | B-P-01..B-P-10 逐条 |
| `...-C-render-template.md` | 分报告 C（render/templates 层） | R-01..R-42 逐条 |
| `reports/R45-tir-scope.md` | 上一只读批产物 | **D1–D4 v1 可删面**（判 T1 的权威依据） |

### 1.2 本批「42 条」的口径规则（可复现）

1. **只取分报告中三态标为「违例」的条目**（排除「存疑」「按设计」「正面」）。
2. **同代码点去重**：A-F4（`internal/analytics/sqlgen.go:45-51` 方言发射集）与 C-R-11（`internal/render/v2/target.go` 方言闭集 switch）——总报告 `:40`/`:23` 逐字「A-F4 与 C-R-11 为同一发现的两侧」⇒ 计一次，归入 **C-R-11**（A-F4 不再单列）。
3. **剔除非 target 轴条目**：A-F5（`internal/projection/requests.go:18-21`）被 A 报告 `③F5` 自述为「**非 target 通用性违例（分页是 delivery 契约）**」⇒ 不计入 target 通用性 42。

**实测校验（口径自洽证据）**：
- 严格按「违例」标签穷举 = 4（A）+ 8（B）+ 31（C）= **43**；
- 应用规则 3（剔 A-F5）⇒ **42**；
- 按严重度反算：A(F1阻塞/F2重要/F3次要=1/1/1) + B(2/3/3) + C(3/14/14) = **6/18/18**，与总报告 §1.2 合并去重行逐字一致。✅
- 若**不**剔 A-F5（即把 delivery 契约的注释失真也计入），则为 **43（6/18/19）**，与总报告不符。⇒ 总报告的 42 隐含规则 3。

### 1.3 42 条 ID 列表

- **A 域（3）**：`A-F1`、`A-F2`、`A-F3`
- **B 域（8）**：`B-P-01`、`B-P-02`、`B-P-03`、`B-P-04`、`B-P-05`、`B-P-06`、`B-P-07`、`B-P-08`
- **C 域（31）**：`R-01`、`R-02`、`R-03`、`R-04`、`R-06`、`R-07`、`R-08`、`R-09`、`R-10`、`R-11`、`R-12`、`R-14`、`R-15`、`R-16`、`R-17`、`R-18`、`R-19`、`R-20`、`R-21`、`R-22`、`R-23`、`R-24`、`R-27`、`R-28`、`R-30`、`R-31`、`R-32`、`R-33`、`R-35`、`R-36`、`R-37`

> 计数：3 + 8 + 31 = **42**。
> 未被列入 42 的登记项（供交叉核对）：A-F4（存疑→并入 C-R-11）、A-F5（轴外）、B-P-09（存疑）、B-P-10（按设计）、C 域 R-05/13/25/26/29/34/38/39（按设计 8）、R-40/41/42（存疑 3）。

### 1.4 判 T1 的权威依据（`R45-tir-scope.md` §5）

| 项 | 路径 | 文件数 | 本批用途 |
|---|---|---|---|
| **D1** | `internal/render/pipeline/` | 22 | 路径前缀命中即 T1 |
| **D2** | `internal/pass/{lower,documentflow_lower,field_expand,multicompany_lower}.go`（+4 测试） | 8 | 路径前缀命中即 T1 |
| **D3** | `internal/tir/`（仅 `types.go`） | 1 | 路径前缀命中即 T1 |
| **D4** | `templates/{laravel,laravel-cap,vue,vue-cap}/` | 4 目录 | 路径前缀命中即 T1 |

> `R45-tir-scope.md:203` 另注：`internal/render/registry.go` 同为 v1（只被 `Run` v1 用），`internal/render/` 顶层**其余文件不随 S3d 删**（见 §2 对 R-04 的实测）。

---

## §2 逐条落回仓库复核（主体表）

**判档方法（不靠文件名猜测）**：
1. 该条 `文件` 是否命中 §1.4 的 D1–D4 ⇒ **T1**；
2. 否则实测该包的**实际 import 者/调用者**属 v1 还是 v2 ⇒ **T2**（判例见 R-04、A-F3）；
3. **T3**：复核 `ddd4fef..HEAD`（审计锚点→收工）之间是否被修；
4. 都无法判定 ⇒ **T4**（本批为 0）。

**行号锚点＝HEAD（`0f7c42b`）**，全部经 `git show HEAD:<file>` 实测（见 §5.2 表）。

| 条目 | 报告出处 | `文件:行号@HEAD` | 分档 | 依据（代码事实） |
|---|---|---|---|---|
| **A-F1** | 分A §②F1 / 总 §2主线1、§3.1#2 | `internal/projection/wire/wire.go:610,634,668,727` | **T2** | `projection/wire` 属 v2（`R45-tir-scope.md:134-141` 实测不 import v1 tir，只 import `tir2`）；`:610` 逐字 `strings.TrimPrefix(src.Path, "/api")`。删 v1 不触及此包。 |
| **A-F2** | 分A §②F2 / 总 §3.2 | `internal/analytics/window.go:121-124` | **T2** | `internal/analytics` 非 D1–D4；`:122` 逐字 `LayoutDateTime = "2006-01-02 15:04:05"`（Go 参考时间词法）。 |
| **A-F3** | 分A §②F3 / 总 §3.2 | `internal/pass/lower.go:32-37`；`internal/compile/compile.go:105-110,573` | **T1** | `pass/lower.go`＝**D2**（`R45 §5`：`lower.go` 属 v1 附属）；`compile.go:105-110` 实测位于 `case PipelineV2: return runV2`(**`compile.go:94`**) **之后**，v2 早退不达 ⇒ v1 专属；`:573` `LowerOnly` 逐字 `LowerOnlyWithTargets(inputDir, "laravel", "vue-tdesign")`，同为 v1（`R45 §7.2` 列 `compile.go` v1 路径）。 |
| **B-P-01** | 分B §②/§③B-P-01 / 总 §2主线1、§3.1#1 | `internal/pattern/crud.go:156`；`internal/pattern/search.go:164` | **T2** | `internal/pattern` 为**共享层**（`R44 §4.1:232` 明写「共享层，S3d 不删」）；`:156` 逐字 `Base: "/api/" + path`（发射源）。 |
| **B-P-02** | 分B §②/§③B-P-02 / 总 §2主线2、§3.1#3 | `internal/pattern/crud.go:136`；`internal/pattern/attachment.go:109,116` | **T2** | 同上，共享层；`:136` 逐字 `Path: "/" + path + "/:id/edit"`。 |
| **B-P-03** | 分B §②/§③B-P-03 / 总 §3.2 | `internal/pattern/crud.go:149` vs `search.go:138`；`conformance/level-2/crud-search/expected/capability.ir.yaml:11-38` | **T2** | 共享层；`crud.go:149` `Path: path` vs `search.go:138` `Path: "/" + path` 斜杠双形态。conformance golden 亦不随 S3d 删。 |
| **B-P-04** | 分B §②/§③B-P-04 / 总 §2主线3、§3.2 | `internal/pattern/naming.go:44-50`；`internal/naming/naming.go:59-71` | **T2** | 共享层；`:44` 逐字 `func resourcePath(...) { return pluralize(toSnake(entityName)) }`；`internal/naming` 非 D1–D4。 |
| **B-P-05** | 分B §②/§③B-P-05 / 总 §3.2 | `schemas/capability.ir.schema.yaml:105-110` | **T2** | `schemas/` 非 D1–D4；实测 `:105` 逐字 `required: [kind, expression, php]`、`:110` `php: { type: string }`。 |
| **B-P-06** | 分B §②/§③B-P-06 / 总 §3.3 | `schemas/backend.ir.schema.yaml:72,117,122`；`internal/tir/types.go:112` | **T2（含 T1 半边）** | 混合条目：`tir/types.go:112`＝**D3（T1 半边，随 S3d 消失）**；`schemas/backend.ir.schema.yaml:72/117/122` 实测仍在（非 D1–D4）⇒ 条目整体判 T2。 |
| **B-P-07** | 分B §②/§③B-P-07 / 总 §3.3 | `internal/pattern/masterdetail.go:101` | **T2** | 共享层；`:101` 逐字 `... which Laravel renders via the foreignId overlay.` |
| **B-P-08** | 分B §②/§③B-P-08 / 总 §3.3 | `patterns/registry/crud.yaml:141,188,278,301`；`search.yaml:286-292` | **T2** | `patterns/registry/` 非 D1–D4；实测 `crud.yaml:141` `api_base: "/api/{resource_path}"`、`:188` `path: "/{resource_path}/:id/edit"`、`:278` `base: /api/customers`、`:301` `path: /customers/:id/edit`；`search.yaml:286` 笔误 `snance_case`、`:292` `saved_views_route: /{resource_path}/saved-views`。 |
| **R-01** | 分C §②/§③R-01 / 总 §3.1#4 | `internal/render/pipeline/crud_backend.go:272-281` | **T1**〔D1〕 | `internal/render/pipeline` = D1；实测 `:272` `if vm.HasPermissions {`，其下 `filepath.Join(outDir, "app/Contracts/CurrentSubject.php")`。 |
| **R-16** | 分C §②/§③R-16 / 总 §3.1#5 | `internal/render/pipeline/crud_backend_vm.go:671-704` | **T1**〔D1〕 | D1；实测 `:683` 逐字 `func phpRoundingExpr(mode, scaled string) string {`。 |
| **R-18** | 分C §②/§③R-18 / 总 §3.1#6 | `internal/render/pipeline/crud_backend_vm.go:341-385` | **T1**〔D1〕 | D1；实测 `:341` 逐字 `func toMigTable(t tir.Table) migTable {`。 |
| **R-02** | 分C §②/§③R-02 / 总 §3.2 | `internal/render/pipeline/crud_backend.go:35-45` | **T1**〔D1〕 | D1；实测 `:35` 逐字 `func defaultBackendCRUDPaths() BackendCRUDPaths {`。 |
| **R-03** | 分C §②/§③R-03 | `pipeline/crud_backend.go:175-277`、`pipeline/crud_frontend.go:132,146,166,173,176` | **T1**〔D1〕 | D1；实测 `crud_frontend.go:132` `render.ExecuteTemplate(tmpls, "list.vue.jet", ...)`（硬编码模板名）。 |
| **R-04** | 分C §②/§③R-04 / 总 §3.3 | `internal/render/engine.go:172-176` | **T2** | **仅按路径会误判为 T1（`internal/render/` 顶层）**——实测 v2 **仍在用**本包：`internal/render/v2/pipeline.go:74` `render.ParseOverlays(...)`、`:96/246` `render.CopyDir(...)`、`v2/target.go:518` `render.NormalizeOutputPath(...)` ⇒ 包不随 S3d 删，死代码 `TargetPaths`（`:173`）仍在。 |
| **R-06** | 分C §②/§③R-06 / 总 §2主线3、§3.2 | `internal/render/v2/context.go:308,500`；`context_export.go:89`；`context_reporting.go:515` | **T2** | `internal/render/v2` ＝ v2 主管线；实测 `context.go:308` `Controller: ep.Resource + "Controller"`、`:500` 同、`context_export.go:89` 同、`context_reporting.go:515` `rep.Entity + "Controller"`。 |
| **R-07** | 分C §②/§③R-07 / 总 §2主线3、§3.2 | `internal/render/v2/context_service.go:83,105-115` | **T2** | 实测 `:83` `ContractClass: class + "Contract"`（`sortParamsRequiredFirst` 注释自认 target 决定）。 |
| **R-08** | 分C §②/§③R-08 / 总 §2主线3、§3.2 | `internal/render/v2/context_frontend.go:264-270`；`context_frontend_action.go:425-430` | **T2** | 实测 `context_frontend.go:264` `func statsFetchName(entity string) string`、`context_frontend_action.go:425` `func frontActionName(...)`。 |
| **R-09** | 分C §②/§③R-09 / 总 §3.3 | `internal/render/v2/context.go:523` | **T2** | 实测 `:523` 逐字 `key = "_invariant"`。 |
| **R-10** | 分C §②/§③R-10 / 总 §3.3 | `internal/render/v2/onceabi.go:159` | **T2** | 实测 `:159` 逐字 `sig := &ServiceSignature{Method: "execute", Returns: "array"}`。 |
| **R-11** | 分C §②/§③R-11 / 总 §2主线5、§7-O2 | `internal/render/v2/target.go:585-594` | **T2** | 行号**已漂移**：HEAD 实测闭集 switch 落在 `target.go:648-658`（`case "sqlite"`/`case "mysql"`/错误串 `outside the known set (sqlite\|mysql)`）；因 `T-F2 per_avg` 批（`30cb632`）使文件增长约 64 行。 |
| **R-12** | 分C §②/§③R-12 / 总 §3.2 | `internal/render/pipeline/crud_backend_vm.go:442,659-669,737` | **T1**〔D1〕 | D1；实测 `:442` `Name: ep.Resource + "Controller"`。 |
| **R-14** | 分C §②/§③R-14 / 总 §3.1#5、§3.2 | `internal/render/pipeline/crud_backend_vm.go:190-203` | **T1**〔D1〕 | D1；实测 `:193` 逐字 `func phpParamMap(params map[string]string) string {`。 |
| **R-15** | 分C §②/§③R-15 / 总 §3.2 | `internal/render/pipeline/crud_backend_vm.go:614-635` | **T1**〔D1〕 | D1；实测 `:616` 逐字 `func phpAssocMap(pairs [][2]string) string {`。 |
| **R-17** | 分C §②/§③R-17 / 总 §3.2 | `internal/render/pipeline/crud_backend_vm.go:750-760` | **T1**〔D1〕 | D1；实测 `:754` 逐字 `func phpStrList(items []string) string {`。 |
| **R-19** | 分C §②/§③R-19 / 总 §3.2 | `internal/render/pipeline/crud_backend_vm.go:419-436` | **T1**〔D1〕 | D1；实测 `:419` `for _, rel := range r.Relations {`（其下 `Type: "hasMany"`/`belongsTo`）。 |
| **R-20** | 分C §②/§③R-20 / 总 §3.2 | `internal/render/pipeline/crud_backend.go:347` | **T1**〔D1〕 | D1；实测 `:347` 逐字 `parts = append(parts, "'nullable'")`。 |
| **R-21** | 分C §②/§③R-21 / 总 §2主线4、§3.2 | `internal/render/v2/context_frontend_action.go:313-366` | **T2** | v2；实测 `:313` 逐字 `func frontDisabledAtom(entity string, a FrontActionView, p FrontPrecondition, read string) (string, error) {`。 |
| **R-22** | 分C §②/§③R-22 / 总 §2主线4、§3.2 | `internal/render/v2/context_frontend.go:137-139`；`context_frontend_action.go:262,267` | **T2** | v2；实测 `context_frontend.go:137` 逐字 `func tsPath(path string) string {`（`:id`→`${id}`）。 |
| **R-23** | 分C §②/§③R-23 / 总 §2主线4、§7-O5 | `internal/render/v2/context_reporting.go:245-491` | **T2** | v2；实测 `:245` `func reportingColumn(relation, column string) string {`（SQL 骨架段）。 |
| **R-24** | 分C §②/§③R-24 / 总 §3.3 | `internal/render/pipeline/globals.go:9-27,29-35,62-73` | **T1**〔D1〕 | D1；实测 `:9` `func JetGlobals(keys []string) map[string]any {`、`:29` `func quoteList(...)`、`:62` `func jsStringArray(...)`。 |
| **R-27** | 分C §②/§④ / 总 §3.2 | `templates/*`（v2 `target.v2.yaml` 词汇盘点；缺口：命名策略/JS 谓词/JS 语法/方言集合） | **T2** | 盘点对象为 **v2** target 词汇表；实测 `templates/laravel.v2/target.v2.yaml` 仍无 `naming`/`suffix` 词汇键（grep 仅命中注释行）。 |
| **R-28** | 分C §②/§③R-28 / 总 §3.2 | `internal/render/v2/pipeline.go:67-73` | **T2** | v2；实测 `:67` `globals := map[string]any{`（Jet 全局仅 join/phpStr/jsStr/goStr/pascal，无模板内自定义函数机制）。 |
| **R-30** | 分C §②/§③R-30 / 总 §3.3 | `templates/{laravel,vue,laravel-cap}/…/list.php.jet` | **T1**〔**D4**〕 | v1 模板目录；实测 `templates/laravel/overlays/methods/list.php.jet:11` 逐字 `$query->orderByDesc('id')->paginate(20)`。**注意：这是 D4 资产，不在总报告「16 条 C 域 v1（＝pipeline）」口径内**——见 §3.2。 |
| **R-31** | 分C §②/§③R-31 / 总 §3.2 | `internal/render/v2/actiongate.go`（vs `templates/laravel.v2/overlays/action_controller.php.jet:39-46`） | **T2** | v2；实测 `actiongate.go:3` 逐字 `// actiongate.go — the Canonical six-ring authorization gate evaluator`。 |
| **R-32** | 分C §②/§③R-32 | `internal/render/pipeline/paths.go` + `crud_backend.go:57-58` | **T1**〔D1〕 | D1；实测 `crud_backend.go:57` `if paths.Migration == "" {`（Go 默认值即 laravel 约定）。 |
| **R-33** | 分C §②/§③R-33 / 总 §3.3 | `internal/render/v2/context_frontend.go:836-850` | **T2** | v2；实测 `:836` 逐字 `func formPayloadKeys(declaredType, name string) []string {`。 |
| **R-35** | 分C §②/§③R-35 / 总 §3.3 | `internal/render/pipeline/bigint_test.go:68-105` | **T1**〔D1〕 | D1（测试文件在 pipeline 目录内）；实测 `:78` `for _, manifestPath := range targets {`（跨 target 循环断言 Laravel 路径）。 |
| **R-36** | 分C §②/§③R-36 / 总 §3.3 | `internal/render/pipeline/prohibited_test.go:98-101` | **T1**〔D1〕 | D1；实测 `:98` `for _, rel := range []string{`（同类跨 target 断言）。 |
| **R-37** | 分C §②/§③R-37 / 总 §3.3 | `internal/render/pipeline/numeric_rounding_test.go:127-181` | **T1**〔D1〕 | D1；实测 `:127` `for _, manifestPath := range targets {`（把 R-16 焊进测试）。 |

**主体表计数**：T1 = **18**，T2 = **24**（含 `B-P-06` 的 T2 半边；其 D3 半边为 T1，不单计），T3 = **0**，T4 = **0**。合计 42，与 §1.3 清单逐条对应。

---

## §3 汇总与对照

### 3.1 T1/T2/T3/T4 计数表

| 分档 | 计数 | 阻塞 | 重要 | 次要 |
|---|---|---|---|---|
| **T1 属 v1 资产**（随 S3d 消失） | **18** | 3 | 6 | 9 |
| **T2 v2 仍需修** | **24** | 3 | 12 | 9 |
| **T3 已闭合** | **0** | 0 | 0 | 0 |
| **T4 不可判定** | **0** | 0 | 0 | 0 |
| **合计** | **42** | **6** | **18** | **18** |

**T1 明细（18）**：A-F3；R-01、R-02、R-03、R-12、R-14、R-15、R-16、R-17、R-18、R-19、R-20、R-24、R-30、R-32、R-35、R-36、R-37
**T2 明细（24）**：A-F1、A-F2；B-P-01..B-P-08（8）；R-04、R-06、R-07、R-08、R-09、R-10、R-11、R-21、R-22、R-23、R-27、R-28、R-31、R-33（14）

**T1 按可删面（D 项）细分**：
| D 项 | T1 条数 | 条目 |
|---|---|---|
| D1 `internal/render/pipeline/` | 16 | R-01,02,03,12,14,15,16,17,18,19,20,24,32,35,36,37 |
| D2 `internal/pass/` v1 附属 + compile.go v1 分支 | 1 | A-F3 |
| D3 `internal/tir/` | （含于 B-P-06 半边，未单计） | — |
| D4 v1 模板目录 | 1 | R-30 |

> **与总报告 `:19`「16/31 条 C 域违例在 v1」核对**：本批实测 `internal/render/pipeline` 命中 **恰 16**，与总报告逐字吻合 ✅。但**C 域真正的 v1 资产是 17 条**（多出 R-30，落在 D4 模板目录而非 pipeline）——总报告的「16」是 pipeline-only 口径。

### 3.2 与 `R44-1`「≈26 条仍需修」逐字对照

| 项 | R44 §4.1（`R44-s3d-gate-dossier.md:226-227`） | R47 本批实测 | 结论 |
|---|---|---|---|
| v1 资产 | **16**（并注明「C 域 31 条中」） | **18**（T1） | **不吻合**（+2） |
| v2 仍需修 | **≈26**（＝42−16 算术推论） | **24**（T2） | **不吻合**（−2） |
| v2 桶分解 | C 域约 15 + B 域 8 + A 域约 3 | C 域 **14** + B 域 **8** + A 域 **2** | C −1、A −1 |

**不吻合成因（已逐条定位）**：R44 的 16 是**总报告明写的 pipeline-only 口径**；它漏掉了两条**同样随 S3d 消失、但不在 `internal/render/pipeline` 下**的 v1 资产：
1. **A-F3**（`internal/pass/lower.go:32-37`）——`internal/pass/lower.go` 属 **D2 v1 附属**（`R45-tir-scope.md:213`）；R44 把它算进了 A 域「≈3 条 v2 仍需修」。
2. **R-30**（`templates/laravel/…/list.php.jet:11`）——v1 模板目录属 **D4**（`R45-tir-scope.md:201`）；R44 的「C 域约 15」含它。

⇒ **本批实测为准：T1 = 18、T2 = 24**。R44 的「≈26」作为算术推论被本批**证伪**（差 2 条）。

**其它已核对的 R44 承述**：
- R44 `:232`「B 域 8 条在 `internal/pattern`（共享层）——已逐条读 B 报告确认」：本批复核 **成立**（B-P-01..08 全落 `internal/pattern`/`internal/naming`/`schemas`/`patterns/registry`，均为共享层）。
- R44 `:233`「A 域 B-P-06 触及 `internal/tir/types.go:112`（v1 死字段）——这一半随 D3 消失」：本批复核 **成立**（`tir/types.go:112` = D3）；但条目另一半 `schemas/backend.ir.schema.yaml:72/117/122` **仍在**，故整条判 **T2**。
- R44 `:235`「O4 的 16 条 v1 违例随 S3d 自动消失」：本批修正为 **18 条**（同 §3.2 成因）。

### 3.3 T2（仍需修）按严重程度分档 —— `D-22` 排期输入

| 严重程度 | 计数 | 条目 |
|---|---|---|
| **阻塞** | **3** | A-F1（wire.go 4 处 `/api` 硬编码）、B-P-01（pattern 发射源 `Base: "/api/"+path`）、B-P-02（`:id` 冒号形态 + 双参数约定） |
| **重要** | **12** | A-F2（window Layout）、B-P-03（斜杠双形态）、B-P-04（命名约定双拷贝）、B-P-05（CapIR schema `php`）、R-06/R-07/R-08（v2 命名后缀/函数名配方）、R-21（JS 谓词编译）、R-22（JS 路径/属性语法）、R-23（SQL 骨架）、R-27（v2 词汇缺口盘点）、R-31（六环双轨） |
| **次要** | **9** | B-P-06（backend schema/`tir` 死字段）、B-P-07（注释词法）、B-P-08（registry `api_base`/`:id` 写死）、R-04（`TargetPaths` 死代码）、R-09（`_invariant`）、R-10（once ABI `execute`/`array`）、R-11（方言闭集）、R-28（Jet 无模板内函数）、R-33（`formPayloadKeys` 双轨） |
| **合计** | **24** | —— |

**T2 按层细分**：`internal/render/v2` **13** 条（R-06,07,08,09,10,11,21,22,23,27,28,31,33）；共享层（`pattern`/`naming`/`schemas`/`registry`）**8** 条（B-P-01..08）；`internal/projection`+`analytics` **2** 条（A-F1、A-F2）；`internal/render` 顶层 **1** 条（R-04）。

> **对 D-22 的含义**：S3d 删 v1 后，**3 条阻塞全部保留**（都在共享层/ v2），不会因切换而消解；`D-22` 的「重要/次要」面（21 条）也全部保留。**唯二「随切换消失」的**是 T1 的 18 条——其中 16 条（pipeline）为压舱式遗留。

---

## §4 未覆盖 / 不可判定（如实声明）

**T4 = 0**：42 条全部落到 T1/T2/T3，本批**没有**不可判定条目。以下为**方法边界与残留不确定性**（不得读成「不存在」）：

1. **T3 的判定范围**：本批只复核审计锚点 `ddd4fef` → 收工 `0f7c42b` 之间。命令与输出（**未截断**）：
   `git diff --name-only ddd4fef..HEAD -- internal/render internal/pattern internal/analytics internal/projection internal/compile internal/pass internal/tir schemas patterns/registry templates internal/naming`
   → **恰 7 个文件**：`internal/analytics/{compile,compile_test,pipeline_test,sqlgen,sqlgen_test,types,validate}.go`、`internal/render/v2/target.go`、`templates/laravel.v2/target.v2.yaml`。其中 **R-11 的文件（`render/v2/target.go`）确有改动**，但逐行实测违例仍在（仅行号漂移至 `:648-658`）；`sqlgen.go` 改了但 A-F4 的 `Dialects` 闭集仍在（`:46-51`）；`laravel.v2/target.v2.yaml` 改了但**未**新增命名词汇。⇒ 无一条闭合。
2. **R-30 的模板清单只部分复验**：`/usr/bin/grep -rn "paginate(20)" templates/{laravel,vue,laravel-cap}` 全量输出仅 **1 行命中**（`templates/laravel/overlays/methods/list.php.jet:11`）；据此不能断言 vue/laravel-cap 亦有同款（C 报告 `:352` 称「v1 三 target 的 list 模板」）。该条分档不受影响（D4 整体删除）。
3. **`internal/render` 顶层的 v1/v2 归属**：本批只对 **R-04 所在 `engine.go`** 做了 import 者实测（v2 在用 ⇒ 存活）。`overlay_registry.go` 的归属**未核实**（`R45-tir-scope.md:264` 同为未决），不影响本 42 条分档。
4. **「T1 随 S3d 消失」是静态可达性结论**，非运行时验证：依据 `R45-tir-scope.md` 的 D1–D4 清单；本批**未跑构建**（只读纪律，未执行 `regress.sh build`）。
5. **`templates/*.v2` 的词汇缺口（R-27）** 只做了存在性 grep（无 `naming`/`suffix` 键），未逐 target 全量盘点——判 T2 的依据是「R-06/07/08 的实现仍在 `internal/render/v2/*.go`」，不依赖该盘点。
6. **无「需实现批」项**：本批未遇到「必须改代码才能判定」的条目，故未产 T4。

---

## §5 锚点

### 5.1 提交锚点
- **开工 HEAD**：`0f7c42ba7e9167880cbe7731b458f22a144ed69a`（分支 `integrate/sc-mini`）。
- **收工 HEAD**：`0f7c42ba7e9167880cbe7731b458f22a144ed69a`（本批纯只读，**无新提交**）。
- `git status --porcelain` 开工快照：` M internal/conformance/targetlayer.go`（**兄弟会话在途，本批未触碰**）、`?? .workbuddy/skills/scc-lowcost-regress.zip`。
- 审计基准锚点（上游报告自述）：总报告 `:43` 记 `fd94a77→ddd4fef→7935bf2`；本批的 `..HEAD` 区间下界取 **`ddd4fef`**（A/C 分报告自述审计时点），上界 `0f7c42b`。

### 5.2 被读取的关键文件版本锚点表（`文件:行@HEAD=0f7c42b`）

| 文件:行 | 内容 | 本批用途 |
|---|---|---|
| `internal/projection/wire/wire.go:610` | `strings.TrimPrefix(src.Path, "/api")` | A-F1 T2 依据 |
| `internal/analytics/window.go:122` | `LayoutDateTime = "2006-01-02 15:04:05"` | A-F2 T2 依据 |
| `internal/pass/lower.go:32-37` | `opts.BackendTarget = "laravel"` 默认 | A-F3 T1 依据（D2） |
| `internal/compile/compile.go:94` | `return runV2(opts)`（早退） | A-F3「v1 专属」依据 |
| `internal/compile/compile.go:105-110` | 默认值（v2 早退后不可达） | A-F3 T1 依据 |
| `internal/compile/compile.go:573` | `LowerOnlyWithTargets(inputDir, "laravel", "vue-tdesign")` | A-F3 T1 依据 |
| `internal/pattern/crud.go:156` / `search.go:164` | `Base: "/api/" + path` | B-P-01 |
| `internal/pattern/crud.go:136` / `attachment.go:109,116` | `"/:id/edit"`、`+ "/:id"`、`+ "/:id/preview"` | B-P-02 |
| `internal/pattern/crud.go:149` / `search.go:138` | `Path: path` vs `Path: "/" + path` | B-P-03 |
| `internal/pattern/naming.go:44` / `internal/naming/naming.go:59` | `func resourcePath` / `func TableName` | B-P-04 |
| `schemas/capability.ir.schema.yaml:105,110` | `required: [kind, expression, php]`、`php:` | B-P-05 |
| `schemas/backend.ir.schema.yaml:72,117,122` | `php:` ×3 | B-P-06 |
| `internal/tir/types.go:112` | `PHP string \`yaml:"php,omitempty"\`` | B-P-06（T1 半边，D3） |
| `internal/pattern/masterdetail.go:101` | `... Laravel renders via the foreignId overlay` | B-P-07 |
| `patterns/registry/crud.yaml:141,188,278,301`；`search.yaml:286,289,292` | `api_base`/`:id`/`snance_case`/`saved_views_route` | B-P-08 |
| `internal/render/engine.go:172-176` | `func TargetPaths(...)` | R-04 |
| `internal/render/v2/pipeline.go:74,96,246`；`v2/target.go:518` | `render.ParseOverlays/CopyDir/NormalizeOutputPath` | **R-04 判 T2 的反误判依据**（v2 在用 `internal/render` 顶层包） |
| `internal/render/v2/target.go:648-658` | `case "sqlite"/"mysql"`、`outside the known set (sqlite\|mysql)` | R-11 **重锚**（原报 585-594） |
| `internal/render/v2/context.go:308,500,523` | `+"Controller"`、`_invariant` | R-06 / R-09 |
| `internal/render/v2/context_service.go:83` | `class + "Contract"` | R-07 |
| `internal/render/v2/context_frontend.go:137,264,836` | `tsPath`、`statsFetchName`、`formPayloadKeys` | R-22 / R-08 / R-33 |
| `internal/render/v2/context_frontend_action.go:313,425` | `frontDisabledAtom`、`frontActionName` | R-21 / R-08 |
| `internal/render/v2/context_reporting.go:515` / `context_export.go:89` | `+"Controller"` | R-06 |
| `internal/render/v2/onceabi.go:159` | `Method: "execute", Returns: "array"` | R-10 |
| `internal/render/v2/pipeline.go:67` | `globals := map[string]any{` | R-28 |
| `internal/render/v2/actiongate.go:3` | 六环 gate evaluator 文件头 | R-31 |
| `internal/render/pipeline/{crud_backend.go:35,272,347；crud_backend_vm.go:193,341,419,442,616,683,754；crud_frontend.go:132；globals.go:9,29,62}` | 逐条违例锚点 | R-01/02/03/12/14..20/24/32 |
| `internal/render/pipeline/{bigint_test.go:78；prohibited_test.go:98；numeric_rounding_test.go:127}` | 测试焊死锚点 | R-35/36/37 |
| `templates/laravel/overlays/methods/list.php.jet:11` | `->paginate(20)` | R-30（D4） |
| `templates/laravel.v2/target.v2.yaml` | grep `naming\|suffix` 零词汇命中 | R-27 |
| `reports/R45-tir-scope.md:192-203` | D1–D4 可删面清单 | T1 判据来源 |
| `reports/R44-s3d-gate-dossier.md:216-235` | §4.1「≈26」原文 | §3.2 对照对象 |

### 5.3 本批「有把握 / 存疑」边界

- **有把握（已实测穷举）**：① 42 条口径自洽（严重度反算 6/18/18 吻合）；② T1 = 18 / T2 = 24 / T3 = 0 / T4 = 0；③ `internal/render/pipeline` 命中恰 16 条（与总报告 `:19` 吻合）；④ R-04 的 `internal/render` 顶层包被 v2 使用（`render.ParseOverlays/CopyDir/NormalizeOutputPath` 三处 import 实测）。
- **存疑（未穷举）**：① R-30 在 vue/laravel-cap 是否同款（只实测到 laravel 1 处，不影响分档）；② `internal/render/overlay_registry.go` 的 v1/v2 归属未核（不影响本 42 条）；③ T1「随删消失」为静态结论，未跑构建。
- **本批不判定**：`R44 §6` 的 X6 前端投影 pending 是否阻断 S3d（属 owner 裁决域）；R-23 的模板侧可行性（O5）；R-27 缺口是否阻塞第二 target（O6）。
