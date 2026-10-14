# R44-sr-list-filtersort：SR-01 / SR-02（v2 列表 filter/sort/search）复核与处置

> 批次：`r44-sr-list`｜角色：修复 agent｜分支：`integrate/sc-mini`
> 开工 HEAD：`e4fc36c`｜收工 HEAD：`e4fc36c`（未变动）
> 结论（一句话）：**任务书对 SR-01/SR-02 的定性（「L4 契约已声明、模板没实现」）在 HEAD 上已被推翻——该修复早在 `1edcf9c`（S3b）落地，并由 `8c49c72`（S3d）收敛为契约纯净形态；HEAD 实测 v2 M1 10/10、OTC 5/5，SR-01/SR-02 两轨皆通过。本批零代码改动。**

---

## §0 与任务书的出入（定性被推翻，明示）

任务书的二级转述与仓库事实**不符**，逐条列出入如下：

| # | 任务书陈述 | HEAD 事实 | 证据 |
|---|---|---|---|
| 0.1 | 「模板现状：`templates/laravel.v2/overlays/methods/list.php.jet:1-13` 只渲染单字段 `search` + 硬编码 `orderByDesc('id')`，**零 filter、零 sort**」 | 该文件在 HEAD **已渲染 C1 多字段搜索 + C2 白名单 filter + C3 白名单 sort**（并有 C5 eager-load） | `git show HEAD:templates/laravel.v2/overlays/methods/list.php.jet`（§1.2 逐行） |
| 0.2 | 「契约声明了、模板没实现 ⇒ 不是未声明的新增能力」 | 契约声明**与**模板实现**都在**；缺失的是任务书引用的证据的**时效** | §0.3、§3 |
| 0.3 | 引用证据 `reports/evidence/v2-led-erp-m1.spec-report.json`（M1 7/10，SR-01/SR-02 失败）为「当前有效 v2 回归」 | 该文件 `generated_at = 2026-10-11T01:20:03+00:00`，**早于**修复提交 `1edcf9c`（`2026-10-11T03:35:50+00:00`）与 `8c49c72`（`2026-10-11T03:48:44+00:00`）；同目录已有修复后证据 `v2-led-erp-m1.sr-fix.spec-report.json`（M1 9/10，SR-01/SR-02 pass） | `ls -la reports/evidence/` + `git show -s --format=%ci` |
| 0.4 | 「`RunnerEngine.php` 的 `specRunAll` 在首个失败场景即 `throw`，失败时不生成报告 ⇒ 拿不到分母」 | 该 fail-fast **已被修复**；当前实现收集全部场景、先 `specWriteReport` 再 `fail`，失败路径也落报告（含 summary） | `shared/acceptance/RunnerEngine.php:73-106`；§3 反向实验即产出了 `8/10` 的失败报告 |
| 0.5 | 目标「让 SR-01/SR-02 在 v2 通过」 | HEAD 上**已通过**（无需修复）；原属「4 项有效回归」的 RB-02/RC-02 在 HEAD 亦通过 | §3 实测 |

**根因定性更正（以代码为准）**：SR-01/SR-02 的实测根因**不是**「模板没实现」，而是任务书沿用了**修复前的历史证据**。真实时间线：

1. `14b44f7`（S3b batch 1）：v2 渲染管线 + laravel v2 target 落地，list 模板最初确为「单字段 search + 硬编码 orderByDesc('id')」。
2. `1edcf9c`（2026-10-11 03:35Z，提交信息「fix(s3b): laravel.v2 list 端点补齐白名单 filter/sort/多字段搜索」）：补齐 C1/C2/C3/C5。
3. `8c49c72`（2026-10-11 03:48Z）：把「双查询名（`keywords`+`search`）」收敛为「模板只读契约键 `search`，`keywords`→`search` 的映射归方言」。
4. 任务书引用的 v2 证据（01:20Z）与 S3d-prebatch 的更正段（2026-10-10 18:2x）**均早于**上述两步，故其「失败」结论在 HEAD 上**失效**。

---

## §1 取证

### 1.1 全链路（L4 契约 → 模板渲染），逐跳 `文件:行号`

版本锚点均以 `git show HEAD:<file> | grep -n` 实测（HEAD=`e4fc36c`）。

1. **L4 契约（wire）声明 list 查询键** —— `internal/projection/wire/wire.go:345`（`listSource`）：
   - `:359` 当 DP 保留 search 键 ⇒ 追加 `"search"`；`:362` filter 白名单非空 ⇒ 追加 `"filter"`；`:365` 有可排序项 ⇒ 追加 `"sort","sort_dir"`。
2. **DP（data projection）声明实体级白名单** —— 样例 `led-erp-full` 的 Partner 实体：
   `internal/compile/testdata/v2ir/led-erp-full/data.projection.yaml:212`（`entity: Partner`），`:233 filter_keys`、`:242 query_keys`、`:249 sortable`。
   （任务书引用的 `led-erp/data.projection.yaml:27-33` 是**另一样例** `led-erp` 的 DeliveryOrder 块 —— 键集合同为 `filter/page/page_size/search/sort/sort_dir`，见该文件 `:27-33`。）
3. **lowering 拷贝请求面到端点 IR** —— `internal/lower/endpoint.go:57`（`listSearch`）→ `:65-66`（`out.Search` / `out.SearchFields`）；`:115-135` 从 DP 填充 `out.Requests`（`:123 FilterKeys`、`:125 Sortable`、`:126 SearchKeys`）与 `out.Pagination`。注释 `:110-114` 明示「whitelists 由 projection pass 一次派生，lowering 不重导」。
4. **render/v2 组装 ControllerView** —— `internal/render/v2/context.go:514-515`：
   `c.SearchColumns = searchColumns(ep, ctx.Entity)`；`c.QueryMaps = queryMaps(ctx.Entity)`。
   - `internal/render/v2/context_query.go:12-29 searchColumns`：取 `ep.SearchFields`（无则退 `ep.Search`）并解析为物理列；
   - `:35-45 queryMaps`：取 `ent.ReadShape.ListKeys`（排除 computed / id）→ 逻辑名→物理列。
5. **模板消费点** —— `templates/laravel.v2/overlays/methods/list.php.jet`：
   - `:4-25` C1 多字段关键词 OR 组，读 `$request->query('search')`，白名单 `$searchable = .Controller.SearchColumns`（`:10`）；
   - `:27-41` C2 白名单 filter，读 `$request->query('filter')`，白名单 `$filterable = .Controller.QueryMaps`（`:28`）；
   - `:43-51` C3 白名单 sort，读 `sort`/`sort_dir`，白名单 `$sortable = .Controller.QueryMaps`（`:44`）。
6. **acceptance 运输层（spec 词汇 → HTTP）** —— `shared/acceptance/CompilerDialect.php:160 specDoList`：`:171-173` 把 spec 的 `keywords` 改名为契约键 `search`；`filter`/`sort`/`sort_dir` 经 `:175 http_build_query` 原样发出（`filter[level]=gold&sort=code&sort_dir=asc`）。
7. **acceptance 断言面** —— `shared/acceptance/RunnerEngine.php:262-271`（`contains_id`/`not_contains_id` 在 list 自身捕获的 id 集上判定）；`:73-106 specRunAll`（收集全部场景 + 落报告）。

**产物层闭环（编译验证，非推断）**：`/tmp/r44/v2out/.../Api/PartnerController.php:29-52` 实测渲染出
`$searchable = ['name','code','level','phone','region']`、`$filterable`/`$sortable` 含 `level=>level`、`code=>code` —— 白名单非空，C1/C2/C3 均有实渲染点。

### 1.2 v1 权威实现（baselines/led-erp-handwritten，逐行引用）

v1 轨的权威是**手写 baseline**（realsee 风格），非编译器 v1 模板：

- `baselines/led-erp-handwritten/app/Http/Controllers/PartnerController.php:31` `$searchFields = ['name','code','phone','region']`（C1）；
  `:37` `$allowFilter = ['level','region']`（C2）；`:40` `$allowSortBy = ['name','code','level','created_at','updated_at','id']`（C3）。
- `app/Traits/ModelList.php:305-327 applyRequestKeywords`：读 `@keywords`，对 `searchFields` 做 `orWhere like` 组；
  `:217-245 applyRequestFilter`：读 `@filter`，按 `allowFilter` 白名单 `=`/`in`；
  `:346+ applyRequestedSortColumn`：读 `@sort`，按 `allowSortBy` 白名单排序。
- 运输映射：`shared/acceptance/RealseeDialect.php:195-210 specListBody`：`keywords→@keywords`、`filter→@filter[[col,'=',val]]`、`sort+sort_dir→@sort "col dir"`。

⇒ 两轨对同一 spec 词汇 `keywords/filter/sort` 各自映射到自己的契约键，**语义等价**；v1 白名单与 v2 渲染出的白名单覆盖同一批物理列。

### 1.3 acceptance 运行方式（含单场景能力）

- 入口：`scripts/acceptance.sh`（`--pipeline v2 --backend laravel --backend-only led-erp-full`）；注入逻辑 `scripts/lib/acceptance-env.sh:187 inject_acceptance` 把 `examples/<sample>/acceptance/*.php` 与 `shared/acceptance/*` 注入生成产物 `tests/`。
- 样例 `led-erp-full` 有 `AcceptanceM1Test` / `AcceptanceOtcTest`（`examples/led-erp-full/acceptance/`）。
- **单 spec 运行**：`php artisan test --filter=AcceptanceM1Test`（或 `AcceptanceOtcTest`）；报告路径由容器内环境变量 `SPEC_REPORT` 指定。
- ⚠️ 任务书警告的「首个失败即 throw、拿不到分母」在当前 `RunnerEngine` **已不成立**（§0.4）；本次即依此取得逐场景分母。

---

## §2 修复清单

**无。** 「唯一可改域」（`templates/laravel.v2/**`、`internal/render/v2/**`、`internal/lower/**`）**零改动**：

```
$ git status --porcelain -- templates/laravel.v2 internal/render/v2 internal/lower
（空）
$ shasum -a 256 templates/laravel.v2/overlays/methods/list.php.jet
dffc0789280d33c23ab815710cda97430d7b1708a67e06bf7762199145e69e37
```

理由：实测根因是「修复已存在于 HEAD、任务书证据过期」，而非代码缺陷。按「最小修复」「不扩大范围」纪律，**不制造无谓改动**：改动只会让产物与既有 golden/测试发生无意义漂移。为使「无改动」不沦为「无判别力」，以反向实验证明现有实现是 load-bearing（§3.4）。

---

## §3 实验（逐字命令与输出）

环境：镜像锁定 `scc-acceptance-php:8.4`，一律 `--pull=never`，禁止 pull/build。新构建的 `scc` 位于 `/tmp/r44/scc`（**不使用仓库根陈旧 `./scc`**）。

### 3.0 构建与编译 sanity

```
$ go build -o /tmp/r44/scc ./cmd/scc        # EXIT=0
$ /tmp/r44/scc compile examples/led-erp-full -o /tmp/r44/v2out --pipeline v2 --backend laravel
  → COMPILE_EXIT=0；entities 13(v2)/endpoints 13(v2)/pages 39(v2)
$ /tmp/r44/scc compile examples/led-erp-full -o /tmp/r44/sanity -templates /tmp/r44/tpl --pipeline v2 --backend laravel
$ diff /tmp/r44/sanity/.../PartnerController.php /tmp/r44/v2out/.../PartnerController.php
  → IDENTICAL      # 证明「-templates 副本」与默认模板根等价，反向实验有效
```

### 3.1 v2 全跑（acceptance.sh）

```
$ SCC_ACCEPTANCE_TMP=/tmp bash scripts/acceptance.sh --docker --keep --pipeline v2 --backend laravel --backend-only led-erp-full
   ✓ 后端/led-erp-full: scc compile
   ✓ 后端/led-erp-full: 注入 2 个 acceptance 测试到 tests/Feature/
   ✓ 后端/led-erp-full: 注入 8 个 shared/acceptance 支撑文件到 tests/Acceptance/
   ✓ 后端/led-erp-full: v2 产物准备(鉴权基建装配 + migrate)
   ✓ 后端/led-erp-full: php artisan test
     Tests:    4 passed (181 assertions)
   汇总：5 通过, 0 失败, 0 skipped        结论：全部实际执行且通过。
```

### 3.2 v2 逐场景（SPEC_REPORT）

```
$ docker run --rm --pull=never --user $(id -u):$(id -g) \
    -v <prepared-backend>:/app -w /app -v /tmp/r44/reports:/out -e HOME=/tmp \
    -e SPEC_REPORT=/out/m1-v2.json scc-acceptance-php:8.4 php artisan test --filter=AcceptanceM1Test
  → EXIT=0；Tests: 1 passed (109 assertions)
  m1-v2.json:  generated_at 2026-10-14T07:53:57+00:00
               summary {total:10, executed:10, passed:10, failed:0, failed_ids:[]}
               SR-01 → pass    SR-02 → pass    （RB-02 亦 pass）

$ ... -e SPEC_REPORT=/out/otc-v2.json ... --filter=AcceptanceOtcTest
  → EXIT=0；Tests: 1 passed (70 assertions)
  otc-v2.json: summary {total:5, executed:5, passed:5, failed:0}
               RC-02 → pass
```

### 3.3 v1 对照（baselines/led-erp-handwritten 实跑）

```
$ cp -R baselines/led-erp-handwritten /tmp/r44/appv1
$ docker run ... -v /tmp/r44/appv1:/app -e COMPOSER_CACHE_DIR=/ccache ... \
    scc-acceptance-php:8.4 sh -c 'cp -n .env.example .env; composer install --no-interaction --prefer-dist --no-progress && php artisan key:generate --force'
  → EXIT=0；Application key set successfully.

$ ... -e SPEC_REPORT=/out/m1-v1.json  ... php artisan test --filter=AcceptanceM1ATest
  → EXIT=1；Tests: 1 failed (90 assertions)
  m1-v1.json: summary {total:10, executed:10, passed:9, failed:1, failed_ids:["RB-03"]}
              SR-01 → pass    SR-02 → pass
              RB-03 detail: "list_all should contain $ob … contains 4"（v1 已知缺陷：manager 未见全部）

$ ... -e SPEC_REPORT=/out/otc-v1.json ... php artisan test --filter=AcceptanceOtcATest
  → EXIT=0；Tests: 1 passed (60 assertions)
  otc-v1.json: summary {total:5, executed:5, passed:5, failed:0}
```

> 两轨 spec 副本的差异（v1 副本无 `tenant` seed、DF-02 用 `partner_id`）系各轨按自身契约断言的既有设计，**非本次引入**；`diff` 结果见附录，SR-01/SR-02 章节两轨逐字相同。

### 3.4 反向实验（证明现有实现 load-bearing）

在**模板副本** `/tmp/r44/tpl` 内把 `list.php.jet` 回退为 `1edcf9c^` 版本（单字段 search、无 filter、无 sort），**仓库文件不动**：

```
$ git show 1edcf9c^:templates/laravel.v2/overlays/methods/list.php.jet \
    > /tmp/r44/tpl/laravel.v2/overlays/methods/list.php.jet
$ /tmp/r44/scc compile examples/led-erp-full -o /tmp/r44/revert -templates /tmp/r44/tpl --pipeline v2 --backend laravel
  → 回退版 PartnerController::index：只 `where('name','like',...)` + `orderByDesc('id')`
$ cp /tmp/r44/revert/.../PartnerController.php <prepared-backend>/app/Http/Controllers/Api/PartnerController.php
$ ... -e SPEC_REPORT=/out/m1-v2-revert.json ... php artisan test --filter=AcceptanceM1Test
  → EXIT=1；Tests: 1 failed (112 assertions)
  m1-v2-revert.json: summary {total:10, executed:10, passed:8, failed:2, failed_ids:["SR-01","SR-02"]}
     SR-01 fail: "assert k2: k2 should contain $p2"（单字段 name 搜不到 code=G-002）
     SR-02 fail: "assert f1: f1 should NOT contain $p2"（无 filter）
```

还原（sha256 复原）+ 复绿：

```
$ cp /tmp/r44/PartnerController.head.php <prepared-backend>/.../PartnerController.php
  sha256 还原：261def15704de8487c52aa330edf5e4d9e29de63a5f7f65576e147c4777c392d  （与改前一致）
$ ... -e SPEC_REPORT=/out/m1-v2-restored.json ... php artisan test --filter=AcceptanceM1Test
  → EXIT=0；summary {total:10, executed:10, passed:10, failed:0}
```

**判别力成立**：同一 spec、同一产物其余部分，仅 list 渲染分支不同 ⇒ 10/10 → 8/10（SR-01/SR-02 复红）→ 10/10。

### 3.5 conformance / regress

本批**未改模板、未改 Go 代码**（§2），故 `regress.sh build` / conformance 扩展 / `regress.sh test` **不适用**（无被改动面）。反向实验的模板改动只发生在 `/tmp/r44/tpl` 副本，未进入仓库，不构成需回归的改动。

---

## §4 验收「改前 → 改后」

「改前」有两层含义，分别给出：① 任务书沿用的历史基线（二手）；② HEAD 实测（本批真实入口）。

| 场景 | 任务书引用基线（2026-10-10/11，二手） | HEAD v2 实测（本批） | HEAD v1 实测（对照） |
|---|---|---|---|
| SR-01 | v2 fail（`k1` 含 $p2） | **pass** | pass |
| SR-02 | v2 fail（`f1` 含 $p2） | **pass** | pass |
| SO-01 | pass | pass | pass |
| QA-01 | pass | pass | pass |
| RB-01 | pass | pass | pass |
| RB-02 | fail（403→422） | **pass** | pass |
| RB-03 | pass（v2 修好 v1） | pass | **fail**（v1 既有缺陷：manager 未见全部） |
| VL-01 | pass | pass | pass |
| VL-02 | pass | pass | pass |
| CM-01 | pass | pass | pass |
| **M1 合计** | 7/10 | **10/10** | **9/10** |
| DF-01 / RC-01 / RC-02 / UQ-01 / DF-02 | v2 3/5（RC-02/DF-02 fail） | **5/5**（RC-02 pass） | 5/5 |
| **OTC 合计** | 3/5 | **5/5** | **5/5** |

**本批零改动**，故「改前→改后」在代码面无差异；差异全在「二手证据时效」→「HEAD 实跑」。SR-01/SR-02 唯一验收判据（v2 通过 + v1 对照）**已满足**。

---

## §5 未完成 / 不确定项（不写成已达成）

1. **本批未产生代码改动**——若 lead 的意图是「必须见到一份 diff」，本报告无法提供；事实是无需改动（§0/§2）。
2. **RB-02 / RC-02 为何在 HEAD 转绿未逐提交溯源**——超出本批范围，未深查其修复提交。仅如实记录「HEAD 实测 pass」（§4）。
3. **v2 OTC / M1 的 `RB-02` 转绿**与任务书「RB-02/RC-02 仍失败是允许的」的登记不符；已按实测记录，未改任何既有报告。
4. **环境**：本机 docker 正常（`scc-acceptance-php:8.4`、`mysql:8.0` 镜像在位，`--pull=never` 全程），未触发已知 137/SIGKILL 故障；v2 prepare 的 composer 下载阶段较慢（约 2 分钟），非报错。
5. **反向实验的边界**：仅回退 `laravel.v2` 的 list 模板分支；未回退方言 `keywords→search` 映射（该映射属另一层，回退它会使 SR-01 复红而 SR-02 无关），已足以证明 list 渲染分支的判别力。

---

## §6 锚点

- 开工 HEAD：`e4fc36cd479b4363cc8e2832018c14e1328e59dd`（分支 `integrate/sc-mini`）
- 收工 HEAD：`e4fc36cd479b4363cc8e2832018c14e1328e59dd`（**未变动**）
- 与 SR 直接相关的历史提交：
  - `14b44f7` S3b batch 1（v2 渲染核心，list 模板初版为单字段 search）
  - `1edcf9c` 2026-10-11T03:35:50+00:00 「fix(s3b): laravel.v2 list 端点补齐白名单 filter/sort/多字段搜索」
  - `8c49c72` 2026-10-11T03:48:44+00:00 「fix(s3d): …」含 `keywords/search` 收敛（映射归方言）
- 关键产物/证据（本批，位于 `/tmp`，非入库）：
  - `/tmp/r44/reports/m1-v2.json`（10/10）、`otc-v2.json`（5/5）、`m1-v1.json`（9/10）、`otc-v1.json`（5/5）
  - `/tmp/r44/reports/m1-v2-revert.json`（8/10，SR-01/SR-02 复红）
  - `/tmp/r44/v2out/backend/app/Http/Controllers/Api/PartnerController.php`（HEAD 渲染）
  - `/tmp/r44/revert/backend/app/Http/Controllers/Api/PartnerController.php`（回退渲染）
- 仓库既有（未改动）：`docs/planning/integrate-sc-mini/reports/evidence/v2-led-erp-m1.spec-report.json`（`2026-10-11T01:20:03+00:00`，修复前）、`…v2-led-erp-m1.sr-fix.spec-report.json`（`2026-10-11T02:18:49+00:00`，修复后 9/10）

---

## 附录：spec 副本差异（既有设计，非本批引入）

`diff shared/acceptance/led-erp-m1.yaml baselines/led-erp-handwritten/tests/Acceptance/led-erp-m1.yaml` 的差异只有两类：
1. 共享副本含 `tenant` seed（T12a §4 的 seed 前提修复），v1 副本无（v1 无分区注入）；
2. DF-02 断言的 FK 键名：共享用线上键 `partner`、v1 副本用存储拼写 `partner_id`（各按自身契约）。
两轨 SR-01/SR-02 段落**逐字相同**，故对照有效。
