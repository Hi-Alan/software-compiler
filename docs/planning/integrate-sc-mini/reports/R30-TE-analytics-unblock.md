# R30 — T-E：analytics.x6 语料「时态解禁」收口

- **批次**：T-E（RFC-0023 analytics 语料解禁，最后一环）
- **仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
- **起始 HEAD**：`f53be4b`
- **二进制**：`go build -o /tmp/scc-regress/integrate-sc-mini-501/scc ./cmd/scc`
- **未经 `git add` / `git commit`**；改动全部留在工作区。

**一句话结论**：`date`/`datetime` 已可声明（BIR 0.5，RFC-0023）；本批把语料里因「无时态字段可声明」而做的 **PRES-039 措辞替代**、**PRES-044/045/046 的 co-fire 说明** 还原为事实，并新增 **一个真正可达的时态 bucket 正例**（`visits_by_month`，逐字段对齐 sc-mini 消费者契约）。单跑 `analytics.x6` 由 **109 → 111**（计划内），裸跑 **50 不变**，`go test ./...` **全绿**。

---

## §1 逐点定性：语料里每一处 `date_field` / `bucket` 的现状

> 计数核对：HEAD 的 `manifest.yaml` 中 `date_field` **6 次**、`bucket` **15 次**（`/usr/bin/grep -c`）——与任务书数字一致。
> 下表只列**声明位**（`value:` / spec 字段），注释里的词不计入「用法」。

### 1.1 `date_field`

| 位置（HEAD 行号，声明位） | 内容 | 定性 |
|---|---|---|
| `manifest.yaml:346`（an.065） | require `date_field: created_at` + `link: within_days_before_close` | **本来如此**：系统时间戳锚点；与 link 耦合 ⇒ T-F 域，本批不动 |
| `manifest.yaml:359`（an.061） | require `date_field: created_at` | **本来如此**：系统时间戳 |
| `manifest.yaml:414`（neg.pres-039-bad-date-field） | `add /queries/0/date_field = amount` | **缺口替代（措辞层）**：见 §2.3 |
| `manifest.yaml:638/651/664`（neg.pres-061/065×2） | require `date_field: created_at`（±link/not） | **本来如此**：系统时间戳；link 耦合 ⇒ T-F 域 |
| `input/analysis.yaml`（新增） | `date_field: visited_on` | **新增正例**（本批） |

### 1.2 `bucket`

| 位置（HEAD 行号，声明位） | 内容 | 定性 |
|---|---|---|
| `manifest.yaml:252`（an.046_via_and_bucket_combined） | query2（via 维度）加 `bucket: month` | **本来如此**：`validateDimensions` 在 `len(Via)>0 && Bucket!=""` 时发 PRES-046 并 **return**（`internal/analytics/validate.go:167-171`），**根本不进** `validateBucket` ⇒ 从不 co-fire PRES-044 |
| `manifest.yaml:442`（neg.pres-044-bad-bucket） | query0（enum `status`）加 `bucket: decade` | **缺口替代**：`status` 非时态 ⇒ PRES-044 从「越界」与「非时态」**两处**各发一次（同码，被掩盖） |
| `manifest.yaml:458`（neg.pres-045-bucket-no-window） | query0（`status`）加 `bucket: month` + 删 window | **缺口替代**：显式 co-fire 说明在 `:443` |
| `manifest.yaml:578`（neg.pres-046-compare-bucket） | query0（`status`）加 `bucket: month` + compare | **缺口替代**：显式 co-fire 说明在 `:559` |
| `input/analysis.yaml`（新增） | `{field: visited_on, bucket: month}` | **新增正例**（本批） |

**实测（`internal/analytics/validate.go:262-271` 的两条 PRES-044 臂）**：
非时态字段时 PRES-044 发两次、时态字段时只发一次 —— 证据见 §8「实测」栏。

---

## §2 逐字改动 + 「为什么现在必须变」

### 2.1 `input/business.ir.yaml` — 升版本 + 声明时态字段 + 更新头部

```diff
-version: "0.2"
+version: "0.5"
```
**为什么必须变**：声明 `date`/`datetime` 的最小文档版本是 0.5（RFC-0023 §6.6；`internal/bir/validate.go` 新增门控）。
**实测反证**：把 0.5 改回 0.2 并保留 `date` 字段 ⇒ `error PROC-001 at entities[1].fields[5].type: field type "date" requires Business IR version 0.5`（门控真实存在）。

```diff
-# NO DECLARABLE TEMPORAL FIELD. BIR 0.3's allowedFieldTypes has no date or
-# datetime member (internal/bir/validate.go:14) — the same gap S4-B §6.4
-# recorded for reporting's bucket dimension. Consequence: a declared
-# date_field or a bucket dimension cannot be expressed, so PRES-039/044/045
-# have no reachable conformance case and are covered by unit tests instead.
-# Queries anchor on the system-injected created_at implicitly.
+# DECLARABLE TEMPORAL FIELD. BIR 0.5 (RFC-0023) admits the `date` / `datetime`
+# field types, so the gap this file used to record — S4-B §6.4's "no temporal
+# field is declarable", the same one reporting's bucket dimension hit — is
+# closed. Visit.visited_on is a real `date` field, and the base sample's
+# visits_by_month query anchors its window on it with a bucket dimension. A
+# query that declares no date_field still anchors on the system-injected
+# created_at implicitly.
+#
+# The type is `date`, not `datetime`, because the window and bucket semantics
+# are calendar-granular (day..year) and a date anchors the window at the day
+# boundary; this also mirrors the authoritative consumer exemplar, sc-mini's
+# Visit.visited_on (examples/mini-crm/business.ir.yaml:155-158, `type: date`).
```
**为什么必须变**：原文的事实陈述（「allowedFieldTypes 无 date/datetime」）已被 T-B/T-C/T-D1/T-D2 证伪。

```diff
       - { name: kind, type: enum, values: [onsite, phone], label: 方式 }
+      - { name: visited_on, type: date, label: 拜访日期 }
       - { name: amount, type: integer, label: 商机金额 }
```
**为什么选 `date` 而非 `datetime`**（RFC-0023 §11 D3/D4 已定二者语义与物理列类型）：
1. window/bucket 的粒度是**日历粒度**（day..year），锚点在**日边界**，`date` 语义即此；
2. **权威消费者范式**是 sc-mini 的 `Visit.visited_on`，实测其声明就是 `type: date`（`/Users/edo/Projects/sc-mini/examples/mini-crm/business.ir.yaml:155-158`）；
3. `datetime` 会暴露一处**本批不修的缺口**：窗口参数的 layout 不按字段类型放宽（见 §7-O1）。

### 2.2 `input/analysis.yaml` — 更新头部 + 新增正例

- 头部 7-10 行原「No query declares date_field or a bucket dimension: BIR 0.3 has no declarable temporal field … those shapes are unreachable from a real BIR」⇒ 改为陈述正例 `visits_by_month` 及其镜像来源。
- 文件尾新增：

```yaml
  - id: visits_by_month
    label: 拜访按月趋势
    entity: Visit
    date_field: visited_on
    window: { kind: rolling, period: day, window_days: 180 }
    dimensions:
      - { field: visited_on, bucket: month }
    measures:
      - { name: visit_count, agg: count }
    order: key_asc
```
**为什么现在可行**：`validateBucket`（`validate.go:248-273`）要求 ①bucket 属闭集 ②window 有界 ③字段时态。上面三条由 `date` 字段 + rolling 窗口同时满足。
**为什么用 rolling 180 天**：bucket 的零填充序列需要**有界**窗口（PRES-045），而 rolling 恰好给 180 天的**可枚举端点**；这也是 sc-mini 自身 `visits_by_month` 的声明形状（`.../analysis.yaml:98`）。

### 2.3 `manifest.yaml` — 头部与 4 个 case

**(a) 头部「NOT COVERED HERE」清单（18-29）**：删去时态那一条，并补一段说明 PRES-039/044/045 已可被真实 BIR 触达。
**为什么必须变**：该条以「no temporal field is declarable」为唯一理由，理由已消失。

**(b) S7a-2b 迁移说明块（373-377）**：
```diff
   # adapts it and says so in its own description (median joined the agg closed
-  # set; the query-id check is duplicate-only; no temporal field is declarable,
-  # so a bucket case co-emits PRES-044).
+  # set; the query-id check is duplicate-only). The bucket cases target the real
+  # temporal field Visit.visited_on since BIR 0.5 (RFC-0023), so PRES-044 no
+  # longer co-fires on them.
```

**(c) `neg.pres-039-bad-date-field`**：**锚点保持 `amount`，只改 description**。
- 原 description 断言「this app can declare no temporal field at all … so the case anchors on `amount` (integer)」——前半句已假，后半句暗示 `amount` 是被迫的，均需更正。
- **判断：本 case 无需实质改动。** sc-mini 源意是「anchor names a declared but **non-temporal** field」（其原文锚 `content`，text）。`amount`（declared integer, non-temporal）触发的是**同一臂**（`validate.go:140-143`）。为「有产出」而换字段**不增加任何诊断信息**，且 Visit 上无普通 text 字段（`remark` sensitive、`internal_token` write_only，换用会引入授权噪声）。
- ⇒ 只更正理由陈述（已落 `manifest.yaml:437`）。

**(d) 三个 bucket case：把 bucket 目标字段移到真时态字段 `visited_on`，并删 co-fire 说明**

`neg.pres-044-bad-bucket`：
```diff
-    description: a dimension buckets by a granularity outside the closed set (...)
+    description: a dimension buckets a real date field by a granularity outside the closed set (...). The field is moved to the temporal Visit.visited_on so PRES-044 fires from the granularity alone; bucketing the base's enum `status` would fire it a second time from the "bucket needs a date or datetime field" arm.
     patches:
+      - file: analysis.yaml
+        op: replace
+        path: /queries/0/dimensions/0/field
+        value: visited_on
       - file: analysis.yaml
         op: add
         path: /queries/0/dimensions/0/bucket
         value: decade
```

`neg.pres-045-bucket-no-window`：删去「(PRES-044 also fires …)」，加同一条 `field → visited_on` 的 replace。
`neg.pres-046-compare-bucket`：删去「PRES-044 co-fires …」，加同一条 `field → visited_on` 的 replace。

**为什么必须变**：原 patch 让 bucket 落在 query0 的 **enum `status`** 上 ⇒ `validateBucket` 除预期码外**多发一条 PRES-044（`.field` 臂）**。把字段移到时态 `visited_on` 后该臂不再触发（**逐条实测**见 §8）。

> 注：`neg.pres-044-bad-bucket` 的旧 description **本就没有** co-fire 句子（`git show HEAD:...:431-432` 实测原文）；任务书 §2.1 表格把该引文归到了 428-440，实际它出现在 pres-045（`:443`）与 pres-046（`:559`）。见 §6-①。

---

## §3 Golden 改动逐条理由（含与 sc-mini 契约的对应）

| 文件 | 改前 | 改后 | 为什么现在必须变 |
|---|---|---|---|
| `expected/sql/visits_by_status.{sqlite,mysql}.sql` 等 **10 个既有 SQL** | — | **逐字节不变** | 既有 5 个查询的声明与授权都未动 |
| `expected/catalog.json` | — | **+6 行**：新增 `{entity: Visit, field: visited_on, type: date, basis: unrestricted}` | 基样新增了一个字段，目录是「可读字段表」，必须随之列出；`spec_vocabulary` 未变（`bucket`/`temporal_field_types` 早已在闭集，见 `catalog.json:135-138`、`110-116` 的既存值） |
| `expected/analytics.json` | — | **+52 行**：追加 `visits_by_month` 查询条目 | 基样新增了查询，清单是其逐条投影 |
| `expected/sql/visits_by_month.{sqlite,mysql}.sql` | 无 | **新增** | 新查询的两个方言语句 |

**新增 `visits_by_month` 清单条目与 sc-mini 契约的对应（硬证据）**：本仓产出的该条目与 sc-mini 权威 golden `examples/agent-analytics/golden/analytics.json`（`visits_by_month` 条目，`:381-425`）**逐字段相等**于契约键 `id/label/file/date_column/columns/params/order`；本仓**仅有既知超集键** `entity/table/subject/files`（`.workbuddy/memory/MEMORY.md` §19 明列「顶层/条目独有键不删」），**sc-mini 没有本仓缺失的键**。实测比对脚本输出 7/7 MATCH、`scmini-only keys: []`。

**SQL 语义合规（RFC-0023 §6.7 要求 2）**：新语句的窗口谓词是 **半开区间** `WHERE visits.visited_on >= :from AND visits.visited_on < :to` —— 符合「比较一律半开区间」，**未**出现裸 `<=` 或 `=` 命中时态列。

**与 sc-mini SQL 的差异（不是缺陷，属 target 词汇）**：本仓 sqlite bucket 用 `strftime('%Y-%m', ...)`，sc-mini 用 `date(visited_on,'start of month')`；两者是各自 target 的 `storage.buckets` 词汇（`templates/laravel.v2/target.v2.yaml:135-156`），本仓 golden 固定在 `laravel` target（`internal/conformance/analytics_artifacts.go:59`）。清单契约（消费者读的那一层）逐字段一致，SQL 文本层按本仓 target 词汇产出。

---

## §4 新基线与旧基线（本批**计划内**变动）

| 口径（三要素写全） | 改前（T0, HEAD=`f53be4b`） | 改后（T0, 工作区） |
|---|---|---|
| **单跑** `scc conformance --extension analytics.x6`（**不带** `--level`） | **109 passed / 0 skipped** | **111 passed / 0 skipped** |
| **裸跑** `scc conformance` | **50 passed / 0 skipped** | **50 passed / 0 skipped** |
| `go test ./...` | 绿 | **绿** |

**111 的分解（实测）**：`47 negative_patch + 14 artifact = 61`（analytics 组）＋ `50`（基础套件，`--extension` 单跑仍会带上它）＝ **111**。
- 旧 `109 = 47 + 12 + 50`；新多出的 **2** 恰是新增正例的两个方言 SQL golden。
- **这是计划内**：语料新增 1 个查询 ⇒ 每查询 2 个 SQL golden，artifact 计数 +2。既有 47 个负例**一个未删**、`status` 全部仍为 `pass`。

**「单跑 = 109」被多处文档当基线的连带**：本项目多处文档引用「单跑 analytics.x6 = 109」（如 `PROGRESS.md:2573/2896/2951`、各 R 系列报告）。**新基线 = 111**。这些引用宜由 lead 收口时按批同步（历史报告记的是其当时状态，⛔ 不追改历史报告）。已核实：**没有测试硬编码 109**（`go test ./...` 与裸跑均绿，数字来自运行时计算）。

---

## §5 我改了什么 / 我没改什么

### 改了
1. `conformance/extensions/analytics.x6/input/business.ir.yaml`：`0.2→0.5`；加 `Visit.visited_on: date`；更新头部（§2.1）
2. `conformance/extensions/analytics.x6/input/analysis.yaml`：更新头部；新增 `visits_by_month`（§2.2）
3. `conformance/extensions/analytics.x6/manifest.yaml`：头部清单 + S7a-2b 块 + 4 个 case（§2.3）
4. `conformance/extensions/analytics.x6/expected/`：`analytics.json`、`catalog.json` 重生成；新增 2 个 `visits_by_month` SQL golden
5. **下游 e2e 支撑（因语料合法增删而必须同步）**：
   - `internal/conformance/agui_e2e_test.go:507`：语料查询数 pin `5 → 6`
   - `internal/conformance/testdata/agui-e2e/gen_results.py`：visits 表 schema/seed 加 `visited_on`（与 `created_at` 同日）
   - `internal/conformance/testdata/agui-e2e/results.json`：**用真实 sqlite 执行新 SQL 重生成**（既有 5 条逐字节不变，只多 `visits_by_month`）
   - `internal/conformance/testdata/agui-e2e/events_all.ndjson`：`AGUI_E2E_REGEN=1` 重生成（仅多 `visits_by_month` 的 3 行事件）；`events_scalar_customer_stats.ndjson` md5 不变

### 没改（显式登记未做项与原因）
- ⛔ **`link` / `within_days_before_close` / `compare` / `duration` / `per`**：owner 已裁「全部另批」（T-F）。语料里 5 处 `require.link`（`manifest.yaml:346/651/664` 等）**原样保留**，其 `date_field: created_at` 未动。
- ⛔ `internal/bir/**` · `pass/**` · `lower/**` · `render/**` · `templates/**`：**只读未动**。
- ⛔ 其它扩展语料（`presentation/wire/reporting/service/actions/targets.x6`）：**只读未动**。`reporting.x6` 的同类缺口**只报告**（§7-O2）。
- `neg.pres-039-bad-date-field` 的锚点 `amount`：**未改**（理由见 §2.3c）。
- 历史报告里的 109：**未追改**（历史记录）。

---

## §6 与任务书不符的发现（如实登记）

① **co-fire 引文的归属偏差**：任务书 §2.1 表格把「PRES-044 also fires …」标到 `manifest.yaml:428-440`（`neg.pres-044-bad-bucket`）。实测（`git show HEAD:...|sed -n '431,432p'`）该 case 的 description **没有**这句话；该引文的正文出现在 `neg.pres-045-bucket-no-window`（`:443`）与 `neg.pres-046-compare-bucket`（`:559`）。⇒ 任务书表里 4 行中 **3 行的行号/归属需要更正**（pres-044 无 co-fire 句子；468 行的引文实际在 443；556 行的实在 559）。**不影响结论**：三个 case 的 bucket 字段确实是缺口的产物。

② **`manifest.yaml:1` 的 `version: "0.2"` 不是 BIR 版本**：它是 conformance manifest 的 schema 版本，与 BIR 文档版本**无关**（其余 5 个扩展同样写 `0.2`/`0.1`）。⇒ 本批**只升** `input/business.ir.yaml`，**不动** manifest 的 `version`。

③ **任务书说「`expected/` 下 12 个文件此前是不变式」**：实测为 **10 个 SQL + `analytics.json` + `catalog.json` = 12**。本批：10 个既有 SQL **逐字节不变**；`analytics.json`/`catalog.json` **变**；**新增 2 个 SQL** ⇒ 现为 14 个。不存在「12 个里含有 `customer_stats.{sqlite,mysql}.sql` 特例」的结构（10 个 SQL 全部未变）。

④ **`go test ./...` 的预期**：任务书说「不应因此变红」。实测**先是变红**（5 条，全在 `internal/conformance` 的 agui e2e）——根因是**下游 fixture 与计数 pin 死 5 查询**，属**测试数据滞后于合法语料**，非产物缺陷（产物正确产出 6 查询；`visits_by_month` 的 SQL/清单/事件均正确）。已按 §5-5 同步，现**全绿**。

---

## §7 需要裁决的开放项

**O1｜窗口参数 layout 恒为 `date`，`datetime` 分支不可达（疑似缺陷，本批未修）**
- 位置：`internal/analytics/sqlgen.go:500` `layout := paramLayout("date")` + `:501-502` `Kind: "date"`。
- 事实：`internal/analytics/window.go:128-133` 的 `paramLayout(kind)` 明确**按 BIR 时态类型**取 layout（仅 `datetime` 放宽到 `2006-01-02 15:04:05`），**但调用点写死 `"date"`** ⇒ `paramLayout("datetime")` **无调用者**。
- **实测**：把一个 `datetime` 字段 `closed_at` 当 `date_field`，产出参数的 `kind:"date"` / `layout:"2006-01-02"`（**不是** `2006-01-02 15:04:05`），见 §8。
- 与 RFC-0023 §6.7 要求 1（datetime 存储格式 = `2006-01-02 15:04:05`）的关系：**需裁决**——若「window 边界参数」被判定为须服从字段存储格式，则这是一处不一致；若判定边界参数有自己的格式（当前半开区间下 `date` layout 对 datetime 列仍字典序正确：`'2026-01-31 14:00' < '2026-02-01'`），则不属缺陷。
- 本批**选择 `date` 字段**从而**绕开**该点，⛔ 未改 `internal/**`（禁改域）。**需 owner/后续批裁决**。

**O2｜`reporting.x6` 同类缺口（只报告，本批不动）**
- `reporting.x6/input/business.ir.yaml:1` = `version: "0.2"`，**无** `date`/`datetime` 字段；`reporting.x6/manifest.yaml` 的 bucket 负例（`:174 rpt.013`、`:216 rpt.017`、`:35 rpt.002`）与 date_field 负例（`:104 rpt.008`）**无对应的时态正例**。
- 同类性：与 analytics.x6 一样，PAT-RPT-013 的「非时态字段」臂与「越界」臂**同码**，故 rpt.013 的 co-fire **不表现为文档不一致**（不像 PRES-044/045/046 是不同码）。⇒ 缺口是**缺正例**，不是 co-fire 措辞。**留待 reporting 的对应批次**。

**O3｜`PRES-063`/link 耦合点（留给 T-F）**
- 语料里 `require` 的 5 处 `date_field: created_at`（`manifest.yaml:346/359/638/651/664`）中，3 处带 `link`。本批按任务书「只改时态那一半、保留 link 不动」**已保留**；这些 case 不涉 bucket，故与时态解禁**无交叉**。

---

## §8 证据边界

### 实测（我亲自跑过、有输出）
- **基线**：`conformance --extension analytics.x6` → 改前 **109**、改后 **111**；裸跑 **50**（改前=改后）。
- **版本门控**：`date` + `version:"0.2"` ⇒ `PROC-001 ... requires Business IR version 0.5`。
- **正例可达**：`visits_by_month` 编译通过，产出真实 SQL（半开区间 `>= :from AND < :to`）；清单条目与 sc-mini golden 的 `id/label/file/date_column/columns/params/order` **7/7 相等**，`scmini-only keys: []`。
- **co-fire 实测（同一 query0 维度，逐情形）**：
  | 情形 | 诊断（实测原文摘要） |
  |---|---|
  | `status`(enum) + `bucket: decade`（有界） | **两条 PRES-044**：`bucket "decade" is outside the closed set ...` ＋ `bucket groups Visit.status (type enum) ...` |
  | `visited_on`(date) + `bucket: decade` | **一条 PRES-044**（仅越界） |
  | `status` + `bucket: month`（无 window） | PRES-045 ＋ PRES-044 |
  | `visited_on` + `bucket: month`（无 window） | **仅 PRES-045** |
  | `status` + `bucket: month` + compare | PRES-044 ＋ PRES-046 |
  | `visited_on` + `bucket: month` + compare | **仅 PRES-046** |
- **layout 缺口（O1）**：`closed_at`(datetime) 当锚点 ⇒ 参数 `kind:"date"`、`layout:"2006-01-02"`。
- **测试**：`go test ./...` **绿**（20 个 `ok`，0 FAIL）。e2e 首跑 5 红 → 定位为 fixture/计数滞后 → 同步后绿。

### 仅静态阅读（上限 = 「倾向」，未运行）
- `internal/analytics/validate.go:167-171` 的「via+bucket 先于 validateBucket 返回」导致 `an.046_via_and_bucket_combined` 不 co-fire —— **静态推断**（未单独构造该 patch 的隔离实验；但该 case 在 111 中 `pass`）。
- `reporting.x6` 的同类性（O2）—— 基于其 `business.ir.yaml` 无时态字段与负例清单的**静态阅读**。
- `paramLayout("datetime")` 「无调用者」—— 基于 `internal/analytics` 全包 `grep` 的**静态阅读**（本次未用 LSP/`go vet` 交叉验证）。

---

## 附：本次改动的文件清单

```
 M conformance/extensions/analytics.x6/input/business.ir.yaml
 M conformance/extensions/analytics.x6/input/analysis.yaml
 M conformance/extensions/analytics.x6/manifest.yaml
 M conformance/extensions/analytics.x6/expected/analytics.json
 M conformance/extensions/analytics.x6/expected/catalog.json
 M internal/conformance/agui_e2e_test.go
 M internal/conformance/testdata/agui-e2e/gen_results.py
 M internal/conformance/testdata/agui-e2e/results.json
 M internal/conformance/testdata/agui-e2e/events_all.ndjson
?? conformance/extensions/analytics.x6/expected/sql/visits_by_month.sqlite.sql
?? conformance/extensions/analytics.x6/expected/sql/visits_by_month.mysql.sql
```
（未 `git add`/`commit`；工作区另有一个与本批无关的未跟踪 `.workbuddy/skills/scc-lowcost-regress.zip`，未触碰。）
