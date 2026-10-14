# R53 — `cmd/agui-emit` 补齐第 5 条 fail-closed 规则（非孪生却带合法 `compare_of`）

- **批次**：`r53-emitter-rule5`（owner 裁「补」：R52 消费端只落了 4 条规则，缺规则⑤）
- **锚点**：worktree `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`，**`HEAD = 81bc088`**
- **证据强度**：`[committed]` = committed 文件逐字；`[实跑]` = 亲跑命令输出；`[静态阅读]` = 亲读代码未执行
- **检索纪律**：命中用 Grep 工具或 `/usr/bin/grep -E`；⛔ 未用 toybox shim 的 `\|`/`\d`/`-P`

---

## 0. 一句话结论

`cmd/agui-emit` 的 `comparePairs` 此前只有 4 条 fail-closed 规则（`main.go:92-95` 注释与 `:108-133` 实现），**缺产出端 `internal/analytics.ValidateTwinLinks` 的规则⑤**（`twin_links.go:75-79`）。
后果：一个「`generated=false` 却带**合法** `compare_of`」的契约会通过全部结构检查，被静默当作非孪生跳过（既不报错、也不标注），即 `PROGRESS.md §72.4 #2` 登记的静默不标注口子。
本次补上该规则（`main.go:119-128`），语义与措辞与产出端逐字对齐，并留常驻自证 + 承重突变 + 语料逐字节核验。

---

## 1. 落地形态（改了 `cmd/agui-emit/main.go` 一处）

**规则⑤实现**（`main.go:119-128`，在既有 `if !q.Generated { continue }` 处改为 fail-closed）：

```go
// A compare_of belongs to a twin alone: a query that is not generated
// yet carries one is malformed (rule 5, ...). Fail closed instead of emitting a
// stream that would silently drop the marker.
if !q.Generated {
    if q.CompareOf != "" {
        return nil, nil, fmt.Errorf("query %q carries compare_of %q but is not a generated twin", q.ID, q.CompareOf)
    }
    continue
}
```

- 位置对齐产出端：产出端规则次序为 ①→②→③→④→**⑤**→(rule4 的 twinOf)（`twin_links.go:57-85`）；
  本端 ①→②/③→**⑤**→rule4，⑤ 落在 `!q.Generated` 分支内，与产出端「`!Generated` 即报」同点。
- 复用既有体例：`return nil, nil, fmt.Errorf(...)` + 「query %q ...」措辞，与 `main.go:109/113/116/130` 完全同型。
- **措辞逐字取自产出端** `twin_links.go:77`：`"query %q carries compare_of %q but is not a generated twin"`。
- 文档注释仅追加一行 `//  5. a non-twin carrying a compare_of.`（`main.go:96`）。
- ⛔ **未新增任何 `PRES-*` 诊断码**（emitter 层无诊断码，`internal/diagnostic/**` 未动）。
- ⛔ **未改 `analytics.schema.json`**（R52 已裁本批不扩张 schema；`compare_of` 键早已在 `:69` 声明）。

R52 的 4 条只覆盖「孪生侧缺键 / 键悬空 / 自指 / 两孪生同主」；规则⑤覆盖「非孪生侧带键」——正是
`ValidateTwinLinks` 有而 `comparePairs` 没有的那一条 `[committed]`。

---

## 2. 常驻自证（`internal/conformance/agui_e2e_test.go`）

按既有 `TestAguiE2EGateGoesRedOnRoleMutation` / `...MissingBound` / `...CompareOfMutation` 的体例，新增第 4 条自证：

| 新增物 | 行号 | 作用 |
|---|---|---|
| `TestAguiE2EGateGoesRedOnNonTwinCompareOf` | `agui_e2e_test.go:763` | 构造「非孪生 + 合法 `compare_of`」契约，断言 emitter **拒绝** |
| `mutateNonTwinCompareOf` | `agui_e2e_test.go:989` | 取一个 `generated!=true` 的 query，给它挂一个**真实存在**的 query id（避开自指/悬空），返回 (manifest, victim, target) |
| `runAguiEmitRaw` | `agui_e2e_test.go:193` | `runAguiEmit` 的「不致命」版本，返回 (stdout, stderr, err)；`runAguiEmit:181` 改为委派它（签名/行为不变） |

自证断言三件事 `[实跑]`：
1. **合法语料仍被接受**：先跑未突变 manifest，`len(events) != 0`（防止规则过宽误伤 corpus）。
2. **非法契约被拒绝**：突变契约下 `err != nil`（exit≠0）。
3. **fail-closed 零事件**：`len(stdout) == 0`；且 stderr **命名** `victim` 与 `target` 两个 id。

突变定位实测为 `victim="visits_by_status"`, `target="scoped_total"`（`[实跑]`，见 §3 输出），
即一个**真实存在但非孪生**的 query 被挂上指向另一真实 query 的 `compare_of`——恰好只违反规则⑤。

---

## 3. 承重证明（语义突变，非删变量）

**突变**：把新检查的内层条件改成**恒假但可编译**：`if q.CompareOf != ""` → `if false && q.CompareOf != ""`
（保留 `return`，模拟「规则失效 ⇒ 恢复静默不标注」的旧行为）。`[实跑]`：

```
$ regress.sh test -r TestAguiE2EGateGoesRedOnNonTwinCompareOf
  FAIL  --- FAIL: TestAguiE2EGateGoesRedOnNonTwinCompareOf
    agui_e2e_test.go:775: emitter accepted compare_of on non-twin "visits_by_status" (naming "scoped_total") — rule 5 is not enforced
```

⇒ 规则失效时，**新增自证变红**，报错正是「emitter 接受了非孪生带 compare_of」＝恢复静默不标注。
这是承重证明（**不是**「删变量导致构建失败」那种伪证）。

**复原核验**：改回后 `shasum -a 256 cmd/agui-emit/main.go`：
```
突变前/复原后：9428be70c00fe9846087d6a1b13b464c57e91a8fff9b2f493486b2907690a64f
```
⇒ sha256 逐位复原。复原后重跑 `regress.sh test ./internal/conformance ./cmd/agui-emit` ⇒ **两个包均 PASS** `[实跑]`。

---

## 4. 既有语料逐字节不变

**手段一（independent，手动跑 emitter）** `[实跑]`：
```
$ go build -o /tmp/agui-emit-check ./cmd/agui-emit
$ /tmp/agui-emit-check -contract conformance/extensions/analytics.x6/expected/analytics.json \
      -results internal/conformance/testdata/agui-e2e/results.json > /tmp/agui-events-live.ndjson
exit=0
52a4c558c553a64120670cf9fdf5a94134d791240b031348c8c389ec669aaa0a  /tmp/agui-events-live.ndjson
52a4c558c553a64120670cf9fdf5a94134d791240b031348c8c389ec669aaa0a  internal/conformance/testdata/agui-e2e/events_all.ndjson
diff ⇒ BYTE_IDENTICAL
```
两个 sha256 相同 + `diff` 空 ⇒ emitter 输出与 committed golden **逐字节相同**。

**手段二（gate 内）** `[实跑]`：`TestAguiE2EFullStreamPassesConsumerAssertions` 内 `assertGolden(..., "events_all.ndjson", got)` 执行 `bytes.Equal(want, got)`，该包测试 PASS；且 `git status --short -- internal/conformance/testdata/` **为空**（golden 未被写）。

**归因**：合法 corpus 无「非孪生带 compare_of」，规则⑤不可能触发 ⇒ 输出不变，符合预期。

---

## 5. 验证记录（均经 `regress.sh`，单独跑）

| 命令 | 结果 | 归因 |
|---|---|---|
| `regress.sh test ./internal/conformance ./cmd/agui-emit` | **PASS / PASS** | 我的改动 |
| `regress.sh test -r TestAguiE2EGateGoesRedOnNonTwinCompareOf`（突变态） | **FAIL**（预期红） | 承重证明 |
| `regress.sh conformance presentation.x6 analytics.x6` | **PASS** | 基线，计数未变 |

- 基线 `presentation.x6` + `analytics.x6` conformance **PASS**；corpus 基数（`agui_e2e_test.go:588` 的 `len(doc.Queries)!=17`）**未变**。
- ⛔ 未跑全量 `go test ./...`（低本钱纪律，只做定点取证）。⚠️ 同 worktree 另有 agent 在改 `internal/compile/v2_ir_test.go`、`internal/render/v2/*_test.go`（派发时已知，文件不重叠）；我的 `regress.sh test ./internal/conformance` **未出现**无法归因的红。

---

## 6. 改动清单与一句话归因（未 commit，留工作区）

```
 M cmd/agui-emit/main.go                     # 补规则⑤（:96 注释 + :119-128 检查），复用既有措辞体例
 M internal/conformance/agui_e2e_test.go     # +TestAguiE2EGateGoesRedOnNonTwinCompareOf(:763) +mutateNonTwinCompareOf(:989) +runAguiEmitRaw(:193，runAguiEmit 委派)
?? docs/planning/integrate-sc-mini/reports/R53-emitter-rule5.md   # 本报告
```
（`git status` 中的 `.workbuddy/memory/2026-10-14.md`、`internal/compile/v2_ir_test.go`、`internal/conformance/targetlayer.go`、`?? .workbuddy/skills/scc-lowcost-regress.zip` **均非本次改动**，属他人/在途。）

⚠️ `internal/conformance/testdata/**` **未动**（无需重生成，§4 已证逐字节不变）；`internal/analytics/**`、`internal/diagnostic/**`、`cmd/agui-emit/analytics.schema.json` **均未动**（已 `git status` 复核为空）。

---

## 7. 风险 / 残留

- **判据核对**：我加的是「非孪生（`Generated=false`）且 `compare_of` 非空 ⇒ 报错」；产出端规则⑤是同一属性
  （`twin_links.go:75-79`）。**判别轴** = 是否 `Generated`，两条一致——不是「闸门绿了」而是「断言属性对齐」。
- **结论强度**：承接 §4，只能说「committed 全量语料 + scalar golden 逐字节不变」，**不能**外推到未跑语料。
- **未覆盖**：`PRES-069` 产出端诊断（R52 已落，本次只读未改）；`kind` 语义（本仓契约无该键，R52 §3.2 已记）。
