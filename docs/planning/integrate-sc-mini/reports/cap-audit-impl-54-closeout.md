# 能力审计 · impl-54 closeout（analytics golden 与 CONF-RPT-02 执行核验）

- **日期**：2026-10-20
- **批次**：波次 8 / impl-54（M 面 — 生产力）
- **依据**：`reports/cap-audit-index-reconciliation-2026-10-19.md` `CONF-RPT-02`（状态「已闭合，golden 未 regen，执行核验仍应做」）；
  `spec/level-2-profile.md` `L2-RPT-003`；`templates/{laravel,laravel-cap,gin}/target.yaml` 的 `median`；
  `reports/cap-audit-impl-41-closeout.md` §7 与 `reports/cap-audit-impl-50-closeout.md` §3（同一处失败）
- **范围**：只 regen `conformance/extensions/analytics.x6/expected/**`。未改代码、未改 target、未开诊断号、
  未 regen 任何无关 suite、未 commit、未写 memory

## 1. 事实基线（regen 前）

```
$ go test ./internal/conformance/... -run Analytics -count=1
--- FAIL: TestAnalyticsArtifactRunnerPassesItsOwnGoldens (0.01s)
    analytics_artifact_test.go:55: … 3 artifact(s) differ from their golden
      analytics.projection.json:239
      sql/median_decision_days.mysql.sql:4
      sql/median_decision_days.sqlite.sql:4
```

三处差异是**同一个 token**：

```
golden:    SELECT COALESCE(AVG(_m._v), 0) AS _v FROM ( …
generated: SELECT AVG(_m._v) AS _v FROM ( …
```

即编译器（batch3 已改的三个 `target.yaml`）不再给 `median` 加 `COALESCE(...,0)`，
而 committed golden 仍是旧产物。`CONF-RPT-02` 记的「golden 未 regen」在 HEAD 上可复现，
与 impl-41 / impl-50 的描述一致。

## 2. 裁决对账：`median` 空集 ≠ 0

`spec/level-2-profile.md` `L2-RPT-003` 逐字：

> `sum`, `avg`, `min`, and `max` over an empty set MUST read 0; `median` over an empty set
> MUST read NULL/empty and MUST NOT be coalesced to 0.

因此当前模板形状才是规范真值：`sum/avg/min/max` 仍保留 `COALESCE(...,0)`（**不动**），
`median` 是整句查询且**不得**包裹 `COALESCE`。本批只把 golden 追到编译器实际输出，
没有反向要求编译器加回 `COALESCE`。

运行期实证（`sqlite3`，两张表建空后跑 golden 语句；`:from/:to` 取任意值）：

```
no-coalesce = NULL     ← 新 golden
old-coalesce = 0       ← 旧 golden
```

⇒ 「空集≠0」不仅在字节上成立，在执行结果上也成立。

## 3. Regen（只 analytics.x6）

```
$ S7A2_REGEN_SQL=1 /tmp/scc-regress/scc conformance --extension analytics.x6
  [regen] S7A2_REGEN_SQL: wrote 37 artifact(s) under conformance/extensions/analytics.x6/expected
```

`git diff --stat` 恰好 **3 文件 / 4 行**：

| 文件 | before → after（一句） |
|------|------------------------|
| `expected/sql/median_decision_days.mysql.sql` | `COALESCE(AVG(_m._v), 0)` → `AVG(_m._v)` |
| `expected/sql/median_decision_days.sqlite.sql` | `COALESCE(AVG(_m._v), 0)` → `AVG(_m._v)` |
| `expected/analytics.projection.json` | 两处 `median.query` 同步去 `COALESCE`（laravel 与 laravel-cap 词汇） |

其余 34 个 golden（manifest / catalog / slots / skill / 其他 SQL）逐字节未动；
`git status` 中 `conformance/extensions/` 下没有第四个被改文件。

## 4. 验收

```bash
$ go test ./internal/conformance/... -run Analytics -count=1
ok  github.com/Alan/SoftwareCompiler/internal/conformance

$ go test ./internal/conformance/... -count=1
ok  github.com/Alan/SoftwareCompiler/internal/conformance

$ go test ./... -count=1
exit=0（24 个包 ok，0 FAIL）

$ /tmp/scc-regress/scc conformance --extension analytics.x6   # 无 regen 开关
conformant: BM Spec 0.3.0-rc.1 Level 2
  checks: 135
  extension: analytics.x6
```

正对照仍是 `TestAnalyticsArtifactRunnerPassesItsOwnGoldens`（37 个产物逐个比较，
floor = 37）；变异证伪测试 `TestAnalyticsArtifactGoldenGoesRedOnAMutatedMeasure`
未改动、仍绿。

## 5. 残余（记录在案）

1. `analytics.projection.json` 同时含 `laravel` 与 `laravel-cap` 两套词汇；`gin` 的
   `median` 目前不在该 projection 产物里（artifact target 固定 `laravel`，
   `analytics_artifacts.go:58` 的既定选型）。本批按该选型 regen，未扩大 target 面。
2. 本批只做了 SQLite 的空集运行期实证；MySQL 侧未起容器复跑，字节一致性由同一模板
   与 golden 对比覆盖。
3. golden 只证明字节与规范一致；下游消费者（reporting 运行时）是否把 `NULL` 与 `0`
   区分对待，仍属 target/运行时验收面，未在本批范围。

## 6. 边界遵守

- 未改 `internal/**`、`templates/**`、`spec/**`、`patterns/**`。
- 未 regen 无关 suite；未手工编辑任何 golden（全部由 `S7A2_REGEN_SQL=1` 写出）。
- 未 commit、未写 memory。
