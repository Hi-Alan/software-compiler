# own-merge — ownership 决策字段在 pattern merge 环节被丢弃

分支 `integrate/sc-mini`，基线 `a48c1f5`。

## 结论一句话

merge 确实丢了 `RequiredOwner` / `OwnershipTarget`；接通后 **v2 golden 按预期变化（判据 2/3/4/5/7 通过）**，但 **判据 6 不通过**：`conformance/level-2/quote-to-cash/expected/capability.ir.yaml` 也持有 ownership，其 golden 会漂移。**该文件不在我的写入边界内，我未 regen 落盘**，`internal/compile` 目前因它红。详见「未完成项」。

---

## 判据逐条

### 1. merge 搬运两字段 + 冲突检测 — ✅ 通过

`internal/pattern/merge.go:215-240`（新增块在 `:216-240`，紧接既有 `OwnershipActions` 的 `appendUnique` 之后）。

搬运**在 `if src.Permissions.OwnershipField != ""` 块之内**（块起于 `:209`，`OwnershipActions` 同块 `:215`），符合「不得让 rbac-only policy 借用默认决策值」的要求。注释 `:216-225` 写明了这一约束及其理由。

冲突检测沿用既有 `m.conflict(origin, key, current, incoming, currentOwner)` 形状，**诊断码 `PAT-CONFLICT-001`**（`merge.go:539-545`）：

- `merge.go:228-231` — `permissions.ownership_target`（User vs Group）
- `merge.go:232-235` — `permissions.required_owner`（true vs false）

「已落定」哨兵用 `dst.OwnershipTarget != ""`，**不是** `RequiredOwner` 的 bool 零值 —— 理由见下节。

### 2. pending 自动消失 — ✅ 通过

`internal/lower/lower.go:325-332`：原 `:334-336` 的 `if perm := ec.Permissions; perm != nil && perm.OwnershipField != "" { l.pend["ownership:required-owner-decision"] = true }` **已删除**（连同描述该缺口的整段注释，替换为说明「已交付、非 pending」的注释）。

注意：pending 不是「因 lowering 条件变真而自动消失」的——`lower.go` 里那个 pending 与 `OwnershipTarget` 无关（它只看 `OwnershipField != ""`），所以 merge 修好后它**仍会照旧触发**。因此删除它不是可选项，留着就是谎报状态。真正的下游条件在 `internal/lower/endpoint.go:354`（`if in.OwnershipTarget != ""`），merge 修好后它才为真。

实证：6 份 v2 golden 的 pending 列表各少一行（判据 4 的 diff 归因）。

### 3. 测试断言翻转 — ✅ 通过

`internal/compile/v2_authz_test.go:137-155`。翻转后的断言：

- `:147-149` — `RequiredOwner == nil` 即 Fatal（决策必须到达 IR）
- `:150-152` — `*RequiredOwner` 为真即 Error（要的是声明的 `false`）
- `:153-155` — `OwnershipTarget != "Group"` 即 Error
- `:156-158` — pending **不得**再含 `ownership:required-owner-decision`

声明值来源已核对 `:170-172` 的 mutate：`required_owner: false` / `target: Group`。测试同时用「值不等于默认值」来防「决策被默认值替换」这一退化，而不只是「非空」。

### 4. regen 6 份 v2 golden + 逐行归因 — ✅ 通过

`git diff -U0 -- internal/compile/testdata/v2ir/` 的**全部**增删行（无第四类差异）：

| 文件 | 差异 |
|---|---|
| `led-erp-full/backend.ir.v2.yaml` | +10 行（5 对 `required_owner: true` / `ownership_target: User`，分布在 5 个 `permissions:` 段），-1 行 pending |
| `led-erp-full/frontend.ir.v2.yaml` | +4 行（2 对），-1 行 pending |
| `led-erp/backend.ir.v2.yaml` | +8 行（4 对），-1 行 pending |
| `led-erp/frontend.ir.v2.yaml` | +4 行（2 对），-1 行 pending |
| `quote-to-cash/backend.ir.v2.yaml` | +2 行（1 对），-1 行 pending |
| `quote-to-cash/frontend.ir.v2.yaml` | -1 行 pending（frontend 无 permissions 段，故无新增字段） |

差异**只有**两类：(a) `permissions:` 段内新增 `required_owner` / `ownership_target`；(b) pending 列表少一行。**无任何其他差异。**

值均为 `true` / `User`：这三份 fixture 的 ownership 声明未写 `required_owner`/`target`，走的是 pattern 默认（`internal/pattern/ownership.go:27-35`），所以 `true`/`User` 是**声明经默认值解析后的真实决策**，不是 merge 伪造的默认值——判据 1 的「不伪造」约束针对的是「未声明 ownership 的 policy 凭空取值」，此处已声明。

### 5. 反向证有牙 — ✅ 通过

在同一命令内临时把 `merge.go:226` 的条件改为 `if false && src.Permissions.OwnershipTarget != ""`（`trap ... EXIT` 保证恢复），跑 `test ./internal/pattern ./internal/compile`：

```
  FAIL  ./internal/pattern
--- FAIL: TestCapabilityMergeCarriesOwnershipDecision (0.00s)
    merge_ownership_test.go:50: merged ownership_target = "", want the declared Group
--- FAIL: TestCapabilityMergeRejectsConflictingOwnershipDecision/different_target
        merge_ownership_test.go:120: expected conflict for permissions.ownership_target, got <nil>
--- FAIL: TestCapabilityMergeRejectsConflictingOwnershipDecision/different_required_owner
        merge_ownership_test.go:120: expected conflict for permissions.required_owner, got <nil>
  FAIL  ./internal/compile
--- FAIL: TestV2OwnershipDenyGuardAndPolicy (0.00s)
    v2_authz_test.go:144: the declared required_owner decision must reach the IR, got nil
--- FAIL: TestV2IRGolden/led-erp (0.03s)
        v2_ir_test.go:69: v2 IR golden drifted for led-erp/backend.ir.v2.yaml
[RESTORED]
```

恢复后 `grep -c 'if src.Permissions.OwnershipTarget != ""' internal/pattern/merge.go` = 1，且最终态 `./internal/pattern` PASS、`./internal/lower` PASS。**证据已回迁入库**（merge 块与三个测试都在仓库里，非 /tmp 脚本）。

### 6. v1 golden 零漂移 — ❌ **不通过**（前提事实被推翻）

简报称「`conformance/level-1/quote-to-cash/input/business.ir.yaml` 无 ownership ⇒ 改 merge 不会动任何 v1 golden」。该前提对 level-1 成立，**对 level-2 不成立**：

- `conformance/level-2/quote-to-cash/input/business.ir.yaml:89` — `- name: ownership`（确实声明了）
- `conformance/level-2/quote-to-cash/expected/capability.ir.yaml:428-429` — golden 既有 `ownership_field: owner` / `ownership_actions:`
- 该 golden 是 **CapIR** 产品（`version: "0.2"`，含 `capability.*` 字段），不是 v1 IR；故 merge 的 CapIR 变更**必然**波及它。

`regen masterdetail` 捕获到的差异**恰好 2 行**，性质与 v2 golden 同类：

```
+++ b/conformance/level-2/quote-to-cash/expected/capability.ir.yaml
+        required_owner: true
+        ownership_target: User
```

即：**「原报告代价估计错误」这一结论只在 v1 IR golden 上成立，在 CapIR golden 上不成立。** 代价不是零，而是「1 份 CapIR golden 增 2 行」。

`git diff --stat -- testdata/ conformance/level-1/ conformance/level-2/` 的最终状态：`testdata/` 与 `conformance/level-1/` **空**；`conformance/level-2/` **也空**——但这是因为我把它 revert 了，不是它天然不漂。**空在这里是掩盖，不是证据。**

### 7. 冲突路径负例 — ✅ 通过

`internal/pattern/merge_ownership_test.go`（新增，gofmt clean）：

- `TestCapabilityMergeRejectsConflictingOwnershipDecision:96-127` — 表驱动两例：不同 target、不同 required_owner；断言 `PAT-CONFLICT-001` + 字段名 + 指名冲突方。
- `TestCapabilityMergeCarriesOwnershipDecision:39-53` — 一致决策必须原样落地（防「被默认值替换」的退化）。
- `TestCapabilityMergeDoesNotBorrowOwnershipDecision:55-77` — rbac-only policy 合并后**不得**获得任何决策；这是判据 1 约束的正面守卫。

---

## 冲突语义的选择与论证

**选定：严格 fail-closed，target 与 required_owner 均报 `PAT-CONFLICT-001`，不用 last-write-wins，也不用「任一 false 即 false」。**

论证：

1. **「任一 false 即 false」被显式否决**。该合并律常用于单调能力轴（如 `AuditLog.FieldLevel` 的 `if !dst.FieldLevel && src.FieldLevel`，`merge.go:241-243`）。但 `required_owner` 不是单调轴：它**不是**「能力越多越强」，而是**作者对归属约束的一个取值**。`false`（允许非属主写）并不比 `true`（强制属主）弱，它是一个不同的策略。把它当单调量 OR 掉，等于让任何一个声明 `false` 的 pattern 静默地废掉另一个声明 `true` 的 pattern 的约束——这是**伪造决策**，与本任务要修的「丢失决策」是同一类错误的镜像。
2. **last-write-wins 被否决**。它把矛盾转成顺序依赖：同一份 IR 里 pattern 顺序一变，产出的授权语义就静默改变。这类「改了顺序才复现」的 bug 极难归因。
3. **「已落定」必须用非零值哨兵**。`RequiredOwner` 是 bool，`false` 是合法作者决策，**不能**当「未设置」标志——否则声明 `false` 的 policy 会被后续任意 ownership pattern 当成「尚未表态」而覆盖。`OwnershipTarget` 是 string 且 ownership pattern **总是**填（`ownership.go:32-35` 默认 `"User"`），空串才能可靠地代表「未声明」。故冲突门用 `dst.OwnershipTarget != ""`（`merge.go:227`）。
4. **诊断信息的诚实性**。沿用既有形状后，`currentOwner` 位传的是能力族标签 `"ownership"`（与既有 `OwnershipField` 冲突 `merge.go:211-212` 一致），而**不是**首个 pattern 的名字。因此冲突文案是 `pattern "ownership"` vs `pattern "two"`。我在负例测试里如实断言现状（`merge_ownership_test.go:120-122`）而**没有**去改 `m.conflict` 的形状——改动那个形状会波及全部 18 处既有冲突诊断，超出本批范围。此处是已知的命名粗糙点，记录待后续统一。

---

## 未完成 / 未通过项

| 项 | 状态 | 原因 |
|---|---|---|
| **判据 6** | ❌ 未通过 | `conformance/level-2/quote-to-cash/expected/capability.ir.yaml` 确实漂移（+2 行）。简报的前提事实有误。**该文件在我的写入边界之外，故未 regen 落盘。** |
| `internal/compile` 全绿 | ❌ 当前红 | 唯一失败是 `TestMasterDetailLevel2Golden`（`internal/compile/masterdetail_test.go:53`），根因即上一行。`internal/pattern`、`internal/lower` 均 PASS。 |

### 需要 team-lead 裁决的一件事

`conformance/level-2/quote-to-cash/expected/capability.ir.yaml` 的这 2 行**应当被 regen 落盘**——它的输入 `input/business.ir.yaml:89` 声明了 ownership，golden 理应携带该决策，不带才是缺陷。修复方式一条命令：

```
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh regen masterdetail
git add conformance/level-2/quote-to-cash/expected/capability.ir.yaml
```

我没有做，原因是：① 简报把 `conformance/level-2/` 明确列入「零漂移」判据，且在「边界」一节声明 `⛔ 其他文件一律不动`；② 若由我落盘，会与正在跑同批的 agent 对该文件的归属产生冲突。**请指派或授权。**

### 过程中被回滚的越界写入

`regen masterdetail` 会连带写 `examples/quote-to-cash/ir/capability.ir.yaml`（同样 +2 行，不在我边界内）。我已 `git checkout -- examples/ conformance/` 回滚，并对照本批开始时的 `git status` 快照确认**未覆盖任何他人改动**。回滚后 `git status --short -- examples/ conformance/ testdata/` 为空。

---

## 附：改动文件清单

| 文件 | 性质 |
|---|---|
| `internal/pattern/merge.go` | 修改（+25 行，含冲突检测与规格注释） |
| `internal/lower/lower.go` | 修改（删除谎报 pending，替换为说明性注释） |
| `internal/compile/v2_authz_test.go` | 修改（断言翻转） |
| `internal/pattern/merge_ownership_test.go` | 新增（gofmt clean） |
| `internal/compile/testdata/v2ir/**`（6 份） | regen |

`internal/pattern/ownership.go` 在本批开始前**即已** gofmt 不干净（`gofmt -l` 在我改动前就列出它）；我未触碰该文件，也未对 `internal/pattern/` 目录做整体格式化。
