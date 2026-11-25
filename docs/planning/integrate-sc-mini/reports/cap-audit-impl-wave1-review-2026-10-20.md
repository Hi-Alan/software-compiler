# 能力审计实现波次 · lead 复核（2026-10-20）

> **对象**：owner 交来的 `capability-audit-wb-prompt-impl-1…5.txt`（波次 1）及其后续派生（HEAD `820a067`，`7887b08..HEAD` 共 71 个提交，派发到 impl-59）。
> **性质**：纯复核。本轮未改任何 Go / spec / RFC / registry / golden，只在 `docs/planning/integrate-sc-mini/reports/` 写本报告。
> **判据**：以仓库当前内容为准，不以任务单勾选或 closeout 自述为准。

## 1. 结论一句话

机械层面**已转绿**（全量 `go test ./... -count=1` 零失败），实现层面**波次 1 的 5 项只有 1 项存在方法性缺陷**；
但**完成度台账（reconciliation sidecar）显著高估**，且收口工作自己**新增了 3 处「同一条规则两份真值」**——
正是审计主题一点名要消灭的缺陷类别。

## 2. 波次 1 五项逐条判定

| 项 | 判据原句 | 复核结论 | 证据 |
|---|---|---|---|
| impl-1 `auth_trimmed` 并集 | spec/09 §4.5 两类并集 | **✅ 正确** | `spec/09-data-projection.md:191-196` 并集 MUST 与 `internal/projection/baseline.go:248-260` 逐句对得上；`runtimeAuthorizations`（`:192-213`）只收 Reachable，满足 `:196`「被裁字段 MUST NOT 出现在该列表中」 |
| impl-2 `PROC-003` | 优先 B：转 reserved + spec 一行 | **✅ 正确** | `internal/diagnostic/codes.go` 该码 `StatusReserved`；`spec/06-processing-and-diagnostics.md:191` 同行已标 reserved、`:195` 记 2026-10-19 波次 2 改判 |
| impl-3 重复 path-less 视图 | 复用 `PRES-001`、⛔ 不开新号 | **✅ 正确** | `internal/presentation/spec.go:75` 的 `add` 统一产 `PRES-001`/error，新分支未开新码；`spec_test.go` 负例锁定 |
| impl-4 PAT Active⇔raiser | **不把 message 文本通道算抛出点** | **⚠️ 不达标** | 见 §3 |
| impl-5 `not_run` 第四态 | runner 报告显式区分 | **✅ 落地** | `internal/conformance/runner.go:38-83`、`targetlayer.go`、`notrun_test.go`；残余（CLI 未打印）已在 closeout §4 自陈 |

**closeout 质量**：impl-5 报告 59 行（含验收命令、禁令核对、残余表）；**impl-1/2/3/4 各只有 4 行**，无验收命令、无残余、无禁令核对。
派发单要求的四段结构在 4/5 份交付里缺失。

## 3. 唯一的方法性缺陷：状态闸门检测不了它自己规定的违例

`pat_active_raiser_test.go`（impl-4 原物）已被 `80e47f0`/impl-9 折叠进
`internal/diagnostic/status_consumer_test.go`，9 个命名空间各有 Active→有抛出点 + Reserved→无抛出点双向测试。
**方向对，但判据仍是空的**：

- 共享扫描器 `scanCodeLiterals`（`codes_lockstep_test.go:119-172`）接受**任何** `*ast.BasicLit` 中的字符串字面量，
  过滤条件只有目录 `.git|node_modules|vendor` 与文件名 `codes_lockstep_test.go`。
- 因此 `fmt.Errorf("… (PAT-RPT-001)")` 的**格式串文本**与**其它包的 `_test.go`** 都算「抛出点」。
  这与 `CONF-INFRA-6` 已裁定的「码身份不得由消息文本反推」直接矛盾。

后果（复核实测，非推测）：约 **29 个 `PAT-*` + `KERN-012` 共 30 个 Active 码**今天只靠消息文本命中而通过闸门，
典型如 `internal/pattern/crud.go:46`、`internal/pattern/search.go:107`、`internal/lower/reporting.go:136`。
反向（Reserved 越权）目前零违例，闸门这一侧是真的。

最小修法：给站点记位置，只承认 `Code:`/`diagnostic.Diagnostic` 字段值、已知 raiser 的实参这类**代码位**，
并在 Active 方向排除 `*_test.go`。按实测会让上述 30 个码变红、其余 127 个保持绿。

## 4. 完成度台账高估（reconciliation sidecar）

`cap-audit-index-reconciliation-2026-10-19.md:80` 记「**blocking 31/31 全闭合，0 部分，0 open**」。逐条回读不符：

| 条目 | 台账 | 实测 | 证据 |
|---|---|---|---|
| `CONF-CAP-TARGET-VOCAB-3` 成员槽 | 已闭合 | **未闭合** | `spec/10-target-vocabulary.md:57-58`「规范 MUST NOT 强制全局字面量 `id`」 vs 同波新写的 `spec/11-presentation-authoring.md:131`「edit 路径 MUST 恰含一个 `:id` 段」；生成侧 `internal/pattern/crud.go:101`/`:137` 仍两套并存 |
| `CONF-INFRA-2` active 码零抛出 | 已闭合 | **部分** | 8 个码确已补上抛出点，但 `spec/06:128` 的 reserved 名单仍列 `PAT-RPT-WARN-001`/`PAT-SRCH-WARN-001`/`PAT-VAL-WARN-001`…，而 `codes.go:203/214/253` 已注册为 `StatusActive`；`status_consumer_test.go` 只核 Go 侧，spec 状态表**无闸门** |
| `GAP-CAP-TARGET-VOCAB-1` target 词汇 | 已闭合 | **部分→转成新 CONF** | `spec/10:20-21` 现以 MUST 要求 `skeleton`/`overlays`/`driver`，代码 `internal/target/target.go:506-511` 仍静默取默认、`:67-69` 无 driver 校验 |
| `GAP-KERN-TYPES-1` 字段级 unique | 已闭合 | **✅ 真闭合** | `spec/02-kernel.md:271` MUST ↔ `internal/lower/fields.go:79,221`、`internal/lower/endpoint.go:295`、`internal/render/v2/migration_index_test.go:14`（`b657fcd`） |
| `CONF-KERN-TYPES-2/-6`、`CONF-RPT-01`、`GAP-PRESENT-3`、`STALE-CAP-ACT-SVC-2` | 已闭合 | **✅ 站得住** | 码/Profile/spec 三处一致（`spec/level-2-profile.md:207`、`internal/expression/expression.go:93,144-158`、`spec/04-expressions.md:168`、`spec/11:122-133`、`spec/05:160,236`） |

两点定性：

1. **「补文档」被计入「闭合」**。`spec/02`/`spec/10`/`spec/11` 新写的 MUST 若代码尚未满足，按审计自己的四分类是**新增 blocking CONF**，不是 GAP 归零。
   这类至少 3 处，故 blocking 净减少数应低于 31。
2. **同一份审计的账实漂移在 planning 层复现**：`INDEX.md:162/176` 仍写「12 条 CONF blocking 要动手改代码 · 29 条待裁」，
   sidecar 写「31/31 全闭合」。两份真值，无闸门——与主题一的成因一模一样。

## 5. 我这一轮实际跑过什么

- `go test ./... -count=1` → **零失败**（HEAD `820a067`）。
- 同一命令在 `7887b08`+当时工作树曾出现 **7 个失败**：`internal/compile` 5 个（impl-1 改了 DP 半边、`internal/lower/fields.go:175` 的等值闸门随即反对）
  与 `internal/conformance` 2 个（median golden 未随模板重生成、`spec/03` 相对链接深度错）。
  **两组都已被后续提交正确收口**：`405ad7d fix(lower): readShape 校验与 spec/09 auth_trimmed 并集一致`、
  `f85f913 test(conformance): regen analytics median SQL without COALESCE`。
  这说明：波次 1 交付当时**只跑了 4 个窄包**，跨包一致性靠后面两个补丁才补上。
- `gofmt -l` 与 `go vet` 于改动包：干净。
- 临时 `git worktree`（`/tmp`，用毕已 `remove`）验证「同 5 个失败在干净 HEAD 不存在」，从而把根因归到 DP 改动而非既有状态。
- 全程未跑 `targets.x6`（本机 OOM，禁令）。

## 6. 建议下一步（三条，按性价比排序）

1. **修闸门判据**（§3 最小修法），让 30 个「只有消息文本」的 Active 码显形；随后逐码决定补结构化抛出或转 reserved。
   这条不做，后面每一批「补抛出点」都无法验收。
2. **给 `spec/06 §5.3` 状态表加闸门**（与 `codes.go` 对账），并把 reconciliation sidecar 的「闭合」定义改成
   「文档与代码同时满足」，重算 blocking 计数；同时把 `INDEX.md` §3.1/§9 与 sidecar 合并成一份账。
3. **裁决 `spec/10` vs `spec/11` 的成员槽冲突**（owner 级：逻辑槽名 vs 字面 `:id`），再回头改生成器；
   这是唯一会动产物的 blocking。
