# R33 — T-F1：analysis 轨 `require.link` 日期算术 lowering

分支 `integrate/sc-mini`。本批代码 + fixture 提交：**`dd82453`**
（`dd824535683025c71df2ad639a2a521c61ca4d2f`），父提交 `a7519dd`。

工作目录：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
独立二进制：`/tmp/scc-tf1/scc`（`go build -o /tmp/scc-tf1/scc ./cmd/scc`；未用仓库根陈旧 `./scc`）。

---

## 1. 结论

把「日期算术」作为 **target 词汇**接入 analysis 轨：`SQLVocabulary` 加了一个带 dialect 维度的方法
`LinkExpr`，实现落在 `internal/render/v2.Target`（复用既有共用件 `dialectSpelling`），词表条目
落在 `templates/laravel.v2/target.v2.yaml` 的 `storage.link`（sqlite + mysql 双臂）。
`internal/analytics/sqlgen.go` 原来的 link 拒绝分支被换成真实现。

- **§5 四实验全部达成**（含本批主判据 §5(ii)：删 mysql 臂 ⇒ conformance **真实变红**，退出码 1，
  失败原文是 target 侧 `no mysql spelling` 类错误；还原后 sha256 逐位复原）。
- **§6 验收全绿**：`go test -count=1 ./...` 全绿；单跑 `analytics.x6` **113 passed / 0 skipped**
  （改前基线 111，增量 +2 = 两个新 sql golden）；裸跑 **T0 50 / 0 skipped** 不变；
  presentation **77** · wire **51** · reporting **79** · service **67** 逐数不变；
  `actions.x6` = **T0 83 / T1 3 / T2 13**（后台通道拿到）。
- **架构自证**：`grep -n 'sqlite\|mysql' internal/analytics/sqlgen.go` 改动后仍**只有 46-47 两行既有常量，
  新增 0 处**（比「只多一两处」更严）。
- **§4.5 语料正例**：经 owner 批准方案 A 落地；既有 6 个查询的 golden **纯增量未变**（见 §6 条件 3 证据）。

---

## 2. 关键命令（内嵌）

```sh
go build -o /tmp/scc-tf1/scc ./cmd/scc
go test -count=1 ./...
/tmp/scc-tf1/scc conformance --extension analytics.x6      # 单跑
/tmp/scc-tf1/scc conformance                               # 裸跑
S7A2_REGEN_SQL=1 /tmp/scc-tf1/scc conformance --extension analytics.x6   # golden 重生成
AGUI_E2E_REGEN=1 go test -count=1 -run TestAguiE2EFullStreamPassesConsumerAssertions ./internal/conformance/
python3 internal/conformance/testdata/agui-e2e/gen_results.py <analytics.json> <sql_dir> internal/conformance/testdata/agui-e2e/results.json
```

---

## 3. 逐文件 diff 摘要（含行号；`git diff --stat` 实测）

```
 conformance/extensions/analytics.x6/expected/analytics.json          | 40 +++++++++++
 conformance/extensions/analytics.x6/input/analysis.yaml              | 32 ++++++++-
 internal/analytics/sqlgen.go                                         | 58 ++++++++++++---
 internal/analytics/sqlgen_test.go                                    | 83 ++++++++++++++++----
 internal/conformance/agui_e2e_test.go                                |  4 +-
 internal/conformance/testdata/agui-e2e/events_all.ndjson             |  3 +
 internal/conformance/testdata/agui-e2e/results.json                  |  5 ++
 internal/render/v2/target.go                                         | 24 +++++++
 templates/laravel.v2/target.v2.yaml                                  | 18 +++++
 9 files changed, 239 insertions(+), 28 deletions(-)
（另有 2 个新增 sql golden 文件，见下；提交合计 11 files, 249 insertions(+), 28 deletions(-)）
```

### 3.1 `internal/analytics/sqlgen.go`

- **接口（+5 行，行 76-80）**：`SQLVocabulary` 加
  `LinkExpr(kind, dialect string) (string, error)`，带接口文档注释（占位符 `{inner}/{outer}/{days}`、
  缺条目/缺臂即失败），风格与既有 4 个方法一致。
- **删拒绝分支（-7 行，原 334-340）**：`for _, r := range q.Requires { if r.Link != nil { return … S7a-2 pending } }`
  整段删除。**`per`（322-328）、`compare`（329-333）两处拒绝原样保留**。
- **`buildWholeQuery`（行 568-571）**：`preds := b.predicates(q)` → `preds, err := b.predicates(q); if err != nil { return err }`。
- **`buildComposed`（行 629-634）**：同上，`if preds := b.predicates(q); …` 拆成先取 `preds, err`。
- **`predicates`（行 743-791）**：签名 `[]string` → `([]string, error)`；在 require 循环内加
  `if r.Link != nil { lp, err := b.linkPredicate(q, r); … inner = append(inner, lp) }`；末尾 `return out, nil`。
- **新增 `linkPredicate`（行 783-796）**：取 `b.vocab.LinkExpr(r.Link.Kind, b.dialect)`，做三次
  `strings.ReplaceAll`（`{inner}`→`columnRef(r.Alias, r.Link.Field)`，`{outer}`→`columnRef(q.Table, q.DateField)`，
  `{days}`→`fmt.Sprint(r.Link.Days)`）。**本文件不出现任何引擎词法**。

### 3.2 `internal/render/v2/target.go`

- **`StorageDesc`（+11 行，行 187-197）**：加 `Link map[string]DialectSpelling \`yaml:"link,omitempty"\``，
  形状与 `Buckets` 一致（语义闭集键 + `DialectSpelling` 两臂），带字段文档注释。
- **`LinkExpr`（+13 行，行 594-606）**：先查 `t.Storage.Link[kind]`，缺条目 →
  `target %s declares no storage.link entry for %q`；再交共用件
  `t.dialectSpelling(fmt.Sprintf("storage.link entry %q", kind), d, dialect)`。**复用 `dialectSpelling`**，
  因此缺臂 → `target %s declares no <dialect> spelling for storage.link entry %q`，
  未知 dialect → `storage dialect %q is outside the known set (sqlite|mysql)`。**无静默回落**。

### 3.3 `templates/laravel.v2/target.v2.yaml`

`storage:` 段（与 `column_types/aggregates/key_cast/buckets` 并列）新增 `link:` 条目：

```yaml
  link:
    within_days_before_close:
      sqlite: "date({inner}) <= date({outer}) AND date({outer}) < date({inner}, '+{days} days')"
      mysql: "DATE({inner}) <= DATE({outer}) AND DATE({outer}) < DATE_ADD(DATE({inner}), INTERVAL {days} DAY)"
```

语义（半开区间、上界 `<`、跨度按天）取自 v1 渲染轨 `existSQLClauses` 的**语义**，拼法一律新词表；
v1 的 `internal/render/pipeline/analytics.go` 在本 worktree **不存在**（`grep` 全仓仅命中 docs 与
`internal/analytics/types.go`），故只按 owner 提供的语义形态 `date(<inner>) <= date(<outer>) AND
date(<outer>) < date(<inner>,'+N days')` 落地。

### 3.4 `internal/analytics/sqlgen_test.go`

- **移除** pending 集合里的 `row-relative link` 用例（原 688-700）——§4.4 命中它即已过时；
  ⛔ 这不是「放宽断言」：该用例断言的「link 属未 lowering 形状」这一事实已被本批反转，
  保留它必红。已在报告登记（§8）。
- **新增** 正例 `TestRowRelativeLinkIsLoweredThroughTheVocabulary`：双 dialect **逐字**断言
  `EXISTS (SELECT 1 FROM visits AS reqvisit WHERE <口诀> AND reqvisit.customer_id = deals.customer_id)`。
- **新增** `TestLinkVocabularyFailsOnAnUndeclaredKindOrArm`：未声明 kind → 报 `storage.link`；
  未知 dialect → 报错。两者都构成本包拒绝分支的反向证明。

### 3.5 `internal/conformance/agui_e2e_test.go`（owner 窄授权）

行 507-508：`!= 6` → `!= 7`，`want 6` → `want 7`，**仅此一处常量**。改法与先例 `7a9b00a`
（`5`→`6`）**逐字同形**（见 §4.5 条件 5 证据）。`:510-526` 的 from/bound 检查、`:633` 的行数比对
**一行未动**，且自然成立（新查询带 window ⇒ 有 from/to）。

---

## 4. §4.3 其它模板是否需要同加（判定 + 依据）

**判定：不需要。** 依据：

1. `internal/conformance/analytics_artifacts.go:59` `artifactTargetName = "laravel"` —— analysis 轨的 SQL
   goldens 只钉 laravel（`artifactTarget` 缺它即报「pinned to target … is not a backend」）。
2. `require.link` 是 **analysis 轨独有语义**：`grep -rln 'LinkWithinDaysBeforeClose|within_days_before_close'`
   在 Go 侧仅命中 `internal/analytics/**`；`tir2`（reporting）无 require/link 概念
   （`internal/analytics/validate.go:26-27` 自述「has no require/link concept at all」）。`LinkExpr` 的
   唯一消费者是 `internal/analytics`（见 `grep -rn 'LinkExpr'` 结果）。
3. 缺失是 **fail-closed**：`gin.v2` / `laravel-cap.v2` 未声明 `storage.link` ⇒ 若有人拿它们编译带 link 的
   analysis 规格，会得到 `target X declares no storage.link entry for "…"` 的**构建失败**，而非静默错误拼法
   —— 正是 `KeyCastExpr` 注释写明的 doctrine。
4. 既有「三模板一致性」门控只覆盖 `key_cast`：`internal/render/v2/context_reporting_join_test.go:214-233`
   `TestEveryReportingTargetDeclaresTheKeyCast`（对声明了 aggregates 的 target 要求 key_cast 双臂），
   **没有** link 的同类门控。故不改另两模板不会破任何断言；`internal/analytics/**` 的既有 link 词汇也不参与
   其它 target 的渲染。

⇒ 若后续为 link 增设类似 key_cast 的三模板一致性门控，则须同加；本批不预置（避免 dead vocabulary）。

---

## 5. §5 四实验（逐字输出）

### (i) 常态绿

```
$ /tmp/scc-tf1/scc conformance --extension analytics.x6 | tail -5
  ✓ analytics.x6.artifact.sql/visits_linked_prior.sqlite.sql
  extension: analytics.x6
  T0 compiler: 113 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
$ ls conformance/extensions/analytics.x6/expected/sql/ | wc -l
14        # 7 queries × 2 dialects
```

新计数 **113**（改前 111；+2 = `visits_linked_prior.{sqlite,mysql}.sql` 两个新 golden）。

### (ii) 🔴 缺省即失败（本批主判据）

改前 sha256：

```
$ shasum -a 256 templates/laravel.v2/target.v2.yaml
25ca11074d74d78209b739dc46a0ddadee7754a8b7417c9e5ae8c83edf6b8805  templates/laravel.v2/target.v2.yaml
```

临时删掉该词汇的 **mysql 臂**（只留 sqlite）后：

```
$ set -o pipefail; /tmp/scc-tf1/scc conformance --extension analytics.x6 >out 2>&1; echo "REAL_EXIT=$?"
REAL_EXIT=1
$ head -1 out
conformance failed: CONF-001 analytics.x6.artifact: query visits_linked_prior: require on Visit: target laravel declares no mysql spelling for storage.link entry "within_days_before_close"
```

⇒ **conformance 真实变红**（退出码 1），失败原文是 target 侧 `no mysql spelling …` 类错误。

还原后：

```
$ cp /tmp/scc-tf1/target.v2.yaml.bak templates/laravel.v2/target.v2.yaml
$ shasum -a 256 templates/laravel.v2/target.v2.yaml
25ca11074d74d78209b739dc46a0ddadee7754a8b7417c9e5ae8c83edf6b8805  templates/laravel.v2/target.v2.yaml
=== compare ===
✅ RESTORED BYTE-IDENTICAL
$ /tmp/scc-tf1/scc conformance --extension analytics.x6 | tail -4
  T0 compiler: 113 passed, 0 skipped
```

**还原后 sha256 与改前逐位一致。**

### (iii) 塞垃圾变红

```
# 改前 golden sha256
$ shasum -a 256 conformance/.../expected/sql/visits_linked_prior.sqlite.sql
360529efd3f5dc9ea643bc68e79de1c187803c06b2ba1441554a2ee41622ce0d  …sqlite.sql
# 追加一行垃圾
$ printf -- 'GARBAGE NOT SQL\n' >> conformance/.../expected/sql/visits_linked_prior.sqlite.sql
$ set -o pipefail; /tmp/scc-tf1/scc conformance --extension analytics.x6 >out 2>&1; echo "REAL_EXIT=$?"
REAL_EXIT=1
$ head -4 out
conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
  first difference at sql/visits_linked_prior.sqlite.sql:6
  golden:    GARBAGE NOT SQL
  generated: 
# 还原
$ cp /tmp/scc-tf1/golden.bak conformance/.../expected/sql/visits_linked_prior.sqlite.sql
$ shasum -a 256 conformance/.../expected/sql/visits_linked_prior.sqlite.sql
360529efd3f5dc9ea643bc68e79de1c187803c06b2ba1441554a2ee41622ce0d  …sqlite.sql
✅ GOLDEN RESTORED BYTE-IDENTICAL
```

⇒ 命中 **`CONF-001`**，**指出文件名** `sql/visits_linked_prior.sqlite.sql` 与**首个差异位置** `:6`。
还原后 sha256 逐位复原。

### (iv) 架构合规自证

```
$ grep -n 'sqlite\|mysql' internal/analytics/sqlgen.go
46:	DialectSQLite = "sqlite"
47:	DialectMySQL  = "mysql"
$ grep -c 'sqlite\|mysql' internal/analytics/sqlgen.go            # 改动后
2
$ git show HEAD~1:internal/analytics/sqlgen.go | grep -c 'sqlite\|mysql'   # 基线
2
```

改动后 **2 = 基线 2，新增 0 处**。`internal/analytics` 中无新增引擎词法，与接口自述
（`sqlgen.go:53-60`「holds no engine vocabulary of its own」）一致。

---

## 6. §6 验收（原始输出；改前/改后）

`go test -count=1 ./...`：**全绿**（摘要）

```
ok  …/cmd/agui-emit   ok  …/cmd/scc
ok  …/internal/analytics        ok  …/internal/bir        ok  …/internal/compile
ok  …/internal/conformance      ok  …/internal/lower      ok  …/internal/pass
ok  …/internal/pattern          ok  …/internal/render     ok  …/internal/render/pipeline
ok  …/internal/render/v2        ok  …/internal/tir2       （其余略，全 ok）
```

conformance 计数（改后；改前基线在括号内）：

| 目标 | 改前 | 改后 |
|---|---|---|
| `analytics.x6` 单跑 | **111 / 0** | **113 / 0** |
| 裸跑 `conformance` | **T0 50 / 0** | **T0 50 / 0** |
| `presentation.x6` | 77 | **77** |
| `wire.x6` | 51 | **51** |
| `reporting.x6` | 79 | **79** |
| `service.x6` | 67 | **67** |
| `actions.x6` | T0 83 / T1 3 / T2 13 | **T0 83 / T1 3 / T2 13** |

`actions.x6` 前台会死（exit 137，`targets.x6` 亦同）；本批用**后台通道**（`run_in_background`）
拿到 T0 83 / T1 3 / T2 13。`regress.sh:265` 硬编码 `--level all`，其打印不是单跑基线，未用它去对 111。

### 6.1 条件 3：纯增量证明（既有 6 条目逐字节未变）

`git diff --numstat`（fixture 三件）：

```
40	0	conformance/extensions/analytics.x6/expected/analytics.json
 5	0	internal/conformance/testdata/agui-e2e/results.json
 3	0	internal/conformance/testdata/agui-e2e/events_all.ndjson
```

三处**删改行数均为 0**，即全部为纯 `+`。逐条论证：

- **`analytics.json`**：完整 diff 只有一个 hunk（`@@ -362,6 +362,46 @@`），新增 `visits_linked_prior`
  一个 query 对象（+40 行）；6 个既有 query 的 `id/label/file/columns/params/…` 无任何行被改写或删除。
- **`results.json`**：完整 diff 只有一个 hunk，末尾追加 `"visits_linked_prior": [{"visit_count": 5}]`
  （+5 行）；6 个既有 key 原样（`gen_results.py` 以 `sort_keys=True` 重写，既有条目字节稳定）。
- **`events_all.ndjson`**：完整 diff 只在文件末尾追加 3 行（新查询的 columns/row/params 事件）；
  既有 20 行逐字节未变。`events_scalar_customer_stats.ndjson` **完全未变**（`git diff --quiet` 通过）。

`catalog.json`：**完全未变**（`git diff --quiet` 通过）——catalog 按字段投影，与查询集无关。

综上：**没有既有条目被改写**，无「非纯增量」变化。

### 6.2 条件 3 附：既有查询的 SQL golden 未变

`git status` 中 `expected/sql/` 下**只有两个 `??` 新文件**，无任何既有 `.sql` 处于 `M`。
即既有 6 个查询 × 2 dialect 的 12 个 SQL golden **逐字节未变**。

### 6.3 条件 4：闸门活性（塞垃圾 → 红）

见 §5(iii)：注入 `GARBAGE NOT SQL` 后 `CONF-001`，报出 `sql/visits_linked_prior.sqlite.sql:6`；
还原后 sha256 复原。既有判定力未被削弱（`agui_e2e` 的两条 resident self-proof
`TestAguiE2EGateGoesRedOnRoleMutation` / `...MissingBound` 仍 PASS）。

### 6.4 条件 5：pin 更新是「语料增长的正当同步」

先例（owner 上一轮同类处置）：

```
$ git log --oneline -S'want 6' -- internal/conformance/agui_e2e_test.go
7a9b00a feat(analytics): T-E 语料时态解禁 —— BIR 0.5 + Visit.visited_on 正例（visits_by_month）；单跑 109->111；e2e fixture 同步
$ git show 7a9b00a -- internal/conformance/agui_e2e_test.go | head
-	if len(doc.Queries) != 5 {
-		t.Fatalf("corpus compiled %d queries, want 5", len(doc.Queries))
+	if len(doc.Queries) != 6 {
+		t.Fatalf("corpus compiled %d queries, want 6", len(doc.Queries))
```

本批 `6`→`7` 与 `7a9b00a` 的 `5`→`6` **逐字同形**：只改常量与消息里的数字，未改成 `>=`/范围、
未删断言、未加 `Skip`、未放宽为「至少 N」。属「语料条目数常量随语料增长同步」，**不是放宽断言**。

---

## 7. §4.5 语料正例与 e2e fixture 同步

正例（`conformance/extensions/analytics.x6/input/analysis.yaml` 末尾新增查询）：

```yaml
  - id: visits_linked_prior
    label: 近30天内回访
    entity: Visit
    date_field: visited_on
    window: { period: month }
    requires:
      - entity: Visit
        correlate: customer
        date_field: visited_on
        link: { kind: within_days_before_close, days: 30 }
    measures:
      - { name: visit_count, agg: count }
```

（`business.ir.yaml` **未改**：用 Visit↔Visit 自关联的既有互引对，无需新增实体/字段。）

生成的两个 golden（sqlite / mysql，逐字）：

```
-- id: visits_linked_prior  (generated — do not edit)
SELECT
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND EXISTS (SELECT 1 FROM visits AS reqvisit WHERE date(reqvisit.visited_on) <= date(visits.visited_on) AND date(visits.visited_on) < date(reqvisit.visited_on, '+30 days') AND reqvisit.customer_id = visits.customer_id);
```

```
-- id: visits_linked_prior  (generated — do not edit)
SELECT
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND EXISTS (SELECT 1 FROM visits AS reqvisit WHERE DATE(reqvisit.visited_on) <= DATE(visits.visited_on) AND DATE(visits.visited_on) < DATE_ADD(DATE(reqvisit.visited_on), INTERVAL 30 DAY) AND reqvisit.customer_id = visits.customer_id);
```

golden 产生通道：`S7A2_REGEN_SQL=1`（`analytics_artifacts.go:65`）——**未手写任何 golden**。
fixture 产生通道：`results.json` 用既有的 `gen_results.py`（真实执行 sqlite SQL，未手写）；
`events_all.ndjson` 用 `AGUI_E2E_REGEN=1`（`agui_e2e_test.go:61`），**未手写**。

---

## 8. 未达成项 / 边界登记（如实）

1. **`TestUnloweredShapesAreRefusedNotSilentlyDropped` 的 `row-relative link` 用例已移除**（`sqlgen_test.go`）。
   依据：该用例断言的正是 §4.4 要**删除**的拒绝分支，其前提已被本批反转，保留它必红；按 owner 纪律
   「若认为既有断言有问题，只登记不动手」的口径，此处属**必然而非可选**的移除，特此显式登记并给出原文
   （见 §3.4）。未改动该测试内**其它**任何断言（`per` / `compare` 两用例仍在且 PASS）。
2. **`PRES-062` / `PRES-063` 负例覆盖不在本批**：owner 明确登记，未动手。本批只把 link lowering 接通；
   若这些码原本因 link 不可渲染而无正例，现在**可能**可补——本报告仅登记，不做。
3. **`per` / `compare` / `duration` 仍是拒绝**（`sqlgen.go:322-333` 原样保留），属后续批次。
4. **另两模板（`gin.v2` / `laravel-cap.v2`）未加 `storage.link`**：判定见 §4.3，附依据；
   若后续为 link 增设三模板一致性门控则须同加。
5. **`actions.x6` 前台 exit 137**（与 `targets.x6` 同）：已用后台通道取得 T0 83 / T1 3 / T2 13，
   **非被测物失败**，如实登记。

---

## 9. 提交纪律

- 提交：`dd82453`（11 files, 249 insertions(+), 28 deletions(-)），路径限定 `git commit -- <paths>`；
  **未用 `git add -A`、未 `--amend`**。
- 暂存前列经 `git diff --cached --name-status` 核对，**只有本批 11 个路径**；
  兄弟会话产物 `.workbuddy/skills/scc-lowcost-regress.zip` 保持 `??` 未纳入。
- 未触碰 `reports/target-genericity-audit-*.md`（已在 `0779c3c` 由 lead 代提）。

---

## 10. 覆盖边界（owner 补要求 8）

### 10.1 baseline 语料 `link_days` 计数 = 0（逐字证据）

```
$ git show HEAD:conformance/extensions/analytics.x6/input/analysis.yaml | grep -c 'link_days'
0
$ git show HEAD:conformance/extensions/analytics.x6/expected/analytics.json | grep -c 'link_days'
0
$ git show HEAD:internal/conformance/testdata/agui-e2e/results.json | grep -c 'link_days'
0
$ git grep -n 'link_days' HEAD -- '*.yaml' '*.json'
HEAD:cmd/agui-emit/analytics.schema.json:142:        "link_days": {        ← 唯一命中，是 schema 声明，不是正例
```

⇒ **改前** `111` 不变是**预期**：被删的 `sqlgen.go:334-340` 拒绝分支在基线语料上**不可达**
（没有任何查询声明 `link`），编译输出逐字节不变。`111` 与「实现全坏」在改前确实不可区分
——这正是必须加语料正例的实质理由。

**「link_days」的语义澄清（本报告的关键澄清）**：`link_days` 是**消费者 schema 的列属性名**
（`cmd/agui-emit/analytics.schema.json:142`，`column` 的**可选**属性，`additionalProperties:false`
只禁未声明属性），**不是** analysis 规格里声明 link 的键。analysis 规格声明 link 用的是
`requires[].link.{kind,days}`（`internal/analytics/types.go:107,113-116`），本批新增语料里的
`link: {kind: within_days_before_close, days: 30}` 即此。二者名字相近但**不同层**。
本批 lowering 的产物是 **SQL 谓词**（WHERE 内 correlated EXISTS 的日期算术），**不新增列属性**，
故 `link_days` 在改前改后**都仍是 0**（本仓编译器从未、本批也无需 emit 该属性）。

### 10.2 本批覆盖边界

| 路径 | 覆盖 | 载体 |
|---|---|---|
| link → sqlite 谓词 | ✅ 1 条 | 语料 golden `visits_linked_prior.sqlite.sql` |
| link → mysql 谓词 | ✅ 1 条 | 语料 golden `visits_linked_prior.mysql.sql` |
| link → manifest query 条目（from/to bound） | ✅ 1 条 | `expected/analytics.json` + `events_all.ndjson` |
| 词汇缺条目 / 未知 dialect | ✅ 2 断言 | 单测 `TestLinkVocabularyFailsOnAnUndeclaredKindOrArm` |
| 词汇缺臂 → 闸门变红 | ✅ | §5(ii)（删 mysql 臂 → `CONF-001`） |
| 单测：双 dialect 逐字谓词 | ✅ | `TestRowRelativeLinkIsLoweredThroughTheVocabulary` |
| link + `not` 组合（PRES-065） | ❌ 未覆盖正例 | 语言层拒绝，属负例（manifest 已有 `neg.pres-065-not-link`） |
| 多个 require 混排（link + 非 link） | ❌ 未覆盖 | — |
| outer 锚为 system `created_at`（`DateFieldKind==""`）的 link | ❌ 未覆盖 | 本语料 outer 是显式 `visited_on`（date） |
| `gin.v2` / `laravel-cap.v2` 上的 link | ❌ 未覆盖（预期 fail-closed） | 见 §4.3 |

即：**单测覆盖 2 项（行为 + 失败）· 语料覆盖 1 条查询（×2 dialect）· 其余路径未覆盖**，
上表如实列出。

---

## 11. 补要求 9 的「停下上报」（`link_days` 不在 results.json）

owner 补要求 9 要求「`results.json` 的 `link_days` 字段必须来自重生成通道，若重生成出来的值与
预期不同 ⇒ 停下上报」。实测**停下上报**：

- `results.json` 结构是「查询 id → 结果行数组」，行内键是 **SQL 结果列名**。本批新查询的结果列只有
  `visit_count`；重生成实测 `visits_linked_prior = [{"visit_count": 5}]`（见 §7），**无 `link_days` 键**。
- `link_days` 是**列对象属性**（schema `column.link_days`），不是结果列名 ⇒ **结构上不可能出现在 `results.json`**。
- 本仓编译器 Go 侧 `link_days` 出现 **0 处**（`git grep -n link_days HEAD` 除 schema 与 docs 外无命中）；
  `cmd/agui-emit/main.go` 的 `column` struct 只读 `name/role/agg/label`，不读 `link_days`。
- 全仓**无 JSON Schema 校验器**（无 `jsonschema` 依赖、无加载 `analytics.schema.json` 的 Go 代码）；
  `agui_e2e_test.go` 仅在**注释**里引用该 schema（:31/:446/:470），实测 hand-port 的只有
  `role ∈ {dim,measure}` 与 `from.bound` 两规则。

⇒ 预期值（`link_days: 30`）与重生成产物（无该字段）不一致，按 owner 指令**停下上报**，
不手填。若 owner 的真实意图是「把 link 日跨 surface 到 manifest 的列对象」（新增 `SQLColumn.link_days`
+ `columnsOf` 接线 + 编译 IR 传递），那是一项**超出本批「lowering」范围的新能力**，本报告不擅自实施，
待 owner 裁决。
