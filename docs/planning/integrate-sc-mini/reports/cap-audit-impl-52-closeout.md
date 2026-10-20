# 能力审计 · impl-52 closeout（`unique` 物理约束：TIR index → migration）

- **日期**：2026-10-20
- **批次**：波次 8 / impl-52（M 面，lower 契约 + 渲染）
- **依据**：`reports/cap-audit-impl-46-closeout.md` §4 R1（`Field.Unique` 已到 TIR，
  migration/model 不消费 ⇒「MUST 产物理唯一约束」只满足应用层半边）；
  `spec/02-kernel.md` §3.1；`spec/level-2-profile.md` `L2-FTS-008`
- **范围**：`internal/tir/tir.go`、`internal/lower/fields.go`、
  `templates/{laravel,laravel-cap}/overlays/migration.php.jet`、
  `templates/gin/overlays/migration.sql.jet`、两个新单测、两份 v2 IR golden。
  未改 BIR 判定、未开诊断号、未 commit、未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `tir.Index` | 只有 `Columns` | IR 无法区分「唯一约束」与「普通查找索引」，模板只能一律 `index()` |
| `lower` | 只发射 list search 的单列非唯一索引 | `Field.Unique`（`fields.go:202`）到 TIR 后无消费者，物理唯一约束永不产出 |
| migration 模板 | 一律 `$table->index([...])` / `CREATE INDEX` | §3.1 / `L2-FTS-008` 的 MUST 只由写路径查重（`unique.rule.jet`）承担，应用层之外没有数据库兜底 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| TIR 字段 | `internal/tir/tir.go` `Index.Unique` | `yaml:"unique,omitempty"`；注释写明「结构事实归 IR，拼写归 target」 |
| TIR 注释 | 同文件 `Entity.Indexes` | 从「只有 search 列」改为「unique 约束 + search 列」 |
| lower 发射 | `internal/lower/fields.go` | 遍历 `in.Fields`，`f.Unique` 的字段各追加一条 `{Columns:[col], Unique:true}`，列序与字段序一致（确定性）；不按 `authz.Cropped` 跳过——裁剪是响应面，不是 schema |
| 去重 | 同上 | search 列已被 unique 索引覆盖时不再追加普通索引（unique 索引服务同样的查找）；`led-erp-full` 的 `Tenant.code` 正是该姿态 |
| laravel / laravel-cap 模板 | `migration.php.jet` | `{{ if .Unique }}unique{{ else }}index{{ end }}`，括号列数组形式不变 |
| gin 模板 | `migration.sql.jet` | `CREATE UNIQUE INDEX … _unique` / `CREATE INDEX … _index`；索引名仍由 target 生成 |
| 单测（lower） | `internal/lower/unique_index_test.go` | ① unique 字段产出 `Unique:true`；② 被裁剪的 unique 字段仍产出约束（裁剪不动 schema）；③ 非唯一 search 列仍产出普通索引 + unique 列顺序在前；④ search 列本身 unique 时不重复发行 |
| 单测（render） | `internal/render/v2/migration_index_test.go` | 加载**真实** `templates/{laravel,laravel-cap,gin}`，同一 `tir.Entity` 断言 `$table->unique(['code'])` / `$table->index(['name'])` 与 `CREATE UNIQUE INDEX items_code_unique` / `CREATE INDEX items_name_index` |

## 3. 验证

```
$ GOMODCACHE=/Users/edo/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off \
    go test ./internal/lower/... ./internal/render/v2/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/lower	0.703s
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	0.952s

$ ... go test ./internal/compile/... ./internal/lower/... ./internal/render/... ./internal/tir/... -count=1
ok  	internal/compile 1.684s · internal/lower 0.291s · internal/render 0.840s
ok  	internal/render/v2 2.100s · internal/tir 1.206s

$ ... go build ./...
（无输出）
```

golden 只 regen 两份，逐行归因（`S3A3_REGEN_V2IR=1`）：

- `blocks-showcase`：`BlockTenant.code` 的既有 search 索引加 `unique: true`（同列去重，不新增行）；
- `led-erp-full`：`Tenant.code` 同上；`Partner` 新增 `code` unique 索引（其 search 是 `name`，故普通索引保留）。

端到端（手工，不入 golden）：

```
$ scc compile examples/led-erp-full -o $T --backend laravel
  …_01_create_tenants_table.php:  $table->unique(['code']);
  …_02_create_partners_table.php: $table->unique(['code']); $table->index(['name']);

$ scc compile examples/blocks-showcase -o $T2 --backend gin
  CREATE UNIQUE INDEX block_tenants_code_unique ON block_tenants (code);
  CREATE INDEX block_tickets_title_index ON block_tickets (title);
```

⚠️ `examples/led-erp-full --backend gin` 在本 worktree 失败于**既有**的
`methods/derive.jet`（`can't use SourceEntity as field name in struct type v2.DeriveView`），
与本批无关（`examples/crm` 与 `blocks-showcase` 的 gin 编译均通过），故 gin 的端到端证据
取自 `blocks-showcase`。

写路径半边（impl-46 R1 的另一半）已存在于 `constraints/unique.rule.jet`
（`'unique:table,column'` / `scc.UniqueVal`），实测 `blocks-showcase --backend laravel-cap`
仍产出 `['required', 'unique:block_tenants,code', …]`。⇒ **impl-46 R1 本批闭合**。

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | `unique` × `soft_delete` 并存时，物理约束不随软删释放（软删行仍占唯一槽位）。当前语料无此组合（`led-erp-full` / `blocks-showcase` 的 unique 实体均非软删），代码也未做特殊处理 | 需 owner 裁决（是否换条件唯一 / 部分索引 / 写入时回收）。属语义决策，本批不擅加 |
| R2 | 去重规则是「单列精确匹配」；复合唯一本版本不可表达（§3.1），故当前无误判。将来若开复合 unique，去重需改为列集比较 | 与复合 unique 同批 |
| R3 | `tir.Index` 不带索引名：gin 用 `<table>_<cols>_unique`，Laravel 交框架命名。这是 target 拼写权，不是缺口；但意味着跨 target 的索引名不可比 | 记录，无需行动 |

## 5. 自评

- 一个 IR 字段、一处发射 + 一处去重判断、三个模板的同一处分支、两个单测；未动
  `validate.go`、未动写路径约束、未给 `Index` 加名字或其他元数据。
- 唯一一处「多做一点」是去重：它不是优化，而是**正确性**——`Tenant.code` 既是 unique
  又是 search 列，若不去重会在同一列上叠一个 unique 和一个普通索引，白占写入成本且
  语义重复。判据可复算：golden diff 里 `Tenant` 只多一个 `unique: true`、没有多一行索引。
- 残余 R1 是**已知的语义张力**而非实现遗漏：本批按 §3.1 的 MUST 产出物理约束，没有替
  软删语义做决定，登记而不静默。
