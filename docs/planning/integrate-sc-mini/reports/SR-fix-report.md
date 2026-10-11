# SR-fix 报告：laravel.v2 list 端点白名单过滤与排序

> 批次：S3b（挂裁决点 1）｜负责：`sr-fix`｜分支：`integrate/sc-mini`
> 结论：**SR-01 / SR-02 已由红转绿（M1 7/10 → 9/10），仅剩 RB-02。**

---

## 1. 改了什么，为什么这么改

### 1.1 唯一改动文件

`templates/laravel.v2/overlays/methods/list.php.jet`（+58 / -6）

**未触碰**：`internal/**`（除新增一个 `_test.go`，见 §4）、`templates/laravel-cap.v2/**`、
`templates/vue*.v2/**`、`conformance/**`、`shared/**`、`baselines/**`。
`git diff --stat templates/` 输出仅 `laravel.v2/overlays/methods/list.php.jet` 一行，可复核。

### 1.2 缺口的事实

改前 plain 侧的 list 片段（`list.php.jet:1-13`）只渲染两件事：

```php
{{- if .Controller.HasSearch }}
if ($search = $request->query('search')) {
    $query->where('{{ .Controller.Search }}', 'like', '%'.$search.'%');
}
{{- end }}
$query->orderByDesc('id')->paginate(...)
```

即：**单列 `search`**、**无 filter**、**无 sort**。而 wire 契约声明的 list query 键有四个
（`internal/projection/wire/wire.go:354-366`）：`page`/`page_size`、**`search`**、
**`filter`**、**`sort`**+**`sort_dir`**。三者中两个在 plain 产物里根本没有渲染点——
L4 声明了、模板没渲染，acceptance 自然查不动。这与 `S3D-PROGRESS.md:32-33` 的登记一致。

### 1.3 移植内容（cap → plain）

lead 给的前提全部复核通过，未新增任何 Go 字段：

| 能力 | cap 变体 | plain 变体（改后） |
|---|---|---|
| C1 多字段关键词 | 已有 | 移植，但**同时接受 `keywords` 与 `search`**（见下） |
| C2 白名单过滤 | 已有 | 移植 |
| C3 白名单排序 | 已有 | 移植 |
| C5 白名单 eager-load | 已有 | 移植 |
| C4 page size | 已有 | plain 已有等价写法，未动 |
| 主体注入判据 | `HasAuthSubject` | **保持 `HasPermissions`**（按 lead 要求） |

渲染上下文字段均为既有、通用（`internal/render/v2/context.go:214-223`，填充于 `:507-508`），
`derive.php.jet` 两套 diff 为空，印证 cap 是「adds coverage, does not fork semantics」。

### 1.4 唯一有意的偏离：双查询名（`keywords` + `search`）

cap 变体只读 `keywords`。我没有照抄，因为**两个名字在本仓各有真实调用方**：

- `keywords` —— acceptance 规约（`shared/acceptance/led-erp-m1.yaml:92-93`），
  经 `CompilerDialect::specDoList` 以 `http_build_query` 原样发到 query string
  （`shared/acceptance/CompilerDialect.php:110-117`）。SR-01/SR-02 只认它。
- `search` —— wire 契约声明的键（`wire.go:359`），也是生成的前端列表页实际发送的键
  （`templates/vue.v2/overlays/list.vue.jet:33`：`{ search: keyword.value || undefined, ... }`）。

若只移植 `keywords`，SR 转绿但**前端搜索当场失效**；若只保留 `search`，SR 依然红。
故实现为二者喂同一个白名单、同一个 OR 组：

```php
$keywords = trim((string) ($request->query('keywords') ?? $request->query('search', '')));
```

这是**并集而非分叉**：一条查询走同一段代码，不存在两套语义。

---

## 2. 三条护栏的结果

全部在改动**之后**执行。

| 护栏 | 命令 | 结果 |
|---|---|---|
| `TestWireIsReadOnly` | `go test ./internal/projection/wire/` | ✅ PASS |
| `TestSearchColumnsFallbackChain` | `go test ./internal/render/v2/ -run ...` | ✅ PASS |
| `TestQueryMapsExcludesComputed` | 同上 | ✅ PASS |
| `internal/render/v2` 全包 | `go test ./internal/render/v2/...` | ✅ ok 0.576s |
| conformance `wire.x6` | `scc conformance --extension wire.x6` | ✅ T0 51 passed, **0 skipped** |
| conformance `targets.x6` | `scc conformance --extension targets.x6` | ✅ T0 50 / T1 18 / T2 13 passed，**0 skipped** |

`targets.x6` 含 laravel 与 laravel-cap **两侧**的 T1 静态检查与 T2 行为场景
（`conformance/targets.yaml:18-28`、`:57-64`），两侧全绿，未出现「plain 修好、cap 坏了」。

> **诚实声明**：收尾复跑 `targets.x6` 时shell 连续 3 次被 SIGTERM（exit 137），
> 上表 `targets.x6` 一行为**改动后已完成的完整一次运行**（日志 `/tmp/scc-regress/targets.log`）。
> 随后新增了 §4 的测试文件，此后未再成功复跑该套件。新增文件是纯 `_test.go`、
> 不参与 conformance 渲染路径，但**这一点未由实跑复证**，列为 §6 未完成项。

---

## 3. 是否真的让 SR-01/SR-02 转绿

**是，已实跑证实（非推断）。**

容器内实跑（镜像 `scc-acceptance-php:8.4`，`--pull=never`，未 pull/build 新镜像）：

```
v2 pipeline + --backend laravel + examples/led-erp-full
M1:  9/10 passed, 1 failed    failed: RB-02
```

**改前基线**（`reports/S3d-prebatch.md:165` 登记）：M1 **7/10**，失败 `RB-02/SR-01/SR-02`。
**改后**：失败集合收敛为 `{RB-02}`，SR-01、SR-02 均通过；且 10/10 场景全部实际执行
（`executed: 10`，非 fail-fast 早退）。

入库证据：`reports/evidence/v2-led-erp-m1.sr-fix.spec-report.json`

```
summary:    {'total': 10, 'executed': 10, 'passed': 9, 'failed': 1}
failed_ids: ['RB-02']
SR-01 -> pass
SR-02 -> pass
RB-02 -> fail
```

RB-02 不属本批（另有 `RB-02-diagnosis.md` 派发），RC-02/DF-02 属OTC 批次，均未触碰。

### 3.1 产物层核对

编译 `examples/led-erp-full --pipeline v2 --backend laravel`，`PartnerController::index`
渲染出的白名单正好覆盖 SR-01/SR-02：

```php
$searchable  = ['name', 'code', 'level', 'phone', 'region'];        // SR-01 keywords
$filterable  = ['code'=>'code', 'level'=>'level', 'name'=>'name',
                'tenant'=>'tenant_id', ...];                        // SR-02 filter[level]
$sortable    = [同上];                                              // SR-02 sort=code&sort_dir=asc
```

- SR-01 `keywords=光明` → 命中 `name`；`keywords=G-002` → 命中 `code`（多字段 OR 组）。
- SR-02 `filter[level]=gold` → `where('level','gold')`；`sort=code&sort_dir=asc` → 白名单内排序。
- computed 键未泄漏进任一白名单（`queryMaps` 排除 computed，见 `context_query.go:38-40`）。

PHP 语法检查：`backend/app/Http/Controllers/**/*.php` 全部 `php -l` 通过，无告警。

### 3.2 cap 侧未被破坏（已证）

跑`--backend laravel-cap` 时 M1 是 0/10，**但这不是本批造成的**。两步取证：

1. **失败原因与 list 无关**：所有用例的 seed 阶段即 HTTP 500，
   `Class "App\Http\Controllers\Api\ValidationException" not found`（`PartnerController.php:111`），
   即 `create.php.jet` 的分区守卫缺 `use Illuminate\Validation\ValidationException`。
2. **产物逐字节比对**：把本批改动 `git stash` 后重新编译 cap，
   `diff` 改动前后的 `PartnerController.php` → **完全一致**。

即cap 侧存在一个**先前已存在的** `create.php.jet` 缺 import 缺陷（cap 模板目录本批未改），
按 lead 的范围约束（`templates/laravel-cap.v2/**` 禁改）**未修**，登记为 §6 遗留。

---

## 4. 回迁入库的回归保护

按「证据必须是仓库里的文件」的要求，验证断言已从`/tmp` 临时脚本**回迁入库**：

`internal/render/v2/plain_list_query_test.go`（新增，2 个测试）

- `TestPlainListRendersWhitelistedQuerySurface` —— 断言**渲染出的 PHP**携带
  C1/C2/C3 的白名单与 OR 组，且 computed 键不泄漏。刻意断言渲染产物而非上下文字段：
  上下文字段本就共享（`TestSearchColumnsFallbackChain`/`TestQueryMapsExcludesComputed` 已钉），
  从未证明的是**plain 模板真的消费了它们**。
  片段路径经 target 自己的 registry 解析（同 `buildMethodsBody` 的查法），
  registry 改名会让测试显式失败而非静默跳过。
- `TestPlainListKeepsUnscopedSubjectGuard` —— 钉住§1.3 那条「不要顺手统一」的边界：
  plain 用 `HasPermissions`、cap 用 `HasAuthSubject`，二者是**故意不同**的判据。
  一个「把两套模板对齐」的善意改动会让所有无分区端点静默丢失 `scopeRead`，此测试使其失败。

**变异验证**（证明测试真的有牙）：把模板 `git stash` 回旧版后重跑，
命中 **9 条**失败断言；恢复后 PASS。

---

## 5. 复现命令

```bash
# 编译与护栏
go test ./internal/render/v2/...
go test ./internal/projection/wire/            # TestWireIsReadOnly
go run ./cmd/scc conformance --extension wire.x6
go run ./cmd/scc conformance --extension targets.x6

# SR 转绿取证（--pull=never，禁止 pull/build 新镜像）
bash scripts/acceptance.sh --docker --keep --pipeline v2 --backend laravel --backend-only led-erp-full
#   → M1 9/10 passed, failed: RB-02
# 带 SPEC_REPORT 环境变量可把报告落到仓库（见 §3 的 evidence JSON）
```

注：`scripts/acceptance.sh` 的样例参数是**相对 `examples/` 的短名**（`acceptance.sh:437`），
传 `examples/led-erp-full` 会拼成 `examples/examples/...` 而报「样例不存在」。
（lead 提到的 `scripts/regress.sh` 在本仓与所有 worktree 均**不存在**，故直接用上述命令。）

---

## 6. 未完成项与建议

1. **`targets.x6` 收尾复跑未完成** —— 连续 3 次 exit 137（shell 被 SIGTERM，非测试失败）。
   已完成的改动后运行全绿，但新增 `_test.go` 之后未复证。建议 lead 择机复跑一次。
2. **cap 侧 `ValidationException` 缺 import（先前既有，不属本批）**——
   `templates/laravel-cap.v2/overlays/methods/create.php.jet:8,29` 用了未 import 的类，
   导致 cap 产物 M1 **0/10**（OTC 亦0/5）。证据见 §3.2。
   建议新开批次修 `create.php.jet`（及`derive.php.jet:21,26,53` 同类问题）的 `use` 语句。
   在此之前，**cap 侧任何 acceptance 结论都不可用**——它整体不通，与 SR 无关。
3. **RB-02 仍在红** —— 属另一批次（`RB-02-diagnosis.md`），未触碰。
4. **OTC 侧 RC-02/DF-02 未动** —— 属另一批次。
5. **建议**：`keywords` / `search` 双名并收属本批的兼容决定。若后续前端全面切到
   `keywords`，应收敛为单名并同步 `wire.go:359` 的契约声明；届时本测试的
   `$request->query('search', '')` 断言需一并撤除。