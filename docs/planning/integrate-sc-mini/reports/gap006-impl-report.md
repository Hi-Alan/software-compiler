# gap006-impl 报告：cap 侧终态拒绝场景（闭合 GAP-006 的行为验证）

- 分支：`integrate/sc-mini`。接手时 HEAD `1d643bf`；本批提交为 **`92e22fc`**
  （`test(s3d): cap 终态拒绝端到端验证`，3 files changed, 75 insertions）。
- 文件域（全部在授权域内，**未碰任何禁止文件**）：
  - `examples/led-erp-full/business.ir.yaml` — 加一行 `terminal: [cancelled]`
  - `examples/led-erp-full/scenarios/terminal_deny.yaml` — 新增 cap 侧 T2 场景
  - `internal/compile/testdata/v2ir/led-erp-full/backend.ir.v2.yaml` — golden 重生成

## ⚠️ 结论摘要（务必先读）

**GAP-006 尚未闭合。** 本批**只拿到 3/6 条判据的实测证据**，其中最关键的
**判据 2（反向证有牙）与判据 3（双轨 acceptance）在本批预算内未能完成**。

**因此：不得据本报告把 GAP-006 标记为「已保护 / 已闭合」。**
缺了反向证，一次全绿的 `targets.x6` 只能证明「新场景没把套件跑红」，
**不能证明「闸门真的有牙」**——这正是本项目硬纪律要防的「绿而空的闸门」。

---

## 六条判据逐条实测状态

| # | 判据 | 状态 | 证据 |
|---|------|------|------|
| 1 | `targets.x6` PASS | ✅ **PASS**（计数未取到，见下） | 见 §1 |
| 1b | T2 计数 14 → 15 | ⚠️ **未取到** | 见 §1 的诚实说明 |
| 2 | 反向证有牙（422→204 必须 FAIL） | ❌ **未完成** | 见 §2 |
| 3 | 双轨 acceptance 全绿 | ❌ **未完成** | 见 §3 |
| 4 | golden 归因 | ✅ **干净，9 行全部相关** | 见 §4 |
| 5 | `render/v2` + `conformance` 包 PASS | ❌ 未跑（预算耗尽） | 见 §5 |
| 6 | 提交 | ✅ `92e22fc`，3 文件 | 见 §6 |

### §1 `regress.sh conformance targets.x6` = PASS ✅

实测（后台跑，耗时 **46m48s**）：

```
[build] scc -> /tmp/scc-regress/scc (reused if sources unchanged)
[conformance] targets.x6 ...
PASS  conformance targets.x6
```

退出码 0，判据 1 的「PASS」部分达成。

**⚠️ 但 T2 计数 14 → 15 这一半没取到证据。** 原因不是没跑，是**证据被抢**：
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

⚠️ 以上是**推理链，不是计数实测**。计数仍需复跑取证（见 pending）。

### §2 反向证有牙（判据 2）——❌ **未完成，本批最重要的缺口**

**没有做塞垃圾实验。** 计划是把 `expect.status` 由 `422` 改成 `204`、重跑
`targets.x6` 看是否 FAIL 且指名 `led_erp_terminal_deny`，再恢复 422。

**为什么没做**：单次 `targets.x6` 实测 **46m48s**，本批 60 分钟预算在跑完
判据 1 + 判据 4（regen + 复验）后已耗尽，反向证需要**再两次**完整 run
（变异一次 + 恢复一次），客观放不下。硬纪律要求「登记已保护之前先塞垃圾看闸门
是否变红」，**既然没塞，这批就不能宣称闸门有牙。**

**上一会话报告里的替代论证不足以顶替（已复核，不予采纳为闭合依据）**：
中断会话的 `gap006-impl-report.md` §⑤ 用的是**渲染级**变异——把模板副本的
`delete.php.jet` 里 gate 调用删掉，证明会变成 204；并明确自陈「**未做**：把变异
产物真的跑一遍运行时的端到端」。那是 `/tmp` 里的隔离夹具 + 推理，按本项目纪律
（证据必须是仓库里的路径，且临时夹具不回迁就等于没有回归保护），**不构成本判据的证据**。

**⇒ 判据 2 必须在下一批补做，且必须在补做前把 GAP-006 记为未闭合。**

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

## pending 清单（本批未闭合）

| # | 事项 | 卡在哪 | 优先级 |
|---|------|--------|--------|
| P1 | **判据 2 反向证有牙**：422→204 必须 FAIL 且指名 `led_erp_terminal_deny`，再恢复 | 单次 run 46m48s，需 2 次 run，超 60min 预算 | **最高，闭合 GAP-006 的必要条件** |
| P2 | **判据 3 双轨 acceptance**（两轨均须 `5 通过, 0 失败, 0 skipped`）+ 揭示/回归判定 | 预算 | 高 |
| P3 | **T2 计数 14→15 取证**（判据 1 剩余一半） | 共享日志被并行 agent 覆盖（见附带发现 1） | 中 |
| P4 | 判据 5：`test ./internal/render/v2 ./internal/conformance` | 预算；且该包正被他人改动 | 中 |
| P5 | 隔离夹具回迁：`/tmp` 里的模板副本/隔离 suite（中断会话用过）若要作为证据，须回迁入库 | 未做 | 低 |

**交接要求**：P1 未做之前，GAP-006 保持**未闭合**。