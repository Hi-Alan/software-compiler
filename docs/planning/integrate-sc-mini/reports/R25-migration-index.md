# R25：v2 migration 关键词索引补全（批次 `r25-migidx`）

日期：2026-10-13　分支：`integrate/sc-mini`　工作区：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`

## 停止条件（开工前声明）

**四问取证完成 + 最小对齐落地 + golden 逐条归因 + 报告写完** ⇒ 立即停止。本文达成这四项即终止，不再深挖相邻议题。

## 结论摘要（TL;DR）

1. **列源同源**，未触发 🔴 停止条件：v1 与 v2 的索引列都源自 CapIR **list page 的单数 `page.Search` 字段**，经同一套「reference→FK 列名」规则映射为物理列。
2. **v2 真正缺的不是「索引名」，而是「列集」本身**：`tir2.Entity.Indexes` 在**全仓 Go 代码中从无任何生产者**，因此 `templates/laravel.v2/overlays/migration.php.jet:17-19` 的 `range .Entity.Indexes` 迭代空切片 ⇒ **v2 迁移文件一行索引都不输出**。
3. v1 模板里的 `unique` 分支与「索引名后缀」是**休眠分支**：v1 的 lowering 从不设置 `tir.Index.Unique` / `tir.Index.Name`（全仓唯一生产者 `internal/pass/lower.go:361` 两个字段都不填）⇒ v1 实际只发无名、非唯一索引。
4. 最小对齐 = **在 v2 lowering 补列集生产者**（`internal/lower/fields.go`），**模板零改动**。对齐后 v2 迁移的索引行与 v1 **逐字节一致**（6 样例 40 张表，0 不一致）。
5. 逃生门（v1/v2 语义分叉）**未触发**；但「v2 模板是否补 `unique`/名字分支」是一个**需 owner 裁决的项**（见文末 §9），本轮**未采纳**，理由与证据在 §9。

---

## 一、取证四问（含文件:行号）

### 问 1：v1 与 v2 的索引列源分别是什么？是否同源？

**v1**：
- 模板消费者：`templates/laravel/overlays/migration.php.jet:14` `{{- range .Indexes }}`（`.Indexes` = `tir.Table.Indexes`）。
- 类型：`internal/tir/types.go:64-68` `type Index struct { Columns []string; Unique bool; Name string }`。
- **唯一生产者**：`internal/pass/lower.go:361`
  `t.Indexes = append(t.Indexes, tir.Index{Columns: []string{enr.ColumnFor(e.Name, searchField)}})`
  —— 位于 `buildTable`（`internal/pass/lower.go:323`）内，`Unique`/`Name` **均未设置**。
- 该 `searchField` 入参来自调用点 `internal/pass/lower.go:112`，其上游是 `internal/pass/lower.go:93` 的 `searchField := capabilitySearchField(ec)`，并在 `:107-109` 被 `cropped` 过滤；`capabilitySearchField` 定义于 `internal/pass/lower.go:296-303`，语义 = **第一个 list page 的 `page.Search`**。
- `buildTable` 仅在 `if ec.EmitSchema` 分支内被调用（`internal/pass/lower.go:111-112`）。

**v2**：
- 模板消费者：`templates/laravel.v2/overlays/migration.php.jet:17` `{{- range .Entity.Indexes }}`（`.Entity` = `tir2.Entity`）。
- 类型：`internal/tir2/tir2.go:256-258` `type Index struct { Columns []string }` —— **只有 Columns，没有 Name/Unique**。
- 字段声明：`internal/tir2/tir2.go:123-125`，注释自称 *"the secondary indexes the lowering derives (currently the keyword-search column, mirroring the v1 table builder)"*。
- **生产者：不存在。** `rg -n 'Indexes' --type go` 在全仓仅命中：
  - `internal/pass/lower.go:361`（v1）
  - `internal/tir/types.go:40`（v1 字段声明）
  - `internal/tir2/tir2.go:123/125`（v2 字段声明 + 注释）
  - `internal/render/pipeline/crud_backend_vm.go:37/342`（v1 渲染路径）
  - `internal/bir/units_test.go:330/332`（无关）
  没有任何一处对 `tir2.Entity.Indexes` 赋值（含结构体字面量 `Indexes:`）。第二条独立检索见 §7「否定性结论复验」。
- v2 的搜索列来自 `internal/lower/endpoint.go:325-332` 的 `listSearch(ec)`，返回 `(page.Search, page.SearchFields)`，在 `internal/lower/endpoint.go:57` 消费，`:61-64` 做 cropped 过滤。

**同源判定**：两者都是「CapIR list page 的 `page.Search`」。列名映射规则也一致：
- v1 `Enrichment.ColumnFor`（`internal/pass/normalize.go:18`）→ 依据 `FieldColumn`，而 `FieldColumn` 由 `internal/pass/relation.go:29/31` 填充：reference → `FKName(target)`，否则字段名。
- v2 `columnFor`（`internal/lower/lower.go:523-528`）：reference → `FKName(f.Reference.Target)`，否则字段名。
⇒ **规则等价，列源同源**。

### 问 2：「关键词搜索消费的列」在本仓是哪个集合/函数？索引列是否与它同源？

**是。** 关键词搜索列与索引列是**同一个字段**：
- v1 侧：`internal/pass/lower.go:93` `searchField := capabilitySearchField(ec)`（单数，索引与 `Endpoint.Search` 共用）；另有 `:305-312` `capabilitySearchFields`（复数，供 `Endpoint.SearchFields`）。
- v2 侧：`internal/lower/endpoint.go:325-332` `listSearch(ec)` 一次返回两者；`Endpoint.Search`（单数）与 `Endpoint.SearchFields`（复数）分别是它的一、二返值。
- **索引消费的是单数 `Search`，不是复数 `SearchFields`** —— 这一点是承载性事实：crm 的 Customer `search: name` 而 `search_fields: [name, phone, level]`（`internal/compile/testdata/v2ir/crm/backend.ir.v2.yaml:237-241`），v1 产出的索引是 `['name']` 而非三列（见 §7 ground truth）。我的实现严格取单数。

### 问 3：v2 缺的究竟是什么？（逐项）

| 项 | v2 现状 | v1 现状 | 结论 |
|---|---|---|---|
| **列集**（索引行本身） | **缺** —— `tir2.Entity.Indexes` 无生产者，迁移文件零索引行 | 有 | **本轮的实质缺口** |
| **`unique` 分支** | 模板无此分支（`migration.php.jet` 只有 `index`） | 模板**有**（`templates/laravel/overlays/migration.php.jet:15-16`），但 lowering 从不设 `Unique=true` ⇒ **休眠** | v1 可观测行为无 unique；v2 不缺可观测行为 |
| **索引名后缀** | 模板无 `{{ if .Name }}`，且 `tir2.Index` 无 `Name` 字段 | 模板**有**（`:16/:18` 的 `{{ if .Name }}, '{{ .Name }}'{{ end }}`），但 lowering 从不设 `Name` ⇒ **休眠** | v1 可观测行为无名；v2 不缺可观测行为 |

**逐项结论**：v2 缺的是**列集**（可观测、必须补）；`unique` 分支与索引名是 v1 的**不可达模板分支**（无生产者），非可观测缺口。

### 问 4：v1 与 v2 列源是否不同源？（🔴 判据）

**同源，未触发停止条件。** 依据：两者同为 `page.Search`，列名映射规则等价（`FKName`/字段名），见问 1。故改法确属「对齐」而非「语义分叉」。
> 但请注意 §9：v1 模板的 `unique`/名字分支是**死分支**——这不是「不同源」，而是「v1 自身有一处未接线的能力」。按任务纪律「若你认为 v1 也有缺陷，只报告、不修改」，**仅报告**。

---

## 二、第二步：最小对齐（改动 diff）

**改动仅 1 个非 golden 文件**：`internal/lower/fields.go`（`lowerEntity` 内，紧贴 `ec.HasTree` 块之后）：

```diff
@@ -68,6 +68,20 @@ func (l *lowering) lowerEntity(ec *capir.EntityCapabilities, in *capir.EntityInp
 		out.Tree = l.tree(ec)
 	}
 
+	// The keyword-search index, mirroring the v1 table builder
+	// (internal/pass lower.go buildTable): one secondary index on the list
+	// page's *singular* search column — v1 indexes `page.Search`, never the
+	// plural `page.SearchFields`. The column is dropped when it is cropped
+	// from every response, exactly as the endpoint's Search is filtered, and
+	// no index is emitted when the entity declares no list search field.
+	// The v1 builder emits an unnamed, non-unique index; tir2.Index carries
+	// those same facts (no Name/Unique today — the v1 lowering sets neither).
+	if search, _ := listSearch(ec); search != "" && !authz.Cropped[search] {
+		if f := l.field(in, search); f != nil {
+			out.Indexes = append(out.Indexes, tir2.Index{Columns: []string{columnFor(f)}})
+		}
+	}
+
 	shape, err := l.readShape(ec, in, trimmed, authz, l.dp[ec.Entity])
```

**模板零改动**：`templates/laravel.v2/overlays/migration.php.jet` **未修改**——它在 `range .Entity.Indexes` 内已经能渲染 `$table->index([...]);`，缺的是喂给它的数据。这正是否定「缺口在模板」假设的证据。

**未触碰**：`internal/tir2/**` 未改（无需给 `tir2.Index` 加 `Name/Unique`，因无生产者，加了即死代码，违反「紧贴需求」与「可测闸门」纪律）。

**禁改域检查**（`git diff --name-only` 过滤）：未触碰 `cmd/**`、顶层 `conformance/**`、`templates/laravel/**`（v1 模板）、`PROGRESS.md`、`templates/laravel.v2` 其它文件。
> 说明：改动的 `internal/compile/testdata/v2ir/conformance-presentation-x6/backend.ir.v2.yaml` 位于 **`internal/compile/testdata/`**（golden 树），**不是**被禁的顶层 `conformance/` 套件目录。

---

## 三、第三步：golden 逐条归因

**全部 golden 变化都是同一类：在实体块末尾新增 `indexes:` 块，内容 = 该实体单数搜索列。** 无一例外。

| golden 文件 | 新增行 | 逐实体归因（实体 → 索引列） |
|---|---|---|
| `v2ir/crm/backend.ir.v2.yaml` | +9 | Customer→name；Contact→name；Visit→status |
| `v2ir/lookup-demo/backend.ir.v2.yaml` | +6 | ComplaintCategory→name；Ticket→title |
| `v2ir/procurement/backend.ir.v2.yaml` | +9 | Supplier→name；Product→name；PurchaseOrder→order_number |
| `v2ir/quote-to-cash/backend.ir.v2.yaml` | +18 | Customer→name；Contact→name；Product→name；Quote→quote_number；SalesOrder→order_number；OrderLine→qty |
| `v2ir/led-erp/backend.ir.v2.yaml` | +27 | Partner→name；Linkman→name；ProductCategory→name；Product→sku；Lead→company；Quotation→quote_no；SalesOrder→order_no；DeliveryOrder→state；Receipt→method |
| `v2ir/led-erp-full/backend.ir.v2.yaml` | +27 | Tenant→code；Partner→name；Linkman→name；ProductCategory→name；Product→sku；Quotation→quote_no；SalesOrder→order_no；DeliveryOrder→delivery_no；Receipt→receipt_no |
| `v2ir/conformance-level1-quote-to-cash/backend.ir.v2.yaml` | +21 | Customer→name；Contact→name；Product→name；Quote→quote_number；QuoteLine→qty；SalesOrder→order_number；OrderLine→qty |
| `v2ir/conformance-level2-lifecycle/backend.ir.v2.yaml` | +3 | ProcurementOrder→title |
| `v2ir/conformance-presentation-x6/backend.ir.v2.yaml` | +3 | Customer→name |
| `internal/lower/testdata/ps-narrow-list-columns/golden/backend.ir.v2.yaml` | +6 | Order→code；Customer→name |

**为什么变**：这些实体的 list page 声明了单数 `search` 字段，`lowerEntity` 现在据此产出 `tir2.Entity.Indexes`，IR 序列化多出 `indexes: [{columns: [...]}]`。
**没变且应没变**：`v2ir/conformance-level2-unit-conversion/backend.ir.v2.yaml` 未变（该样例实体无 list `search`）；所有 `frontend.ir.v2.yaml` 与 `data.projection.yaml` 未变（`indexes` 是后端 IR 事实）。
**排除项**：每个被加索引实体的索引列 = 其 endpoint `search`（由同一 `listSearch(ec)` 派生，结构上恒等）；已抽样核对一致（§7）。

---

## 四、回归证据

### 口径三要素（逐条声明）

1. **取样扩展**：无（不涉及 conformance 扩展单跑）。golden 由各包 Go 单测驱动。
2. **单跑 / 聚合**：二者都做了——① 「单跑基线」= **直调二进制** `$SCC conformance`（**不带 `--level`**，见 §7）；② 「聚合」= `regress.sh conformance`（带 `--level all`，全扩展）。
3. **是否带 `--level`**：单跑基线**不带**；聚合**带 `--level all`**。⛔ 未使用 `--level 2`（规避已知前端 typecheck 间歇故障）。

### 取样全集（明写枚举方式）

- **`go test ./...`**：全仓 20 个包（`regress.sh test ./...` 枚举）。
- **v2 IR golden 全集**：`internal/compile/testdata/v2ir/**`（`TestV2IRGolden` 覆盖 examples 样例；`TestV2ConformanceSampleGoldens` 覆盖 conformance 样例；`TestPSNarrowListColumnsGolden` 覆盖 `internal/lower/testdata/ps-narrow-list-columns/golden/`）。
- **v1/v2 迁移产物逐字节对照**：`examples/{crm,lookup-demo,procurement,quote-to-cash,led-erp,led-erp-full}` × `--backend laravel`，共 **40 张 `2*_create_*_table.php`**。
- **cap 对照**：`examples/crm` × `--backend laravel-cap`（v1 与 v2），3 张表。

### 数字

| 证据 | 结果 |
|---|---|
| `go test ./...` | **PASS —— 20 packages ok，0 FAIL** |
| v1↔v2 迁移索引行，6 样例 40 表 | **不一致 0 处** |
| 单跑基线 `scc conformance`（直调，无 `--level`） | **T0：50 passed, 0 skipped**；T1/T2：0/0 |
| 聚合 `regress.sh conformance`（`--level all`，全扩展） | **PASS** |
| cap v1↔v2 CRM 索引行 | 3 表 **全 SAME** |

**闸门活性（纪律 §8）**：改动后、regen 前，`TestV2IRGolden` 与 `TestPSNarrowListColumnsGolden` **确实变红**（记录见 §7），证明 golden 是活闸门，不是事后盖章。所有失败在 regen 后转绿。

---

## 五、跨 target 副作用（共享 lowering 的必然结果，需登记）

`internal/lower/**` 被 **laravel.v2 与 laravel-cap.v2、gin.v2 共用**，故：
- `templates/laravel-cap.v2/overlays/migration.php.jet:17-19` 读同一 `.Entity.Indexes` ⇒ **cap v2 迁移也开始输出索引**（已验证：`examples/crm --backend laravel-cap` 三表 `table->index` 与 v1 cap **SAME**）。
- `templates/gin.v2/overlays/migration.sql.jet:14-16` 读 `.Entity.Indexes` ⇒ **gin v2 也会输出** `CREATE INDEX <table>_<cols>_index ...`（无 gin v2 golden 在库，故无 golden 变化）。
> 这是「关键词索引」作为结构事实的自然传播，**不是**本轮引入的回归。本轮未改 `templates/laravel-cap.v2`、`templates/gin.v2`（在文件域外）。若 owner 认为 cap/gin 不应共享该事实，需另立裁决——**但按「列源同源」判定，共享是正确的**。

---

## 六、未完成 / 不确定项（如实登记）

1. **v1 模板的 `unique` 与索引名分支是死分支**（无生产者）。本轮**只报告、未修改 v1 模板**（遵守禁改）。是否要给 v2 补等价能力见 §9（需裁决）。
2. **未做真实 `composer install && php artisan route:list` / `npm ci && npm run build`**（S3b 验收的 T1 层）。本轮改动仅新增 SQL 索引行，不改 PHP 结构，且我在文件域内**不碰 cmd/、conformance/**，未重建 T1 镜像——本轮交付以 **IR golden + 迁移产物 diff + conformance** 为证据链。
3. **cap/gin 的 golden 未全量回归**：cap 只对照了 `examples/crm`（文件域外，未刷 cap 专属 golden）；gin 无 v2 golden。若需 cap/gin 的全量 golden 刷新，应作为后续批次。
4. **`led-erp` 的 `Quotation` 列名**：解析器曾因名字前缀（`Quotation` vs `QuotationLine`）产生假 MISMATCH；已定位为**解析脚本缺陷**，非产物缺陷。索引列与 endpoint `search` 的相等性由**结构保证**（同出 `listSearch(ec)`）而非仅实测。

---

## 七、关键命令与输出（内嵌，供新会话复现）

### 7.1 ground truth：v1 发索引、v2 不发

```
$ SCC=/tmp/scc-regress/integrate-sc-mini-501/scc
$ $SCC compile examples/crm --pipeline v1 --backend laravel --frontend vue-tdesign -o /tmp/r25-v1
$ $SCC compile examples/crm --pipeline v2 --backend laravel --frontend vue-tdesign -o /tmp/r25-v2
$ diff -u /tmp/r25-v1/backend/database/migrations/20000101000000_01_create_customers_table.php \
          /tmp/r25-v2/backend/database/migrations/20000101000000_01_create_customers_table.php
@@ -18,7 +18,6 @@
             $table->timestamps();
-            $table->index(['name']);          # ← v1 有，v2 无
         });
```

### 7.2 否定性结论复验（纪律 §7：两条独立检索，判据「没采到 ≠ 不存在」）

```
# 检索一：Grep 工具，pattern "Indexes"，全仓 *.go
命中中含 tir2 赋值的仅字段声明/注释：tir2.go:123/125、tir/types.go:40；无生产者。

# 检索二：shell + rg，模式打到赋值侧
$ ~/.local/bin/rg -n 'Indexes' --type go
internal/pass/lower.go:361:  t.Indexes = append(...)          # v1 唯一生产者
internal/tir/types.go:40; internal/tir2/tir2.go:123,125       # 声明
internal/render/pipeline/crud_backend_vm.go:37,342            # v1 渲染
internal/bir/units_test.go:330,332                            # 无关
# ⇒ 两条手段均未在任何 Go 代码中采到 tir2.Entity.Indexes 的赋值。
```

### 7.3 对齐后：v1↔v2 索引行 40 表 0 不一致

```
$ python3 <脚本>   # 见 §三，遍历 6 样例 v1/v2 迁移文件，抽取 $table->index/unique 行
表总数=40 索引行不一致=0
```

### 7.4 闸门变红 → regen → 转绿

```
$ regress.sh test ./internal/lower ./internal/compile ./internal/render/v2
  FAIL  TestV2IRGolden (internal/compile)          # 新 indexes 未入 golden
  FAIL  TestPSNarrowListColumnsGolden (internal/lower)
$ regress.sh regen v2ir                              # S3A3_REGEN_V2IR=1 go test ./internal/compile/...
$ R17_REGEN_PS_NARROW=1 go test -count=1 ./internal/lower -run TestPSNarrowListColumnsGolden
$ R9B1_REGEN_V2CONF=1 go test -count=1 ./internal/conformance      # conformance 样例 golden
$ cp /tmp/r25-present/ir/backend.ir.v2.yaml \
     internal/compile/testdata/v2ir/conformance-presentation-x6/backend.ir.v2.yaml   # 无 regen 开关，手工重建
$ go test -count=1 ./internal/conformance    -> ok
$ regress.sh test ./...                       -> PASS ./... (20 packages ok, 0 FAIL)
```

### 7.5 conformance 两条口径

```
$ $SCC conformance                       # 直调，无 --level
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped

$ regress.sh conformance                 # 聚合，--level all，全扩展
  PASS  conformance (all extensions)
```

---

## 八、文件清单（本批次产出）

**改动**（11 文件，+143 行，无删除）：
- `internal/lower/fields.go`（+14，唯一代码改动）
- 10 个 golden（§三表；`internal/compile/testdata/v2ir/**` 9 个 + `internal/lower/testdata/...` 1 个）

**未改**（有意）：`templates/laravel.v2/overlays/migration.php.jet`（已具备渲染能力）、`internal/tir2/**`、v1 模板、cap/gin v2 模板。

> ⛔ 未执行 `git add`/`git commit`（纪律 §11）；改动留工作区由 lead 代提。

---

## 九、待裁决项（逃生门之外的明确登记）

**议题**：v2 的 `migration.php.jet` 是否要补 `unique` 分支与索引名后缀，以「结构对齐」v1 模板？

**本轮判断：不补。** 理由（结论强度=证据强度）：
1. v1 的两个分支**无生产者**（`internal/pass/lower.go:361` 不设 `Unique`/`Name`），全仓**没有**任何 `$table->index([...], '<name>')` 或生成器产出的 `$table->unique(` 命中（两条独立检索，见 §7.2 同类方法）——即 v1 可观测行为就是「无名、非唯一索引」。
2. `tir2.Index` 无 `Name`/`Unique` 字段；补模板分支必须先扩展 IR，而扩展出的字段**无生产者** ⇒ 死代码，且**无法用会变红的闸门钉死**（违反纪律 §8 精神）。
3. 任务纪律「紧贴需求、能不改就不改」与「不要顺手加特性」。

**若 owner 采信「结构对齐」优先**，后续动作应为：(a) `internal/tir2/tir2.go` 给 `Index` 加 `Name string`/`Unique bool`；(b) `lowerEntity` 产出相应事实（**需先定义 v1 从未实现的命名/唯一规则**——这是一个**新的语义决策**，非对齐）；(c) 同步 v2 模板分支。**本报告不预判该决策。**

**另一登记**：`internal/tir2/tir2.go:123-125` 的注释自称 *"mirroring the v1 table builder"*，但**此前并无对应生产者**——本批次使注释与实现一致。该注释此前是「声明了未实现的意图」，是本次欠账的根因，建议保留。
