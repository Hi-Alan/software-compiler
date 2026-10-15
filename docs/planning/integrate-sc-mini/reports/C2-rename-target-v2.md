# C2 — `target.v2.yaml` → `target.yaml` 与 `templates/<name>.v2` → `templates/<name>`

> 批次：C 批改名**第二部分 C2**（资产去 `.v2`）。C1（`internal/tir2`→`internal/tir` + `*.ir.v2.yaml`→`*.ir.yaml`）已合主线，本批**未重做**。
> 隔离工作树：`/tmp/c2-rename`（`git worktree add --detach … b71f9ea0202443be97043090389fd9832ee07cd3`）。
> 基线：`b71f9ea0202443be97043090389fd9832ee07cd3`（HEAD == 基线）。
> 约束：⛔ 未触碰主线工作区；⛔ 未 merge/rebase；⛔ 未删任何测试/断言；⛔ 未改任何 golden 内容语义。

---

## 阶段 0 — 引用面枚举（只读）

**两种独立手段交叉验证**（避免本机 toybox `grep` shim 的静默假阴性）：
1. Grep 工具（ripgrep 内核）；
2. `/usr/bin/grep -rE` 全仓 + `git grep -c/-o … b71f9ea` 在**基线 SHA** 上取权威计数。

### 0.1 `target.v2.yaml` 字面引用（基线全仓 **437** 命中）

非文档 / 非 agent-memory 的**功能+注释**引用面（20 文件）：

| 路径 | 命中 | 是否在已知清单内 |
|---|---|---|
| `internal/conformance/action_vocab.go` | 5 | ✅ 是（清单明列 `action_vocab.go`） |
| `internal/render/v2/target.go` | 3 | ✅ 是（清单明列 `manifestName`） |
| `internal/conformance/onceabi_test.go` | 2 | ✅ 是（派生自 manifest 名，§4.4） |
| `templates/vue.v2/target.v2.yaml` / `vue-cap` / `laravel` / `laravel-cap` / `gin` | 各 1 | ✅ 是（资产本体，待改名） |
| `templates/laravel.v2/overlays/registry.yaml`、`templates/gin.v2/overlays/registry.yaml` | 各 1 | ✅ 是（派生：`target.v2.yaml` 注释） |
| `internal/conformance/targetlayer.go` | 1（**仅 :26 注释**） | ✅ 是（清单明列「targetlayer.go 注释」） |
| `internal/conformance/targetlayer_behavior_test.go` | 1 | ✅ 是（派生） |
| `internal/conformance/t2_target_filter_test.go` | 1 | ✅ 是（派生） |
| `internal/render/v2/context_reporting_join_test.go` | 1 | ✅ 是（派生） |
| `internal/tir/service.go` | 1（注释） | ✅ 是（派生） |
| `conformance/targets.yaml` | 1（注释） | ✅ 是（脚本/配置层，T1 §4.5） |
| `scripts/acceptance.sh`、`scripts/lib/v2-acceptance-prepare.sh` | 各 1（注释） | ✅ 是（T1 §4.5「仅注释，顺手更新」） |
| `gap.md` | 2 | ❌ 否 — root 分析文档（含过期行号锚），**未改**，见 §未决 |
| `AGENTS-02-decision-model.md` | 1（:75 契约清单） | ❌ 否 — 治理文档，**未改**，见 §未决 |
| `docs/**` + `.workbuddy/memory/**` | 约 414 | ❌ 否 — 历史规划/报告/agent 记忆；C1 亦未改（先例），**未改** |

> ⚠️ **行号核实**：报告与 PROGRESS §1352 曾称 `targetlayer.go:27,155`；实测基线该文件**仅 `:26` 一处注释**引用 `target.v2.yaml`，`:155` 引用**不存在**（此前已被证伪，本批复核一致）。

### 0.2 模板目录 `.v2` 后缀上下文（基线非文档/非 memory **156** 命中，51 文件）

| 路径 | `.v2` 命中 | 是否在已知清单内 |
|---|---|---|
| `internal/render/v2/discover.go` | 3（`.v2` 后缀发现逻辑 + 注释） | ✅ 是（清单明列「discover.go 的 `.v2` 后缀发现」） |
| `internal/render/v2/go_test.go` | 17 | ✅ 是（派生：`"gin.v2"` 字面 + 路径） |
| `internal/render/v2/action_vocab_test.go` | 14 | ✅ 是（派生） |
| `internal/conformance/action_vocab.go` | 6（`+".v2"` 拼接） | ✅ 是（清单明列） |
| `internal/render/v2/target.go` | 5（注释 + `manifestName`） | ✅ 是（清单明列） |
| `internal/conformance/actions.go` | 4（`"vue.v2/overlays/…"`） | ✅ 是（派生：模板目录改名） |
| `internal/render/v2/{plain_list_query,pipeline_frontend_realtemplate,pipeline_frontend,context_reporting,context_cap,composite,action_controller,php,js,go}*` | 各 1–4 | ✅ 是（派生） |
| `internal/analytics/sqlgen_test.go` | 1 | ✅ 是（派生） |
| `internal/compile/compile.go` | 4（2 处 `templates/*.v2` 模板目录语境 + 2 处 `.v2 IR` 语义） | 🟡 部分（模板目录语境改；`.v2 IR` 留，见 §未决） |
| `cmd/scc/main.go` | 3（1 处 `templates/*.v2` + 2 处 `.v2 IR`） | 🟡 部分（同上） |
| `templates/**`（target.yaml / registry.yaml / *.jet / skeleton） | 多处 | ✅ 是（资产本体 + 派生注释） |
| `scripts/acceptance.sh`、`shared/acceptance/led-erp-otc.yaml`、`examples/…/terminal_deny.yaml` | 各 1–2 | ✅ 是（注释，T1 §4.5） |
| `closedset*.go`、`compile*_test.go`、`v2_*_test.go`（Go 内 `.v2 IR`） | 各 1–3 | ❌ 否（语义命名，非模板目录/文件名） |
| `gap.md`（7）、`AGENTS-02-decision-model.md`（1） | — | ❌ 否（markdown，见 §未决） |

**结论**：功能引用面（决定编译/测试是否断裂的部分）**全部落在已知清单及其直接派生范围内**；未出现必须动 `internal/render/v2` **目录名**或 `PipelineV2`/`runV2`/`ProjectV2`/`spec_v2.go` 的情形。超出清单的命中**均为 markdown 文档或 `.v2 IR` 语义短语**，不改（见 §未决）。⛔ 未因本阶段停下来报——功能面未越界。

---

## 阶段 1 — 改动清单

### 1.1 资产改名（`git mv`，415 个 R 条目）
- 目录 5：`templates/{gin,laravel,laravel-cap,vue,vue-cap}.v2/` → `templates/{…}/`；
- manifest 5：`target.v2.yaml` → `target.yaml`（在每个 target 目录内）。

### 1.2 代码/配置/脚本改动（30 个 M）
| 文件 | 改动性质 |
|---|---|
| `internal/render/v2/discover.go` | **发现逻辑**：删除 `.v2` 后缀判据（改为扫描 templates 根下所有子目录）；删无用 `strings` import；注释更新 |
| `internal/render/v2/target.go` | `const manifestName = "target.yaml"`；命名理由注释重写 |
| `internal/conformance/action_vocab.go` | 3 处 `+".v2"` 目录拼接去后缀；2 处 `"target.v2.yaml"`→`"target.yaml"`；注释 |
| `internal/conformance/actions.go` | 4 处 `"vue.v2/overlays/…"`→`"vue/overlays/…"` |
| `internal/conformance/onceabi_test.go` | 2 处 `"target.v2.yaml"`→`"target.yaml"` |
| `internal/conformance/t2_target_filter_test.go` | 1 处同名 |
| `internal/conformance/targetlayer_behavior_test.go` | 1 处同名 |
| `internal/conformance/targetlayer.go` | `:26` 注释 `target.v2.yaml`→`target.yaml` |
| `internal/render/v2/{go,action_vocab,plain_list_query,composite,pipeline_frontend_realtemplate,pipeline_frontend,context_cap,context_reporting,context_reporting_join,action_controller}_test.go` | 模板目录字面量/路径去 `.v2`（`"gin.v2"`→`"gin"`、`tc.target+".v2"`→`tc.target` 等）；注释 |
| `internal/render/v2/{php,js,go}.go` | 注释里 `templates/<lang>.v2/`→`templates/<lang>/` |
| `internal/analytics/sqlgen_test.go` | `"../../templates/laravel.v2"`→`"../../templates/laravel"` |
| `internal/compile/compile.go` | 2 处注释 `templates/*.v2`→`templates/*`（`.v2 IR` 语义保留） |
| `internal/tir/service.go` | 注释路径 |
| `cmd/scc/main.go` | 注释 `templates/*.v2`→`templates/*`（`.v2 IR` 语义保留） |
| `conformance/targets.yaml`、`scripts/acceptance.sh`、`scripts/lib/v2-acceptance-prepare.sh`、`shared/acceptance/led-erp-otc.yaml`、`examples/led-erp-full/scenarios/terminal_deny.yaml` | 注释/配置里的路径与 manifest 名 |

### 1.3 模板内注释（10 个 RM）
`templates/{gin,laravel,laravel-cap,vue,vue-cap}/target.yaml`（命名理由段重写 + 兄弟 target 交叉引用路径）、`templates/{gin,laravel,laravel-cap}/overlays/registry.yaml`、`templates/gin/skeleton/scc/db.go`、`templates/laravel-cap/overlays/methods/list.php.jet`。

**零命中复核（改后）**：`/usr/bin/grep -rE 'target\.v2\.yaml'` + `\.v2` 于**非文档源码/模板/脚本/配置** → `target.v2.yaml` **0 命中**；模板目录语境 `.v2` **0 命中**（`templates/` 整树 `.v2` 零命中）。剩余命中仅：markdown 文档 + Go 内 `.v2 IR` 语义短语（见 §未决）。

---

## 门禁（均在 `/tmp/c2-rename` 内跑）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `go build ./...` | **exit 0** |
| 2 | `./regress.sh conformance presentation.x6` | **PASS**；`checks: 67`；**T0 compiler 67 passed / 0 skipped；T1 target static 0/0；T2 behavior 0/0**（与 §85.3 基线「67 / 0 skipped」一致） |
| 3 | `go test ./internal/conformance/ -run 'TestValueGate' -count=1` | **ok**（`/usr/bin/sqlite3` 在位，无 skip） |
| 4 | `go test ./internal/render/v2/ -run 'TestRenderRealTemplate\|TestRenderFrontend' -count=1 -v` | **32 PASS / 0 FAIL**（真实模板渲染轴，兜底 R1/R2） |
| 5 | `go test ./... -count=1` | **18 包 ok / 1 包 FAIL**：`internal/compile` 的 `TestCompilePipelineFlag` —— **基线 b71f9ea 独立复现同一失败**（见下），**非本批引入** |

> 门禁 2 日志：`/tmp/scc-regress/c2-rename-501/log-78907/conformance.log`（`checks: 67` / `T0 … 67 passed, 0 skipped`）。

### 门禁 5 的失败归因（关键）
`compile_test.go:69: v2 IR-only output must not contain ir/backend.ir.yaml`。
在**基线工作树**（`git worktree add --detach /tmp/c2-baseline b71f9ea`）跑同一测试 → **同样 FAIL，逐字相同**。根因：该测试 `:62` **required** 列表要求存在 `ir/backend.ir.yaml`，`:67` **forbidden** 列表又禁止同名文件 ⇒ 自相矛盾（疑 C1 把 v2 产物名 `backend.ir.v2.yaml`→`backend.ir.yaml` 时改了 required 列表、却漏改 forbidden 列表）。⛔ 本批**未改**此测试（非 C2 范围，且涉及断言），如实上报。

---

## 换口径突变复核（受控对照 · 决定性证据）

**方法**：状态 G（已改名，门禁 1–4 全绿）→ 施加**单一**突变：**仅**将 5 个 `templates/*/target.yaml` 用 `git mv` 反向改回 `target.v2.yaml`（**不动任何代码**，人为制造「改名未完成」坏状态）→ 重跑**同一组**门禁 → 记录变红项 → **还原**（`git mv` 改回，`git status` 干净，仅 `?? regress.sh`）。

| 门禁 | 突变态 | 变红测试 / 报错首行 |
|---|---|---|
| 1 `go build ./...` | **绿**（exit 0） | 编译期不感知资产文件名 |
| 2 `./regress.sh conformance presentation.x6` | 🔴 **红** | `CONF-001 warnings.duplicate-hint: read templates/gin/target.yaml: open templates/gin/target.yaml: no such file or directory` |
| 3 `go test … -run TestValueGate` | **绿**（ok） | 该断言不经 target 清单文件 |
| 4 `go test ./internal/render/v2/ -run 'TestRenderRealTemplate\|TestRenderFrontend'` | 🔴 **红** | `TestRenderRealTemplateFormDerive/vue`、`…/vue-cap`、`TestRenderRealTemplateAddressColumnCell/vue`、`…/vue-cap`：`load target: read ../../../templates/vue/target.yaml: open …: no such file or directory` |
| 5 `go test ./... -count=1` | 🔴 **红** | 失败包：`internal/analytics`、`internal/compile`、`internal/conformance`、`internal/render/v2`（ok 由 18 降为 15）；代表首行 `sqlgen_test.go:170: load target: read ../../templates/laravel/target.yaml: open …: no such file or directory` |

**结论**：**本改名面有闸门覆盖**（门禁 2 与 4、以及门禁 5 的 4 个包会因该改名变红）——**不是「无闸门覆盖」**。这正是 §4 R1/R2 陷阱（`discover.go` 发现逻辑 vs manifest 名耦合）的**可复现实例**。⛔ 未在突变态自行「修好」，原样记录后已还原。

---

## 本轮判级 — **B · 攒批**（原按 A 执行；lead 裁定更正）

> **依据条款**：`AGENTS-02-decision-model.md` **§4「可逆」的判定 第 2 条**逐字列举「**`target.v2.yaml` 词汇表**」为**对外契约** ⇒ 本改名触及该条 ⇒ A 级三条（① 可逆 ② 不触 §2 不变量 ③ 有闸门兜底）**缺第①条** ⇒ 按 §4「三条缺一 ⇒ 降级」分流。因本改名**不阻塞**其余工作，落 **B · 攒批**（写 `OPEN-QUESTIONS.md`，攒批一次问），而非 C。
> **说明**：**C1（同类改名）曾按 A 执行并被接受**；本次判 B 是**规则收紧后**的结果，⛔ **不代表 C1 有误**。
> 注：闸门覆盖已由 §突变复核**实测存在**（非猜测），但第①条不成立，故不足以回到 A 级。

| # | 「本轮 `[自决]`」条目（现判 **B**） | 依据条款 | 影响面 |
|---|---|---|---|
| 1 | `discover.go` 发现逻辑改为「扫描 templates 根下**所有**子目录」（删 `.v2` 后缀判据），删无用 `strings` import | §4：触及对外契约 ⇒ B | 仅 `templates/` 顶层目录可见性；v1 已删，无第二发现器争用 |
| 2 | `manifestName` 常量 `target.v2.yaml`→`target.yaml` + 命名理由注释重写 | §4 第2条（直接触及 `target.v2.yaml` 词汇表）⇒ B | 全 target 清单加载的唯一常量 |
| 3 | 非 markdown **注释**中 `templates/<name>.v2` / `target.v2.yaml` 一并更新（含 `targetlayer.go:26`） | §4 第2条 ⇒ B | 仅注释文本，零运行期语义 |
| 4 | 模板 manifest 头注「命名理由」段重写并**避免字面 `.v2`** | §4 第2条 ⇒ B | 仅 5 份 manifest 注释 |
| 5 | **不改** markdown 与 Go 内 `.v2 IR` 语义短语 | §4：文档零命中无闸门覆盖 ⇒ B/未决 | 见 §未决 |

---

## 未做 / 未决项

1. **markdown 文档的 `target.v2.yaml`/`.v2` 未改**（`docs/**` 约 414 命中、`gap.md` 9、`AGENTS-02-decision-model.md` 2）⇒ 严格「全仓零命中」**未覆盖文档层**。沿用 C1 先例（C1 仅新增自身报告、未改历史文档）。**需 lead 裁决**是否单独出 doc 批，尤其 `AGENTS-02-decision-model.md:75` 的对外契约清单。
2. **Go 内 `.v2 IR` 语义短语未改**（`closedset*.go`、`compile*.go`、`v2_*_test.go`、`cmd/scc/main.go`）：属语义命名（指「v2 管线的 IR」），非模板目录/文件名；T1 §1.4 明确「v2 命名清理（`PipelineV2`/`runV2`/…）」另批。
3. **`tir2` 残留（C1 面）**：模板非 Go 面仍有 `tir2.` 注释 —— `templates/gin/target.yaml:2,103,150,173`、`templates/laravel/target.yaml:2,82,130,210`、`templates/laravel-cap/target.yaml:3,11,12,90,150`、`templates/vue/target.yaml:2`、`templates/vue-cap/target.yaml:3`、`templates/gin/overlays/registry.yaml:70`、`templates/laravel-cap/overlays/policy.php.jet:12`、`templates/laravel-cap/overlays/registry.yaml:74`、`templates/laravel/overlays/registry.yaml:66`、`internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml:21`（+ `gap.md`/`AGENTS-02`）。C1 只保证 **Go 内** `tir2` 零命中；模板非 Go 面遗漏。**本批未改**（属 C1 面，避免范围扩张），建议单独 C1-followup 或并入 doc 批。
4. **`TestCompilePipelineFlag` 基线失败**（`internal/compile` 的 required/forbidden 列表自相矛盾，疑 C1 漏改）⇒ 门禁 5 非全绿。⛔ 未动，报 lead 处置。
5. 未跑 `go vet ./...`（非任务书门禁项）。

---

*C2 改名完成。功能面门禁 1–4 全绿；门禁 5 唯一失败为基线既有（已独立复现）。报告随提交入库。*
