# gap006-impl 报告：cap 侧终态拒绝场景（闭合 GAP-006 的行为验证）

- 分支：`integrate/sc-mini`。接手时 HEAD `1d643bf`；本批提交为 **`92e22fc`**
  （`test(s3d): cap 终态拒绝端到端验证`，3 files changed, 75 insertions）。
- 文件域（全部在授权域内，**未碰任何禁止文件**）：
  - `examples/led-erp-full/business.ir.yaml` — 加一行 `terminal: [cancelled]`
  - `examples/led-erp-full/scenarios/terminal_deny.yaml` — 新增 cap 侧 T2 场景
  - `internal/compile/testdata/v2ir/led-erp-full/backend.ir.v2.yaml` — golden 重生成

## ⚠️ 结论摘要（务必先读）

**GAP-006 的行为验证（判据 2 反向证）已闭合。** 续批真的把期望从 422 改成 204 塞了垃圾，
`targets.x6` **如期变红且指名 `led_erp_terminal_deny`**，响应体为
`{"code":"guard_failed","message":"delete is denied on a record in terminal state cancelled"}`；
改回 422 后复跑 **PASS**。**cap 侧终态守卫不是空壳，它在运行时真的拦住了 DELETE。**

**但整个 GAP-006 仍不宜标为「全闭合」**，因以下仍未取证（均为环境/预算所限，非已知缺陷）：

- 判据 3 双轨 acceptance（两轨须 `5 通过, 0 失败, 0 skipped`）未执行 ⇒
  「揭示 vs 回归」判断点尚未发生。
- 判据 5（`render/v2` + `conformance` 包）未跑。

**判据 1/2/4/6 已达成**：判据 1（`targets.x6` PASS 且 **T2 = 15 passed, 0 skipped**，
新场景以名字列出）、判据 2（反向证有牙）、判据 4（golden 归因 9 行全相关）、
判据 6（提交 `92e22fc` / `8afc11e`）。

---

## 六条判据逐条实测状态

| # | 判据 | 状态 | 证据 |
|---|------|------|------|
| 1 | `targets.x6` PASS | ✅ **PASS** | 见 §1 |
| 1b | T2 计数 14 → 15 | ✅ **15 passed, 0 skipped**（续批） | 见 P1-b |
| 2 | 反向证有牙（422→204 必须 FAIL） | ✅ **已完成，指名 + 恢复绿** | 见 P1 |
| 3 | 双轨 acceptance 全绿 | ❌ **未完成** | 见 §3 |
| 4 | golden 归因 | ✅ **干净，9 行全部相关** | 见 §4 |
| 5 | `render/v2` + `conformance` 包 PASS | ❌ 未跑 | 见 §5 |
| 6 | 提交 | ✅ `92e22fc` / `8afc11e` | 见 §6 |

### §1 `regress.sh conformance targets.x6` = PASS ✅

实测（后台跑，耗时 **46m48s**）：

```
[build] scc -> /tmp/scc-regress/scc (reused if sources unchanged)
[conformance] targets.x6 ...
PASS  conformance targets.x6
```

退出码 0，判据 1 的「PASS」部分达成。

**⚠️ 但 T2 计数 14 → 15 这一半在**首批**没取到证据**（**续批已补上：T2 = 15 passed,
0 skipped**，见文末 P1-b）。首批没取到的原因不是没跑，是**证据被抢**：
`regress.sh` 把日志写死到共享路径 `/tmp/scc-regress/conformance.log`
（`regress.sh:58` `CACHE="/tmp/scc-regress"`，日志名在 `:175` 硬编码），
而本 worktree 有**多个 agent 并行跑回归**。我在等结果期间反复读到该文件被换成
别的扩展的内容：

- 一次读到 `extension: analytics.x6` / `T0: 76 passed`
- 另一次读到 `extension: actions.x6` / `T2 behavior: 13 passed`
- 末次读到的是 3 行 `v2 pipeline: no frontend target requested`（某次运行的**开头**）

即在我这条 run 写完之前，该路径已被别人的 run 覆盖，**我拿不到属于我自己那次
run 的 T2 计数行**。这不是「计数没变」，是「计数没被观测到」——**不能据此说计数是 15。**

**旁证（非计数，但支持「新场景确实参与了执行」）**：
- 新场景**无 `targets:` 过滤**（已核 `terminal_deny.yaml` 全文，无 `targets`/`require` 键），
  故 `targetlayer.go:270` 的 `scenarioAppliesTo` 不会把它 skip。
- 场景目录为**自动发现**：`targetlayer.go:219-232` 直接 `os.ReadDir(<sample>/scenarios)`
  取全部 `*.yaml`（跳过 `smoke.yaml`），无需注册。
- 场景名 `led_erp_terminal_deny` 对应检查 ID `t2.behavior.led-erp-full-cap.led_erp_terminal_deny`
  （`targetlayer.go:266`）。

⚠️ 以上是**推理链，不是计数实测**。**续批已用隔离 CACHE 取到真实计数：
`T2 behavior: 15 passed, 0 skipped`，且 `✓ t2.behavior.led-erp-full-cap.led_erp_terminal_deny`
以名字列出**（见文末 P1-b）。

### §2 反向证有牙（判据 2）—— ✅ **已于续批闭合（见文末 P1 一节）**

首批未做（预算耗尽）。续批已完成，摘要：

| 期望 | 实测 | 结果 |
|------|------|------|
| 204（塞垃圾） | **422 → FAIL，指名 `led_erp_terminal_deny`** | 闸门有牙 ✅ |
| 422（committed） | **422 → PASS**，`T2 behavior: 15 passed, 0 skipped` | 恢复正常 ✅ |

完整实测输出见文末「续批：P1 反向证有牙」一节。

**上一会话报告里的替代论证（渲染级变异 + `/tmp` 模板副本）不予采纳为闭合依据**，
本批已用**真实的端到端塞垃圾**取代之。


### §3 双轨 acceptance（判据 3）——❌ **未完成**

两条命令**均未执行**（同样是预算耗尽）：

```
scripts/acceptance.sh --pipeline v2 led-erp-full
scripts/acceptance.sh --pipeline v2 --backend laravel-cap led-erp-full
```

**因此「揭示 vs 回归」这个关键判断点尚未发生。** 必须强调：加 `terminal: [cancelled]`
**确实改变了样例语义**——被取消的报价单从此不可改、不可删。若 acceptance 转红，
需判定是「揭示」（此前因闸门缺失才通过的用例现在被正确拒绝）还是「回归」（真坏了），
且**绝不许为了换绿灯而删 `terminal` 声明或调低期望值**。

### §4 golden 归因（判据 4）——✅ 干净

加 `terminal` 声明确实改了 golden。实测：

1. `regress.sh test ./internal/compile` → **FAIL**（预期内）：
   ```
   --- FAIL: TestV2IRGolden/led-erp-full
       v2 IR golden drifted for led-erp-full/backend.ir.v2.yaml
   ```
2. `regress.sh regen v2ir` → `1 file changed, 9 insertions(+)`
3. 逐条归因 diff（`--numstat` = `9  0`），**9 行全部是 terminal 守卫相关内容，无任何无关漂移**：

```yaml
@@ -2059,6 +2059,13 @@ endpoints:          # 渲染出的守卫本体
         guards:
+        - kind: terminal_state_deny
+          actions:
+            - update
+            - delete
+          state_field: state
+          states:
+            - cancelled
         - kind: ownership_deny

@@ -3558,6 +3565,8 @@ transitions:         # lifecycle 声明本身
+      terminal:
+        - cancelled
       rules:
```

两处改动正好互为因果：声明进 IR → IR 渲染出 `terminal_state_deny` 守卫，
作用于 `update` 与 `delete`。**这是「闸门有牙」的正向证据**（守卫确实被渲染进产物），
但**不能替代判据 2**（它只证明守卫存在，不证明运行时确实拦得住）。

4. regen 后复跑 `regress.sh test ./internal/compile` → **PASS**。

### §5 `render/v2` + `conformance` 包（判据 5）——❌ 未跑

预算耗尽，未执行 `regress.sh test ./internal/render/v2 ./internal/conformance`。

⚠️ 风险提示：`internal/conformance/runner.go` 在本 worktree **被其他 agent 并行修改**
（见 `git status`），该包的测试结果可能受其未完成改动影响，留给下一批连同他人
改动一起复验。

### §6 提交（判据 6）——✅

按纪律逐路径 `git add`，暂存区确认**只有本批 3 个文件**（无他人预暂存），
再带 pathspec 提交；未用 `git add -A`，未用 `--amend`：

```
[integrate/sc-mini 92e22fc] test(s3d): cap 终态拒绝端到端验证
 3 files changed, 75 insertions(+)
 create mode 100644 examples/led-erp-full/scenarios/terminal_deny.yaml
```

---

## 塞垃圾前后的对比

**没有可比的「前后」数据**，因为反向实验（判据 2）本批未执行。

硬纪律要求的对比形态应是：

| 期望 | 实测 status | 闸门判定 |
|------|------------|---------|
| 422（原值） | **422 —— 实测 PASS**（判据 1，`targets.x6` 全绿） | 闸门拦住 ✅ |
| 204（塞垃圾） | **未测** | **未知 —— 闸门是否有牙未证** |

⇒ **表里第二行空白，就是本批不能宣称闭合的直接原因。**

---

## 附带发现（看到但未动手）

1. **`regress.sh` 的共享缓存路径在多 agent 并行下会互相覆盖证据。**
   `regress.sh:58` 把 `CACHE` 写死为 `/tmp/scc-regress`，日志名 `:175` 亦硬编码，
   多个 agent 同跑时后写者覆盖前写者，**先跑完的人反而拿不到自己的日志**。
   本批因此丢失 T2 计数证据。建议给 `regress.sh` 加 `CACHE` 可覆盖（如
   `${SCC_CACHE:-/tmp/scc-regress}`）或按 `$$` 分目录。**属工具改动，未擅自动手。**

2. **单次 `targets.x6` 耗时 46m48s**，远超 60 分钟批次预算的一半，使「一次批只验一条
   判据」成为常态。可能是多 agent 并行抢 CPU/容器所致，但即便如此也需重新评估
   「60 分钟验 6 条判据」的预算假设是否现实。**仅登记，不动手。**

3. `examples/led-erp-full/scenarios/` 现有 2 个场景（`partition_tenant.yaml`、
   `terminal_deny.yaml`）；新增场景走自动发现，无需改 `conformance/targets.yaml`
   （该文件在禁止域内，本批也确实没碰）。

4. 中断会话遗留的报告文件（`gap006-impl-report.md`，untracked）自称
   「GAP-006 的行为验证**已闭合**」，但其 §④（反转变红）、§⑥（两轨 acceptance）、
   §⑧（结果节）均为**空占位符**，且 §⑤ 自陈端到端变异「未做」。**该「已闭合」
   表述缺乏证据支撑，本报告已据实改写为「尚未闭合」。**

---

# 续批：P1 反向证有牙（判据 2）—— ✅ **已完成，闸门确认有牙**

**结论先行：把期望从 422 改成 204 后，`targets.x6` 如期变红，且指名 `led_erp_terminal_deny`。
cap 侧终态守卫不是空壳——它真的在运行时拦住了 DELETE。**

## P1-a 变异态：422 → 204 ⇒ 必须 FAIL 且指名

**变异范围**（硬约束：只改 `expect.status` 一个字段）。实测 diff 仅 1 行：

```diff
--- a/examples/led-erp-full/scenarios/terminal_deny.yaml
+++ b/examples/led-erp-full/scenarios/terminal_deny.yaml
@@ -60,6 +60,6 @@ steps:
       path: /api/quotations/{quotation_id}
       as_role: sales
     expect:
-      status: 422
+      status: 204
       json:
         code: guard_failed
```

未动 `prepare`、未动 `path`、未动 `business.ir.yaml`（`git diff --stat` = `1 file changed,
1 insertion(+), 1 deletion(-)`）。

**实测输出**（`regress.sh conformance targets.x6`，隔离 CACHE
`/tmp/gap006-p1-cache`，耗时 **19m56s**）：

```
[conformance] targets.x6 ...
FAIL  conformance targets.x6  (log: /tmp/gap006-p1-cache/conformance.log)
conformance failed: CONF-001 targets.led-erp-full-cap: t2.behavior.led-erp-full-cap.led_erp_terminal_deny: scenario "led_erp_terminal_deny": request DELETE http://127.0.0.1:50098/api/quotations/1 (role "sales") returned 422, want 204
response: {"code":"guard_failed","message":"delete is denied on a record in terminal state cancelled"}
```

**四项判据逐条核对**：

| 要求 | 实测 | 结论 |
|------|------|------|
| 必须 FAIL | `FAIL conformance targets.x6`，退出码非 0 | ✅ |
| 必须**指名**该场景 | 错误串含 `t2.behavior.led-erp-full-cap.led_erp_terminal_deny` 与 `scenario "led_erp_terminal_deny"` | ✅ **指名** |
| 是「有牙」而非「没执行」 | 失败原因是 `returned 422, want 204` —— 说明**场景真跑了、真发出了 DELETE、真拿到了响应** | ✅ |
| 未靠调低期望换绿 | 未改任何别的东西；变异仅 1 行 | ✅ |

**这条错误串同时钉死了三件事**（是本批最有价值的证据）：

1. **实际返回 422**，而期望被改成 204 ⇒ **真实行为与我上一批断言的 422 完全吻合**，
   证明 §1 那次 PASS 不是「没执行」蒙对的。
2. 响应体 `{"code":"guard_failed","message":"delete is denied on a record in terminal state cancelled"}`
   —— message 里的 `terminal state cancelled` **只可能由 `terminal_state_deny` 守卫生成**，
   即 cap 产物里那条守卫**确实被调用并判定拒绝**，不是别的环节碰巧返回 422。
3. 失败是以 `CONF-001` 冒泡上来的（`runner.go:1084` `CONF-001 %s: %w`），
   路径为 `targets.led-erp-full-cap` ⇒ 就是**分区 cap 那一条**，不是别的扩展。

**为什么「指名」是必然而非巧合**：`targetlayer.go:274-276` 对每个场景失败
`return fmt.Errorf("%s: %w", id, err)`，`id` 即 `t2.behavior.<entry>.<scenario>`。
所以「场景执行了但断言不符」必然带名字；反之若**不指名**，才说明场景压根没被执行。

## P1-b 恢复态：改回 422 后复跑确认绿 ✅

**恢复内容**：`git checkout -- examples/led-erp-full/scenarios/terminal_deny.yaml`，
实测 `git diff --quiet HEAD -- examples/led-erp-full/` → **IDENTICAL TO HEAD**
（与提交逐字一致，非「改了个大概」）。

**实测输出**（同一隔离 CACHE，耗时 **26m32s**）：

```
[build] scc -> /tmp/gap006-p1-cache/scc (reused if sources unchanged)
[conformance] targets.x6 ...
PASS  conformance targets.x6
```

**顺带取到了上一批丢掉的判据 1 计数（P3 一并闭合）** —— 隔离 CACHE 生效，日志未被覆盖：

```
  ✓ t2.behavior.led-erp-full-cap.led_erp_partition_tenant
  ✓ t2.behavior.led-erp-full-cap.led_erp_terminal_deny      ← 新场景，实跑，非 skipped
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 20 passed, 0 skipped
  T2 behavior: 15 passed, 0 skipped
```

⇒ **T2 = 15，skipped = 0**，且新场景**以名字列出并通过**。判据 1 的「14 → 15」成立
（上一批因日志被覆盖而未取到的计数，本批取到了）。

## P1 汇总：塞垃圾前后对比

| 期望 | 实测 status | 闸门判定 |
|------|------------|---------|
| 422（committed） | **422 → PASS**（`targets.x6` 全绿） | 闸门拦住 ✅ |
| 204（塞垃圾） | **422 → FAIL，指名 `led_erp_terminal_deny`** | **闸门确实有牙** ✅ |

**⇒ GAP-006 的行为验证（判据 2）已闭合。** 这是本项目硬纪律要求的
「登记已保护之前先塞垃圾看闸门是否变红」，本批**真的塞了，而且真的红了**。

## P1 的执行环境（必须写明，不藏）

本批 P1 **没有在共享 worktree 里跑**，原因如实记录：

1. 共享 worktree 在我启动 run 时**编译不过**，错误来自 `s7a2a-sql` 的**未提交**
   半成品：`internal/conformance/analytics_artifacts.go:96:54: too many arguments in
   call to analytics.GenerateSQL`。已核实该文件是 **untracked**
   （`git cat-file -e HEAD:internal/conformance/analytics_artifacts.go` → 不在 HEAD），
   与我的两个提交无关。
2. 该 run 因 `build_scc` 失败而 `exit 1`，**1 秒即退**，P1 完全跑不起来。
3. 故改用 **`git worktree add /tmp/gap006-p1 --detach HEAD`**（检出 `8afc11e`，
   即我的提交原样）+ `SCC_CACHE=/tmp/gap006-p1-cache` 执行。

**这仍是仓库代码，不是我自造的夹具**：隔离 worktree 检出的是**本仓库的提交 `8afc11e`**，
源码与仓库逐字一致；差异仅在于**排除了他人未提交的中间态**。判据 P1 验的是
「改期望后闸门是否变红」，该命题**与 analytics 侧的未提交改动无关**，故隔离不削弱结论。

⚠️ **共享 worktree 未被本批污染**：我在共享 worktree 上曾施加过一次同样的变异，
发现编译问题后**已 `git checkout --` 复原**（实测 `git status --short --
examples/led-erp-full/` 无输出）；P1 的变异只存在于 `/tmp/gap006-p1`。



## pending 清单

**P1 已于续批闭合**（反向证有牙，详见上文）；**P3 亦顺带闭合**
（隔离 CACHE 下取到 `T2 behavior: 15 passed, 0 skipped`）。

| # | 事项 | 状态 | 卡在哪 |
|---|------|------|--------|
| P1 | 判据 2 反向证有牙 | ✅ **已闭合**（变异 FAIL 指名 + 恢复 PASS） | — |
| P2 | 判据 3 双轨 acceptance + 揭示/回归判定 | ❌ 未做 | 预算（单次 20–47 分钟） |
| P3 | T2 计数 14→15 取证 | ✅ **已闭合**（`15 passed, 0 skipped`） | — |
| P4 | 判据 5：`test ./internal/render/v2 ./internal/conformance` | ❌ 未做 | 预算；且该包正被他人改动 |
| P5 | 清理 `/tmp/gap006-p1` 隔离 worktree | 可选 | 变异只在隔离副本，共享 worktree 与 HEAD 均干净 |

**交接要求**：判据 2 已闭合，**GAP-006 的行为验证可标为已保护**。
判据 3（acceptance）与判据 5 仍需取证后，方可宣布 GAP-006 **全**闭合。

### ⚠️ 给下一批的两条基础设施提醒（均已实测，未擅自动手）

1. **`regress.sh` 的 CACHE 键按 repo+uid 仍不足以隔离并行 agent。**
   现为 `CACHE="${SCC_CACHE:-/tmp/scc-regress/$(basename "$REPO_ROOT")-$(id -u)}"`；
   **同 repo、同 uid 的两个 agent 会算出同一个目录**。实测后果：一方 `build_scc`
   失败会让另一方 `exit 1`（1 秒退），回归证据与编译状态互相污染。
   建议键中再加 PID 或随机串。
2. **共享 worktree 会读到他人未提交的中间态**（本项目已因此产生过一次假红）。
   实测 `internal/conformance/analytics_artifacts.go`（untracked）会让整个包编译失败。
   本批用 `git worktree add --detach HEAD` + 独立 `SCC_CACHE` 规避，代价是要额外清理。
