# T2 行为层的 target 过滤（`targets:`）

- **状态**：机制交付（提交 `6786858` 机制 + `0b939c7` 计数契约测试）。受影响包测试绿（`internal/conformance` / `internal/render/v2`，见 §5）。**gin T2 转真实执行未交付**，阻塞于 §4 的 gin `runtime.reset` 缺陷，已停止上报等裁决。
- **性质**：机制（`internal/conformance` + `internal/render/v2` 一处类型）。**未触碰任何 `templates/**`**，未新增/修改任何诊断码。

---

## 1. `targets:` 加在哪一层，为什么

加在**两层**，因为它们回答的是两个不同的问题。

| 层 | 字段 | 回答的问题 |
|---|---|---|
| 单条命令 | `render2.RuntimeStep.Targets` | 这条**造数命令**属于哪个 target |
| 整个场景 | `conformance.scenarioFile.Targets` | 这个场景的**断言**是否只在某个 target 上成立 |

### 1.1 为什么必须有「场景」这一层（只加步骤层是不够的）

`RuntimeStep` 那一层解决的是 S7c §5.1 登记的那个问题：`metrics.yaml` / `export.yaml` 的 `prepare:` 里嵌了 `php artisan tinker`，在 gin 上报 `errVerifyToolMissing: php`。

但**只过滤步骤会产出一个更坏的结果**：场景的请求照发，只是种子没了，于是它对着空库去断言 `last_week.visit_count: 1`（实际 0）。那是一个**读起来像产品缺陷的红，实际是缺一句声明**——正是本项目已多次吃亏的那类假信号（本项目已有 9 例「声明+注册+无消费方/不可达/恒真」假保护）。

所以场景层的语义是：**当它的断言所依赖的种子在本 target 上跑不了时，整个场景跳过并计入 skipped**，而不是带着空库去跑。

### 1.2 空值 = 对所有 target 生效（兼容说明）

两层的空/缺省都表示「所有 target」：

- `RuntimeStep.AppliesTo`：`len(s.Targets) == 0` 直接 `return true`
- `scenarioFile.appliesTo`：同上

这不是偷懒的默认值，而是**让字段出现之前写的每一条命令、每一个场景行为逐字不变**的唯一方式。已有 4 个后端 target（`laravel` / `laravel-cap` / `vue-tdesign` / `vue-cap`）的 `runtime:` 段与 `actions.x6` 的 13 个场景文件全部不含 `targets:`，它们不因本字段而改变任何行为——这一点由 §6 的测试与 §5 的既有基线共同保证。

---

## 2. 改动清单

| 文件 | 改动 |
| --- | --- |
| `internal/render/v2/target.go` | `RuntimeStep` 加 `Targets []string` + `AppliesTo(name) bool` |
| `internal/conformance/scenario.go` | `scenarioFile` 加 `Targets []string` + `appliesTo(name) bool` |
| `internal/conformance/targetruntime.go` | 加 `scenarioAppliesTo`（判定 + 原因）与 `prepareStepsFor`（按 target 过滤阶段步骤）；`start` / `reset` / `runScenario` 三处消费 |
| `internal/conformance/targetlayer.go` | 场景循环：被过滤的场景 → `recordSkip`（带原因、`Required: entry.Required`）后 `continue`，**不 `recordPass`** |
| `internal/conformance/actions.go` | 同上，同一循环形状（否则 `targets:` 在 actions.x6 里是一个**没有消费方的声明**） |
| `internal/conformance/t2_target_filter_test.go` | **新增** 8 条测试 |

跳过时的原因文本包含三方，可直接据以行动：

```
scenario "crm_metrics_windows" declares targets: [laravel, laravel-cap]; target "gin" is not among them
```

---

## 3. 计数约定

沿用 T12a 已确立的分层计数：**没有执行的检查永远不是通过的检查**。被过滤的场景进 `SkippedCheck`（不进 `Checks`），因此 `TierPassed(2)` 与 `TierSkipped(2)` 分别统计，`passed + skipped` 恒等于场景总数——没有任何场景会凭空消失。

---

## 4. 阻塞：gin 的 `runtime.reset` 是**无效声明**（已停止上报）

### 4.1 现象

`templates/gin.v2/target.v2.yaml` 声明：

```yaml
reset:
  - run: rm -f app.db
  - run: ./sccapp -check -db app.db
```

`targetruntime.go` 的语义是「每个场景前 reset 恢复干净态」。实测**它对运行中的服务不生效**。

### 4.2 实测证据（gin 产物真实起服务，容器外本地跑）

工作副本 `/tmp/ginprobe-t2`，`scc compile examples/crm --backend gin --frontend vue-tdesign --pipeline v2` 的产物，`./sccapp -addr 127.0.0.1:<port> -db app.db` 真实监听，逐个 curl 断言：

| 步骤 | 期望 | 实测 |
| --- | --- | --- |
| reset 前 `GET /api/customers?per_page=100` | `meta.total=1` | `meta.total=1` |
| 执行 `rm -f app.db` | 文件消失 | 消失 |
| 执行 `./sccapp -check -db app.db` | 新库建好 | `migrations ok` |
| 新库磁盘行数 | 0 | **0** |
| reset 后 `GET /api/customers?per_page=100` | **`meta.total=0`** | **`meta.total=1`**（旧数据仍在） |
| reset 后 `POST /api/customers` | **201** | **500 `insert_failed` / "attempt to write a readonly database (1032)"** |

**根因（inode 层面取证）**：服务进程在 `templates/gin.v2/overlays/main.go.jet:47` 的 `scc.Open(*database)` 已经打开 db 并**持有旧 inode 的 fd**（`scc/db.go` 里 `db.SetMaxOpenConns(1)`）。`rm -f` 删的是**目录项**，进程仍握着一个已 unlink 的 inode：读它得到旧数据，写它因链接数为 0 而报 readonly。实测 inode 号从 `39795607`（旧）变成 `39795612`（新文件），服务对后者完全不可见。

**两次独立探针结论一致**（`probe3.sh` 计数对照、`probe4.sh` inode + 写入去向），非单次抽样。

### 4.3 为什么这挡住 gin T2

这不是「prepare 里混了 php」那一个问题。即使把 `targets:` 过滤加上、把 php 造数按 target 过滤掉，**第二个场景起服务就是只读的**（§4.2 最后一行）。任何多场景 T2 套件在 gin 上都跑不起来，且场景间互相污染。

### 4.4 因此没有做的事（明确登记）

**没有把 `conformance/targets.yaml` 里 `crm-gin` 的 `scenarios: false` 改成 `true`。** 改了等于明知必红还提交一个「已交付」的登记，比留着 pending 更糟——那正是本项目吃过亏的「绿灯/绿灯声明不等于验证」。

同时**没有登记任何 gin T2 场景条目**：`crm-gin` 的 T2 场景数仍为 **0**，`crm_metrics_windows` / `crm_export_projection` 在 gin 上仍是 pending。

### 4.5 修 reset 的三条路（**没有一条在本批归属内**，需裁决）

| # | 方案 | 落点 | 是否在本批归属 |
| --- | --- | --- | --- |
| 1 | reset 声明改为 `DELETE FROM` 系列（不删文件） | `templates/gin.v2/target.v2.yaml` | ❌ 明确不得改 `templates/**` |
| 2 | reset 后重启服务 | `internal/conformance/targetruntime.go` | ⚠️ 文件归属我拥有，但这是**共享一致性机制**的语义变更，`laravel` / `laravel-cap` / `actions.x6` 三个 `scenarios: true` 条目全走这条路，风险不属本批可独自判定 |
| 3 | 场景自带 seed、每次自己造数 | 场景文件 | ❌ `rm -f app.db` 仍在，旧 fd 问题依旧（§4.2 已实测） |

---

## 5. 验收命令与输出

```bash
# 编译
go build ./...                                   BUILD OK

# 受影响包测试（HEAD 隔离副本，见 §7 环境说明）
go test -count=1 ./internal/conformance/ ./internal/render/v2/
  ok  github.com/Alan/SoftwareCompiler/internal/conformance  3.202s
  ok  github.com/Alan/SoftwareCompiler/internal/render/v2   1.411s

# gofmt（只跑我改过的文件）
gofmt -l internal/conformance/t2_target_filter_test.go \
          internal/conformance/targetruntime.go \
          internal/conformance/scenario.go \
          internal/conformance/targetlayer.go \
          internal/conformance/actions.go \
          internal/render/v2/target.go
  (空)
```

新增 8 条测试逐条 PASS：

```
--- PASS: TestScenarioTargetFilterAbsentMeansEveryTarget
--- PASS: TestScenarioTargetFilterSelectsNamedTargets
--- PASS: TestScenarioAppliesToReportsTheReason
--- PASS: TestRuntimeStepTargetFilter
--- PASS: TestPrepareStepsForFiltersByTarget
--- PASS: TestScenarioTargetSetSurvivesTheLoader
--- PASS: TestStepTargetSetSurvivesTheLoader
--- PASS: TestTargetFilterCountsSkipNotPass
```

---

## 6. 塞垃圾证伪记录

绿灯不算验证，本批每条断言都做过反向注入。**注入 → 见红 → 恢复 → 复绿**：

| # | 注入什么 | 期望 | 实测（红） |
| --- | --- | --- | --- |
| 1 | `scenarioFile.appliesTo` 改成恒真 `return true` | 选择性失效 | `TestScenarioTargetFilterSelectsNamedTargets` 红（`target "laravel" must not be selected by targets: [gin]`）、`TestScenarioAppliesToReportsTheReason` 红 |
| 2 | `RuntimeStep.AppliesTo` 改成恒真 | 步骤过滤失效 | 3 条红（`a step declaring targets: [gin] must not apply to laravel` 等） |
| 3 | `prepareStepsFor` 直接 `return steps`（不过滤） | 阶段过滤形同虚设 | `TestPrepareStepsForFiltersByTarget` 红（`got 3`，含本该被滤掉的 php 步骤） |
| 4 | `scenarioAppliesTo` 改成恒真（跳过分支不可达） | 跳过永不发生 | `TestScenarioAppliesToReportsTheReason` 红 |

注入 3 的失败输出原文值得留着——它证明过滤真的在按 target 丢弃步骤，而不是恰好没跑到那一步：

```
gin must run the shared and the gin steps, got 3:
[{Run:shared ...} {Run:php artisan tinker Targets:[laravel laravel-cap]} {Run:sqlite3 app.db Targets:[gin]}]
```

**计数契约**（`TestTargetFilterCountsSkipNotPass`）钉住的是报告要引用的算术：

| target | passed | skipped | 总数 |
| --- | --- | --- | --- |
| `gin` | 2 | 1 | 3 |
| `laravel` | 2 | 1 | 3 |
| `no_such_target` | 1 | 2 | 3 |

- gin 与 laravel 镜像对称 ⇒ 过滤器不可能与 target 无关（若无关，其中一侧必然是 3/0）
- 三种情形 `passed + skipped` 都等于场景总数 ⇒ 没有场景凭空消失
- 未知 target 下未声明的场景**仍然跑**（1 passed）——这是「缺省 = 所有 target」这条兼容承诺在起作用

写这条测试时我第一版把未知 target 断言成「全部跳过」，跑出来是红的（`passed=1 skipped=2, want 0/3`）。错的是我的断言不是实现：未声明 `targets:` 的场景按定义适用于所有 target。已按实现的语义改正，并在提交信息里记了这个过程。

---

## 7. 环境阻塞（如实登记）

### 7.1 `targets.x6` 全量数字**未能取得**（改动前基线两次失败）

在 `git archive HEAD` 出的隔离副本 `/tmp/scc-before`（用改动前的 `scc-before` 二进制，确保基线不含本批改动）跑 `--extension targets.x6`，两次都在**同一处**失败，且**该失败与本批无关**（发生在不含我改动的副本上、且发生在前端 vue-tdesign 的 T1 检查上）：

```
CONF-001 targets.crm: t1.target_verify.crm.vue-tdesign.typecheck_and_build: step 2 (npm run build) exited 1, want 0
✗ Build failed in 1.16s
Could not resolve "./components/jump.js" from "node_modules/tdesign-icons-vue-next/esm/index.js"
```

第二次换一个模块报同一类错（`Could not resolve "./index.css" from "node_modules/tdesign-vue-next/es/breadcrumb/style/css.mjs"`）——是 `npm install` 产物不完整一类抖动（S7c §4.4 记录过同族现象），两次无进展。

**因此「改动前 vs 改动后的分扩展 T0/T1/T2 数字对照」这一项我没有拿到，不做任何推断填写。** 需要在机器空闲时重跑 `regress.sh conformance targets.x6` 补齐。

### 7.2 共享工作区 / 并发 agent 干扰（多次实测）

- **共享日志被覆盖**：第一次基线跑在共享工作区、共享 `/tmp/scc-regress/conformance.log`，被另一 agent 的 `actions.x6` 覆盖，进程被杀。改用隔离副本 + 独立日志后解决。
- **共享二进制路径**：`/tmp/scc-regress/scc` 被多个 agent 共用，`regress.sh conformance` 每次先 `build_scc` 重建它。
- **本机被 SIGTERM(137)**：并发高峰期连 `uptime` 这类命令都被杀，`grep` 工具报 30s 超时。同期在跑：`targets.x6`（另一 agent）、ActionGateView 去 PHP 形状、s7a-1。
- **`internal/render/v2` 一度编译不过**（`action_vocab_test.go:241: gin.CelScalar undefined`）：核实为另一 agent 正在把 `CelScalar` 移出 target 词汇表、测试文件尚未同步。`git show 6786858 -- internal/render/v2/target.go | grep -c CelScalar` = **0**，与本批零重叠。**未替他人改其文件**，改用 `git archive HEAD` 的隔离副本验证本批自洽。

---

## 8. 未完成 / 待决

| # | 事项 | 状态 |
| --- | --- | --- |
| 1 | gin T2 场景转真实执行 | **pending**，阻塞于 §4 的 reset 缺陷，待裁决三条路之一 |
| 2 | `crm-gin` 的 `scenarios` 仍为 `false` | 显式 pending，未动 |
| 3 | gin T2 场景条目 | **未登记任何一条**（0 条）。gin 确实支持的 CRUD/分页/404/422 已在 `/tmp/ginprobe-t2` 实测通过（POST 201 / GET 200 / PUT 200 / DELETE 204 / 404 `not_found` / 422 `validation_failed` / `meta.total`+`per_page` 正确），但**多场景套件需要 reset 先修好**，故一条都没有落盘 |
| 4 | `metrics.yaml` / `export.yaml` 的 php 造数按 target 过滤 | **未做**。机制已具备，但既然 gin T2 未转正，现在改这些文件只会产生「已适配 gin」的假象 |
| 5 | 分扩展数字对照 | 待 §7.1 重跑 |

### 附：crm 样例没有 money / quantity 字段

任务清单里 gin 需覆盖的「money·quantity 整数缩放且产物无 REAL·float64」，在 `examples/crm/business.ir.yaml` 上**无对应声明**：`Visit.amount` 是 `integer`，全样例无 `money`/`quantity` 字段。该条若要成为 gin 的场景断言，需要一个带这类字段的样例；gin 侧的**静态**证据在 S7c §3 第 4 项（`amount INTEGER`、产物无 REAL/float64），已实跑取证。

---

## 9. 诊断码变化

无。未新增、未修改、未废弃任何诊断码（`internal/diagnostic/codes.go` 未触碰）。
