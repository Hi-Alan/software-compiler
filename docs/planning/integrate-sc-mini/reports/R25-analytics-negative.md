# R25-neg：sc-mini 24 个 acceptance 负例迁移为 T0 conformance 负例

> 批次：`r25-neg`｜任务：S7a-2b 目标6①｜分支：`integrate/sc-mini`
> 落地形态：**`conformance/extensions/analytics.x6/manifest.yaml` 内联 `negative_patch`**（⛔ 未新建 `negative/` 目录，理由见 §6）。

---

## 0. 停止条件与结论

**停止条件**（达成即停）：24 条全部归类 + manifest 接线 + 单跑 conformance 出数字 + 报告写完。

**一句话结论**：24 个源文件已逐条对账，**21 条真实触发**（本批新增 21 个 `neg.<源文件>` 用例，单跑 T0 由 **88 → 109**），**0 条无法映射**，**3 条确认不触发/待裁**（已在 §3 用红/绿对照与探针取证，均**未**接线）。

| 归类 | 数量 | 含义 |
|---|---|---|
| **N 真实触发** | **21** | 期望码在本仓编译器下被真实抛出（本批新增 `neg.*` 用例 1:1 承接） |
| **M 无法映射** | **0** | 24 个源码在 `code-mapping.md` S2a 表中**全部有**父项目码 |
| **K 不触发/待裁** | **3** | 期望码在本仓**无 raiser**，无法构造会变红的负例 |
| **合计** | **24** | ✅ 与 lead 核实的源文件数一致 |

---

## 1. 24 = 21 + 0 + 3 逐条对账表

码号来源：`docs/planning/integrate-sc-mini/code-mapping.md`（S2a）§4.12（PRES-*）、§4.1（`SCM-*`→`PROC-*`）、§4.13（`PRES-WIRE-001`→`WIRE-014`）。⛔ 全部按表查得，无一凭名字相似度猜。

| # | 源文件（`sc-mini/examples/agent-analytics/acceptance/`） | sc-mini 期望码 | S2a 父项目码 | 实际触发的码 | 归类 | 触发用例 / 证据 |
|---|---|---|---|---|---|---|
| 1 | `pres-001-app-mismatch.yaml` | PRES-001 | PRES-001 | `PRES-001` | N | `neg.pres-001-app-mismatch` |
| 2 | `pres-033-bad-name.yaml` | PRES-033 | PRES-033 | `PRES-033` | N ① | `neg.pres-033-bad-name` |
| 3 | `pres-034-unknown-entity.yaml` | PRES-034 | PRES-034 | `PRES-034` | N | `neg.pres-034-unknown-entity` |
| 4 | `pres-035-unknown-field.yaml` | PRES-035 | PRES-035 | `PRES-035` | N | `neg.pres-035-unknown-field` |
| 5 | `pres-036-bad-agg.yaml` | PRES-036 | PRES-036 | `PRES-036` | N ① | `neg.pres-036-bad-agg` |
| 6 | `pres-037-bad-filter.yaml` | PRES-037 | PRES-037 | `PRES-037` | N | `neg.pres-037-bad-filter` |
| 7 | `pres-038-window-all-offset.yaml` | PRES-038 | PRES-038 | `PRES-038` | N | `neg.pres-038-window-all-offset` |
| 8 | `pres-039-bad-date-field.yaml` | PRES-039 | PRES-039 | `PRES-039` | N ① | `neg.pres-039-bad-date-field` |
| 9 | `pres-040-bad-order.yaml` | PRES-040 | PRES-040 | **（无码）** | **K** | §3.2 探针：`got [no diagnostics]` |
| 10 | `pres-041-empty-queries.yaml` | PRES-041 | PRES-041 | `PRES-041` | N | `neg.pres-041-empty-queries` |
| 11 | `pres-042-bad-via.yaml` | PRES-042 | PRES-042 | `PRES-042` | N | `neg.pres-042-bad-via` |
| 12 | `pres-044-bad-bucket.yaml` | PRES-044 | PRES-044 | `PRES-044, PRES-044` | N | `neg.pres-044-bad-bucket` |
| 13 | `pres-045-bucket-no-window.yaml` | PRES-045 | PRES-045 | `PRES-045, PRES-044` | N | `neg.pres-045-bucket-no-window` |
| 14 | `pres-046-compare-bucket.yaml` | PRES-046 | PRES-046 | `PRES-044, PRES-046` | N | `neg.pres-046-compare-bucket` |
| 15 | `pres-046-two-dimensions.yaml` | PRES-046 | PRES-046 | `PRES-046` | N | `neg.pres-046-two-dimensions` |
| 16 | `pres-046-year-ago-day.yaml` | PRES-046 | PRES-046 | `PRES-046` | N | `neg.pres-046-year-ago-day` |
| 17 | `pres-047-via-chain-too-deep.yaml` | PRES-047 | PRES-047 | `PRES-047` | N | `neg.pres-047-via-chain-too-deep` |
| 18 | `pres-061-bad-correlate.yaml` | PRES-061 | PRES-061 | `PRES-061` | N ① | `neg.pres-061-bad-correlate` |
| 19 | `pres-065-link-inherit.yaml` | PRES-065 | PRES-065 | `PRES-065` | N | `neg.pres-065-link-inherit` |
| 20 | `pres-065-not-link.yaml` | PRES-065 | PRES-065 | `PRES-065` | N | `neg.pres-065-not-link` |
| 21 | `pres-wire-001-sensitive.yaml` | PRES-WIRE-001 | WIRE-014 | **（无码，仅 Rejection）** | **K** | §3.2 探针：authorization refused |
| 22 | `pres-wire-001-write-only.yaml` | PRES-WIRE-001 | WIRE-014 | **（无码，仅 Rejection）** | **K** | §3.2 探针：authorization refused |
| 23 | `scm-002-unknown-key.yaml` | SCM-002 | PROC-004 | `PROC-004` | N | `neg.scm-002-unknown-key` |
| 24 | `scm-004-bad-version.yaml` | SCM-004 | PROC-001 | `PROC-001` | N | `neg.scm-004-bad-version` |

① = 源违例在本仓编译器下**不可原样表达**，改用同码的另一可触发违例（见 §4 适配说明）。

**关于「实际触发的码」的度量**：每行由独立探针取得实际码（把该用例 `expect_codes` 改成哨兵 `ZZZ-000`，跑 conformance，读 runner 打印的 `got [...]`）。命令见 §3。

---

## 2. conformance 口径三要素与数字

**口径（三要素写全）**：

1. **取样扩展**：`analytics.x6`（单扩展，非聚合）。
2. **单跑 / 聚合**：**单跑**。命令：`<bin>/scc conformance --level all --extension analytics.x6`（一次只吃一个扩展值）。
3. **是否带 `--level`**：**带 `--level all`**（⛔ 未用 `--level 2`，避免前端 typecheck 间歇故障）。

**取样全集**：`analytics.x6` 单跑覆盖的 T0 全集 = 基础层闸门（declaration / positive.* / level-1、level-2 基础负例 / determinism 等，与扩展无关，恒跑）**+** 本扩展贡献（S7a-1 的 26 条 `negative_patch` + S7a-2a 的 12 条 `artifact` + 本批 21 条 `neg.*`）。**不含 v1 语料**（该扩展无 v1 切片）。读数是 `T0 compiler:` 那一行。

| 口径 | 数字 | 出处 |
|---|---|---|
| 批前基线（干净 HEAD，analytics.x6 单跑 T0） | **88** | `21903f8` 后基线，本批独立复现（§3.1） |
| 批后（本批 manifest 落地后，analytics.x6 单跑 T0） | **109** | `88 + 21`，无既有用例被改/被删 |
| 其中 `analytics.x6.negative_patch.*` | 26 → **47** | `an.*`(26) + `neg.*`(21) |
| 其中 `analytics.x6.artifact.*` | **12**（未变） | `analytics.json` + `catalog.json` + 10 个 `.sql` |
| T1 / T2 | 0 / 0（未变） | analytics.x6 不产 T1/T2 |

> **差异来源已全部归因**：+21 恰为本批新增的 `neg.*` 用例数（`grep -c 'id: neg\.'` = 21）。
> ⚠️ **基线 88 的取证在干净 worktree 完成**：本批开工时主树被**并行 agent（r25-migidx）未提交的 `internal/lower/fields.go`（+14 行，新增关键词搜索索引）**染红——该改动使其 v2 golden 漂移，`positive.backend_projection` 先于扩展分支失败（`runner.go:180` 在扩展分支之前）。为取得**不受他人未提交改动污染**的基线，本批用 `git worktree add /tmp/sc-negbase HEAD` 取干净 HEAD 测量：
> ```
> $ git worktree add --detach /tmp/sc-negbase HEAD      # 干净 HEAD
> $ cd /tmp/sc-negbase && .../regress.sh build          # -> /tmp/scc-regress/sc-negbase-501/scc
> $ /tmp/scc-regress/sc-negbase-501/scc conformance --level all --extension analytics.x6 | tail -3
>   T0 compiler: 88 passed, 0 skipped
> ```
> r25-migidx 随后重生成 v2 golden，主树亦恢复绿，主树复测同为 **109**，两处一致。

---

## 3. 关键命令与输出（内嵌，非路径）

### 3.1 基线与落地后（干净 worktree）

```console
$ BIN=/tmp/scc-regress/sc-negbase-501/scc
$ $BIN conformance --level all --extension analytics.x6 | tail -3
  T0 compiler: 88 passed, 0 skipped          # 批前基线
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped

# 落地 21 条 neg.* 之后：
$ $BIN conformance --level all --extension analytics.x6 | tail -3
  T0 compiler: 109 passed, 0 skipped          # 88 + 21
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped

$ $BIN conformance --level all --extension analytics.x6 | /usr/bin/grep 'neg\.' | sort
  ✓ analytics.x6.negative_patch.neg.pres-001-app-mismatch
  ✓ analytics.x6.negative_patch.neg.pres-033-bad-name
  ✓ analytics.x6.negative_patch.neg.pres-034-unknown-entity
  ✓ analytics.x6.negative_patch.neg.pres-035-unknown-field
  ✓ analytics.x6.negative_patch.neg.pres-036-bad-agg
  ✓ analytics.x6.negative_patch.neg.pres-037-bad-filter
  ✓ analytics.x6.negative_patch.neg.pres-038-window-all-offset
  ✓ analytics.x6.negative_patch.neg.pres-039-bad-date-field
  ✓ analytics.x6.negative_patch.neg.pres-041-empty-queries
  ✓ analytics.x6.negative_patch.neg.pres-042-bad-via
  ✓ analytics.x6.negative_patch.neg.pres-044-bad-bucket
  ✓ analytics.x6.negative_patch.neg.pres-045-bucket-no-window
  ✓ analytics.x6.negative_patch.neg.pres-046-compare-bucket
  ✓ analytics.x6.negative_patch.neg.pres-046-two-dimensions
  ✓ analytics.x6.negative_patch.neg.pres-046-year-ago-day
  ✓ analytics.x6.negative_patch.neg.pres-047-via-chain-too-deep
  ✓ analytics.x6.negative_patch.neg.pres-061-bad-correlate
  ✓ analytics.x6.negative_patch.neg.pres-065-link-inherit
  ✓ analytics.x6.negative_patch.neg.pres-065-not-link
  ✓ analytics.x6.negative_patch.neg.scm-002-unknown-key
  ✓ analytics.x6.negative_patch.neg.scm-004-bad-version
```

主树（r25-migidx 重生成 golden 后）：

```console
$ /tmp/scc-regress/integrate-sc-mini-501/scc conformance --level all --extension analytics.x6 | grep 'T0 compiler'
  T0 compiler: 109 passed, 0 skipped
$ diff -q conformance/extensions/analytics.x6/manifest.yaml /tmp/sc-negbase/.../manifest.yaml   # 主树与 worktree 逐字节一致
```

### 3.2 红对照（纪律#7：「塞进去会变红」）与「不触发」取证

把用例 `expect_codes` 改成哨兵 `ZZZ-000`，runner 便会打印**实际**触发的码——这既证明断言会咬，也直接给出「实际触发的码」。探针脚本 `/tmp/probe.py`（21 条逐条）输出：

```console
neg.pres-001-app-mismatch       PRES-001
neg.pres-033-bad-name           PRES-033
neg.pres-039-bad-date-field     PRES-039
neg.pres-041-empty-queries      PRES-041
neg.pres-044-bad-bucket         PRES-044, PRES-044
neg.pres-045-bucket-no-window   PRES-045, PRES-044
neg.scm-002-unknown-key         PROC-004
neg.scm-004-bad-version         PROC-001
neg.pres-034-unknown-entity     PRES-034
neg.pres-035-unknown-field      PRES-035
neg.pres-036-bad-agg            PRES-036
neg.pres-037-bad-filter         PRES-037
neg.pres-038-window-all-offset  PRES-038
neg.pres-042-bad-via            PRES-042
neg.pres-046-compare-bucket     PRES-044, PRES-046
neg.pres-046-two-dimensions     PRES-046
neg.pres-046-year-ago-day       PRES-046
neg.pres-047-via-chain-too-deep PRES-047
neg.pres-061-bad-correlate      PRES-061
neg.pres-065-link-inherit       PRES-065
neg.pres-065-not-link           PRES-065
```

单条红对照的原始输出（决定性一条）：

```console
$ # 把 neg.pres-045 的期望码改成 PRES-041（错的）
$ $BIN conformance --level all --extension analytics.x6 | tail -1
conformance failed: CONF-001 analytics.x6.negative_patch.neg.pres-045-bucket-no-window: case neg.pres-045-bucket-no-window expected diagnostic PRES-041, got [PRES-045, PRES-044]
```

**3 条 K 的探针**（`/tmp/probe2.py`，同样以哨兵问「实际码是什么」）：

```console
=== pres-040-bad-order（order: not_an_order） ===
conformance failed: ... case probe.pres-040-bad-order expected diagnostic ZZZ-000, got [no diagnostics]
=== pres-wire-001-sensitive（measure.filter field: remark） ===
conformance failed: ... authorization refused 1 field(s) but raised no diagnostic: Visit.remark [sensitive]
=== pres-wire-001-write-only（measure.filter field: internal_token） ===
conformance failed: ... authorization refused 1 field(s) but raised no diagnostic: Visit.internal_token [write_only]
```

⇒ pres-040 的 spec **编译成功**（`[no diagnostics]`，`order` 无校验）；两条 `PRES-WIRE-001` 被拒但只是结构化 `Rejection`，**不抛任何诊断码**。

**否定结论的双手段复验**（纪律#6：没采到 ≠ 不存在）：

```console
# 手段1：全仓 rg（排除 _test.go）
$ ~/.local/bin/rg -n 'WIRE-014|PRES-040' --glob '*.go' . | grep -v _test.go
./internal/diagnostic/codes.go:275: {Code: "PRES-040", ... Status: StatusReserved},
./internal/diagnostic/codes.go:291: // WIRE-014: ...（注释）
./internal/diagnostic/codes.go:304: {Code: "WIRE-014", ... Status: StatusReserved},
# 手段2：码表状态字段
$ /usr/bin/grep -nE '"WIRE-014"|"PRES-040"' internal/diagnostic/codes.go
275: {Code: "PRES-040", ... Status: StatusReserved},
304: {Code: "WIRE-014", ..., Status: StatusReserved},
```

两条独立手段一致：`PRES-040`、`WIRE-014` 均**只在码表登记**、状态 `StatusReserved`、**全仓无发出点**；且与 3.2 的运行期探针（`[no diagnostics]` / `refused … raised no diagnostic`）互证。

```console
# 适配证据（/tmp/probe3.py）：证明「原违例确已不可触发」
=== probe.illegal-id（id: VisitsByState，sc-mini pres-033 的原违例） ===
... got [no diagnostics]        # 父项目不校验查询 id 合法性
=== probe.median-agg（agg: median，sc-mini pres-036 的原违例） ===
... got [no diagnostics]        # median 已进 reporting agg 闭集，合法
```

---

## 4. 适配说明（3 处 N①：同码，但违例换成可触发臂）

源违例在本仓编译器下**不可原样表达**，用例改用**同一父项目码**的另一可触发违例；每条都在用例 `description` 里写明了。

| 源文件 | 源违例 | 本仓为何不可触发 | 采用的替身违例 |
|---|---|---|---|
| `pres-033-bad-name` | 查询 id **合法性**（`VisitsByState`） | `internal/analytics/validate.go` 只查 id **重复**，无正则（probe 实证 `[no diagnostics]`）。S2a 给 PRES-033 的语义是「**非法或重复**」，仅重复臂可触发 | `/queries/1/id` 与 `/queries/0` 撞名 |
| `pres-036-bad-agg` | `agg: median` | `median` 已进 reporting agg 闭集（RFC-0018），现为**合法值**（probe 实证 `[no diagnostics]`） | `agg: median_distinct`（仍在闭集外） |
| `pres-039-bad-date-field` | `date_field: content`（已声明的非时间字段） | 本仓**不可声明任何 date/datetime 字段**（`internal/bir/validate.go:14` 的 `allowedFieldTypes` 无 date/datetime，与 S7a-1 底样注释同因） | `date_field: amount`（已声明的 integer，同「锚点非时间」诊断） |

另两处**非码级但需说明**：
- `pres-061-bad-correlate`：源用 `Deal` 实体，本仓不声明 `Deal`；保留 PRES-061 诊断，改用已声明的 `Visit`↔`Visit` 关联对。
- `pres-046-compare-bucket` / `pres-045-bucket-no-window` / `pres-044-bad-bucket`：因无可声明时间字段，bucket 落在非时间字段上会**共生 PRES-044**（§3.2 实测）。用例断言的是自己的码，共生码不影响。

---

## 5. 未完成 / 不确定项（如实登记）

1. **K 三条未接线，属「不触发/待裁」**，非本批可解：
   - `PRES-040`（`analysis order key / limit`）：码已 `StatusReserved`，本仓**无 raiser**。要接活需先在 `internal/analytics` 落地 order/limit 校验——**属 `internal/**`，本批禁区**。
   - `PRES-WIRE-001 → WIRE-014`（2 条）：`WIRE-014` 已登记但 `StatusReserved`，S7a-1 把授权拒绝做成结构化 `Rejection`（`CompileResult.Failed`）而非诊断码。`codes.go:297-303` 明写「S7a-2 把它翻 Active」——**是 owner 裁决的语义变更，本轮任务书明确「不派」**。
2. **`analytics.x6` 单扩展之外未测**：本批只跑单扩展；**未做六/七扩展聚合**（本批不需要，且聚合会引入 targets.x6 的 npm/typecheck 环境噪声）。
3. **基线取材于 worktree**：主树开工时被他人未提交改动染红（§2）。主树恢复后复测一致（109），但**批前 88 是在 worktree 测的**，两次不是同一棵工作树——非同一挂载点的两次测量，已如实标注。
4. **`neg.*` 与 S7a-1 `an.*` 有 13 个同码**：本批是**逐源文件 1:1 迁移**，故与既有 `an.*` 在若干码上重叠。这不是重复登记缺陷——本 manifest 的既有风格本就是「一码多例」（S7a-1 的 `an.036`/`an.038`/`an.046` 各已有 4 条同码用例）。⛔ 未改动、未删除任何既有 `an.*`（S7a-2a 已验证「26 条一条不少」，本批 `git diff` 只**增行**）。

---

## 6. 关于「`negative/` 目录」——形态纠偏记录（lead 已采纳）

> **本条为 lead 明确要求的「纠偏必须留在仓库里」记录**：下一轮不得重复传播同一错误。

**lead prompt 原话**：「负例目标目录 `conformance/extensions/analytics.x6/negative/`（**新建**）+ manifest 接线」。

**agent 核查后证明该形态无消费点**，改按仓库唯一范式（manifest 内联 `negative_patch`）落地。复核用的**两条命令与输出**（lead 独立复验亦采用同两条）：

```console
$ ls -d conformance/extensions/*/negative
conformance/extensions/presentation.x6/negative

$ sed -n '132,135p' internal/conformance/negativepatch.go
type extensionManifest struct {
	Extension string         `yaml:"extension"`
	Tests     []manifestTest `yaml:"tests"`
}
```

- 命令1：全仓 `extensions/*/negative` 目录**只有 `presentation.x6`** —— 唯一读它的 `internal/conformance/runner.go:886` 是 presentation 专用**硬编码切片**，非 manifest 驱动。
- 命令2：`extensionManifest` **只有两个键**，**无目录机制**；`testTypeNegative`（negativepatch.go:26）全仓**无使用**。
- 佐证：逐扩展统计内联 `type: negative_patch`（本次落地后）——analytics **47**（26 `an.*` + 21 `neg.*`）· reporting 27 · actions 20 · service 16 · wire 1 · presentation 2。

⇒ 建该目录＝**没有 runner 读的死注册目录**，正是 `runner.go:855` 注释警告的反模式（「一个看起来像 live registration 但实际上没人读的条目」）。**故 ⛔ 未建该目录**，24 条负例全部落为内联 `negative_patch`。

**错误根源（记为纪律）**：PROGRESS §24.1 把「`analytics.x6/` 下无 `negative/` 目录」当作**该工作未做的证据**（诊断依据），lead 在派发 prompt 里把它误读成了**目标形态**。「用来证明缺口存在的证据」与「修复后的目标形态」是两种东西，**不可互相转写** —— 正确判据是「24 个 acceptance 负例未迁移」。lead 已在 `7b577e6`（§24.2/§25.4/§25.6）就地修正。

---

## 7. 落地清单（改动文件）

| 文件 | 性质 | 说明 |
|---|---|---|
| `conformance/extensions/analytics.x6/manifest.yaml` | **改**（+292 行，纯新增） | 新增 21 条 `neg.<sc-mini stem>` `negative_patch` 用例 + 段首说明 |
| `docs/planning/integrate-sc-mini/reports/R25-analytics-negative.md` | 新增 | 本报告 |

**未改**（遵守文件域）：`internal/**`、`cmd/**`、`templates/**`、既有 `conformance/extensions/analytics.x6/input/**` 与 `expected/**`、`PROGRESS.md`。
**未执行**：`git add` / `git commit` / `--amend`（按纪律第 10 条）。

---

## 8. 复现命令（新会话自包含）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
BIN=/tmp/scc-regress/integrate-sc-mini-501/scc     # 或 regress.sh build 产出

# 单跑 T0（口径三要素：analytics.x6 单扩展 · 单跑 · 带 --level all）
"$BIN" conformance --level all --extension analytics.x6 | grep 'T0 compiler'   # => 109 passed

# 逐条看 neg.* 是否绿
"$BIN" conformance --level all --extension analytics.x6 | grep 'neg\.' | sort

# 逐条实际码探针（把 expect_codes 换哨兵，读 got [...]）
python3 /tmp/probe.py        # 21 条 -> 实际码（见 §3.2）
python3 /tmp/probe2.py       # 3 条 K -> 不触发证据（见 §3.2）
python3 /tmp/probe3.py       # 2 条适配证据（非法 id / median 合法）

# 干净 HEAD 基线（若主树被他人未提交改动染红时）
git worktree add --detach /tmp/sc-negbase HEAD
cd /tmp/sc-negbase && ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
/tmp/scc-regress/sc-negbase-501/scc conformance --level all --extension analytics.x6 | grep 'T0 compiler'
```

> `/tmp/probe*.py` 是本批的探针脚本（text 级改 manifest，非产物）；其输出已全文内嵌于 §3，故不依赖 `/tmp` 留存。
