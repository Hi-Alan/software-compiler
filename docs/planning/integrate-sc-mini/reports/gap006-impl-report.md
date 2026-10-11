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
| P2 | 判据 3 双轨 acceptance + 揭示/回归判定 | ✅ **已闭合**（双轨 `8 通过, 0 失败, 0 skipped`, EXIT=0；判定为**零影响**，未改任何用例） | — |
| P3 | T2 计数 14→15 取证 | ✅ **已闭合**（`15 passed, 0 skipped`） | — |
| P4 | 判据 5：`test ./internal/render/v2 ./internal/conformance` | ✅ **已闭合**（P5 实跑，两包一次 PASS, EXIT=0） | — |
| P5 | 清理 `/tmp/gap006-p1` 隔离 worktree | 可选 | 变异只在隔离副本，共享 worktree 与 HEAD 均干净 |

**交接要求**：判据 2、3、5 均已闭合，**GAP-006 可标为全闭合**
（P1 反向证有牙 · P2 双轨 acceptance 绿且零影响 · P3 T2=15 · P5 包级回归 PASS）。

### ⚠️ 给下一批的两条基础设施提醒（均已实测，未擅自动手）

1. **`regress.sh` 的 CACHE 键按 repo+uid 仍不足以隔离并行 agent。**
   现为 `CACHE="${SCC_CACHE:-/tmp/scc-regress/$(basename "$REPO_ROOT")-$(id -u)}"`；
   **同 repo、同 uid 的两个 agent 会算出同一个目录**。实测后果：一方 `build_scc`
   失败会让另一方 `exit 1`（1 秒退），回归证据与编译状态互相污染。
   建议键中再加 PID 或随机串。
2. **共享 worktree 会读到他人未提交的中间态**（本项目已因此产生过一次假红）。
   实测 `internal/conformance/analytics_artifacts.go`（untracked）会让整个包编译失败。
   本批用 `git worktree add --detach HEAD` + 独立 `SCC_CACHE` 规避，代价是要额外清理。

---

## P2：双轨 acceptance（判据 3）✅ 两条全绿

**环境**：`scc-acceptance-php:8.4`（`--pull=never`，未 pull/build 新镜像），
node v22.22.2 / npm 10.9.7，脚本全程自建 `$WORK/scc`。

### 两条命令的实际输出尾行

```
$ scripts/acceptance.sh --pipeline v2 led-erp-full
   ✓ 后端/led-erp-full: scc compile
   ✓ 后端/led-erp-full: 注入 2 个 acceptance 测试到 tests/Feature/
   ✓ 后端/led-erp-full: 注入 8 个 shared/acceptance 支撑文件到 tests/Acceptance/
   ✓ 后端/led-erp-full: v2 产物准备(鉴权基建装配 + migrate)
   ✓ 后端/led-erp-full: php artisan test
     Tests:    4 passed (181 assertions)
   ✓ 前端/led-erp-full: npm ci
   ✓ 前端/led-erp-full: npm run typecheck
   ✓ 前端/led-erp-full: npm run build

── 汇总
   8 通过,0 失败,0 skipped

结论:全部实际执行且通过。
EXIT=0
```

```
$ scripts/acceptance.sh --pipeline v2 --backend laravel-cap led-erp-full
   （同上，后端换成 laravel-cap 产物）

── 汇总
   8 通过,0 失败,0 skipped

结论:全部实际执行且通过。
EXIT=0
```

⚠️ **计数口径更正**：brief 与 `S3D-PROGRESS.md:736` 写的期望值是 `5 通过`，
实测两条都是 **`8 通过`**。差额 3 是前端链路的 `npm ci` / `typecheck` / `build`
（`scripts/acceptance.sh:404-427`，每次调用各计一次 `ok()`）。**历史那个 `5 通过`
是 `--backend-only` 口径**（后端恰好 5 个 `ok()`：compile / 注入×2 / prepare / test）。
本次两条命令都**未加** `--backend-only`，故 5+3=8。判定所要求的
「0 失败, 0 skipped + 退出码 0」两条均满足，**期望值本身的口径需更正，不是回归**。

### 三数口径：通过 / 失败 / 未执行

| 轨 | 脚本级通过 | 脚本级失败 | skipped | 未执行（链路级） | PHPUnit |
|---|---|---|---|---|---|
| v2 plain | 8 | 0 | 0 | 0 | `Tests: 4 passed (181 assertions)` |
| v2 laravel-cap | 8 | 0 | 0 | 0 | `Tests: 4 passed (181 assertions)` |

**未执行 = 0**，依据是本次**没有任何失败或 skipped**——脚本逐条走完
`scc compile → 注入 → prepare → test → npm ci → typecheck → build` 才打印汇总。

### ⚠️ brief 里「RunnerEngine 是 fail-fast」的前提**已过期**（影响三数口径的算法）

brief 要求「fail-fast 会让未执行伪装成跑过，故须报三数」。实测代码**已不是 fail-fast**：

- `shared/acceptance/RunnerEngine.php:57-72` 的注释明写「The engine used to `throw` on
  the first failing scenario … So: collect every scenario's real outcome first」；
- `:79-88` 是 `foreach` + `try/catch (\Throwable)`，**逐条收集**，
  失败只 `$failed[] = $scenario['id']`，不中断循环；
- `:90-97` 的 summary 里 `total` 与 `executed` **同源**（都是 `count($rows)`），
  即「未执行」在当前实现下**恒等于 0**，不是需要单独估计的未知量；
- 变更来源：`cb43399 fix(acceptance): runner 改为全量收集，更正 S3d 裁决点 1 的验收记录`。

所以本批的 `Tests: 4 passed` 背后是 **M1 10 条 + OTC 5 条 = 15 条场景全部真实执行**
（`led-erp-m1.yaml` 10 个 `- id:`、`led-erp-otc.yaml` 5 个，两份 spec 分别由
`AcceptanceM1Test.php:19` / `AcceptanceOtcTest.php:14` 装载）。
**未动 `RunnerEngine`**——它在 `shared/**`，不在本批文件域内，且无需改动。

### 判定：**既非「揭示」，也非「回归」——加 terminal 对 acceptance 零影响**

brief 的判断题是「有没有哪条 acceptance 场景原本对 **cancelled** 报价单做
update/delete 并期望成功」。答案是**没有**，三路独立取证：

1. **`grep -rEn 'cancel|terminal|guard_failed' shared/acceptance/` → 零命中**
   （EXIT=1）。即这些场景**从未把任何报价单置为 cancelled**，
   更谈不上对终态记录做写操作。
2. **Grep 工具独立复验** `cancel|terminal|guard_failed` @ `shared/` → `No matches found`。
   （按纪律用第二种手段复验否定性结论；本机无 `rg`、BSD `grep` 不支持 `\|`，
   故一律走 `grep -E` + Grep 工具。）
3. **逐条读仅有的两处 quotation 写操作**，都在 `shared/acceptance/led-erp-m1.yaml`：
   - `QA-01`（`:33-38`）：seed 建报价单 + 一行报价行，`call: delete` 该报价单，
     断言报价行级联消失。**期望成功**——但这是本次最需要警惕的一条。
   - `RB-02`（`:60-64`）：`call: update`，以 `sales_b` 身份改 `sales` 的报价单，
     `expect_error: true` + 断言 `http_error: 403`（ownership 越权，非终态）。

**为什么 QA-01 的 delete 不会被新守卫拦**：守卫是**按记录状态条件触发**的，
不是按实体无差别拦截——`templates/laravel.v2/overlays/action_controller.php.jet:399-404`：

```php
case 'terminal_state_deny':
    $state = $record === null ? null : (string) self::valueOf($g['state_field'], $record, $request);
    if ($state !== null && $state !== '' && in_array($state, $g['states'], true)) {
        return $action['name'] . ' is denied on a record in terminal state ' . $state;
    }
    break;
```

`in_array($state, $g['states'])` 里 `$g['states']` 就是 `terminal: [cancelled]`。
QA-01 的报价单是**刚 seed 出来的**，其 `state` 取 lifecycle 的
`initial: draft`（`examples/led-erp-full/business.ir.yaml:153-154`），
`draft ∉ [cancelled]` ⇒ 守卫 `break` 放行 ⇒ 删除照旧成功。
RB-02 的 `expect_error: true` 本就期望失败，且 403 由 ownership 环先拦，
与 terminal 无关。

⇒ **没有用例需要改**。`examples/led-erp-full/**` 本批**零改动**，
`terminal: [cancelled]` 声明原样保留（⛔ 未为换绿灯删改任何期望值或声明）。

**方法论备注（比结论本身更重要）**：这次的「揭示」压力测试之所以落空，
根因是前序加 `terminal` 时**只给 `targets.x6` 补了 `terminal_deny.yaml` 一条正向用例**，
没人在此之前回答「既有验收语料里有没有依赖『cancelled 可写』的假设」。
本批等于替这个盲区做了一次全量扫描，结论是**该盲区不存在**——
这比「跑绿了」更有价值：它把「加 terminal 有没有隐藏代价」从未知变成了已证否。

## P5：包级回归 ✅ PASS

```
$ ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/render/v2 ./internal/conformance
  [test] running 2 package(s) with -count=1 ...
  PASS  ./internal/render/v2
  PASS  ./internal/conformance
EXIT=0
```

两条包**一次通过**，未触发「并行污染」判定分支，故无需隔离 worktree 复跑。
摘要行读自 `/tmp/gap006-p2/p5.log`（未把原始日志带入上下文）。

## 本批未取证项

| 项 | 原因 |
|---|---|
| `--backend-only` 口径的 `5 通过` 复现 | brief 给的两条命令都不含该 flag，实测口径为 8；未额外跑第三次去凑那个数字（避免为对齐数字而无谓起 docker） |
| v1 pipeline 下的 acceptance | 不在本批判据内；`business.ir.yaml` 的 `terminal` 是 v2 概念，v1 链路不消费它 |
| `laravel-cap` 前端产物差异 | 两条轨前端均只跑 `npm ci/typecheck/build` 三步（脚本级 3 个 ok），未逐字节比对 cap/plain 前端产物——brief 判据只要求通过数 |

**未改动任何文件**（除本报告），故本批**无提交**。
工作区另有他人并行改动（`.workbuddy/memory/**`、`S3D-PROGRESS.md`、
`reports/S7a-2a.md`、`examples/led-erp-full/business.ir.yaml` 的瞬时暂存态），
均**未触碰**；`business.ir.yaml` 在本批全程 `git diff HEAD` 为空，
terminal 声明保持在 HEAD 状态。
