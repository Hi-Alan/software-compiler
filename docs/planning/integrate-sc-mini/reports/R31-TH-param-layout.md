# R31-TH — 按字段类型取 window 参数的 layout / kind

批次：T-H ｜ 分支：`integrate/sc-mini` ｜ 执行者：t-h-param-layout

## 0. 一句话结论

`windowPredicates` 不再写死 `paramLayout("date")` / `Kind: "date"`：显式锚点的 **BIR 时态类型**
在编译期解析后随 `QueryIR` / `RequireIR` 下传，`datetime` 锚点现在能真正取到
`layout=2006-01-02 15:04:05` / `kind=datetime`（此前该分支不可达）。**系统锚点行为零改动**，
`analytics.json` 逐字节等于 golden、递归键集合不变。

---

## 1. 改动逐文件 diff 摘要 + 承载方式的理由

改动仅两个既有文件 + 一个新测试文件，全部在 `internal/analytics/` 内。

### 1.1 `internal/analytics/compile.go`

| 位置 | 改动 |
| --- | --- |
| `:11` | 新增 import `internal/pattern`（`validateDateField` 同款闭集来源） |
| `QueryIR`（`:45-57`） | 新增 `DateFieldKind string \`json:"-" yaml:"-"\``（实际落点 `:53`） |
| `RequireIR`（`:104-118`） | 新增 `DateFieldKind string \`json:"-" yaml:"-"\``（实际落点 `:116`） |
| `compileQuery`（`:307`） | 解析默认锚点后 `out.DateFieldKind = dateFieldKind(ent, out.DateField)` |
| `compileRequire`（`:484`） | 捕获 `reqEnt, ok := snap.Entity(r.Entity)`（原为丢弃） |
| `compileRequire`（`:516`） | `out.DateFieldKind = dateFieldKind(reqEnt, out.DateField)`（用 **require 自己**的实体视图） |
| 新增 `dateFieldKind`（`:549`） | 见下 |

```go
func dateFieldKind(ent *EntityView, anchor string) string {
	if anchor == "" || pattern.IsSystemDateField(anchor) {
		return ""
	}
	f, ok := ent.Field(anchor)
	if !ok {
		return ""
	}
	return f.Type
}
```

### 1.2 `internal/analytics/sqlgen.go`

| 位置 | 改动 |
| --- | --- |
| `windowPredicates`（`:503-511`） | 签名加 `anchorKind string`；`kind := anchorKind`（空回落 `"date"`）；`layout := paramLayout(kind)`；`Kind: kind` |
| `predicates`（`:744`） | 主查询调用点传 `q.DateFieldKind` |
| `predicates`（`:753`） | require 调用点传 `r.DateFieldKind` |

### 1.3 为什么选这个承载方式

- **为什么放在 `QueryIR` / `RequireIR` 而不是 `WindowIR`**：require 的 inherit 窗口**共享同一个
  `*WindowIR` 指针**（`compile.go:511` `out.Window = queryWindow`）。类型若挂在 `WindowIR` 上，
  inherit 的 require 会错误地继承主查询锚点的类型，而它的锚点列在**另一张表**上。类型是
  「锚点列」的属性，就挂在持有锚点列名的 `QueryIR` / `RequireIR` 上。
- **为什么在编译期解析而不是在 sqlgen 里查快照**：`GenerateSQL` 的公开约束就是「只吃
  IR + vocab，不吃 snapshot/spec」（`sqlgen.go:263-277` 的 doc），在 sqlgen 里回查快照会破坏这条
  已声明的分层。类型在 `compileQuery` / `compileRequire` 里**与锚点同一处、同一实体视图**
  解析，是唯一不越权的位置。
- **为什么解析用的边界与 `validateDateField` 完全一致**：`validate.go:128-133` 对
  `pattern.IsSystemDateField(anchor)` 直接 `return nil` 而**不查实体字段**。`dateFieldKind` 复用
  同一条边界，保证「校验接受的锚点」与「取类型的锚点」是同一个集合。
- **为什么不扩契约面**：新字段是 `json:"-" yaml:"-"`，两个 IR 都不是 `analytics.json` 的序列化
  载体（载体是 `SQLManifest`/`SQLQuery`/`SQLParam`），即便被 `json.Marshal` 也不会产生任何键。
  实测见 §5。

---

## 2. 三条断言（date / datetime / 系统锚点）的实测输出

命令（记录实测 kind/layout）：

```
go test -count=1 -v -run 'TestWindowLayoutFollowsAnchorType' ./internal/analytics/
```

逐字输出（`window_paramlayout_test.go:166` 为测试内 `t.Logf`）：

```
    window_paramlayout_test.go:166: q_date :from => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_date :to => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_datetime :from => kind="datetime" layout="2006-01-02 15:04:05"
    window_paramlayout_test.go:166: q_datetime :to => kind="datetime" layout="2006-01-02 15:04:05"
    window_paramlayout_test.go:166: q_system :from => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_system :to => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_require_datetime :from => kind="datetime" layout="2006-01-02 15:04:05"
    window_paramlayout_test.go:166: q_require_datetime :to => kind="datetime" layout="2006-01-02 15:04:05"
--- PASS: TestWindowLayoutFollowsAnchorType (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.470s
```

- `q_date`（`date_field: happened_on`，BIR `date`）⇒ `kind=date` / `layout=2006-01-02` ✅
- `q_datetime`（`date_field: stamped_at`，BIR `datetime`）⇒ `kind=datetime` /
  `layout=2006-01-02 15:04:05` ✅
- `q_system`（不声明 `date_field`，回落 `created_at`）⇒ 仍为 `kind=date` /
  `layout=2006-01-02` ✅
- （额外）`q_require_datetime`：**第二调用点**（require 独立窗口，锚点 `Event.stamped_at`
  datetime）⇒ `kind=datetime` / `layout=2006-01-02 15:04:05` ✅。该 query 不带主窗口，故
  `:from/:to` 无重名歧义。

测试源码内嵌见 §6。

---

## 3. 注入实验（逐字失败原文 + 还原后 sha256）

### 3.1 注入

把 `windowPredicates` 的新逻辑回退成原始写死形态：

```go
	from, to := windowBounds(win)
	kind := "date"
	layout := paramLayout("date")
```

（`anchorKind` 形参保留不用——Go 允许未使用的形参，故可编译。）

### 3.2 逐字失败原文

命令与输出：

```
go test -count=1 -v -run 'TestWindowLayoutFollowsAnchorType' ./internal/analytics/

    window_paramlayout_test.go:166: q_date :from => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_date :to => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_datetime :from => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:168: q_datetime (explicit datetime anchor) :from = kind "date" layout "2006-01-02", want kind "datetime" layout "2006-01-02 15:04:05"
    window_paramlayout_test.go:166: q_datetime :to => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:168: q_datetime (explicit datetime anchor) :to = kind "date" layout "2006-01-02", want kind "datetime" layout "2006-01-02 15:04:05"
    window_paramlayout_test.go:166: q_system :from => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_system :to => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:166: q_require_datetime :from => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:168: q_require_datetime (require arm on a datetime anchor) :from = kind "date" layout "2006-01-02", want kind "datetime" layout "2006-01-02 15:04:05"
    window_paramlayout_test.go:166: q_require_datetime :to => kind="date" layout="2006-01-02"
    window_paramlayout_test.go:168: q_require_datetime (require arm on a datetime anchor) :to = kind "date" layout "2006-01-02", want kind "datetime" layout "2006-01-02 15:04:05"
--- FAIL: TestWindowLayoutFollowsAnchorType (0.00s)
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.434s
FAIL
```

`date` 与系统锚点两例仍绿（证明写死形态恰好只对它们正确），datetime（含 require 臂）两例变红。

### 3.3 精确还原后 sha256（与注入前逐字节一致）

```
$ shasum -a 256 internal/analytics/sqlgen.go internal/analytics/compile.go internal/analytics/window_paramlayout_test.go
82ae434f04931a2a0f27ecc5cf8df210740df1ab5413c23db7a9fbb6face6e28  internal/analytics/sqlgen.go
db2c6a543bb0210f40fc13cad1fc8b3e9d55de175740d5ee985d1ec204966f70  internal/analytics/compile.go
8558509f6386cdf68fc23831eec56aeb79be6b9e255914cb86473d8419c758df  internal/analytics/window_paramlayout_test.go
```

注入前同一命令的哈希（见 §3 起始记录）与上**逐字符相同**——`sqlgen.go` = `82ae434f…6e28`，
`compile.go` = `db2c6a54…6f70`，测试 = `8558509f…58df`。还原后新测试重新回绿
（§2 即还原后的 -v 输出）。

---

## 4. 验收（全部实测）

二进制：`mkdir -p /tmp/scc-th && go build -o /tmp/scc-th/scc ./cmd/scc`（自有目录，未碰共享
`/tmp/scc-regress/.../scc`，未碰仓库根 `./scc`）。

### 4.1 `go test -count=1 ./...`

```
ok  	github.com/Alan/SoftwareCompiler/cmd/agui-emit	7.136s
ok  	github.com/Alan/SoftwareCompiler/cmd/scc	0.627s
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.834s
ok  	github.com/Alan/SoftwareCompiler/internal/bir	1.291s
ok  	github.com/Alan/SoftwareCompiler/internal/buildinfo	1.649s
ok  	github.com/Alan/SoftwareCompiler/internal/compile	4.325s
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	12.132s
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	3.378s
ok  	github.com/Alan/SoftwareCompiler/internal/expression	3.652s
ok  	github.com/Alan/SoftwareCompiler/internal/lower	2.372s
ok  	github.com/Alan/SoftwareCompiler/internal/pattern	4.603s
ok  	github.com/Alan/SoftwareCompiler/internal/presentation	4.958s
ok  	github.com/Alan/SoftwareCompiler/internal/projection	6.214s
ok  	github.com/Alan/SoftwareCompiler/internal/projection/wire	5.773s
ok  	github.com/Alan/SoftwareCompiler/internal/render	5.347s
ok  	github.com/Alan/SoftwareCompiler/internal/render/pipeline	10.359s
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	7.354s
ok  	github.com/Alan/SoftwareCompiler/internal/sra/golden	6.846s
ok  	github.com/Alan/SoftwareCompiler/internal/tir2	6.862s
… （其余 package 亦全部 ok，退出码 0）
```

### 4.2 单跑 `conformance --extension analytics.x6`（不带 `--level`）

```
/tmp/scc-th/scc conformance --extension analytics.x6
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
```

### 4.3 裸跑 `conformance`

```
/tmp/scc-th/scc conformance
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
```

### 4.4 golden 零变动

```
$ git status --short -- conformance/extensions/analytics.x6/expected/
（空）
```

`expected/**` 全部文件（`analytics.json`、`catalog.json`、`sql/**`）**零改动**——因为语料里唯一
显式锚点 `visited_on` 是 `date`（`input/business.ir.yaml:52`），require 用的 `created_at` 是系统
锚点 ⇒ 本批不改动任何既有契约值，与预期一致。

### 4.5 直接证明契约面未变（不止靠 golden）

用自有二进制重生成整个语料产物并与 golden 逐字节比对：

```
$ /tmp/scc-th/scc analytics conformance/extensions/analytics.x6/input \
      -o /tmp/scc-th/out --backend laravel --subject finance
$ diff -q /tmp/scc-th/out/analytics.json conformance/extensions/analytics.x6/expected/analytics.json
IDENTICAL analytics.json (byte-for-byte)
```

递归收集按键路径（改前 golden vs 改后产出，字面比对）：

```
golden key-paths: 42
generated key-paths: 42
equal: True
in generated not golden: []
in golden not generated: []
```

⇒ `analytics.json` 的键集合**未新增任何键**，`DateFieldKind` 不可见。

### 4.6 全仓 `git status --short`

```
 M conformance/extensions/analytics.x6/manifest.yaml
 M internal/analytics/compile.go
 M internal/analytics/sqlgen.go
 M internal/conformance/analytics.go
 M internal/conformance/negativepatch.go
 M internal/conformance/negativepatch_test.go
?? .workbuddy/skills/scc-lowcost-regress.zip
?? internal/analytics/window_paramlayout_test.go
```

⚠️ **说明**：`conformance/extensions/analytics.x6/manifest.yaml` 与 `internal/conformance/**`
（`analytics.go` / `negativepatch.go` / `negativepatch_test.go`）**不是本批改动**——它们是并行
teammate（t-g-absent-codes）在同一工作树内的在途改动，属于本批的禁改域，我**未触碰**。本批
产出只有：

```
 M internal/analytics/compile.go      (+63 / -17 含重排)
 M internal/analytics/sqlgen.go       (+21 / -10 含重排)
?? internal/analytics/window_paramlayout_test.go   (新增)
```

`git diff --stat internal/analytics/`：

```
 internal/analytics/compile.go | 63 +++++++++++++++++++++++++++++++++++--------
 internal/analytics/sqlgen.go  | 21 ++++++++++-----
 2 files changed, 67 insertions(+), 17 deletions(-)
```

（未 `git add` / `commit` / `amend`，改动留在工作区，由 lead 代提。）

---

## 5. 未决问题 O1b：系统锚点的 BIR 类型缺失

### 5.1 事实链（证据）

owner 的裁决**只覆盖显式声明的 `date_field`**。系统锚点 `created_at` / `updated_at` 在 BIR
分析轨里**没有声明类型**：

1. **闭集**：`internal/pattern/reporting.go:125`
   `var systemDateFields = map[string]bool{"created_at": true, "updated_at": true}`
2. **接受点**：`internal/analytics/validate.go:130-132` —— `anchor == "" ⇒ "created_at"`，且
   `pattern.IsSystemDateField(anchor)` 时**直接 `return nil`，不查实体字段**。require 臂
   `validate.go:320-332` 同款边界。
3. **默认常量**：`internal/analytics/compile.go:373` `const SystemDateAnchor = "created_at"`。
4. **只在 lowering 层定型**：`internal/pass/lower.go:368` 与 `:459` 的
   `tir.Column{Name: "created_at", Type: "timestamp", …}`——这是 **lower 层（reporting/lowering
   轨）**的 `timestamp`，**不在 BIR 分析轨的类型词汇里**（`FieldView.Type` 只会是
   string/enum/reference/integer/… /date/datetime，见 `snapshot.go:51-56`）。

⇒ 分析轨**取不到**系统锚点的 `date` vs `datetime`：它不是「未实现」，而是**该类型在此轨根本
不存在**。因此本批保持系统锚点为 `Kind:"date"` / `Layout:"2006-01-02"`（本批前既有行为），
⛔ 不臆定。`dateFieldKind` 对系统锚点返回 `""`，`windowPredicates` 把 `""` 回落为 `"date"`——
这条回落路径**就是**「系统锚点行为不变」的实现。

### 5.2 若把系统锚点改判为 datetime，会影响的既有 golden **清单**（只列，⛔ 未改）

系统锚点窗口参数出现在以下载体中（均为 `"kind":"date"` / `"layout":"2006-01-02"`）：

| # | 文件 | 受影响内容 |
| --- | --- | --- |
| 1 | `conformance/extensions/analytics.x6/expected/analytics.json` | 5 个 `created_at` 锚点 query（`visits_by_status` / `scoped_total` / `visits_by_customer_level` / `visits_by_priority` / `customer_stats`）各含 `from`+`to` 两个窗口参数 ⇒ **10 个 param 对象**的 `kind` 与 `layout` 会翻转 |
| 2 | `internal/conformance/testdata/agui-e2e/events_all.ndjson` | 上述 created_at 锚点 query 的 `analytics.params` 事件 |
| 3 | `internal/conformance/testdata/agui-e2e/events_scalar_customer_stats.ndjson` | `customer_stats` 的 `analytics.params` 事件 |

**不受影响**（锚点均为显式 `date`，故改判系统锚点不影响它们）：

- `cmd/agui-emit/testdata/contract.json`（`date_column` ∈ {visited_on, closed_on}）
- `cmd/agui-emit/testdata/golden/*.ndjson`（visits_by_state / visits_total /
  dual_query_pair 等）
- `conformance/extensions/analytics.x6/expected/catalog.json`（catalog 不携带 window layout）
- 所有 `sql/*.sql`（SQL 文本只有 `:from`/`:to` 占位符，不含 kind/layout）

补充事实：语料 golden 生成所需的 `analytics.json` 里，6 个 query 的 `date_column` 分布为
`created_at`×5、`visited_on`×1（脚本实测）。另：任务文字提到的
`examples/agent-analytics/golden/analytics.json` **在本工作树不存在**；本仓权威 golden 是
`conformance/extensions/analytics.x6/expected/analytics.json`。

### 5.3 消费者 schema 兼容性（旁证）

`cmd/agui-emit/analytics.schema.json:91-98` 对 param `kind` / `layout` **不枚举取值**
（注释明言「此处不枚举以免复制闭集」），故 `kind:"datetime"` 不会触发 schema 校验失败。
但这只是「不阻塞」；是否**允许** datetime 锚点进入契约仍需 owner 就 O1b 裁决。

---

## 6. 探针 / 测试源码内嵌（可复现）

新测试文件 `internal/analytics/window_paramlayout_test.go`（package `analytics_test`）。
要点：

- `layoutSnapshot(t)`：实体 `Event` 同时声明 `happened_on: date` 与 `stamped_at: datetime`；
  `Session`/`Event` 共享 `calendar: reference→Calendar` 以支撑 require 臂；无实体声明
  `created_at`，故系统锚点路径与真实匿名窗口一致。
- `layoutSpec`：4 个查询 —— `q_date`(date)、`q_datetime`(datetime)、`q_system`(无 date_field)、
  `q_require_datetime`(require 独立窗口 / datetime，锚点在 require 自己的表上)。
- `windowParam(t, man, queryID, name, nth)`：取第 nth 个同名参数（require 臂可能与主窗口重名）。
- `TestWindowLayoutFollowsAnchorType`：断言 §2 的三（+1）条；每个参数额外 `t.Logf` 实测
  `kind/layout`（§2 的 -v 输出即由它产生）。

复现命令：

```
go build -o /tmp/scc-th/scc ./cmd/scc
go test -count=1 -v -run TestWindowLayoutFollowsAnchorType ./internal/analytics/
/tmp/scc-th/scc conformance --extension analytics.x6
/tmp/scc-th/scc conformance
```

---

## 7. 交付物清单

- `internal/analytics/compile.go`（改）
- `internal/analytics/sqlgen.go`（改）
- `internal/analytics/window_paramlayout_test.go`（新）
- 本报告 `docs/planning/integrate-sc-mini/reports/R31-TH-param-layout.md`

未决：**O1b**（系统锚点类型缺失，见 §5）——需 owner 裁决「系统锚点是否按 datetime 定型」，
本批不改，事实链与受影响 golden 清单已登记。
