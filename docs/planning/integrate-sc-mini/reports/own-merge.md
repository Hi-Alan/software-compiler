# own-merge — ownership 决策字段在 pattern merge 环节被丢弃

分支 `integrate/sc-mini`。本批提交 **`0511476`**（11 文件）。
**CapIR golden 的 +2 行漂移由 team-lead 在 `4168f76` 处理，不在本提交内。**

## 结论一句话

merge 确实丢了 `RequiredOwner` / `OwnershipTarget`；接通后 **7 条判据全部通过**。判据 6 的原始表述（「v1 golden 无一含 ownership」）经 lead 与我双向复证为**错**，已在下文改写。

---

## 判据逐条

### 1. merge 搬运两字段 + 冲突检测 — ✅

`internal/pattern/merge.go:216-240`。搬运**在 `if src.Permissions.OwnershipField != ""` 块之内**（块起于 `:209`，与 `OwnershipActions` 的 `appendUnique`（`:215`）同块），符合「不得让 rbac-only policy 借用默认决策值」。

冲突检测沿用既有 `m.conflict(origin, key, current, incoming, currentOwner)` 形状，**诊断码 `PAT-CONFLICT-001`**（`merge.go:539-545`）：

- `merge.go:228-231` — `permissions.ownership_target`（User vs Group）
- `merge.go:232-235` — `permissions.required_owner`（true vs false）

「已落定」哨兵用 `dst.OwnershipTarget != ""`（`:227`），**不用** `RequiredOwner` 的 bool 零值——理由见「冲突语义」节。

### 2. pending 消失 — ✅

`internal/lower/lower.go:325-332`：原 `:334-336` 的 `if perm := ec.Permissions; perm != nil && perm.OwnershipField != "" { l.pend["ownership:required-owner-decision"] = true }` **已删除**（连同描述该缺口的整段注释，替换为「已交付、非 pending」的说明）。

⚠️ **该 pending 不是「因 lowering 条件变真而自动消失」的**：它只看 `OwnershipField != ""`，与 `OwnershipTarget` 无关，所以 merge 修好后它**仍会照旧触发**。因此删除它不是可选项，保留即为谎报状态。真正的下游条件在 `internal/lower/endpoint.go:354`（`if in.OwnershipTarget != ""`），merge 修好后它才为真。

**实测输出**（`git show 0511476`，以 led-erp backend 为例）：

```
-    - ownership:required-owner-decision
```

6 份 v2 golden 各少这一行，无任何新增 pending 补偿行。

### 3. 测试断言翻转 — ✅

`internal/compile/v2_authz_test.go:137-155`：

| 行 | 断言 |
|---|---|
| `:147-149` | `RequiredOwner == nil` 即 Fatal（决策必须到达 IR） |
| `:150-152` | `*RequiredOwner` 为真即 Error（要的是声明的 `false`） |
| `:153-155` | `OwnershipTarget != "Group"` 即 Error |
| `:156-158` | pending **不得**再含 `ownership:required-owner-decision` |

声明值来源已核对 `:170-172` 的 mutate：`required_owner: false` / `target: Group`。断言刻意用「不等于默认值」而非仅「非空」，以防「决策被默认值替换」这一退化。

**实测输出**：

```
  PASS  -run TestV2OwnershipDenyGuardAndPolicy
```

### 4. regen 6 份 v2 golden + 逐行归因 — ✅

`git diff -U0 0511476^ 0511476 -- internal/compile/testdata/v2ir/` 的**全部**增删行：

| 文件 | 差异 |
|---|---|
| `led-erp-full/backend.ir.v2.yaml` | +10（5 对 `required_owner: true` / `ownership_target: User`），-1 pending |
| `led-erp-full/frontend.ir.v2.yaml` | +4（2 对），-1 pending |
| `led-erp/backend.ir.v2.yaml` | +8（4 对），-1 pending |
| `led-erp/frontend.ir.v2.yaml` | +4（2 对），-1 pending |
| `quote-to-cash/backend.ir.v2.yaml` | +2（1 对），-1 pending |
| `quote-to-cash/frontend.ir.v2.yaml` | -1 pending（frontend 无 `permissions:` 段，故无新增字段） |

差异**只有**两类：(a) `permissions:` 段内新增两字段；(b) pending 少一行。**无第三类差异。**

值均为 `true` / `User`：这三份 fixture 未显式写 `required_owner`/`target`，走 pattern 默认（`internal/pattern/ownership.go:27-35`），故 `true`/`User` 是**声明经默认值解析后的真实决策**，不是 merge 凭空发明的值。

### 5. 反向证有牙 — ✅（在干净基线上重做）

首轮反向证时 `internal/compile` 本已因判据 6 红，归因有歧义。lead 修好 golden 后我在**四包全绿**的基线上重做：临时把 `merge.go:226` 的条件改为 `if false && src.Permissions.OwnershipTarget != ""`（`trap ... EXIT` 保证恢复）。

**结果——3 个包转红，`internal/lower` 仍绿**（合理：lower 无决策断言，pending 已删）：

```
  FAIL  ./internal/compile
--- FAIL: TestMasterDetailLevel2Golden        masterdetail_test.go:53
--- FAIL: TestMasterDetailExamplesGolden      masterdetail_test.go:53
--- FAIL: TestV2OwnershipDenyGuardAndPolicy   v2_authz_test.go:144: the declared required_owner decision must reach the IR, got nil
--- FAIL: TestV2IRGolden                      v2_ir_test.go:69  (led-erp / quote-to-cash / led-erp-full 三个子例)
  PASS  ./internal/lower
  FAIL  ./internal/pattern
--- FAIL: TestCapabilityMergeCarriesOwnershipDecision        merge_ownership_test.go:50: merged ownership_target = "", want the declared Group
--- FAIL: TestCapabilityMergeRejectsConflictingOwnershipDecision/different_target
        merge_ownership_test.go:120: expected conflict for permissions.ownership_target, got <nil>
--- FAIL: TestCapabilityMergeRejectsConflictingOwnershipDecision/different_required_owner
        merge_ownership_test.go:120: expected conflict for permissions.required_owner, got <nil>
  FAIL  ./internal/conformance
--- FAIL: TestLevel2CumulativeSuite         runner_test.go:36: CONF-001 level2.expand: golden mismatch
--- FAIL: TestPresentationExtensionSuite    runner_test.go:73: CONF-001 level2.expand: golden mismatch
[RESTORED]
```

覆盖面比首轮更广：不仅 pattern 侧，**compile、conformance 两个下游包也被打红**——说明这条搬运同时被 CapIR golden、v2 IR golden 和 conformance 关集三处依赖，牙齿够硬。

恢复校验：`grep -c 'if false && src.Permissions' merge.go` = **0**，`grep -c 'if src.Permissions.OwnershipTarget != ""' merge.go` = **1**；恢复后四包全 PASS。**证据已回迁入库**（merge 块与三个测试都在仓库里，非 /tmp 脚本）。

### 6. v1 golden 零漂移 — ✅（**已按 lead 裁决改写表述**）

**原始表述有误。** lead 更正自己的派发前提：当时只核了 `conformance/level-1/`，漏了 `conformance/level-2/quote-to-cash/input` 与 `examples/quote-to-cash`。

**正确表述：不动的只有 v1 IR golden（backend/frontend）；动的是 CapIR golden（capability），后者每份 +2 行、零删除。**

实测依据（两份 CapIR golden 的输入都在第 89 行声明 ownership）：

- `conformance/level-2/quote-to-cash/input/business.ir.yaml:89` — `- name: ownership`
- `examples/quote-to-cash/ir/capability.ir.yaml`（同源输入）
- 漂移内容，紧跟既有 `ownership_field: owner` 之后：
  ```
  +        required_owner: true
  +        ownership_target: User
  ```
  即 pattern 的**默认值**，不是发明的值。

**这两份 golden 由 team-lead 在 `4168f76` regen 并提交，不在我的 `0511476` 内。** 我已回滚我自己误跑的越界写入（`regen masterdetail` 会连带写 `examples/`，边界外），并对照本批开始时的 `git status` 快照确认**未覆盖任何他人改动**。

我原报告未列出 `TestMasterDetailExamplesGolden`，失败面报小了——lead 复证并补正，此处一并记录。

### 7. 冲突路径负例 — ✅

`internal/pattern/merge_ownership_test.go`（新增，gofmt clean，已入库）：

| 行 | 测试 | 锁住什么 |
|---|---|---|
| `:92-127` | `TestCapabilityMergeRejectsConflictingOwnershipDecision` | 表驱动两例（不同 target / 不同 required_owner），断言 `PAT-CONFLICT-001` + 字段名 + 指名冲突方 |
| `:40-60` | `TestCapabilityMergeCarriesOwnershipDecision` | 一致决策必须原样落地（防「被默认值替换」的退化） |
| `:63-88` | `TestCapabilityMergeDoesNotBorrowOwnershipDecision` | rbac-only policy 合并后**不得**获得任何决策——判据 1 约束的正面守卫 |

判据 5 的反向证已实测这三个测试确实有牙（禁用搬运后全部转红）。

---

## 冲突语义的选择与论证

**选定：严格 fail-closed，target 与 required_owner 均报 `PAT-CONFLICT-001`；不用 last-write-wins，也不用「任一 false 即 false」。**

1. **否决「任一 false 即 false」**。该律常用于单调能力轴（如 `AuditLog.FieldLevel` 的 `if !dst.FieldLevel && src.FieldLevel`，`merge.go:241-243`）。但 `required_owner` **不是单调轴**，它是作者对归属约束的取值：`false`（允许非属主写）不比 `true`（强制属主）弱，是另一个策略。OR 掉等于让任一声明 `false` 的 pattern 静默废掉另一个声明 `true` 的 pattern 的约束——这是**伪造决策**，与本任务修的「丢失决策」是同一类错误的镜像。
2. **否决 last-write-wins**。它把矛盾转成顺序依赖：同一份 IR 里 pattern 顺序一变，授权语义静默改变。这类「改了顺序才复现」的 bug 极难归因。
3. **「已落定」必须用非零值哨兵**。`RequiredOwner` 是 bool，`false` 是合法作者决策，**不能**当「未设置」标志——否则声明 `false` 的 policy 会被后续 ownership pattern 当成「尚未表态」而覆盖。`OwnershipTarget` 是 string 且 ownership pattern **总是**填（`ownership.go:32-35` 默认 `"User"`），只有空串能可靠代表「未声明」。
4. **诊断信息的诚实性**。沿用既有形状后 `currentOwner` 位传的是能力族标签 `"ownership"`（与既有 `OwnershipField` 冲突 `merge.go:211-212` 一致），不是首个 pattern 的名。故文案为 `pattern "ownership"` vs `pattern "two"`。负例测试如实断言现状（`merge_ownership_test.go:120-122`），**未**改 `m.conflict` 形状——那会波及全部 18 处既有冲突诊断，超出本批范围。记录为待统一的命名粗糙点。

---

## 未完成项

**无。7 条判据全部完成。**

过程记录（均已闭环，非遗留）：
- 判据 6 的两份 CapIR golden 由 lead 在 `4168f76` 处理，非我提交。
- `targets.x6` 按 lead 指示本批不要求，未跑。
- 我误跑 `regen masterdetail` 产生的越界写入（`examples/`）已回滚并核验未覆盖他人改动。

---

## 附：改动文件清单（提交 `0511476`）

| 文件 | 性质 |
|---|---|
| `internal/pattern/merge.go` | 修改（+25 行，含冲突检测与规格注释） |
| `internal/lower/lower.go` | 修改（删除谎报 pending，替换为说明性注释） |
| `internal/compile/v2_authz_test.go` | 修改（断言翻转） |
| `internal/pattern/merge_ownership_test.go` | 新增（gofmt clean） |
| `internal/compile/testdata/v2ir/**`（6 份） | regen |
| `docs/planning/integrate-sc-mini/reports/own-merge.md` | 本报告 |

`internal/pattern/ownership.go` 在本批开始前**即已** gofmt 不干净（改动前 `gofmt -l` 就列出它）；我未触碰该文件，也未对 `internal/pattern/` 做整体格式化。
