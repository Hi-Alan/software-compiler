# R49 — `cmd/agui-emit` 实机验证：孪生只认 `compare_of`、零 schema 扩张

- **批次**：`r49-agui-emit-compare-of`（只读验证批）
- **仓库/分支**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，`integrate/sc-mini`，`HEAD=45bf81d`
- **目标**：销掉决策台账 `D-26 重开条件 3`——「`cmd/agui-emit` 消费者**未实机验证**只认 `compare_of`」。用**实机判据**（实跑 + 反证突变）替代此前的 schema 文本论据。
- **唯一写入物**：本文件。其余一切只读（含 `cmd/agui-emit/**`，未做任何修改）。

---

## 1. 被验命题

`D-26 裁决①`（`DECISION-JOURNAL.md:923`）：**只发孪生（`generated` + `compare_of`），⛔ 不扩 schema**。判据（`:936-937`）：孪生带 `generated: true` + `compare_of: <主 id>`；主查询**不带** `compare_link`。重开条件 3（`:939`）：**若实测发现消费者只认 sc-mini 的 `compare_link` 形态（或宿主已依赖 `baseline_id`）⇒ 第①问重开**。

本次要证：消费者在**无 `compare_link`、无 schema 扩张**的情形下，对带 `generated`+`compare_of` 的孪生**正确处理**；且加入 `compare_link` **不改变**其行为（⇒ 重开条件 3 不触发）。

## 2. 输入契约（读 `cmd/agui-emit/main.go`）

消费者 `query` 结构（`main.go:35-47`）**只声明** `id / label / params / columns`；`columns` 只取 `name/role/agg/label`。`params` 经 `paramsPayload`（`:156-184`）投影为 `name/kind/layout/bound`，`bound` 经 `compactBound`（`:186-213`）保留 `anchor` 并**省略零偏移**。**`generated` / `compare_of` / 任何回指键在 `main.go` 中均未被读取**——`json.Unmarshal` 对未知键静默忽略。发射按 `queries` 数组顺序遍历（`emit :95`）。

schema（`analytics.schema.json`）`query.additionalProperties:false`，已**声明** `generated`（`:65-68`）与 `compare_of`（`:69-72`）两键；**未声明** `compare_link`。

## 3. 实跑（唯一判据）

构建（`regress.sh build` 只产 `scc`，故直接构建本消费者二进制，产物落在 `/tmp/scc-regress/r49/`，⛔ 未用仓库根陈旧 `./scc`）：

```
go build -o /tmp/scc-regress/r49/agui-emit ./cmd/agui-emit     # BUILD_OK
```

对 committed 契约 `conformance/extensions/analytics.x6/expected/analytics.json` + committed 结果 `internal/conformance/testdata/agui-e2e/results.json` 实跑，并与 committed golden `events_all.ndjson` 逐字节比对：

```
agui-emit -contract …/expected/analytics.json -results …/results.json > out_all.ndjson
diff out_all.ndjson internal/conformance/testdata/agui-e2e/events_all.ndjson   # 无差异
```

| 项 | 值 |
|---|---|
| exit | `0`（stderr 空） |
| 输出行数 | 57 = golden 57 |
| `sha256(out_all.ndjson)` | `5397a15e378da0bfa22a5e48943d9ed0b9e965f82a36d4c2b78f4079ffe563ed` |
| `sha256(events_all.ndjson)` | `5397a15e378da0bfa22a5e48943d9ed0b9e965f82a36d4c2b78f4079ffe563ed` |
| 结论 | **逐字节相同（DIFF_IDENTICAL）** |

**逐项回答：**

1. **只依赖 `generated`/`compare_of`？有没有用到别的键（schema 是否零扩张）？**
   消费者**根本不读**这两个键（`main.go` 的 `query` 无对应字段）。孪生之所以被正确处理，靠的是**结构信封**：`id`（作 `queryId`）+ `params`（进 `analytics.params`）+ `columns`（进 `analytics.columns`/`row`）。因此**不需要任何键层面的 schema 扩张**；`generated`/`compare_of` 是契约已声明的**纯元数据**，不参与发射映射。
2. **孪生是否被正确消费（`bound.months` 平移）？** 是。实跑输出的孪生 `analytics.params` 逐字：
   - `visits_vs_prev_prev` → `from.bound={anchor:"month",months:-2}`，`to.bound={anchor:"month",months:-1}`
   - `visits_year_ago_prev` → `from={anchor:"month",months:-12}`，`to={anchor:"month",months:-11}`
   - `deals_year_ago_prev` → `from={anchor:"year",years:-1}`，`to={anchor:"year"}`（`years:0` 被 `compactBound` 正确省略）
   三个孪生各发 `analytics.columns`+`analytics.row`+`analytics.params`，平移量与 `D-26 判据②`（主 `offset` + 步长）一致。
3. **崩溃/静默丢弃/误判？** 无。17 条查询全部成对发射；无 stderr；无 missing query（`:101` 未触发）。

**佐证（规范闸门）**：`go test -run 'TestAguiE2EFullStreamPassesConsumerAssertions|TestAguiE2ECompiledContractCarriesConsumerShape|TestAguiE2EResultsFixtureMatchesManifest' ./internal/conformance/` → `ok … 1.023s`。

## 4. 反证实验（受控突变，写在 `/tmp`，⛔ 未改仓库文件）

对契约的**拷贝**注入两种突变，各实跑并与 golden 逐字节比对：

| 实验 | 突变 | exit | 与 golden | 推论 |
|---|---|---|---|---|
| **A**（证伪重开条件 3） | 给**主查询** `visits_vs_prev` 注入 sc-mini 形态 `compare_link={kind:"previous",baseline_id:"visits_vs_prev_prev"}` | 0 | **相同（REVA_IDENTICAL_TO_GOLDEN）** | 消费者**不读** `compare_link`、**不依赖** `baseline_id`。加上 sc-mini 形态**不改变**任一事件 ⇒ 消费者**并非「只认 `compare_link`」** ⇒ **重开条件 3 不触发**。 |
| **B**（证「零键依赖」） | 从孪生 `visits_vs_prev_prev` **删去** `generated` 与 `compare_of` | 0 | **相同（REVB_IDENTICAL_TO_GOLDEN）** | 删掉两键后孪生仍被正确发射（`from.months=-2`/`to.months=-1` 原样保留）⇒ 正确性完全由结构信封承载，两键**非运行时必需**。 |

补充（schema 面）：`query.additionalProperties:false`，故把 `compare_link` 放进契约会**违反 schema**、须扩键才行；而当前 committed 形态（仅 `generated`+`compare_of`）不触发任何扩张——与 `D-26`「零 schema 扩张」逐字吻合。

## 5. 复原核对

- 未修改仓库内任何文件（突变仅作用于 `/tmp` 拷贝），故无需回滚。
- `shasum -a256 conformance/extensions/analytics.x6/expected/analytics.json` = `3f18f12920cfd4a877e10f5040cdabb796dbb6f13b3e72a1ea4139fbca450eba`（**与派发时给定期望值一致**）。
- `git status --porcelain …/analytics.json` 为空 ⇒ 该文件工作树干净、未被触碰。

## 6. 结论

- **命题成立（实机）**：committed 契约中主查询零回指、孪生仅带 `generated`+`compare_of`，消费者开箱正确消费（byte-identical golden）。加 `compare_link` 行为无变化 ⇒ 消费者不认 `compare_link`。
- **重开条件 3 不触发**：无「只认 `compare_link`」证据，无 `baseline_id` 依赖。
- **一处需在台账留痕的口径微调**（非缺陷）：严格说消费者**也不读** `compare_of`——孪生正确性由 id/params/columns 结构信封承载。故销 `D-26 重开条件 3` 的准确表述应为「消费者对**无 `compare_link`、零 schema 扩张**的形态处理正确」，而非「消费者读 `compare_of`」。这不影响裁决①的任何落地。
- **未完成项**：无。`cmd/agui-emit/**` 未发现缺陷（无静默丢弃/崩溃/误判）。

> 停止条件遵守：构建/实跑/反证均一次成功，无同因重试。
