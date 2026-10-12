# 整合计划执行进度与交接（新会话从这里恢复）

> 用途：每轮派发后更新本文件，使新会话无需重读全部报告即可继续。
> 权威索引仍是 `README.md`；本文件只记**当前断点、在途 agent、待裁决项、下一轮建议**。
> 最后更新：2026-10-11 22:1x（**R6/R7 落地：A 批已执行、红灯全清、B 批收敛到单一动作**）
>
> 🔴 **新会话请直接读 §17，它是当前唯一有效的进度依据**（§16 的待决清单已被§17 取代）。
> §17 回答了两个悬置问题：**v2 已是默认管线**（`scc compile` 实测 `endpoints: 3 (v2)`），
> **v1 仍不可删**但阻塞项已从 5 类收敛到 1 个工程动作（§17.4）。
>
> ⚠️ **§17.5 记录了本阶段被推翻的三个错误结论，§17.6 记录了三条方法论教训** ——
> 其中「判定删除清单一律以 `go build ./...` 为准，`go vet` 单包永远不算证据」
> 是第3 次同型事故后固化的纪律。**动手前先读这两节。**
>
> ⚠️ **本轮推翻了 §4 的一半表述。** 四个「待 owner 裁决」里，**两条已实质闭合**（裁决点 1、3），
> **一条性质被更正**（裁决点 2：不是 v1 回归，v1 从未实现该能力），
> **一条维持即可**（裁决点 4）。**真正需要 owner 拍板的只剩一条，且它此前从未被登记：
> `crm-gin` 的 T2 一个场景都没跑、且连 skipped 都不记。**
> 复核证据与派发见 **§16**。

---

## 1. 新会话恢复指令（照做即可）

1. 读本文件 §2–§5。
2. 读 `README.md` §3 任务表 + §4 执行纪律（纪律为强制，不重复抄在本文件）。
3. 用 `git log --oneline -15` 与 `git status --short` 确认在途 agent 是否已落地提交。
4. 按本文件 §4 的裁决状态决定：裁决未闭合 → 先向 owner 要裁决；已闭合 → 按 §5 派发下一轮。
5. 派发 prompt 用 `README.md` §6 模板 + 本文件 §6 纪律速查（skill / shell 陷阱 / 容器白名单）。

---

## 2. 全局状态（按任务表 22 个正式任务）

| 状态 | 任务 |
|---|---|
| ✅ 已交付 | S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a（全批次）、S3c、T12a、T12b、S4（A+B）、S5（A+B）、S5b-B（B-1..B-6）、S6a、S7c |
| ✅ R3 已交付 | **第 6 例架构违规修复**（`f54b8fd` + `589f17a`，lead 已独立复核 grep + golden + 未越界）、**T2 target 过滤机制**（`6786858` + `0b939c7`；gin T2 转真实执行**未交付**，阻塞于 reset inode 缺陷） |
| 🔄 R3 未完成 | **S7a-1** —— 已提交 3 个（`922a4ce`/`6e53109`/`e38533f`），**尚有 1 项阻塞待清**（`zz_probe_test.go` 未删）+ 剩余 2 项（analytics runner、报告补齐）。**接手步骤见 §3.7末** |
| ⏳ 待派发 | S3b 收尾批（SR-01/02，挂裁决点 1）、S6b-B、S6c、S7a-2/3、S7b、PS 接入 v2、PAT-WARN-004/005+KERN-026、i18n §3.2 链接、**gin reset inode 缺陷修复**（裁决 3，需 target 声明层决策） |
| 🔒 待 owner 裁决 | **S3d 切换本体** —— ⚠️ **原 4 个裁决点已复核，剩 1 条真需拍板**（见 §16）。切换动作本身仍需 owner 明确放行（任务书原文「规模中。动手前先请人确认」） |

关键路径：**S3d 切换本体（卡 owner 放行 + gin T2 空洞裁决）** 与 **S7a-1 → S7a-2 → S7b** 两条。

> 🔴 **§2 表的「✅ 已交付 / 🔄 未完成」两行是 2026-10-10 09:20 的快照，已被后续批次超越**
> （S7a-1 已全交付 `db1d818`、GAP-006 已全闭合、`code-drift`/`s7a-2a` 已落地）。
> **以 §16 的 R4/R5 记录为准，不要用这两行判断当前状态。**

---

## 3. 本轮（R1，2026-10-09 晚）在途派发

并行 3 个 agent，文件归属已显式隔离，互不重叠：

| agent | 批次 | 目标 | 拥有文件 | 报告产物 |
|---|---|---|---|---|
| `s5b-b6` | **S5b-B-6** | 把 laravel v2 的 action 六环中 ring 1–5 谓词**真正实现**（当前是 `return null` 透传桩，只有 ring 6 真实现），并新建 `conformance/extensions/actions.x6`（T0/T1/T2），逐 ring 做「篡改→红→恢复→绿」证伪；顺带判定 RC-02 | `templates/laravel.v2/**`、`internal/render/v2/**`、`conformance/extensions/actions.x6/**` | `reports/S5b-B6.md` |
| `s5b-b5` | **S5b-B-5** | vue v2 前端 action 调用面渲染（键集/path 必须来自 L4 wire sources，不得破坏 `TestWireIsReadOnly`）；npm typecheck+build 容器实跑；v1/v2 前端 diff 三分类 | `templates/vue.v2/**`、`internal/render/v2/` 前端渲染文件 | `reports/S5b-B5.md` |
| `s6b-a` | **S6b-A** | i18n 阶段 A：修订/产出 RFC（**仅文档**），必须先裁定「i18n 数据实际存储方式」属 target 词汇表还是编译器机制 | `docs/rfcs/` 下该 RFC、`code-mapping.md`（只追加） | `reports/S6b-A.md` |

硬约束已写入各 prompt：禁止 `git add -A`；禁止改 README 总索引（lead 统一更新）；禁止越界改他人文件。

### R1 结果

| agent | 状态 | 结果 |
|---|---|---|
| `s6b-a` | ✅ **已完成并提交 `6c1678e`**，停在等人审（阶段 B 未动） | 修订既有 `docs/rfcs/RFC-0007-i18n-localization.md`（新增 §11），code-mapping 纯插入 §3.2，报告 `reports/S6b-A.md`。**归属结论**：i18n 物理存储形态/产物语料落盘位置/文件名 = **target 词汇表**（`storage.i18n`、`paths.i18n_*`）；key 体系与发现/合并/校验/回退 = **编译器机制**；locale 集合 = **BIR 顶层应用级**（需 BIR 0.5）。新增 I18N-008..012（reserved）。阶段 B 有 **7 项 owner 前置条件**，最关键：① **BIR 版本推进到 0.5**（与 S6c 争夺同一规范面，时机需 owner 定）；② 待审 D1（locale 是否参与查询/排序）、D2（并发更新粒度）须先闭合 |
| `s5b-b5` | ✅ **已完成并提交 `ecf61c7`**（13 files, +1147/-30） | vue.v2 前端动作面改为逐字消费 `wire.ActionShape`：api.ts 每合约一导出函数（method/path 取自 wire，**删掉了前端自己拼的 `detailPath + '/transitions/' + action`**）；list 行入口按合约挂载、RowOps 空则不渲染 ops 列；form 迁移候选来自 wire cases，**声明生命周期但 wire 无迁移合约即硬失败**；新增 `internal/render/v2/context_frontend_action.go` 与前端词汇表 `labels`（缺条目即失败）。验收：Go 新增 9 测试绿；npm（Docker `node:22-bookworm --pull=never`）led-erp-full 与 crm **CI=0 TS=0 BUILD=0**；后端 `diff -rq backend/` 四样例 0 行；v1/v2 前端三分类 2533 行差异**回归 0**；conformance 全量 PASS（wire 51/0、reporting 77/0、service 66/0、T0 50/0）；两处模板篡改→RED→恢复→GREEN |
| `s7c` | ✅ **主体已交付 `b56ef72`（由 lead 代为提交）** | `templates/gin.v2` 新建 41 文件（target.v2.yaml 词汇+T1 verify+T2 runtime、overlays 主模板/列片段/约束片段/方法片段、skeleton 含自有 go.mod+go.sum）、`internal/render/v2/go.go`（Go 字面量转义，与 php.go/js.go 同构）、`conformance/targets.yaml` 新增 crm-gin + once ABI 金标。架构验收：`grep -rnE '(^|[^a-zA-Z])gin([^a-zA-Z]|$)' internal/ --include='*.go'` 仅命中 go.go:5 注释 ⇒ **未重现 PHP 字面量式违规**。实测：离线 build/vet/tidy 全 exit 0；起服务 POST 201/GET 200/PUT 200/DELETE 204/404 `not_found`/422 `validation_failed`/分页 meta/export/stats 三窗口恒等；money/quantity → INTEGER 缩放整数，产物无 REAL/float64。塞垃圾验证两条：once ABI 改 `GARBAGE_TAMPER`→CONF-001→恢复绿；删 `SCC_UNSUPPORTED` 声明块→GATE RED→恢复绿。⚠️ **T2 场景按 `scenarios: false` 登记 pending**（见下） |
| `s5b-b6` | ✅ **已完成并提交 `8455915`**（24 files, +2287/-59） | ring 1–5 从 `return null` 桩改为真谓词。新增契约通路 `Renderer.Contracts`/`SetActionContracts`/`AppContext.ActionGates`（`internal/render/v2/context_actions.go` 416 行）。ring1 = rbac∩ownership；ring2 = 请求体 ⊆ 输入契约；ring3 = 状态命中 case `from` 且边 guard 成立；ring4 = 闭集谓词或 CEL；ring5 = CEL guard + `terminal_state_deny`/`ownership_deny`。未知算子/未知 guard 族**一律拒绝，不 fail open**。另补两处：update/destroy 的 gate 委派（B-4 只接到 transition/command，两个 guard 族运行时不可达 = 死声明）；修 `ActionController` 缺 `use Controller` import 导致类无法解析 500 的加载缺陷。actions.x6 新建 **T0 18 + T1 2 + T2 9 = 29 全绿 0 skipped**；五扩展全跑 PASS；reporting 77/0、service 66/0、wire 51/0、T0 50/0 零回退；**golden 零漂移**。**lead 独立复核**：产物里 13 处 `return null` 全部位于 `if` 分支内/条件之后（语义=无违反），无一处无条件首行透传 ⇒ 桩态确已消除 |

### B-6 遗留与 lead 裁决

| 项 | 裁决 |
|---|---|
| **RC-02（received_cents 累加）判定** | ⚠️ **不闭合，保持 pending**，但归因已精确：必需件 ① 事务基底**已交付**（effect 与主变更同事务、环失败回滚）；② **声明式累计算子缺**（effect 词汇只有 `service`+`mode`，无算术位、无「写回哪个字段」声明位）；③ **effect 挂 transition 且跨记录写缺**（参数只从请求绑定解析，无目标记录与增量概念）。⇒ **RC-02 不是「S5b 做完就闭合」，② ③ 属新增能力**，直接影响 §4 裁决点 1，需 owner 定：接受 pending 先行切换，还是先补累计 effect 能力 |
| **service.x6 manifest 里那条 `positive_patch` 正例从未被执行** | 🚨 **新发现（第 5 例「声明+注册+无消费」）**：`internal/conformance/runner.go:580` 只调 `RunNegativePatchCases`，正例从未跑；若接上会立刻红，因为 v1 无 `presentation.yaml` 时按设计返回 nil Projection（`compile.go:603`）。service.x6 66/0 的绿**不含这条保护**。已登记，待派小批：接通（需定 v1 nil 的处置）或删除该条目，不得留着当假保护 |
| **逐环证伪（B-6 实测，非推断）** | 篡改 = 在 `gate()` 首行注入 `return null;` 退回桩态，容器内同产物同请求实测：ring2 422→**200 放行**、ring4 422→**200 放行**、ring5 终态删除 422→**204 真删了**、ring1/ring3 403/422 变成**无 code 的裸 abort**；正例仍绿（证明 harness 不是什么都红）。恢复后 PASS |
| **前端扩展点** | B-6 的 actions.x6 **只编译后端目标**，前端面留给下一批：见 R2 第 1 项（已派 B-5b） |

### B-5 遗留与 lead 裁决

| 项 | 裁决 |
|---|---|
| **vue-cap.v2 补 `labels: {export: 导出}`（4 行越界）** | ✅ **接受**，登记为已披露例外。与既有 `icons` 同机制，不补则 `TestCrmCapOnceAbiGolden` 红；且「固定 chrome 文案归 target」与 S6b-A 裁定方向一致。**派生时机重构**（label 解析挪到挂载点）登记后续批，与 S6a/S6b 同批 |
| **任务书 B.5 第 2 条：可投影前置 disable** | ⏸ **确认做不到，暂缓二次派发**。原因已查实：`wire.ActionShape` 不带 preconditions（只在 `capir.ActionContract.Preconditions`），而 `internal/projection/**` 在 B-5 禁改清单内。**不立即派的理由**：`AttachActions` 在 `internal/projection/wire/actions.go:81` 虽不归 B-6，但改 `wire.ActionShape` 会与 B-6 正在构建的 `actions.x6` golden 抢同一表面 → 等 B-6 落地后派（R2 第 1 项）。落地路径见 `reports/S5b-B5.md` §6 |
| **全仓闸门被 gin.v2 卡红** | 🚨 **已升级为最高优先级阻塞项**（非 B-5 问题）。**已确认卡住 B-6（关键路径）**：`regress.sh test ./internal/render/v2` 4 FAIL 全部来自 S7c 在途文件（`TestGoStrEmbedsSafely` = goStr NUL 转义缺陷；`TestGinTargetVocabularyIsACoverageContract` / `TestGinTargetDeclaresOnceServiceABI` / `TestGinTargetVerifyAndRuntimeDeclarations` = `templates/gin.v2/target.v2.yaml` 读不到）。lead 20 分钟前 `ls` 确认该文件存在，现读不到 ⇒ S7c 重构中途留不一致状态。已下硬要求：**每个 commit 必须让树绿**；否则把 `templates/gin.v2` 整体移出扫描路径。**闸门红期间任何 agent 不得做最终全量验收**。已同时通知 B-6：勿把这 4 个红当自己的回归、勿修/删 S7c 文件，改用按名过滤或隔离副本验证 |根因：`templates/gin.v2/skeleton/` 无 `go.mod` ⇒ 其 `scc/query.go` 被当根模块编译，而 gin 不在根 `go.mod` ⇒ `go build ./...` 红，连带拖红 `TestRealV2TargetsLoad`、`TestRenderActionControllerThroughLaravel`、`TestRenderReportingThroughVueV2`；另 `internal/render/v2/go_test.go` 的 `TestGoStrEmbedsSafely` 自身红（`goStr("a\x00b")` 产出不可解析 Go 源码，是 S7c helper 真缺陷）。**闸门红期间任何 agent 不得做最终全量验收** |
| **B-5 给 actions.x6 的 5 条前端断言建议** | 已收，转 B-6：`v2.action_paths_are_wire_paths`（含「产物不含 `'/transitions/' +` 拼装」负例）、`v2.row_entries_follow_the_crud_subset`、`v2.transition_candidates_are_case_derived`、`v2.action_label_is_target_vocabulary`（去 `labels.export` 必须编译失败）、「同一语义不同 `actions:` 声明顺序 → 产物逐字节一致」确定性断言 |
| **未完成项 2**：六样例均无 BIR `actions:` 块 ⇒ command 形态只有渲染层测试覆盖、无 golden 样例差 | 归 **B-6 的「CRM 样例加案例 2 动作与场景」批** |

### R1 追加派发

| agent | 批次 | 目标 | 独占文件 |
|---|---|---|---|
| `s7c` | **S7c** | 新增 Go/gin target（第二后端），严格按任务文件「第二后端的真实等价范围」，范围外显式 pending | `templates/gin.v2/**`（新建）、gin 专有渲染文件、`reports/S7c.md` |

### 🚨 S7c 暴露的两个必须记住的事故（lead 已处置）

**事故 1：并发提交把对方在途改动卷进 HEAD —— 已发生。**
`goStr` 的注册出现在 HEAD 的 `internal/render/v2/pipeline.go:71`，而定义它的 `internal/render/v2/go.go`
**从未提交** ⇒ **HEAD 本身不可构建**。成因：S7c 在 pipeline.go 留了未提交的一行，B-6 随后提交了自己拥有的
pipeline.go，把 S7c 那一行一并卷入。**这正是早先预警的并发陷阱，已实测发生。**
lead 处置：补 `templates/gin.v2/skeleton/go.mod`（嵌套模块使 `./...` 排除它，离线 tidy/build 全绿），
并代为提交 S7c 的产出 `b56ef72`；现 `go build ./...` 与 `go vet ./internal/render/v2` 均干净。
⇒ **新纪律：提交前不仅要看 `git status`，还必须确认自己提交的文件里没有他人的未提交 hunk
（对共享文件用 `git diff -- <file>` 逐条核对）。**

**事故 2：两个会给出假结果的工具坑（已写进 memory）。**
- `regress.sh conformance` **不带参数时一个扩展都不跑**，只打印 `T0 compiler: 50 passed` —— 看起来全绿其实是空的。
  必须显式列出扩展 id：`regress.sh conformance reporting.x6 wire.x6 actions.x6 ...`。
- `/tmp/scc-regress/scc` 是**复用二进制**；别人改完 `internal/render/v2` 后不重建，会看到
  `can't use RowDeleteDisabled as field name` 这类**假故障**，容易被误判成"队友把仓库改坏了"。

### S7c 遗留与 lead 裁决

| 项 | 裁决 |
|---|---|
| **（1）T2 场景跑不了** | ⏸ **保持 `scenarios: false` + 显式 pending**。lead 此前已授权给 `render2.RuntimeStep` 加 `targets:` 过滤并改 `internal/conformance/targetruntime.go`，但 S7c 未收到/未执行且 shell 已死 ⇒ **转为独立批**（R2 第 2 项），不阻塞 S7c 交付 |
| **（2）`ActionGateView` 是 PHP 形状的** | 🚨 **第 6 例架构违规，登记待修**：`internal/render/v2/context_actions.go:167` 硬编码 `"App\\Models\\" + Entity`，`CelTypes` 注释写明「field → PHP scalar map」。由 B-6 的 `8455915` 引入。S7c 的处置**正确**：不在「真实等价范围」内，模板逐条列 `SCC_UNSUPPORTED`，并用 T1 检查 `action_contract_is_declared_not_silently_dropped` 把「承认缺口」这句话本身锁住（删掉即红）。⇒ 修复批归 target 词汇表（R2 第 3 项） |
| **（3）`breakdowns/by_customer_level` 500** | 🚨 **编译器侧真缺陷，已立即派修复批**（在途）。三处：范围谓词 `created_at` **未加表别名**（维度带 JOIN → `ambiguous column name`）、`CAST(... AS CHAR)` 是 **MySQL 拼写泄漏**、**`status IN (?)` 只绑一个占位符**。**与 target 无关，laravel 同样中招** ⇒ S4-B 的 reporting 能力在该形状上从未真正工作。**直接动摇 S3d「已交付新增能力不回归」判据**。修复批必须回答：reporting.x6 77/0 与双方言 golden 26/26 **为什么没抓到**，以及新增覆盖是否真堵住（附塞垃圾证据） |

### R2 派发与结果

| agent | 批次 | 状态 |
|---|---|---|
| `s5b-b5b` | **S5b-B 前端收尾批** | ✅ **已完成并提交 `ea9b6b1`**（9 files, +1405/-22）。① 可投影前置 disable：`wire.ActionShape` 增 `Preconditions`（**结构上没有 expression 字段槽**，不可能把 CEL 带下去），`AttachActions` 按 `p.Form != "predicate"` 只投影闭集形态，其余只发 `EXPR-PROJ-002`（Info）后 continue；反例已先红后绿。② 前端编译：10 算子闭集各生成互不相同守卫，未知算子/缺值/空 one_of 一律报错；多前置取 `(a || b)`；`list.vue.jet` 的 `:disabled` **同时在处理函数里落 `if (<expr>) return`**（禁用是提示不是栅栏）。③ actions.x6 接入 `FrontendTarget="vue-tdesign"`，5 条 `v2.*` 断言注册于 `internal/conformance/actions.go:475/478` 等处，**每条都有反向**（`tamperTemplates` + `expectFrontendCheckRed`，且篡改文本不存在时直接报错，防止反向退化成第二个正向）。验收：`conformance actions.x6` PASS（T0 73/0、T1 3/0、T2 9/0、0 skipped）；wire 51/0、reporting 77/0、service 66/0、T0 50/0 零回归零漂移；npm crm + led-erp-full TS=0 BUILD=0；后端六样本 0 变化，前端仅四个生命周期样本 `*Form.vue` 变（全是 disabled 字段） |
| `breakdowns 修复批` | 修 `breakdowns/by_customer_level` 500 | 🔄 在途。已按负例先行落地 `internal/render/v2/context_reporting_join_test.go`（4 个当前必红的测试，涉及 `storage.key_cast` 词汇表 ⇒ CAST 拼写正被移到 target 词汇表）。已授权其改 `internal/conformance/negativepatch.go`：传 `pipeline` + 新增 `expect_backend_artifact_contains` / `absent_backend_artifact_contains`。**其实跑由 lead 代做**（该 agent 侧 shell 持续 SIGTERM） |
| `s7c`（终态） | **S7c 完整交付，5 个提交全绿** | `b56ef72`（lead 代提交）+ `c0795c9` + `794cb36`（gin 声明 `storage.key_cast` 方言臂）+ `eda4699`（删重复 key_cast）+ `a34cf57`。最终验收：`conformance targets.x6` **T0 50/0、T1 18/0、T2 13/0**（T1 由 12 增至 18，含 gin 的 go_mod_tidy/go_build/go_vet/migrations/action_contract_is_declared_not_silently_dropped 与 once_abi）；`reporting.x6 service.x6 actions.x6` T0 116/0、T1 3/0、T2 9/0；`presentation.x6 wire.x6` T0 78/0；既有 crm/crm-cap/quote-to-cash/procurement **基线未回退**；最后一次 targets.x6 在最终提交之后复跑仍 PASS。两条塞垃圾：once ABI 改 `GARBAGE_TAMPER`→CONF-001→恢复绿；删 `SCC_UNSUPPORTED` 声明块→`GATE RED`→恢复绿。架构：`internal/` 内 `gin` 仅命中 `go.go:5` 注释。⚠️ 自报失误一次：补 `storage.key_cast` 时只在 `internal/` 搜键名、未搜 `templates/gin.v2/` ⇒ 与 gp-6 已写的段重复 ⇒ `target.v2.yaml` decode 失败、闸门红；删重复段后转绿（报告 §4.4） |
| `t12b` | **T12b 新增能力迁移覆盖** | 🔄 在途（依赖 T12a/S4-B/S5b-B 均 ✅ 后派出）。已告知：勿把修复批那 4 个红当回归、勿动 `internal/conformance/negativepatch.go` 与 `internal/render/v2/**` |

| `t12b`（终态） | ✅ **已完成并提交 `4a2180c`**（5 files, +603） | 新增 4 条 T2 行为场景：610（**Service effect 真的被分派**：现有 9 个场景全以拒绝结束、ring6 在 effect 循环前返回 ⇒ 「放行后直接 return ok、从不解析 service 契约」的控制器能让 actions.x6 继续全绿；改由 once 宿主实现盖章 `remark=EFFECT-RAN` 并经读端点读回，**判的是 effect 写的数据**）、620（effect 盖章后抛异常：422 `service_error` **且** remark 仍是 seed ⇒ 把「effect 与主变更同事务」钉成可观察事实）、700（键集 == `wire.read_shapes.Order.get_keys` 双向比较）、720（属主 manager 200、持同样 read grant 的 sales 403 ⇒ 拒绝可归因于**行**而非授权集）。验收：reporting 77/0、service 66/0、wire 51/0、**actions.x6 T0 73/T1 3/T2 13（基线 9 → +4）**，0 skipped，零回归。四条塞垃圾全部实测变红后恢复（610→`remark EFFECT-RAN want seed`；620→`422 want 200`；700→`no read shape for GhostEntity`；720→`403 want 200`）。§6 九条显式 pending 无静默豁免。⚠️ 一次**恢复事故已修**：620 的恢复正则 `s/^      status: 200$/…/` 同时命中第二步 GET，误改成 422，已手工改回并复跑确认 |

| `t12b 续批` | ✅ **已完成并提交 `34e497e`**（11 files, +309/-19） | **先证真后修**（按 lead 要求，未直接改）：容器实跑两处——语言层最小复现 `execute(int $order,…)` 接 `[["3"],"x"]` → TypeError；**产物层**用编译器生成的 Contract + seeded once 实现（未改一字）同组实参调用 → `TypeError: Argument #1 ($order) must be of type int, array given`。**修法**：以 `selection` 为来源的 binding 若其 `param` 正是某 effect service 的声明入参 → **CAP-023** error；**不做**取首元素（会把建模错误变成不可观测的运行时数据错误）。**关键的一半**：新增正例 `TestActionSelectionBindingFeedsNoServiceInput` 证明**不命中 service 入参时 selection 绑定仍合法**——门（ring 6）与 service 调用是两个不同消费者，没有这半 CAP-023 可被「一律拒绝」满足，那就删掉了 ring 6 的 selection 面而不是守住它。号位 CAP-023 查重为空号（008/009/010 是 reserved 不挪用），已注册 `codes.go` + code-mapping §4.7。**逆变已改回**严格 `int $order` 且 T2 仍 13/0 ⇒ 修复生效。T0 73→74。lead 已核实：CAP-023 在 codes.go 与 code-mapping.md 各 1 处；`int\|array` 仅存于 610 注释 |
| `gp-6 正例机制（选项 A）` | ✅ **已完成并提交 `e2ca2ce` + `e523262`** | reporting.x6 **77 → 79**。机制增量：`runPositivePatchCase` 现在把 `tc.pipeline` 传进 `compile.Run`（**根因：字段早就在 `manifestTest` 上，但结构体里没有搬运，于是每条声明 `pipeline: v2` 的正例都被静默当 v1 编译**）；新增 `expect_backend_artifact_contains` / `absent_backend_artifact_contains`（既有 `absent_frontend_mentions` 的后端孪生：前者读 IR 形状=编译器**决定**了什么，这两个读产物文本=编译器**发出**了什么）；对 `pipeline: v2` 条目在断言完 `expect/absent_codes` **之后**短路到产物断言（顺序刻意，v2 条目不会因短路丢掉诊断断言）。`runReportingX6` 接 `RunPositivePatchCases`。**三条断言各自独立证伪**：① `reportingColumn` 改回裸列名 → expect 臂报「no file contains visits.created_at >= ?」；② **单独证禁止臂不是死的**——把 absent 临时指成产物里确实存在的 `SUM(visits.amount)`，报错**指名文件**；③ 去掉两臂 `COALESCE` → `rpt.null_group_lands_on_the_empty_key` 变红。回归：presentation.x6 **77/0 前后一致**（硬闸门）、service 66/0、wire 51/0、targets.x6 PASS（31m46s，T0 50/T1 18/T2 13）、`go test -count=1 ./...` 无 FAIL。断言里**无任何方言类型名**（CHAR/TEXT 一个都没有），只读 `COALESCE(CAST(` 这层与方言无关的契约 |
| `gp-6 续批` | 🔄 在途 | **service.x6 死正例：lead 裁决接线**。根因已由 gp-6 查明：即使接上，在 Pipeline 传递修好之前它也是死的（v1 管线上断言 v2 才有的 CAP-015/016）。要求：接 `RunPositivePatchCases`，**并用探活实验证明它现在会变红**（只有能变红的断言才算接活，否则等于又造一条恒真保护）；若红则停下报告不得改断言。wire.x6 只调查不接线 |

### 🚨 第 7 例假保护 + 两条新纪律（均来自 gp-6，lead 已采纳）

**第 7 例：声明 + 注册 + 结构上不可达。**
`service.x6` 的 `svc.000_base_compiles` 声明 `absent_codes: [CAP-011..022]`，但：
① 这 11 个码在 `internal/diagnostic/codes.go:316-334` **全是 `SeverityError`**，任何一个真响就编译失败，
`compileErr != nil` 分支先返回；② `absent_codes` 的循环在它**后面**，永远轮不到；③ base 样本不发任何诊断
（把 `expect_codes` 改成 `[PAT-RPT-WARN-001]` 报 `expected PAT-RPT-WARN-001, got no diagnostics`）。
⇒ **真实守卫是「编译必须成功」，`absent_codes` 是装饰性清单。绝不可登记为「CAP-011..022 已被保护」。**
若将来某 CAP 码降级为 warning，该臂才第一次有机会执行。
已接线（`2398a74`，service 66→67）并证伪：临时加触发 CAP-011 的坏名字 patch → 两次均报
`positive case failed to compile: CAP-011`；移除后两次回 67/0。**它现在会红，不是恒真保护。**
对照：reporting.x6 那两条的 `absent_backend_artifact_contains` 是**单独证伪过**的（报错指名 `VisitController.php`），
可以算已保护；service.x6 这边没有对应证据，**不作同等登记**。

**wire.x6 无死条目**：`runWireX6` 同样只跑负例，但 wire.x6 manifest 的 `positive_patch` 条目数 **= 0**
（`negative_patch` 1 条）⇒ 没有正例可跑，接线是空操作，不存在缺口，S3c 面不受影响。

**新纪律 A：关键结论一律连跑两次一致才记录。**
起因：service.x6 中途出现过一次 `positive case failed to compile: no diagnostics`（零诊断的编译失败），
一度被怀疑是 `absent_codes` 加了未注册码；隔离后发现同一份 manifest 连跑两次全绿 ——
真实原因是 S6a 正在改写 `templates/vue.v2/**` 与 `internal/render/v2/context_frontend*.go`，
**中途状态被别人的编译读到**。⇒ **共享 worktree 下并行 agent 时，单点取证不可信；
单点结果只能当线索，不能当结论。**

**新纪律 B：`find -maxdepth N` 的否定性结论必须覆盖实际深度。**
gp-6 曾用 `find -maxdepth 5` 搜 `/Users/edo` 得出「regress.sh 不存在」，实际路径深度是 6 ⇒ 静默漏掉。
这与 BSD grep 的 `\|` 假阴性是同一类错误。（gp-6 在报告 §8.4 **自曝**了这条误报，非被抓。）

⚠️ **澄清一条误报**：gp-6 报「`regress.sh` 原路径已失效」，lead 核实**脚本仍在**
`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`（9824 字节）。`/Users/edo/.Trash/regress/` 是更早的旧副本，不要用。
⚠️ **待复核**：gp-6 采样期间看到 `actions.x6` 红（`command_effect_invoked` → `field rows is not in the input contract`），
但 T12b 的 `34e497e` 声称已把 `rows` 补进请求体且 T2 仍 13/0 —— 两者矛盾。**lead 正在用新编二进制独立复核当前 HEAD**。

### T12b 报出的三条结构性发现（lead 已登记，两条影响后续派发）

| # | 发现 | 处置 |
|---|---|---|
| 1 | **selection 绑定 → 单引用 service 入参没收敛（真缺陷候选）**：`bindInputs` 把 selection（**数组**）原样喂给签名 `int $order` 的 service，产物 PHP 抛 `TypeError`。T12b 用 PHP 参数逆变 `int|array` **绕开**了它，并自标「这是掩盖不是修复」 | 🔄 **已派 T12b 续批修**。lead 已定修法方向：**声明层显式拒绝 + 新增诊断码**，**禁止**「绑定时静默取首元素」（那会把建模错误变成不可观测的运行时数据错误）。并要求修完把 `int\|array` 改回严格 `int` 复跑，若红则说明修复没生效 |
| 2 | **扩展 id 在 `internal/conformance/runner.go:104` 是硬编码闭集** ⇒ 新增扩展必须改该 Go 文件，故「只改 `conformance/extensions/**`」的授权下**无法新建扩展**；且 `reporting.x6`/`service.x6` 只走 `RunNegativePatchCases`、**没有运行时通道**，只有 `actions.x6` 的 `scenarios/` 被 `actions.go:307` 驱动 | 登记为**派发前置约束**：后续凡涉及新建扩展的任务，授权里必须显式包含 `runner.go`；metrics/export 的新增行为覆盖只能落 `examples/*/scenarios/` |
| 3 | **CLI 坑**：`--extension` **一次只吃一个值**，`--extension reporting.x6 service.x6` → `unknown conformance argument: service.x6`，必须逐个重复旗标。（注：`regress.sh conformance a b c` 能跑是因为脚本内部逐个重复旗标，裸 `scc` 不行） | 已登记，后续裸跑 `scc conformance` 必须逐个 `--extension` |

⚠️ **lead 本人刚踩了一次已记录的 grep 陷阱**：用 `grep -c "a\|b\|c"` 校验断言是否落盘，BSD grep 不支持 `\|`
⇒ **静默返回 0** ⇒ 一度误判「断言没落盘」。改用 `grep -E` 后确认存在。**凡「或」检索一律 `grep -E` 或 Grep 工具。**

### 🚨 新增两项环境阻塞（不是代码回归，但会污染所有一致性取证）

1. **npm 离线 cache 里 `@vue/language-core` 包不完整** —— `Cannot find module '../utils/unicode'`。
   仓库树内无 node_modules，是一致性运行时从 npm 离线 cache 安装的；凡是含**前端 typecheck** 的条目
   （`*.vue-tdesign.typecheck_and_build`、`*.vue-cap.typecheck_and_build`）都会因此中止。
   S7c 与 T12b 均已撞到。**绕开办法**：`--level 2`（输出会出现 `no frontend target requested`）。
   ⇒ 凡受影响而未能取证的 T1 前端断言，**必须在报告里显式登记为「未验证/环境阻塞」，不得写成通过**。
2. **本机 shell 周期性全端口 SIGTERM**（约 09:39–09:53、10:15–10:27，lead 侧一个 `find` 也被 137）。
   成因是多 agent 并行跑 docker/conformance 的资源竞争。⇒ 长命令一律后台跑；agent shell 死了就把命令清单
   发给 lead 代跑，**不得硬跑，也不得因无法实跑而降级交付（把未验证写成已验证）**。

### breakdowns 修复批：已交付并提交 `a398a54`（lead 代提交，agent shell 11:12 起死）

- **根因**：查询组合层写裸列名。新增 `reportingColumn(relation, column)`，窗口谓词/scope 谓词/聚合对象列/
  分组列全部带所属关系前缀。分组列归属依据**既有 TIR 契约**（`tir2.Breakdown.GroupColumn` + `lowerViaChain`
  的 via 别名），不是在 Go 里嗅探字符串。
- **方言归位**：`StorageDesc.KeyCast` + `KeyCastExpr(dialect)`，抽出 `dialectSpelling` 供 `BucketExpr` 复用；
  三家 target 各声明 `storage.key_cast`（sqlite=TEXT、mysql=CHAR，各用自己引擎的类型名）。
  **`internal/**` 内已无任何 SQL 类型名，缺方言臂即 build failure。**
- **取证**：gin 500→200；MySQL 8 `ERROR 1052`→`vip 15 / normal 7`；laravel 500→200 且与 `deal_total=22` 守恒；
  双方言 golden PASS；塞垃圾（改回裸列名）→ `exit=1 ambiguous column name` → 恢复 `exit=0`。
- **第 3 条主张被实跑推翻**：`status IN (?)` 少绑占位符 **不成立** —— 占位符数与绑定数都跟随 `len(Values)`，
  观测到的单个 `?` 只因样例是单值 `one_of: [done]`；改成两值后实跑 `IN (?, ?)` + 两个绑定。
- 🚨 **「跑了也不会红」（第 6 例假保护，且性质最重）**：修复批在**未修复**的代码上先加 golden 断言，它是**绿的**。
  两条原因缺一不可：① 用的 `all_time` **无界窗口根本不产生窗口谓词**，`created_at` 一次都没进 SQL；
  ② golden 的 `customers` 表只有 `id`/`level`，与 `visits` **无同名列**。
  ⇒ **S4-B 那份 golden 的缺口不是「少跑一个区域」，而是「跑了也不会红」——schema 从未构造出列冲突。
  加断言条数修不了这类缺口。** 这句将原样写进 S3d 判据输入。
- 闸门：`go test -count=1 ./...` exit 0（18 包）；reporting.x6 77/0；wire/service/actions PASS；targets.x6 PASS。
- ⏸ **reporting.x6 正例机制（选项 A）已授权但未执行**：agent shell 已死，机制改动必须实跑取证，
  故要求其等 shell 恢复再做，否则由 lead 转派。

### T12b 部分结果（lead 代跑）

`--level 2 --extension actions.x6` → **scenario 620 `command_effect_rollback` 红**：
`POST /api/orders/commands/archive_orders (role sales) returned 422, want 200`，
响应 `{"code":"service_error","message":"effect_failed_on_purpose"}`。
归因（待 T12b 确认）：场景第一步期望 200，但 prepare 安装的宿主 impl 在第一次调用就抛了 ——
两个请求若共用同一个 impl，「先 200 再 422」逻辑上不成立，需要两个 impl 或拆两个 scenario。
另：conformance **遇错即停**，故 610/700/720 是否通过**尚未可知**，不得计入已验证。

### S6a 的三项越界（lead 裁决：全部显式 pending，不扩文件归属）

| 项 | S6a 实测 | 裁决 |
|---|---|---|
| **dashboard 呈现** | PS 视图种类闭集只有 `list\|form`（`internal/prespec/types.go:15`、`internal/presentation/spec.go:86`），且 **PS 只在 v1 管线被消费** —— `runV2`（`internal/compile/compile.go:239` 起）**全程不读 `presentation.yaml`**，`presentation.Project` 取的是 v1 `tir.FrontendIR` | ⏸ **单独一批「PS 接入 v2（含 dashboard）」**。本质是「PS 接入 v2」整块（prespec/presentation/compile/tir2），不是加一种视图。**lead 追加理由：S3d 切换裁决未下，此时动 v2 管线核心风险高于收益** ⇒ 等 owner 对 S3d 裁决后派发 |
| **PAT-WARN-004 / PAT-WARN-005 / KERN-026** | `internal/diagnostic/codes.go` **零命中**（全库只有 code-mapping.md 里三行映射）；触发面还需 `internal/prespec/**`、`internal/projection/**`、`internal/bir/actions.go` | ⏸ **第 8 例「已登记零实现」**，登记为独立批。处置原则不变：**要么接通要么删**。接通需跨四处，lead 不因顺手而跨面扩权（本轮多次事故的根因）。授权清单已写进 PROGRESS |
| **`expect_frontend_artifact_contains` 缺失** | `negativepatch.go` 只有 `absent_frontend_mentions`，无前端正向产物断言 | ⏸ 归 **gp-6 下一批**（它拥有 `negativepatch.go`，已加后端孪生 `expect/absent_backend_artifact_contains`）。S6a 的呈现形状断言**保持落在 Go 单测**（`context_frontend_shape_test.go`），不改 |

| `s6a` | ✅ **已完成并提交 `1cec514`**（10 files, +724/-44） | ① **labels 派生时机重构达成**：registry 新增 `action_mounts` 闭集 `{collection, row}`，`frontAction` 不再解析 label（只记 `LabelKey`），挂载点才解析 ⇒ vue-cap 那 4 行 `labels:` **已删除**且 `TestCrmCapOnceAbiGolden` 绿。判据按 lead 给的「移除后仍红说明没到位」：重构前删→红 `labels.export is not registered`，重构后删→绿；且 vue.v2 缺 `labels.export` 仍硬失败（保护没变弱）。② **行级命令/selection UI**：选择列 + 批量入口（`{param: selectedRowKeys}`，空选禁用）+ 可逐行填充时的行级入口；行填不出的绑定**不强行挂载**（"页面没有的值不发明"）。③ **呈现形状断言**新建 `context_frontend_shape_test.go`（列形状逐条 + 声明顺序 + address 六平面 cell join，各带反向半边）。验收：`go test -count=1 ./...` exit 0；T0 50/0、wire 51/0、reporting 79/0、presentation 77/0、actions.x6 T0 74/T1 3/T2 13、五扩展聚合 T0 148/T1 3/T2 13、0 skipped；**六样例产物 `diff -rq` 0 文件差异、golden 零漂移**；塞垃圾 6 条全先红后绿。⚠️ **service.x6 是 67 不是派发单写的 66** —— 用 `git archive HEAD` 编出的改动前副本实测**同为 67** ⇒ +1 非本批引入（属 gp-6 接线） |
| — | ✅ **lead 独立复核通过（终态）** | 树绿状态下：`go build ./...` 干净；`go test -count=1` 对 `internal/render/v2`、`internal/projection`、`internal/projection/wire`、`internal/conformance`、`internal/diagnostic` **五包全绿**。**actions.x6 矛盾记录最终定性：之前的红不是 T12b 回归，是 S6a 未提交的中途状态（`action_mounts` 未落地）污染**；S6a 提交后已消解。 |

## 3.1 本轮终态闸门（lead 实测，非自报）

`/tmp/scc-regress/conformance.log`（07:48 完成，五扩展聚合）：

```
extension: actions.x6 / presentation.x6 / wire.x6 / reporting.x6 / service.x6
T0 compiler:        148 passed, 0 skipped
T1 target static:     3 passed, 0 skipped
T2 behavior:         13 passed, 0 skipped
```

其中 actions.x6 的 T2 含 T12b 全部四条新场景（`command_effect_invoked`、`command_effect_rollback`、
`runtime_keyset_after_authorization`、`row_level_denied`）——**全部绿**，
`command_effect_invoked` 的 `field rows` 争议至此闭合：确属并发污染，非回归。

**未复跑**：`targets.x6`（约 32 分钟，docker 密集；gp-6 在本轮跑过一次 PASS：T0 50/T1 18/T2 13）。
建议下一轮开跑前补一次，作为切换前的最终快照。

## 3.2 「subagent 是否陷入无效循环」核查（2026-10-10 08:51）

**结论：没有。所有 subagent 均已完成/终止，无一在空转。** 三条独立证据：

| 检查 | 结果 |
|---|---|
| 进程列表（`ps`） | **无任何** `scc conformance` / `go build` / `docker` / `node` 进程 |
| 日志写入（两次 `stat` 间隔 2s） | `/tmp/scc-regress/conformance.log` mtime 与 size **均未变**（停在 07:48:32） |
| `TaskList` / `git status` | 任务列表**为空**；工作区除 lead 自己的 `PROGRESS.md` 与 `.workbuddy/**` 外**无在途改动** |

⇒ 早先看到的 `F17Mlx`、`agent-35c6f0f8f6ce44fc` 是**残留的任务记账**，不是真在跑；实际工作已于 07:48 完成。

⚠️ **由此新增一条判据**：**后台任务列表可能残留已结束/被回收的任务**（本轮还出现过一次后台复核任务被系统回收、
结果静默丢失）。判断 agent 是否空转，一律以 **① 进程是否存在 ② 日志文件 mtime/size 是否变化** 为准，
**不要以任务列表状态为准**。

### ⚠️ 一条登记需要修正：npm 环境故障本轮**未复现**

早前登记「`@vue/language-core` 包不完整 ⇒ 前端 typecheck 无法取证」：S7c 撞过一次、lead 代跑 T12b 时撞过一次。
**S6a 本轮实跑 `t1.action_verify.actions.vue-tdesign.typecheck_and_build` 两次独立运行均绿**，
带选择列/`selectedRowKeys` 的产物真的过了 npm typecheck + build ⇒ **不需要标「未验证/环境阻塞」**。
修正后的登记：**该故障曾出现两次但未复现，成因未查明**。⇒ 后续任何人再撞到，必须**当场报告**
（附完整报错与产物特征），不得默认沿用「环境故障」这一结论直接跳过；也不得反过来假定它已消失而不做取证。

### 第 9 例「已定义无消费」（S6a 发现）

`list.vue.jet` 里 `.em-*` 四个 emphasis 样式类**已定义但无任何产物引用** ⇒ v1 的 emphasis 语义在 v2 侧从未落地。
与 dashboard 同因（PS 不在 v2 管线），**归「PS 接入 v2」独立批**一并处理。

### 待 owner 新增裁决（来自 S6b-A，累积到 §4）

| # | 裁决点 | 说明 |
|---|---|---|
| 5 | **BIR 0.5 的推进时机** | `locales:` 顶层段需 schema + `validate.go:41 supportedVersions` + drift guard 同步；**S6c 也在动 BIR 概念**，两者需统一批次或明确先后 |
| 6 | **KERN-023/024/025 号位 drift** | code-mapping §4.2 的 BIR-033/034/035 映射以 sc-mini `i18n:true` + 名为 `i18n` 的 JSON 列为前提，父项目已裁决不采用 → 三条件不可表达。与既有 KERN-015/016 同类，处置需定调 |
| 7 | **动态轨待审 D1/D2** | D1（locale 是否参与查询/排序）、D2（并发更新粒度）须在 S6b-B 前闭合，否则被迫由存储方式反推（任务文件明令禁止） |
| 8 | **`docs/patterns/i18n.md` §3.2 悬空引用** | 引用「RFC-0007 §4 A.1」，该处不存在；应指向 RFC-0007 新增 §11.6。修链接需单独路由 |

### 已固化到 prompt 的既有事实（避免 agent 重复推断或走偏）

- B-4（`d6a6f6d`）后：Go 侧 `internal/render/v2/actiongate.go` 六环**编排器是真的**，但生成产物
  `templates/laravel.v2/overlays/action_controller.php.jet` 的 ring 1–5 为透传桩。
  含义：**桩态下端点永不拒绝 → conformance 会假绿**，故 B-6 必须做证伪而非只看绿灯。
- S3c 已确立「四套 v2 模板只读 L4」，有 `TestWireIsReadOnly` 护栏，B-5 不得破坏。
- RC-02（received_cents 累加 / 声明式累计 effect）归属 S5/S5b，B-6 **只判定不扩范围**。

---

## 3.5 R3 派发（2026-10-10 09:20）

### 派发前实测基线（lead 实测，非自报）

| 检查 | 结果 |
|---|---|
| 工作区 | `git status --short` 仅 `PROGRESS.md` + `.workbuddy/**`；**无在途 agent 改动**（R2 三个 agent 均已落地提交） |
| HEAD | `1cec514`（S6a） |
| `regress.sh build` | exit 0 |
| `regress.sh test ./internal/render/v2 ./internal/projection/... ./internal/conformance ./internal/diagnostic` | **四包全 PASS**（R1 记录的「全仓闸门被 gin.v2 卡红」已消解） |
| 三条遗留缺陷是否真实存在 | **均已复核为真**（非过时记录）：`context_actions.go:167` 的 `"App\\Models\\"` 硬编码在位；`internal/analytics`、`cmd/agui-emit`、`analysis.yaml` 在 WT 中**确认不存在**（S7a 未开工） |
| sc-mini 参考实现 | `internal/analytics/`、`internal/analyticshost/`、`cmd/agui-emit/`、`examples/agent-analytics/acceptance/`（24 负例）**齐备** |

### R3 三个批次（并行，文件归属互斥）

| agent | 批次 | 目标 | 拥有文件 | 报告产物 |
|---|---|---|---|---|
| `s7a-1` | **S7a-1** | 分析轨编译期部分**第一批**。① 证明分析词汇与 S4 reporting 闭集是**同一份**（唯一权威定义 `internal/pattern/reporting.go`，**禁止复制第二份**）② `scc analytics` 子命令骨架 + BIR→CapIR 语义快照 + 授权裁剪（sensitive/write_only/越权拒绝，已授权无 PS 消费字段可查，finance/sales 差异化）③ 24 负例中词汇/加载/授权相关部分迁 `analytics.x6` | 新建 `internal/analytics/**`、`conformance/extensions/analytics.x6/**`、`cmd/scc/**`（analytics 面）、`internal/conformance/runner.go`（仅加扩展 id 一行）、`reports/S7a-1.md` | `reports/S7a-1.md` |
| `gate-vocab` | **第 6 例架构违规修复** | 消除 `context_actions.go:167` 的 `"App\\Models\\"+Entity` 与 `celPHPScalar` 的 PHP 标量字面量。归 target 词汇表，三套 backend target 各自声明，**缺声明即 build failure**（禁止静默回退）。沿用 `a398a54` 的 `storage.key_cast` 先例模式 | `internal/render/v2/context_actions.go`、三套 `target.v2.yaml`、`actions.x6/**`、`reports/S7c-followup-gate-vocab.md` | 同左 |
| `t2-targets` | **T2 target 过滤** | 给 `render2.RuntimeStep` 加 `targets:`（空=全部生效）+ 改 `targetruntime.go` 执行侧；把 gin 的 T2 场景从 `scenarios: false` 改为**真实执行**（S7c 遗留项，lead 此前已授权但 S7c 未执行，本批移交） | `internal/render/v2/target.go`、`internal/conformance/targetruntime.go`、`targets.x6/**`、`reports/T2-target-filter.md` | 同左 |

**为何不派 S3d**：S3d 仍卡在 §4 的 4 个 owner 裁决点，未闭合前不动切换本体。
**为何不派 S6c/S6b-B**：S6c 与 S6b-A 的 BIR 0.5 争夺同一规范面（§4 裁决点 5，未裁）；S6b-B 需 owner 先批准 S6b-A。
**为何不派 S3b 收尾批（SR-01/02）**：它挂 S3d 裁决点 1，切换规则未定前做可能白做。

### R3 派发时固化的既有事实（避免 agent 重复推断）

- `internal/render/v2/` 的 action gate 六环谓词**已是真实现**（B-6 `8455915`），ring 1–5 不再是 `return null` 桩；lead 已逐处复核 13 处 `return null` 全在条件分支内。
- `a398a54` 已把 SQL 方言拼写移出 Go（`StorageDesc.KeyCast` + `dialectSpelling`），`internal/**` 内已无 SQL 类型名 —— **`gate-vocab` 必须沿用同一模式，不得造第二份映射**。
- RFC-0017 批次 2 裁决：**舍入按 target 声明**（`target.v2.yaml` 的 `numeric.rounding`），`numeric_input.php.jet` 有 `narrow()`。`celPHPScalar` 迁移前须先查现有 target 词汇表是否已有可复用段。
- v2 闭集需注册（`internal/render/v2/registry.go`），新增取值**必须改变产物**。
- `conformance` 不带扩展参数时只跑 T0 —— 必须显式列 id，否则误判全绿。
- `regress.sh conformance <ext>` 已内部逐个重复 `--extension`；裸 `scc conformance` 必须逐个重复旗标。

---

## 3.6 R3 过程中的 lead 裁决（2026-10-10 09:40）

两个 agent 上报阻塞级问题，lead 已核实并裁决。**核实方式：lead 亲自读代码，未采信自报。**

### 裁决 1：S7a 诊断码族 —— **复用已预留 `PRES-*` 号位，不开 `AN-*` 族**

`s7a-1` 报「需新增 18 个诊断码」，并问是否可新开 `AN-*` 族。
**lead 核实结论：S2a 交付时已在 `code-mapping.md` §4.12 为 S7a 预登记了 13 个号位**，
每行末列均写「S7a 落地」：`PRES-043..047`、`PRES-061..066`、`PRES-068`、`PRES-069`（`PRES-067` 缺号）。

| 判断 | 依据 |
|---|---|
| 新开 `AN-*` = **制造号位 drift** | 与已登记的 KERN-015/016（指向未注册号位）、ACT-001/002（号位重定义）同类 |
| 映射表处置列写的是「**映射**」 | 号段保持，只做落地，不是新分配 |

⇒ 裁决：优先复用预留号位；找不到对应语义者**停下报告**，不得自行开族。

### 裁决 2：`internal/pattern/reporting.go` 只读约束**放宽为「可追加导出 accessor」**

`s7a-1` 报闭集变量未导出，若不复制一份就得改 `internal/pattern/reporting.go`。
**lead 认定这是机制缺口，不是「所以该复制」的许可**（复制即违反「同一份定义」硬判据）。
⇒ 授权：可在原处导出 accessor/切片，但**不得改变现有取值集合、不得搬动定义位置**，
且须有测试证明两侧消费同一底层定义。

### 裁决 3：gin `reset` 删掉运行中服务持有的 db 文件 —— **确认为真缺陷，但判为不属该批**

`t2-targets` 报 gin 场景全 skipped，根因是 `templates/gin.v2/target.v2.yaml:283-285` 的
`reset: rm -f app.db`。**lead 复核证据链成立**：

| target | reset 声明 | 是否改 inode | 结果 |
|---|---|---|---|
| `laravel.v2` / `laravel-cap.v2` | `php artisan migrate:fresh` | ❌ 原文件重建 schema | ✅ 正常 |
| **`gin.v2`** | **`rm -f app.db`** | ✅ 只删目录项 | ❌ **服务仍持旧 inode** |

机制：`templates/gin.v2/skeleton/scc/db.go:31-35` 用 `sql.Open` + `SetMaxOpenConns(1)` 持有句柄，
`rm` 只移除目录项，运行中服务继续读写的仍是旧 inode ⇒ reset 对它无效。
**gin 是唯一用 `rm -f` 的，所以只有 gin 中招。**

⇒ 裁决：**只登记不修**。修法需动 `templates/gin.v2/**`（该 agent 被明确禁止），
且三条候选修法（重启服务 / truncate-in-place / `sqlite3` 清表）属 target 声明层决策 ⇒ **转独立批**。
`targets:` 过滤机制价值独立成立，照原计划推进。

### 顺带修正一处纪律执行

`t2-targets` 新增的 `sortedKeys` 用了 `sort.Strings` 但 import 区无 `sort`，
导致 `internal/render/v2` 整包编译失败。**该函数在其本批新增、文件在其归属内** ⇒ 自行补齐，不算越界。
它正确地没有替别人改（符合纪律），但**遗漏自己文件的 import 仍是自己的责任**。

⚠️ 已追加要求：**skip 判定本身也必须能变红** —— 故意把某场景 `targets:` 改成不存在的名字，
确认变 skipped 且总数守恒（`passed + skipped + failed = 场景总数`），而非凭空消失。
理由：skip 逻辑与 fail 逻辑同样会恒真，**恒真的 skip 就是第 10 例假保护**。

---

## 3.7 R3 批次结果

### ✅ `t2-targets` —— T2 target过滤（机制已交付，产品层未通）

提交 `6786858`（机制）+ `0b939c7`（计数契约测试），报告 `reports/T2-target-filter.md`。

**两层过滤**（`RuntimeStep.Targets` 造数命令层 + `scenarioFile.Targets` 断言层），空值 = 全部生效。
两层都有而非只做步骤层，理由值得记住：**只过滤步骤会产出「一个读起来像产品缺陷的红」**——
场景请求照发但种子没跑，对着空库断言 `visit_count: 1`（实际 0）。
**这类假信号比缺一句声明更贵**，本项目已因此吃亏 9 次。

| 项 | 结论 |
|---|---|
| 机制 | ✅ 交付，`internal/conformance` + `internal/render/v2` 两包测试绿 |
| gin T2 转真实执行 | ❌ **未交付**，阻塞于 `reset` inode 缺陷（见裁决 3） |
| 塞垃圾 | ✅ 已做。改动 `targets:` → 红并指名 manifest 行；**另做计数契约测试**（跳过必须移进 skipped 而非消失）——这正是我在裁决中追加的要求 |
| 诚实性 | ✅ 自报「机制已交付 / 产品未交付」两栏分开，未把未通融写成完成 |

⚠️ 该 agent 还报了一个**比 `reset` 更硬的阻塞**：sc-mini `acceptance` 有 7 个负例依赖 `php artisan tinker`
造数，而 **gin 无等价物**（gin 要写 Go 种子程序）⇒ 若照搬会得到「缺 vendor/ 种子工具」类红。
⇒ 已裁决：**按 target 跳过是正确行为**，不是缺陷。但要求它把「哪些分析场景 gin 结构性无法支持」
列成清单——**将来 S7b 做 PHP 运行时时会重新需要它们**，清单不能丢。

### ✅ `gate-vocab` —— 第 6 例架构违规修复：**完整交付**（提交 `f54b8fd`）

lead 已复核报告 `reports/S7c-followup-gate-vocab.md` 全文，要点：

| 项 | 复核结论 |
|---|---|
| 改前/改后 | `"App\\Models\\"+Entity` → `r.Target.ActionModelClass()` 读 `action.model_class`；`celPHPScalar(f.Type)` → `r.Target.CelScalar()` 读 `action.cel_types`；`celPHPScalar` 函数整体删除 |
| 三套 target | laravel/laravel-cap 声明 `"App\\Models\\{entity}"` + 各类型标量；gin 声明无命名空间形态 |
| 校验时机（不对称切分） | `model_class` 缺 `{entity}` 占位符、孤儿 coercion 键 ⇒ **加载期拒**；某类型缺 coercion 拼写 ⇒ **使用期**拒（放加载期会迫使不渲染闸门的前端 target 也声明永不消费的后端词汇表 = 死值） |
| 架构 grep | ✅ **无输出 exit=1**（lead 已独立复核） |
| golden | ✅ **零漂移**。成因：新声明与被删Go 常量在 laravel 上拼写相同；gin 不渲染闸门控制器（只出 `SCC_UNSUPPORTED` 注释，注释不含类名） |
| pending | 4 条逐条说明为何不改，含他人文件 `internal/projection/wire/actions.go:57` 注释里的 "laravel"（**只登记不碰**） |

**两处值得学的执行（已入项目记忆）**：
1. **§5.4 它自己发现第一版断言是假保护**——实测把 `CelScalar` 换回 `celPHPScalar` 后**仍绿**，
   因为 laravel 的声明与被删的 Go 常量拼写恰好一致（这也正是 golden 零漂移的成因）。
   **那条断言对刚删除的代码同样成立 ⇒ 不构成保护。** 改为**跨 target 差分**
   （laravel `int` / gin `int64`），任何单一硬编码表都无法同时产出两者。
2. **§4 主动自我修正**：第一版把两个校验方向都放加载期⇒ 25 个既有测试失败
   ⇒ 按「两次同因失败即停」重读先例，改为不对称切分后转绿。

⚠️ 其最终摘要被探针路径 bug 打断，lead 已要求补交（提交清单 + 越界确认 + 报告是否入库）。

### 🔄 `s7a-1` —— 未完成，接手时按此继续

已提交 `922a4ce`（分析轨骨架）、`6e53109`（`scc analytics` 子命令 + **授权 fail-closed 修复**）、
`e38533f`（阻塞报告）。

| 项 | 状态 |
|---|---|
| `internal/analytics/` | **9 文件已落地**（`load/types/validate/compile/snapshot` + 4 测试） |
| `internal/pattern/vocabulary.go` | ✅ **已落地** |
| `analytics.x6/manifest.yaml` | ✅ 已重建 |
| 🚨 `internal/diagnostic/zz_probe_test.go` **仍在** | **lead 已授权删除，尚未执行**。它让 `codes_lockstep_test.go:99` 报 `PRES-0xx` **片段**误报 ⇒ **必须删；扫描器不许放松** |
| 🚨 码注册去重方向**曾被纠正** | s7a-1 一度打算「只留 `PRES-033..042` + `WIRE-014`」，**那会丢掉 `PRES-043..047/061..069` 的注册**，而 `validate.go` 里已有它们的 raiser ⇒ Active 码无注册。已纠正为：**全部保留**，按「**有 raiser ⇒ Active／无 raiser ⇒ 保持 Reserved**」定 Status（依据 `codes.go:26-30` 原文） |
| 剩余项 | 独立 analytics runner（`RunAnalyticsNegativeCases`，**不得改 `RunNegativePatchCases` 现有行为**）+ `runner.go` 接线 + **新 runner 自身塞垃圾证伪** |
| 报告待补 | 码注册对照表、fail-open 独立一节、三处假阴性记录、**gin 结构性无法支持的分析场景清单**（S7b 会重新需要） |

`s7a-1` 本轮三项自我修正**全部正确，lead 已认可**：
- 补`PRES-033`（lead 给的清单漏了它，它两路独立取证——**是 lead 的错**）
- 「Reserved 却有 raiser」= drift，按有 raiser 必须翻 Active（**同类 PAT-RPT-028**）
- `TestActiveAnalysisCodesMatchMappingTable` 查出**是断言自己错了**（映射表每行两列各写一次同一号，应按行计数）
  ⇒ **「红但结论错」时停下来查证、而不是改被测对象，是本项目最该学的动作。**
- `TestActiveAnalysisCodesHaveARaisingSite` ✅ **把S4-B 的 Status 盲区从人工核对变成闸门，价值很高**

#### `s7a-1` 抓到的两个高价值发现

| # | 发现 | 处置 |
|---|---|---|
| 1 | 🚨 **授权 fail-open**：`compile.Check` 不填 `CapIR.InputContract` ⇒ sensitive/write_only 读成Go 零值 `false` ⇒ **授权分拣静默失效**。单测全绿时它就在（单测走已填契约路径，CLI 走 `compile.Check`）| ✅ **已修**（`6e53109`）：cmd 层同口径构建契约 + `tierKnown` + fail closed，理由报 `unknown_field`（**指向正确补救方向**而非 `unauthorized_role`）。**✅ v2 已实跑证伪为安全**（`runV2` 在 `compile.go:266` 填契约，`AuthTrimmed=[remark]` 两字段正确裁掉）⇒ **非更大面**。v1 不填但字段只出现在 DDL `columns:` 与 validation rules、**不在响应 key set** ⇒ **能力边界，非泄漏**，不扩权去动 v1 |
| 2 | **`codes_lockstep_test` 扫全仓码字面量，未注册即红** | 闸门有效，`s7a-1` 撞红证明它起作用。保持红着，**不得靠规避设计绕过** |

⚠️ `s7a-1` **主动撤销了 `analytics.x6` 的半成品注册**，理由是「不报错而是成功、跑 0 个 analytics 检查」。
**这是本轮最正确的动作**——交付一个绿而空的闸门比不交付更坏，是第 9 例假保护的变体。已写入项目记忆。

### ⚠️ lead 的调度失误（如实记录，供后续避免）

`s7a-1` 一度报告「另一个 agent 在并发改我的 `codes.go` / `validate.go`」并据此停下。
**核实结论：这两个文件从未授权给任何其他 agent ⇒ 那是它自己前几轮的产物。**
成因是**lead 反复用 SendMessage 唤醒它**（其运行时两次显示 "restored from disk"），
很可能形成了**多个实例各写一份**。

⇒ **教训（两条）**：
1. **不要反复唤醒同一个 agent**。唤醒一次后等其mailbox 回报；若它报告「仍在等裁决」，
   说明消息未达，此时**先确认是否已有实例在跑**，而不是继续唤醒。
2. **并行 agent 报「分工冲突」时，第一反应应是核对派发名单** ——
   **lead 有权威信息（原始授权表），agent 没有**。应直接给出归属裁决，而不是让它自己推断。

### 🚨 新会话接手必做（按顺序）

```bash
# 1) 探针残留（最高优先级；BSD grep 的 \| 会假阴性，用 -E 或用 Glob 工具）
git status --short | grep -E 'zz_probe|zz-probe'
# 命中即删。删不掉就停下报告，绝不带进提交（本项目已发生过残留致整包编译失败）

# 2) 确认 s7a-1 提交是否落地
git log --oneline -8

# 3) 重建二进制（/tmp/scc-regress/scc 是复用二进制，不重建会看到假故障）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/analytics ./internal/render/v2 ./internal/conformance ./internal/diagnostic
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance analytics.x6 actions.x6 reporting.x6 service.x6 wire.x6 presentation.x6
```

⚠️ `conformance` **必须显式列扩展 id**，不带参数只跑 T0，会误判全绿。

### 🚨 本会话 lead 未做独立复核的项（如实登记，勿当已验证）

- `s7a-1` 的码注册结果与 `PRES-061..069` Status 翻转
- `analytics.x6` 的实际检查数字（本会话只见manifest 存在，**未见其跑出非零检查的证据**）
- 最终全仓闸门与 golden 零漂移
- `gate-vocab` 的提交清单完整性（已知 `f54b8fd` 在链上，报告文件已落盘）

⇒ **新会话必须自己复跑一遍再登记为「已验证」。**

### 本会话的环境阻塞（如实登记）

**lead 侧 shell 连续 SIGTERM 约 4.5 小时**：`git log` / `git show` / `sleep` / `echo` 全部 exit 137，
与命令长度无关；后期 `Glob` / `Grep` 也开始 30s 超时。机器被并行 agent 的 docker/编译负载压满
（`gate-vocab` 跑 4h02m、`t2-targets` 跑约 3h、期间单条 `go test` 需 10 分钟）。

⚠️ 这**不代表 agent 空转或任务失败**。判断 agent 状态一律用：
**① 进程是否存在 ② 日志文件 mtime/size 是否变化 ③ 非 shell 工具（Glob/Read）能否取到证据**。
**不要反复重试 shell**——改用非 shell 工具推进，把 shell 复核留到恢复后。

## 3.8 ⚠️ R3 会话中断时的状态（新会话从这里接手）

**本节记录 lead 最后一次确证的实况。凡未经工具复核的推断，不得当结论。**

| 项 | 最后确证状态 | 确证方式 |
|---|---|---|
| HEAD | `e38533f` 之后已有新提交（`922a4ce`/`6e53109`/`f54b8fd`/`0b939c7`/`6786858` 等已确证在链） | `git log --oneline`（中断前） |
| `internal/analytics/` | **9 个文件已落地**：`load.go` `types.go` `validate.go` `compile.go` `snapshot.go` + 4 个测试 | `Glob`（非shell，可靠） |
| `conformance/extensions/analytics.x6/manifest.yaml` | **已重建** | `Glob`（非 shell，可靠） |
| 三份报告 | `S7a-1.md`、`T2-target-filter.md`、`S7c-followup-gate-vocab.md` **均已落地** | `Glob`（非 shell，可靠） |
| `t2-targets` |✅ **已完成**（机制 `6786858` + 计数契约 `0b939c7`） | agent 自报 + 报告落盘 |
| `gate-vocab` | 🔄 **在途**（已提交 `f54b8fd`，收尾中） | agent 状态 running |
| `s7a-1` | 🔄 **在途**（已提交 3 个；按裁决恢复剩余项） | agent 状态 running |

### 🚨 新会话第一步必做

```bash
# 1) 确认两个在途 agent 是否已收尾（有新提交 = 已收尾）
git log --oneline -8 && git status --short

# 2) 🚨🚨 优先确认无临时探针文件入库（s7a-1 曾遗留 internal/projection/zz_probe*.go）
#    双重手段复验，BSD grep 的 \| 会假阴性
git status --short | grep -E 'zz_probe|zz-probe'
ls internal/projection/ | grep -E 'zz_probe|zz-probe'
# 命中即删除后再做任何验收；本项目已发生过残留文件导致整包编译失败

# 3) 重建二进制后再跑任何 conformance（/tmp/scc-regress/scc 是复用二进制，
#    别人改完 internal/render/v2 不重建会看到假故障）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/analytics ./internal/render/v2 ./internal/conformance ./internal/diagnostic
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance analytics.x6 actions.x6 reporting.x6 service.x6 wire.x6 presentation.x6
```

⚠️ `conformance` **必须显式列扩展 id**，不带参数只跑 T0，会误判全绿。

### 本会话的环境阻塞（如实登记，不掩饰）

- **lead 侧 shell 连续 SIGTERM 约 2.5 小时**：`git log` / `git show` / `sleep` / `echo` 全部 exit 137，
  与命令长度无关；后期 `Glob` / `Grep` 也开始 30s 超时。机器被 docker 负载压满。
- **判据**：这**不代表 agent 空转或任务失败**。判断 agent 状态一律用
  **① 进程是否存在 ② 日志文件 mtime/size 是否变化 ③ 非 shell 工具（Glob/Read/Grep）能否取到证据**。
- 处置：agent prompt 已写明「同一失败两次即停并如实报告，不得硬跑，**不得把未验证写成已验证**」。
- ⚠️ **因此本会话结束时，以下项lead 未做独立复核**：最终闸门全绿、golden 零漂移、
  `s7a-1` 的 `PRES-061..069` 号位注册结果、`gate-vocab` 的架构 grep 自检。
  **这些是 agent 自报，新会话必须自己复跑一遍再登记为「已验证」。**

### ✅ `gate-vocab` —— 第 6 例架构违规修复：**完整交付**（`f54b8fd` + `68f215e`）

lead 已复核报告与代码。要点：

| 项 | 复核结论 |
|---|---|
| 改前/改后 | `"App\\Models\\"+Entity` 与 `celPHPScalar()` 整个函数**均已删除**；改为读 `action.model_class`（`{entity}` 占位符，**无占位符 = 加载期失败**）与 `action.cel_types`；`buildActionGates` 改返回 error |
| 三家 target | laravel / laravel-cap = `App\Models\{entity}` + 12 项 PHP 标量；gin = `{entity}` + Go 标量（`int64`）。**gin 必须声明**：其 `routes.go.jet` 遍历 `.ActionGates` 生成 `SCC_UNSUPPORTED` 注释 ⇒ **声明有消费方，不是死值** |
| **未复用 `language.types`** | ✅ 关键判断。它是模型 cast，两表在 laravel 上 **2/12 项不一致**（`reference` cast int / coercion string；`timestamp` cast datetime / coercion string）。复用会把 `datetime` 塞进只认 `int\|bool\|string` 的 CelEvaluator match，**悄悄把带类型比较变成字符串比较**。由 `TestCelScalarsAreNotTheModelCastTable` 钉住 |
| 闭集校验**刻意不对称** | `model_class` 形状 + 孤儿 coercion 键 → 加载期拒；某类型缺 coercion → 使用期拒（与 `TypeOf`/`KeyCastExpr` 一致）。第一版两者都放加载期 ⇒ 25 测试失败（会迫使不渲染闸门的前端 target 声明永不消费的后端词汇表）⇒ 自我修正 |
| 架构 grep | ✅ `context_actions.go` 与 `internal/render/v2/**` 的 `App\Models` 均 **exit=1**（无命中） |
| golden | ✅ **零漂移** |
| **第 5 条断言的最终形态** | **走 `SkippedCheck`**（非红、非静默）。`runActionGateVocabChecks` 签名已收 `recordSkip`，`actions.go:259` 已透传；`Required: false`；**`recordSkip == nil` 时退化为报错，绝不静默通过** |

**塞垃圾三次，且三次都是断言自身为假（实跑发现，不是理论推演）**：
1. CEL 断言无牙齿——只断言 laravel 时，换回 `celPHPScalar` 仍绿（拼写与旧常量一致）⇒ 改跨 target 差分
2. CEL 负例锚点不唯一——`integer: int` 在同文件出现两次（cast 表 + coercion 表），
   `Replace(...,1)` 改的是 **cast 表** ⇒ 闸门表原封不动 ⇒ **恒真**。现要求锚点恰好命中一次
3. gin 声明层拆成两条，因产物层被既有缺陷阻塞

⚠️ 其摘要措辞曾落后于实际提交（说「3 条断言」「指名 blocker 并失败」），
**lead 以 `action_vocab.go` 的 committed 内容为准复核** ⇒ 实际 5 条且已改 skipped。

#### 第 5 条为何用 skipped 而非红（判据，已入项目记忆）

`targetlayer.go:32-41` 的 `SkippedCheck` 注释原文：skip 是「**neither a pass nor a failure**」，
其存在正是为了让 S3d 的「required checks executed with zero skipped」判据 **decidable**。

| | 缺口可见 | actions.x6 | S3d 判据 |
|---|---|---|---|
| 永久红 | ✅ | ❌ | ❌ 红 ≠ 未执行 |
| 静默跳过 | ❌ | ✅ | ❌ 像已执行 |
| **`SkippedCheck` 带 Reason** | ✅ | ✅ | ✅ 零/非零可区分 |

**红意味着「我要求的没达到」，但此处 gin 渲染失败不是任何人的实现错误**（缺陷先于本批）⇒ 记成红等于**谎报一次回归**。

## 3.10 ✅ 两批闭环：`gate-vocab` 收尾 + `gin-guard` 修缺陷

### 🚨 时序陷阱**真实发生**了（不是模拟）——两态断言的价值被证实

`gin-guard` 修好 `handler.go.jet:259` 的**同一时刻**，`gate-vocab` 那条 skip 就消失了。

- 修前：`v2.gate_go_artifact_carries_no_foreign_class` = `recordSkip`（`Required: false`，Reason 指名 `tir2.Guard`）
- 修后：**0 skipped**，该主张转为真跑并通过
- **`gate-vocab` 全程没改任何断言** ⇒两态设计按预期闭合

⚠️ **若按它原计划钉死「Reason 含 `tir2.Guard`」，此刻就是恒红，而红的原因是「缺陷被修好了」。**
这比恒真更难查——会让人以为是自己改坏了。**lead 在它动手前纠正了这个写法。**

**主工作树 `actions.x6`（非 /tmp）**：`PASS` exit=0 —— **T0 79 / T1 3 / T2 13 / 0 skipped**，五条断言全 ✓。

### `gate-vocab` 的两次诚实修正（本轮最值得记的）

| 次| 内容 |
|---|---|
| 1 | 承认「skip 非恒真已证伪」**只在 `/tmp`、从未入库** —— lead 反复查不到后它答「这是我的错，不是笔误」 |
| 2 | **主动供出第二处**（报告 §8 误称仓库里有等价断言）—— 那是 lead 上一轮**没查到的** |

两次都不是被抓才认。**成因不是诚信问题**：本机并发极重时 lead 侧 shell 连续 SIGTERM 约 5 小时，
所有 agent 被逼改用 `git archive HEAD` 的 `/tmp` 隔离副本验证（**该做法本身完全正确**），
但**副本里的探针没回迁入库** ⇒ 结论正确、证据不在仓库 ⇒ 等于没有回归保护。

**已入库（`internal/conformance/action_gate_vocab_test.go`）**：
- `TestGateVocabSkipIsNotVacuous`（`:119`）—— 谓词不宽 / skip 为良构记录 / 无通道兜底
- 重写后的 `TestActionGateVocabChecksDirectly`（`:33`）—— **两态**：blocker 在→校验 skip 字段；已修→断言真跑过
- **恒真分支 `if err == nil { return }` 已删除**（语义变更后它曾恒过）

**报告改了两处**：①§8 第 7 条删掉「已固化进 `TestPreexistingGinGuardRenderDefect` 的等价断言」
⇒ 改为如实写「取证脚本只在 `/tmp`，仓库内没有该测试；任何人可用 `git archive 922a4ce` 复现」
② skip 证伪全部标注**仓库位置** + 写明与 `gin-guard` 的时序耦合。

### `gin-guard` 的修复

`templates/gin.v2/overlays/handler.go.jet:259`：`.Name` → **`.Kind`**（lead 已独立复核）。
`Kind` 正是 guard 的族名，**与该注释「诚实地告知 gin 不支持哪些 guard」的目的一致**。

## 3.11 ✅ S7a-1 全交付（`922a4ce` / `6e53109` / `ca4d467` / `db1d818` + 报告）

### lead 独立复核的事实

| 项 | 复核结论 |
|---|---|
| `internal/pattern/vocabulary.go` | ✅ **已落地**。纯 accessor，`reporting.go` 零改动 |
| `internal/diagnostic/codes.go` | ✅ `PRES-033..047` 与 `061..066/068/069` **各出现一次、无重复**；`PRES-040`、`PRES-066/068/069`、`WIRE-014` 为 `Reserved`（无 raiser），其余 `Active` ⇒**符合「按有无 raiser 定 Status」** |
| **探针清零** | ✅ **`zz_*` 全仓零命中**（lead 用 Glob 复核）——本会话反复强调的最高优先级项已闭合 |
| `analytics.x6` | ✅ **T0 51 passed / 0 skipped**（25 基础 + 26 负例） |
| 既有基线 | ✅ reporting 54 / service 42 / wire 26 / presentation 52 **逐项未漂移** |
| 六包测试 | ✅ analytics / pattern / diagnostic / conformance / cmd-scc / bir 全 PASS |
| **runner fail-closed** | ✅ lead 实读 `analytics.go:49-52`：空 manifest 直接 `confError`，**不静默通过**；6 个 `TestAnalytics*` 测试全部入库（对应它声称的四种失效写法） |

### `PRES-067`：**留空是正确状态，lead 已核实（2026-10-10）**

`s7a-1` 问缺号是否要补。lead 实查 `code-mapping.md`：**全文零命中 `PRES-067`**
⇒ 它**从未被预登记**，是号码段留空，**不注册才对**。
⚠️ 区别于 KERN-015/016 那类「映射表**有**这行、码表**没有**」的 drift。
**规则：动号位前先查映射表，不要查码表。**（已入项目记忆）

### 塞垃圾 F1–F4（+ `db1d818` 的 Go 层协议）

| # | 注入 | 结果 |
|---|---|---|
| F1 | 去掉 sensitive/write_only 判定 | 红 |
| F2 | 注入「按 PS 消费裁剪」探针 | 红 |
| F3 | 塞未注册码字面量 | 红 |
| F4 | `an.036` 期望码改 `PRES-047` | `expected PRES-047, got [PRES-036]` |

`db1d818` 更进一步，**在 Go 层证明 runner 可被证伪**（4 种让负例 runner 静默失效的写法各配一测）：
删 expect_codes · 指向无人 raise 的码 · **删光所有 case**（这正是假保护形态：报conformant 却一条没查）· manifest 路径不存在。

### 三条值得留下的判断

**1. 等价性 oracle 的选择（方法论）**：验证「两份闭集是同一份」时，
oracle 取 **reporting 自己 `Expand` 的真实校验路径**，**不是访问器自比**——
自比只能证明「访问器等于自己」，**区分不了「同一份定义」与「两份恰好相同的拷贝」**。

**2. `PRES-039/044/045` 不登记 conformance case —— 判断正确，已采纳。**
它们需要可声明的时间字段，而 BIR 0.3 `allowedFieldTypes` 无 date/datetime（S4-B §6.4 同一缺口）。
**登记一个 patch 不存在的用例 = 登记一条永不执行的断言**，正是本项目假保护的同类。
⇒ 改由单元测试覆盖 + 报告写明原因。**owner 若要「宁可占位也要有条目」，需明示——但那会制造一条恒真断言。**

**3. Status 判据从「按号段」改为「按有无 raiser」**，并加
`TestActiveAnalysisCodesHaveARaisingSite`（Reserved 有 raiser 即红）⇒
把 S4-B 登记的 Status 盲区从人工核对变成闸门。

### v2 fail-open：**实跑证伪为假**（已闭合）

| 管线 | 是否填 `InputContract` | 结果 |
|---|---|---|
| **v2**（`runV2`，`compile.go:266`） | ✅ 填 | `auth_trimmed=[internal_token remark]`，两字段正确裁掉 ⇒ **安全** |
| v1 | ❌ 不填 | 字段只出现在 DDL `columns:` 与 validation rules，**不在响应 key set** ⇒ **能力边界，非泄漏** |

与 BIR 注释「两者都不触碰 storage schema」的既定语义一致 ⇒ **不扩权去动 v1**。
**为何单测全绿时fail-open 就在**：最初的夹具**手工装配了已填契约的 CapIR**，比真实入口更完美 ⇒ 闸门绿而产物坏。

### 它自查修掉的 3 处「会红但结论错」的测试

`count` 命名 field撞 `PAT-RPT-007`、`rolling` 缺 `window_days` 撞 `PAT-RPT-026`、
`greater_than` 用在 enum 撞 `PAT-RPT-011`。
⇒ **这类红是被测规则之外的另一条规则造成的**，留着会得出「被测代码有 bug」的错误结论。已入记忆。

### 本批修掉的 4 个真 bug（自己的实现）

1. **via 维度的字段被错查在查询实体上** ⇒ 合法的 via 查询被判越权（`Visit.level [unknown_field]`，而 level 在 Customer 上）
2. 🚨 **`RequireInherit()` 把 link+inherit 冲突变成不可表达** —— 它在**推断意图**而非**核对声明**，
   于是「声明了 inherit 又带 link」这个**唯一该报错的 case 被自己抹掉**。
   **规则问的是「声明了什么」，不是「解析出什么意图」** ⇒ 加 `DeclaresInheritWindow()`
3. require 与 query 侧 `date_field` 结论相反
4. 两个夹具 bug（BIR 0.3 无 `date` 类型 / 引用缺互逆关系）

### pending（S7a-2 全部）

`sql/` · `catalog.json` · `analytics.json` · `SKILL.md` · `agui-emit` · golden · `WIRE-014` 接线 · `PROC-005` 落码 —— 报告 §6 逐项登记。

## 3.12 🔬 lead 亲自实测：既有基线**零漂移**（2026-10-10，shell 恢复后）

`s7a-1` 报「既有基线与我给的数字差 25」并自问是否需归因。**lead 用隔离副本做了对照实验**，
这是本会话第一次由 lead 独立复跑全部扩展（此前 shell 连续 SIGTERM 约 5 小时）。

### 方法

```bash
git archive 1cec514 | tar -x -C /tmp/scc-base# 基线（s7a-1 开工前）
cd /tmp/scc-base && go build -o /tmp/scc-base-scc ./cmd/scc# 基线二进制
# 逐扩展单跑，与当前工作区同法对比
for e in reporting.x6 service.x6 wire.x6 presentation.x6; do ...; done
```

### 结果：**既有四个扩展一条不少**

| 扩展 | 基线 `1cec514` | 当前 `7a7e071` | 判定 |
|---|---|---|---|
| reporting.x6 | **79** | **79** | ✅ 零漂移 |
| service.x6 | **67** | **67** | ✅ 零漂移 |
| wire.x6 | **51** | **51** | ✅ 零漂移 |
| presentation.x6 | **77** | **77** | ✅ 零漂移 |
| analytics.x6 | — | 26（新增） | 本批新增 |

聚合：基线四扩展 **124** → 当前五扩展 **150** ⇒ **差 26 = analytics 新增的 26 条负例**。
另：`internal/{conformance,analytics,pattern,diagnostic,render/v2}` **五包test 全 PASS**。

### 对`s7a-1` 报 54/42/26/52 的判定

**不是回归，是计数口径差异。** 「每扩展恰好少 25」这个整齐数字不像随机回归，
更像某次运行**没跑到同一批 case**（中间态 / 漏 `--level` / 扩展顺序）。
⚠️ **未让任何agent 去「把数字调成 54」**——差值的价值在于钉清口径，不是凑数。

### 值得记的方法论

`s7a-1` 的**怀疑形状是对的**（「像是有 25 个 case 被移除」），只是**证据指向别处**。
⇒ **归因流程应是：先按最坏假设列可能，再逐条用实测排除**，而不是先为自己辩护。
它的方法论（先怀疑自己造成回归）比它的结论更值钱。

---

## 3.12 🔬 lead 亲自实测：既有基线**零漂移**（2026-10-10，shell 恢复后）

### 🚨🚨 先读这一条：**conformance 数字有两种口径，混用会造出假回归**

**基线 commit = `1cec514`（S7a-1 开工前）。确切命令：`scc conformance --extension <单个扩展>`，不带 `--level`。**

**决定性数据（lead 实测，同一二进制、同一 commit）**：

| 跑法 | T0 |
|---|---|
| **单跑** `reporting` / `service` / `wire` / `presentation` | 79 / 67 / 51 / 77 |
| **单跑之和** | **274** |
| **四扩展聚合** | **124** |
| **五扩展聚合**（+analytics） | **150** |
| **六扩展聚合**（+actions） | **179**（T1 3 / T2 13） |

⇒ **274 ≠ 124**，差 150。这证明 **25 项 level-1 共享层在聚合跑里只计一次，不按扩展重复计**。

| 跑法 | 式子 |
|---|---|
| **单跑** | `manifest 分派数 + runner 侧硬编码 + 25` |
| **聚合** | `Σ(各扩展分派数 + runner 侧硬编码) + 25` |

⚠️ 两个额外事实（`s7a-1` 与 `gate-vocab` 各自独立复核）：
- `manifest` 里的 **`generated_target` 类型 runner 从不分派**（只有常量定义，无消费点）
  ⇒ 拿「manifest 条目数」当基数必错
- `runner` 侧还有**硬编码 Go check**（如 `runActionFrontendChecks`/`runActionGateVocabChecks`），
  **不在 manifest 里**；而 reporting/service/wire/analytics 的 `runReportingX6` 内 `recordPass` = 0
  ⇒它们「恰好等于条目 + 25」是巧合，不是规律

⚠️ **引用数字必须写明是单跑还是聚合**。本文件历史两种都有
（§3.1 的聚合 148、基线的单跑 79/67/51/77）⇒ 混用会得出「差 25」的假回归，
本轮 `s7a-1` 与 lead **各踩一边**，两边都一度怀疑对方造成回归。

⚠️ **不要用 `--level 2`**：它会触发前端 typecheck，而本项目已登记 **3 次** npm/tdesign 间歇故障。
基线对照一律用**不带 `--level` 的单跑或聚合**。

### 基线对照：`git archive` 隔离副本，**既有四个扩展一条不少**

| 扩展 | 基线 `1cec514` | 当前 `7a7e071` | 判定 |
|---|---|---|---|
| reporting.x6 | **79** | **79** | ✅ 零漂移 |
| service.x6 | **67** | **67** | ✅ 零漂移 |
| wire.x6 | **51** | **51** | ✅ 零漂移 |
| presentation.x6 | **77** | **77** | ✅ 零漂移 |
| analytics.x6 | — | 26（新增） | 本批新增 |

聚合：基线四扩展 **124** → 当前五扩展 **150** ⇒ **差 26 = analytics 新增的 26 条负例**。
另：`internal/{conformance,analytics,pattern,diagnostic,render/v2}` **五包 test 全 PASS**；
`regress.sh conformance actions.x6` **PASS**（exit=0，lead 亲跑）。

### ⚠️ 未闭合：`actions.x6` 的 `vue-tdesign` T1 间歇失败

`s7a-1` 报**聚合全量跑**时红（`t1.action_verify.actions.vue-tdesign.typecheck_and_build`
step 2 `npm run build` exit 1），但**lead 单跑 `actions.x6` = PASS**。
⇒ **单跑绿、聚合红 ⇒ 强烈指向环境性**（npm/vite 在长跑窗口里挂）。
本项目已登记同族事件**两次**（S7c §4.4、S6a 的 `@vue/language-core`，成因均未查明）。
**已指派 `s7a-1` 用聚合口径复跑 2 次判定可复现性** ——
两次都红 ⇒ 真实缺陷，另派批；时绿时红 ⇒ 登记为环境问题第 3 次，
**不许改代码，也不许为了让闸门变绿而降级断言**。

### 裁决：「共享层被裁一半」指控**已证伪**（lead 实测基线聚合口径）

`s7a-1` 曾推断「基线 79 = manifest + 50，现在 = manifest + 25 ⇒ **有 25 条定点检查从未执行**」。
lead 实测**基线的聚合口径**：

```bash
# 基线 1cec514（s7a-1 开工前），四扩展聚合
/tmp/scc-base-scc conformance --extension reporting.x6 --extension service.x6 \
  --extension wire.x6 --extension presentation.x6
→ T0 compiler: 124 passed, 0 skipped
```

| | 基线 `1cec514` | 当前 |
|---|---|---|
| 四扩展**聚合** | **124** | **124** |
| `reporting.x6` **单跑** | **79** | **79** |

⇒ **两个口径都零漂移，没有任何检查「没跑」。** 该推断错在假设「两版manifest case数相同」——
**基线的 manifest 数比当前少**，故「基线含 50 项扩展级检查」这个前提不成立。

⚠️ **教训：三重独立证据仍可能整体推出一个越界的结论。**
`s7a-1` 的目录 diff /提交面/ 二分**方法全部正确**，它们证明的是
「S7a-1 没动既有扩展」（这已达成目的）；但它**用这个结果又向前推了一步**（推出「共享层被裁」）。
⇒ **采信证据只能采信到它能支撑的那一层。**

### 当前实测基线（lead亲跑，供下一轮直接对照）

| 跑法 | T0 | T1 | T2 |
|---|---|---|---|
| `actions.x6` 单跑 | 79 | 3 | 13 |
| 六扩展聚合（+`actions.x6`） | **179** | **3** | **13** |
| 五扩展聚合（含 analytics） | 150 | 0 | 0 |
| 四扩展聚合（T0 only） | 124 | 0 | 0 |

`internal/{conformance,analytics,pattern,diagnostic,render/v2}` **五包 test 全 PASS**。

### ❌ **已证伪（`volar-fix`，lead 复核）：不存在「skeleton 缺 `@volar/typescript`」缺陷**

⚠️ **本条曾被我写成「新发现」，是错的**——`templates/*/skeleton/package.json` 不含 `volar`
**是正确状态，不是缺陷**。

**lead 复核的证据链**：
- `package.json` 中 `volar` 零命中 ✅（我原先据此判缺陷）
- 但 `package-lock.json` **有 `@volar/typescript@2.4.28`**，
  且它是 `vue-tsc@3.3.8` 的**直接传递依赖**（lock 钉精确版本）
- **`regress.sh conformance targets.x6` = PASS（lead 亲跑）**，vue 那条 T1 **本来就是绿的**
- 离线复现：`npm ci --offline` exit 0（92 包）→ typecheck exit 0 → build exit 0（vite ✓3830 modules）

⇒ **「无「从红到绿」可做。** 加声明即**无效声明**。

**并且我原先给出的修法建议（加 `"@volar/typescript": "^3"`）是有害的**：
`vue-tsc@3.3.8` 把该依赖钉死为**精确版本 `2.4.28`（无 `^`）**，
`volar-fix` 实跑 `^3` 对照实验 ⇒ **`ETARGET`，走不到 `vue-tsc` 就中断**
⇒ **会把绿灯改红**。**该建议已作废，不要再采纳。**

⚠️ **两处更正**：
1. **检查 id 我搞错了**：不是 `t1.action_verify.actions.vue-tdesign.typecheck_and_build`
   （`conformance/extensions/actions.x6/manifest.yaml` 中 vue/vue-tsc **零命中**），
   实际是 `t1.target_verify.crm.vue-tdesign.typecheck_and_build`（属 **targets.x6**）。
   实际命令：`templates/vue.v2/target.v2.yaml:74-80`（`npm ci` → `vue-tsc --noEmit` → `vue-tsc -b && vite build`）。
   ⇒ 我据此派批时，**前提本身就建立在错误的检查 id 上**。
2. **报错串 `Cannot find module 'volar/typescript'` 生态里不存在**（无 scope 无子路径），
   真实报错是 `Cannot find module '@volar/typescript/lib/quickstart/runTsc'`。
   **该报错串来源仍未查明，不要再作断言引用。**

**影响范围**：4 个 vue skeleton（`vue` / `vue.v2` / `vue-cap` / `vue-cap.v2`）状态完全一致
——都有 `vue-tsc ^3.3.8`、都靠传递依赖、**都不需改**。laravel*/gin 是纯 PHP/Go，不跑 npm。

⚠️ **本条的教训见 MEMORY.md「lead 的断言被 agent 实测推翻三次」**。

**区分**：`Could not resolve "./index.css"` 是 `vite build` 的产物入口问题，**独立问题**，尚未定位。

### `targets.x6` 的路径（lead 给错过，已更正）

我派 `t2-targets` 时给的 `conformance/extensions/targets.x6/**` **是错的**。
实际结构：`conformance/targets.yaml` + `internal/conformance/targetlayer.go` 的 `targetsManifest`。
⇒ `gin-guard` 据此判读「该 manifest 无 `targets:` ⇒ 基线未引入过滤」是**可信的**。

### `targets.x6` 基线（`volar-fix` 实测，单跑口径）

**T0 50 / T1 18 / T2 13 / 0 skipped，PASS**。该扩展带 T1/T2 但**不声明 `image:`**
⇒ `targetlayer.go:371` 走**宿主机** `/bin/sh -c`，**不走容器**（故无需镜像白名单）。

### 范围澄清：`handler.go.jet` 缺陷**从未挡住 `crm-gin` 的 T1**（`gin-guard` 实测）

`crm` 样例**不声明 action guards** ⇒ `crm-gin` 的 T1 五项
（`go_mod_tidy` / `go_build` / `go_vet` / `migrations` / `action_contract_is_declared_not_silently_dropped`）
与 `once_abi` **在该缺陷修之前就已全绿**。

⇒ **准确表述**：该缺陷挡住的是「**带 guards 的样本的渲染**」
（lead 实测报错：`can't use Name as field name in struct type tir2.Guard`），
**不是** `targets.x6` 的 T1。`35c8a1f` 修好后，`actions.x6` 的
`v2.gate_go_artifact_carries_no_foreign_class` 由 skipped 转绿（T0 78→79），
**缺口自行闭合，本批未触碰任何断言代码**。

⚠️ 另：`crm-gin` 的 `scenarios: false` 与 `runtime.reset` 的 `rm -f app.db`
是**两个独立问题**，均需 target 声明层决策。

## 3.13 ✅ R3 终态快照（lead 本人实测，2026-10-10 15:30）

**工作区干净**：`git status --short` 仅余 `PROGRESS.md`、`.workbuddy/**`、`.workbuddy/skills/`（工具目录）；
**`zz_*` / 探针文件全仓零命中**。
`t2-targets` 因shell 被 SIGTERM 未能自行提交的报告，**lead 已补交 `9a4a997`**。

### 闸门

```
test ./internal/{conformance,analytics,pattern,diagnostic,render/v2}   五包全 PASS
六扩展聚合 conformance                          PASS  exit=0
```

| 项 | 结果 |
|---|---|
| T0 compiler | **179 passed, 0 skipped** |
| T1 target static | **3 passed, 0 skipped** |
| T2 behavior | **13 passed, 0 skipped** |

⚠️ **六扩展 = reporting / service / wire / presentation / analytics / actions**
（`targets.x6` 未含：它带 T1/T2，需容器，且本项目已登记 npm/tdesign 间歇故障 3 次）。

### 本轮五个批次的最终交付

| 批次 | 提交 | 结果 |
|---|---|---|
| **第6 例架构违规修复** | `f54b8fd` + `a8ff1a7`/`bbf6789` + 后续 5 个 | 5 条断言全 ✓、**0 skipped**、golden 零漂移 |
| **T2 target 过滤** | `6786858` + `0b939c7` +报告 `9a4a997` | 两层过滤 + 计数契约测试；gin T2 转真实执行**未交付** |
| **gin handler 守卫字段** | `35c8a1f` | `.Name`→`.Kind`；使一条**永久 skipped 自动转绿** |
| **S7a-1 分析轨** | `922a4ce`/`6e53109`/`ca4d467`/`db1d818` + 报告 4 个 | `analytics.x6` **T0 51/0**；既有扩展**零漂移**（lead 实测） |
| **skeleton volar 依赖** | ✅ **已证伪**（`4989cbc`，零代码改动） | 见 §3.14 ——**假缺陷**，且我原先建议的 `^3` 实测 `ETARGET` 会改红 |

### 仍待处理（按优先级）

| # | 项 | 性质 |
|---|---|---|
| 1 | **S3d 切换本体** | 🔒 **卡 owner 4 裁决点**，其中裁决点 1 需 owner 背书「违反切换规则字面」 |
| 2 | ~~`volar-fix`：skeleton 缺 `@volar/typescript`~~ |✅ **已证伪**（`4989cbc`）。报告 `reports/vue-volar-dep.md` |
| 3 | **S7a-2**：`sql/`·`catalog.json`·`analytics.json`·`SKILL.md`·`agui-emit`·golden | ⏸ 报告 §6 已逐项登记 |
| 4 | gin `reset` 的 inode 缺陷（`rm -f app.db` vs 服务持旧 inode） | ⏸ 需 target 声明层决策 |
| 5 | `crm-gin` 的 `scenarios: false`（tinker 造数，gin 无等价物） | ⏸ 与 #4 **是两个独立问题**，均需决策 |
| 6 | `S3b` 收尾（SR-01/02 + migration 关键词索引） | 🔒 挂裁决点 1 |
| 7 | `PAT-WARN-004/005`、`KERN-026`（第 8 例「已登记零实现」） | ⏸ 要么接通要么删 |
| 8 | `docs/patterns/i18n.md` §3.2 悬空引用 | ⏸ 成本极低 |
| 9 | S6c（仅 RFC）· S6b-B · S7b | 🔒 分别卡 BIR 0.5 裁决、owner 批准、S7a-1 |

---

## 4. 待 owner 裁决（阻塞 S3d 切换本体）

来源：`reports/S3d-prebatch.md` §6.2。S3d 前置欠账已全部清偿，仅剩裁决。

| # | 裁决点 | 复核后的真实状态（2026-10-11 19:5x） | lead 建议 |
|---|---|---|---|
| 1 | v1 能力缺口是否阻断切换 | ✅ **已实质闭合**。原文记的「4 项回归」（RC-02/RB-02/SR-01/SR-02）已分别由 `92fce5c`/`b18c741`/`6402737`/`8c49c72` 闭合；GAP-006 亦全闭合。双轨 acceptance `8 通过 0 失败 0 skipped` EXIT=0 | **无需裁决。** 切换规则字面已满足，不再需要背书「违反字面」 |
| 2 | ownership merge 丢字段 | ✅ **已修复**（`0511476` + lead 补的 `4168f76`）。`merge.go:216-243` 在 `OwnershipField != ""` 块内携带两字段并对冲突 fail-closed；`lower.go` 的 pending 已删；6 份 v2 golden + 2 份 CapIR golden 已regen 且逐行归因零漂移 | **已闭合，无需裁决。** 但注意：修复过程中 **lead 给的判据 6 前提是错的**（漏了 level-2 与 examples 两个样例），由 agent 实测推翻 |
| 3 | KERN-015/016 号位 drift | ✅ **已归零**（`43e1ed7`/`64cefab`）：BIR-013 改「暂不迁移」（`bir.Entity` 无 `role` 字段，不可表达）、BIR-021 改指既有 `KERN-003`。零新注册码 | **无需裁决。** |
| 4 | Z01–Z13 保持 pending + 探针锁定 | ✅ 探针已锁（`capabilities_probe_test.go` 断言 pending 精确 15 项）；`pattern:*` 类属 S5b/S6a 承接的新增能力 | **维持 pending**，不因切换扩大范围 |
| **5** | 🆕 **`crm-gin` 的 T2 空洞**（**此前从未登记**） | 🔴 `conformance/targets.yaml:40-47` 声明 `required: true` 但 `scenarios: false` ⇒ gin's T2 **一个场景都没跑**，且 `targetlayer.go:180` 的 `if entry.Scenarios` 使它**连 skipped 都不记** ⇒ **闸门结构上看不见这个空洞**。而任务书要求「四套 target 必需 T1/T2 全部实际执行」 | **登记为不阻断 + 让闸门看得见**（R5 派 `gin-t2`）。owner 需回答 §16.3 问题 2 |

## 5. 下一轮（R4 及以后）建议派发

> R3（2026-10-10 09:20）已派 S7a-1 / gate-vocab / t2-targets 三个批次。
> 下表状态截至 R3 派发时；**先确认 R3 三个 agent 是否已落地提交**，再派下一批。

| 顺序 | 任务 | 依赖状态 | 说明 |
|---|---|---|---|
| 1 | **S7a-1** | 🔄 R3 在途 | 见 §3.5。**最大剩余正式任务**，是 S7b 的前置 |
| 2 | **第 6 例架构违规修复** | 🔄 R3 在途 | 见 §3.5。`internal/render/v2/**` 不得再出现 PHP 字面量 |
| 3 | **T2 target 过滤** | 🔄 R3 在途 | 见 §3.5。解除 gin T2 的 `scenarios: false` |
| 4 | **S3d 切换本体** | 🔒 **待 owner 放行**（§4 已复核为 1 条真裁决） | ⚠️ **不再卡「4 个裁决点」**——其中 3 条已闭合/定性完毕。切换动作按 **A→B→C 三批**推进（见 §16.2），**不得一次删完** |
| 5 | **S6c**（剩余 BIR 概念，仅 RFC） | 🔒 待 §4 裁决点 5 | 与 S6b-A 争 BIR 0.5 同一规范面，须先定批次先后 |
| 6 | **S6b-B**（i18n 阶段 B） | 🔒 待 owner 批准 S6b-A + 裁决点 7（D1/D2） | 任务文件明令禁止由存储方式反推 D1/D2 |
| 7 | **S3b 收尾批（SR-01/02 + migration 关键词索引）** | 🔒 挂 §4 裁决点 1 | 切换规则未定前做可能白做 |
| 8 | **S7b**（PHP 运行时） | ⏸ 需 S7a-1 完成 | 最后一批 |
| 9 | **PS 接入 v2（含 dashboard + 第 9 例 `.em-*` 类）** | ⏸ lead 已定：**等 owner 对 S3d 裁决后派发** | 动 v2 管线核心，切换裁决未下时风险高于收益 |
| 10 | **PAT-WARN-004/005、KERN-026**（第 8 例「已登记零实现」） | ⏸ 可独立派 | 处置原则不变：**要么接通要么删**。接通需跨 `internal/prespec/**`、`internal/projection/**`、`internal/bir/actions.go`、`internal/diagnostic/codes.go` 四处 |
| 11 | **`docs/patterns/i18n.md` §3.2 悬空引用**（§4 裁决点 8） | ⏸ 成本极低 | 应指向 RFC-0007 新增 §11.6 |
| 12 | **gin `reset` 的 inode 缺陷**（裁决 3，已定位） | ⏸ 新独立批 | 改 `templates/gin.v2/target.v2.yaml:283-285`。三条候选修法（重启服务 / truncate-in-place / `sqlite3` 清表）属target 声明层决策，**动手前需 owner 或 lead 定调**。修好前 gin T2 场景无法真实执行 |
| 13 | **`templates/gin.v2/overlays/handler.go.jet:259` 引用不存在的字段** | 🔄 **已派批（`gin-guard`，2026-10-10）** | `{{ range .Endpoint.Guards }}{{ .Name }}{{ end }}`，但 `tir2.Guard`（`internal/tir2/endpoint.go:164-174`）只有 `Kind`/`Actions`/`StateField`/`States`/`Field`，**无 `Name`**。**这是当前最高杠杆的一处**：① 阻塞 gin 整个 T2 层 ② 使 `actions.x6` 的 `v2.gate_go_artifact_carries_no_foreign_class` 永久 skipped。**修好后该 skipped 应自动转绿= 缺口自行闭合，这是本批的验收信号** |

**并行度建议**：同一 worktree 内并行**不超过 3 个**代码 agent；纯文档任务（S6b-A/S6c）不占额度。
⚠️ 并行上限是实测得出的：过多 agent 并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM。

---

## 6. 纪律速查（写进每个派发 prompt）

**低成本回归（强制）**：一律用
`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`
（`build` / `test [pkgs]` / `conformance <ext>` / `regen <kind>` / `all`），日志落 `/tmp/scc-regress/*.log`，
**只读一行摘要，禁止把 `go test ./...` 全量日志贴回上下文**。

**验证硬规则**
- 登记任何「已保护/已覆盖」之前先**塞垃圾**，闸门必须变红（已有先例：`conformance/level-2/procurement/expected/backend.ir.yaml` 从未被比较）。
- 涉及框架/运行时行为的断言**必须容器实跑**，不得标「推断」。
- 新增闭集取值必须改变产物；负例先行；golden 先 diff 逐条归因再落盘。

**本机陷阱**
- 无 `rg`；BSD grep 不支持 `\|` 与 `\b`，**静默返回 0**（假阴性）。用 `grep -E` 或 Grep 工具。
  **否定性结论必须两种独立手段复验**（已两次把 owner 决策建立在错误前提上）。
- macOS `sed -i` 间歇失败 → 用 Edit 工具或 `perl -pi -e`。
- 容器镜像白名单：`scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`；`--no-dev`；长命令拆短（可能 SIGTERM 137）。

**提交**：禁止 `git add -A`；`gofmt` 只跑自己改过的文件；消息前缀 `feat(<主题>):` / `docs(<主题>):`。

---

## 16. S3d 裁决点逐条复核 + R5 派发（2026-10-11 19:5x）

> 本节是**当前唯一有效的 S3d 决策依据**。§4 的表格已按本节结论改写。
> 复核方式：lead 逐条读代码 + grep，**未采信任何 agent 自报**。

### 16.1 §4 四点的复核结论（含原文对照）

| 原裁决点 | 原文主张 | 复核结论 | 推翻它的证据 |
|---|---|---|---|
| 1 | 「4 项 v2 回归阻断切换，需 owner 背书违反字面」 | **已闭合** | 四项分别由 `92fce5c`(RC-02)、`b18c741`(RB-02)、`6402737`(RB-02 第一步)、`8c49c72`(SR-01/02) 闭合；GAP-006 全闭合；双轨 acceptance 8/0/0 EXIT=0 |
| 2 | 「修复需动共享 CapIR 产物**与 v1 golden**」 | ⚠️ **代价估计错误，性质也错** | ① `internal/tir/types.go:234-239` 的 `tir.PermissionPolicy` **无** `RequiredOwner`/`OwnershipTarget`；② `internal/pass/lower.go:668` `projectPermissions` 也不搬；③ v1 golden（`testdata/crm/*`、`conformance/level-1/quote-to-cash/expected/*`）**全无 ownership 声明** ⇒ **v1 从未实现该能力，也动不到 v1 golden** |
| 3 | 「KERN-015/016 二选一」 | **已归零** | `43e1ed7`/`64cefab`：BIR-013 → 暂不迁移（`internal/bir/types.go:121-130` 确无 `role` 字段）；BIR-021 → 改指 `KERN-003`（`internal/bir/validate.go:358`） |
| 4 | 「Z01–Z13 维持 pending」 | **维持即可** | 探针已锁；属 S5b/S6a 承接的新增能力，按任务书「不阻断既有能力切换」 |

### 16.2 切换本体的执行方式：必须 A→B→C 三批

**为什么不能一次删完**：v1 待删规模 = `internal/tir`(397 行) + `internal/pass`(4101) + `internal/render/pipeline`(3500)
= **7998 行 Go**，加 `templates/{laravel,laravel-cap,vue,vue-cap}` **319 个模板文件**；
**真实外部依赖面 = 8 + 7 + 1 = 13 个文件**（`internal/render/{registry,registry_test}.go`、
`internal/compile/{compile,x6_test}.go`、`internal/presentation/{spec,spec_test}.go`、
`internal/conformance/{negativepatch,traceability_test}.go`；`internal/compile/compile.go` +
`internal/compile/input_contract_test.go` + `internal/analytics/pipeline_test.go` +
`internal/conformance/{runner,analytics,analytics_artifacts}.go` + **`cmd/scc/analytics.go:15`**；
`internal/compile/compile.go`）。
一次批里同时做「翻默认 + 删代码 + 改名」，任一环出问题都无法定位是哪一步造成的。

> 🔴 **lead 自我更正（2026-10-11 20:3x）**：本节原写「28/12/9」，那**包含三个待删目录自身的文件**
> ——是 `grep -rln | wc -l` 未排除目录内文件所致。`s3d-prep` 推翻，lead 已用
> `grep -rln … | grep -v '^./internal/<dir>/'` 双手段复证。**与「没采到≠不存在」同型的另一个错误：
> 采到了，但没采全。**

| 批 | 动作 | 可回滚性 | 判据 |
|---|---|---|---|
| **A** | `--pipeline` 默认改 v2（**不删任何东西**，`compile.go:88-90` + `cmd/scc/main.go:33`） | ✅ 改一个默认值即回滚 | 四套 target T1/T2 + 双轨 acceptance 在新默认下全绿 |
| **B** | 删 v1 三个目录 | ❌ 靠快照 | `go build ./...` 绿、conformance 全绿、**v2 产物逐字节一致** |
| **C** | 改名（`tir2→tir`；`templates/` 下 **5 个** `.v2` 目录） | ❌ **不是「机械」改名**，见下 | 同上逐字节一致 |

> 🔴 **`s3d-prep` 推翻「C 批是机械改名」**（lead 已复证其代码事实）：
> ① **`.v2` 是发现协议的一部分** —— `internal/render/v2/discover.go` 按 `HasSuffix(name,".v2")` 筛目录，
> `internal/render/v2/target.go` 的 manifest 常名也是 `target.v2.yaml`。
> 去掉后缀 ⇒ `Discover` **跳过所有目录** ⇒ 逐字节判据必然失败，且失败原因极具误导性（看起来像产物坏了）。
> ② **实际有 5 个 `templates/*.v2`**（`gin.v2` / `laravel.v2` / `laravel-cap.v2` / `vue.v2` / `vue-cap.v2`），
> **任务书 `S3d-pipeline-cutover.md:48` 的改名表只列了 4 个，漏了 `gin.v2`** ⇒ 不改则 gin target 在改名后直接消失。
> ⇒ **C 批必须先改发现协议与 manifest 常名，再改目录名**，且任务书该行需 owner 追认。

⚠️ **B 批的前置条件（尚未做，R5 派了 `s3d-prep`）**：
`internal/conformance/closedset_test.go` 的 5 个测试里，**4 个是闭集机制自身的负例**
（`RejectsInertValue`/`RejectsIndistinguishableSiblings`/`ReportsInjectFailure`/`ValidatesInput`），
它们调的是 **v1 入口** `CheckClosedSetCoverage`（`closedset.go:41`）。
v2 入口 `CheckV2ClosedSetCoverage`（`closedset.go:53`）**没有这 4 个机制级负例**
—— v2 侧 8 个测试（`closedset_v2_test.go` + `closedset_v2_authz_test.go`）全是具体闭集 + out-of-set 拒绝。
⇒ **删 v1 会连带删掉闭集机制本身的负例覆盖。必须先移植。**

移植的坑（R5 已写进 prompt）：v1 那 4 个负例用的样本是 `emphasisSample` + `plainListView`，
依赖 `presentation.yaml`——而 **v2 管线完全不读 PS**（`runV2` 全程不消费 `presentation.yaml`，
属「PS 接入 v2」pending 批）。⇒ 不能照搬夹具，必须改用 v2 可消费的样本。

### 16.3 🆕 第五个裁决点：`crm-gin` 的 T2 空洞

**事实**（`conformance/targets.yaml:40-47`）：

```yaml
- id: crm-gin
  backend: gin
  scenarios: false      # T2 完全不跑
  required: true        # 却声明为必需
```

**为什么闸门看不见**：`internal/conformance/targetlayer.go:180` 是 `if entry.Scenarios { … }`
⇒ `scenarios: false` 时**整个 T2 块不执行，也就不存在任何 `recordPass`/`recordSkip`**
⇒ `targets.x6` 的 T2 计数里 gin 一项都不占，数字漂亮，**行为层覆盖为零**。

**任务书原文冲突**：「T12a 的 T1/T2 在 laravel/vue-tdesign、laravel-cap/vue-cap 两组产物上全部实际执行；
必需项 skipped 为零」—— gin 是第四套 target（`templates/gin.v2` 是 S7c 新增的第二后端）。

**为什么 gin 的 T2 现在跑不了**（两个独立问题，均已定位、均需 target 声明层决策）：

| # | 问题 | 证据 |
|---|---|---|
| a | **reset inode 缺陷** | `templates/gin.v2/target.v2.yaml:283-285` 用 `rm -f app.db`，而 `skeleton/scc/db.go:31-35` 用 `sql.Open` + `SetMaxOpenConns(1)` 持句柄 ⇒ `rm` 只删目录项，**运行中的服务继续读写旧 inode**。laravel 两套用 `migrate:fresh` 原文件重建 schema，故只有 gin 中招 |
| b | **造数步骤无 gin 等价物** | `crm` 样例的 `metrics.yaml`/`export.yaml` 用 `php artisan tinker` 造数，gin 要写 Go 种子程序。`t2-targets` 交付的 `targets:` 两层过滤机制**只能按 target 跳过，不能凭空造数** |

**性质判定**：这是**已知技术原因导致的能力空洞**，不是回归 ⇒ 硬造闸门会变永久红，
违反本项目「绿而空 / 永久红两种坏闸门都劣于不交付」的纪律。
**但也不能默默留着**——它正是 §4.2（cap 分区盲区）、§8.6（terminal 盲区）之后的**第三个同型实例**。

**需要 owner 拍板的正是这一条**，选项见 §16.5。

### 16.4 R5 派发（三批并行，文件域严格互斥；上限 3 是本项目实测值）

| agent | 任务 | 独占文件域 | 判据要点 |
|---|---|---|---|
| `own-merge` | ownership merge 补字段（裁决点 2） | `internal/pattern/merge.go`、`internal/lower/lower.go`、`internal/compile/v2_authz_test.go`、`internal/compile/testdata/v2ir/**`、`docs/planning/.../reports/own-merge.md` | ① merge 携带 `RequiredOwner`+`OwnershipTarget`（含冲突检测，与 `OwnershipField` 同规格）② `lower.go:335` 的 pending **随之消失** ③ `v2_authz_test.go:146-151` 断言从「缺口」翻转为「声明的决策 false/Group」 ④ 3 份 v2 golden regen 且**逐行归因只含这两个字段 + pending 删除** ⑤ **反向证有牙**：删掉 merge 的携带 ⇒ 测试必须红 ⑥ v1 golden **零漂移**（实证「不动 v1」） |
| `gin-t2` | gin T2 空洞的可见化与登记（裁决点 5） | `conformance/targets.yaml`、`gap.md`、`docs/planning/.../reports/S3d-gin-t2.md` | ① `targets.yaml` 的 `crm-gin` 加注释，指明原因与解封条件（同 `led-erp-full-cap` 那段规格）② `gap.md` 登记新条（含 Z01–Z13「不阻断 S3d」的归类依据）③ **三条 reset 修法逐一给证据与风险**，产出可裁决材料，**不实现** ④ **⛔ 不得改 `targetlayer.go` 把空洞变成 required skipped**——那会让 `targets.x6` 立刻变红且无法变绿；可见化的写法与时机由 owner 决定 ⑤ 若它判断三条修法中有一条能**在不动 target 声明**的前提下解封 a，则给出该路径的证据 |
| `s3d-prep` | 切换前置：移植闭集机制级负例 + 出切换执行计划 | `internal/conformance/closedset_v2_test.go`、`docs/planning/.../reports/S3d-cutover-plan.md` | ① 把 v1 那 4 个机制级负例移植到 `CheckV2ClosedSetCoverage`，**用 v2 可消费样本**（不可照搬 PS 夹具）② 每条都要反向证有牙 ③ 执行计划含：精确删除清单（逐文件）、改名映射表、快照与回滚程序、每批判据、**B 批前必须先闭合的前置项** ④ **不改** `compile.go`/`cmd/scc` —— 那是 A 批，需 owner 放行 |

**三批的纪律强化**（针对本项目已发生的两类事故）：

1. **必须自己提交**——逐个 `git add <file>`，⛔ 不用 `git add -A`、⛔ 不用 `--amend`、
   提交前**必看 `git status --short` 的暂存列**确认只有自己的文件（或直接 `git commit -- <paths>`，`--` 写在 `-m` 之后）。
   理由：已实测发生两次——普通 `git commit` 把并行 agent 的预暂存一起带走，导致错误归因。
2. **⛔ 共享 worktree 里禁用 `git checkout <commit> -- <dir>` 做对照实验**（已被 SIGTERM 打断过，事后无法判断是谁留下的脏状态）。
   正确做法：`git worktree add --detach /tmp/<name> <sha>`。报告须写明隔离路径 + 检出 SHA（这样仍算证据）。
3. **停止条件要写成可判定的形式**，不是「做完了就停」：
   「同一失败两次无进展即停并报告」/「shell 连续 3 次 exit 137 即停，改用 Grep/Read/Glob 取证」/
   「到预算时间即停，**如实报告哪个步骤没做，比假装全做完有价值**」/「**报告写完即停，不要顺手再跑一次验证**」。
   理由：`sr-fix` 曾写完报告后又重试 `targets.x6` 三次（日志 0 字节 = 启动即死），
   **agent 写完 ≠ 会停**，lead 必须主动审查（报告 mtime + 日志字节数 + 仓库文件改动时间，三者都停即判循环并终止）。
4. **低本回归**：一律用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`
   （`build` / `test <pkgs>` / `conformance <ext>` / `regen <v2ir>`），日志落 `/tmp/scc-regress/*/log-$$/`，**只读一行摘要**。
   ⛔ 禁止手工 `go test ./...` 并把日志贴回上下文。⚠️ conformance **必须显式列扩展 id**，不带参数只跑 T0。

### 16.5 ❗ owner 待决清单（R5 回收后重列）

> 🔴 **本小节已于 20:5x 重写**：原「两问」的第 1 问（裁决点 2）**已由R5 落地**，不再是待决项。

| # | 待决事项 | lead 建议 | 阻塞什么 |
|---|---|---|---|
| ~~1~~ | ~~裁决点 2：ownership merge~~ | ✅ **已闭合**（`0511476` + `4168f76`） | — |
| **2** | **裁决点 5**：`crm-gin` 的 T2 空洞是否阻断切换 | **不阻断**。R5 已按此落地（GAP-008 + `targets.yaml` 注释），**若你改主意要求「立刻可见」**，则必须同批修 reset（见 #4），否则 `targets.x6` 会变红且无法转绿 | 只阻塞「A 批放行」这一决策，不阻塞任何代码 |
| **3** | **`cmd/scc/analytics.go:15` 的 `internal/pass` 依赖**：给 analytics 产物层找 v2 等价物，还是删该子命令？ | 需你定。⚠️ 不定则 **B 批必然中断**（删 v1 时它编译失败） | **B 批** |
| **4** | **gin reset 选哪条修法** | **选 C**（不改 target 声明、成本最低），但**必须同批把 `_pragma=foreign_keys(1)` 从 DSN 移到首次连接时执行**——否则修完会让**外键静默失效**（`sql.Open` 惰性连接 ⇒ 建连时文件已不在 ⇒ pragma 不生效） | gin T2 解封 |
| **5** | **任务书 `S3d-pipeline-cutover.md:48` 改名表漏了 `gin.v2`**，需追认 | 追认。C 批不改则 gin target 直接消失 | **C 批** |
| **6** | **是否放行 A 批**（`--pipeline` 默认翻 v2，**不删任何东西**） | 可放行。A 批只改 `compile.go:88-90` + `cmd/scc/main.go:33` 的默认值，**改一个常量即回滚** | A→B→C 的起点 |

**注**：#3 与 #4 互不阻塞，可并行。#6 只需在 #2 确认后即可开始（不必等 #3/#4/#5 完成——
它们分别卡 B 批和 C 批，而 A 批不删任何东西）。

### 16.6 R5 派发记录（2026-10-11 20:0x，三批并行已启动）

**派发前实测基线**（lead 实测）：HEAD=`a48c1f5`；`git status --short` 仅 `.workbuddy/**` 三项，
**无 `zz_*` 探针残留**；工作区无他人未提交改动。

| agent | task_id | `max_turns` | 状态 |
|---|---|---|---|
| `own-merge` | `agent-466ca0736f7844e3` | 40 | 🔄 在途 |
| `gin-t2` | `agent-b2b1b4fdc7354e12` | 35 | 🔄 在途 |
| `s3d-prep` | `agent-5328727e70c14f11` | 45 | 🔄 在途 |

⚠️ **团队随会话自动清理** ⇒ agent 上下文不可跨会话保留 ⇒ **prompt 已写成自包含**
（含全部已核实事实、文件路径:行号、纪律条款、可判定的停止条件）。
⇒ **新会话不要试图「继续」这三个 agent**，它们必然已消失。**先 `git log --oneline` 看哪些已落地提交，
未落地的部分按 §16.4 的判据重新派发（prompt 可直接复用本文档 §16.4）。**

**lead 的监控判据**（不靠等 agent 自报）——三条都用**非 shell 工具**：
1. `reports/{own-merge,S3d-gin-t2,S3d-cutover-plan}.md` 三份报告的 mtime
2. `/tmp/scc-regress/integrate-sc-mini-501/log-*/` 下 `build.log` 等的**字节数**（0 字节 = 命令启动即死）
3. `git status --short` 里仓库文件的改动时间

三条都停 ⇒ 判为循环，立即终止。⛔ **不要反复重试 shell**（本机并发重载时会连续 exit 137 达数小时）。

**回收时 lead 必做**（`sr-fix` 曾写完报告但未提交，工作差点随进程消失）：
① `git log --oneline` 确认三个提交是否入库；② `git status --short` 查未跟踪/未提交残留；
③ 对 `own-merge` **逐行复核 golden diff**（判据 4 要求只含两个新字段 + pending 删除，多一行即回归）；
④ 对 `s3d-prep` **确认它没有新建第二个 `checkClosedSetCoverage` 实现**（那会造出第二套机制）；
⑤ 对 `gin-t2` **确认它没有碰 `internal/conformance/targetlayer.go` 与 `templates/gin.v2/**`**（prompt 里是硬禁止）。

### 16.7 新会话接手 R5 的第一步

```bash
git log --oneline -6 && git status --short
# Glob docs/planning/integrate-sc-mini/reports/{own-merge,S3d-gin-t2,S3d-cutover-plan}.md
# 逐份核实是否入库、判据是否达成；未入库部分按 §16.4 重派
```

⚠️ 重派前**先跑基线**：
`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` 与
`test ./internal/conformance ./internal/compile ./internal/lower`。
⚠️ conformance **必须显式列扩展 id**，不带参数只跑 T0，会误判全绿。
⚠️ 引用 conformance 数字**必须写明单跑还是聚合**（两种口径差 25，见 §3.12）。
⚠️ **本机无 `rg` 二进制** ⇒ 任务书 `:53` 的 `rg -n "pipeline v1|tir2|\.v2" --type go` 判据
要用 Grep 工具或 `grep -E` 执行。

### 16.8 R5 中途结果（2026-10-11 20:4x）——`s3d-prep` ✅ / `own-merge` ✅

**全部结论由 lead 独立复核，非采信自报。**

| 批次 | 提交 | lead 复核 |
|---|---|---|
| `s3d-prep` | `47e5d25`（`closedset_v2_mechanism_test.go` 新建 149 行）+ `247416e`（`S3d-cutover-plan.md` 405 行） | ✅ 文件面干净。**它推翻 lead 三处记载，全部成立**（见 §16.2 的更正块） |
| `own-merge` | `0511476`（11 文件：merge/lower/v2_authz_test/6 份 v2 golden/新测试/报告）+ `372eb20`（报告改写） | ✅ 五包 `-count=1` 全 PASS；golden diff 已逐行归类（见下） |
| lead 补做 | `4168f76` 两份 CapIR golden（+4 行 0 删除） | ✅ own-merge 被树阻塞后由 lead regen 并提交 |
| `gin-t2` | `94d035f`（3 文件 +364/−5：`conformance/targets.yaml`、`gap.md`、`reports/S3d-gin-t2.md`） | ✅ **hard 禁止项全部守住**（见 §16.10）；`targets.yaml` 非注释改动实测为空 |

#### `gin-t2` 的最重要产出：解封顺序有唯一路径

它给的 a、b 两因**各自独立阻塞**，且**修好一个不解封另一个**。三条 reset 修法的裁决结论：

| 修法 | 是否要改 `templates/gin.v2/target.v2.yaml` | lead 采信 |
|---|---|---|
| A `restart` 步骤 | ✅ 要改 | 可行但每场景多一次进程重启（4 场景成本未知） |
| B truncate-in-place | ✅ 要改 | ✅ **最稳**。但 `db.Exec(TRUNCATE)` 在 `SetMaxOpenConns(1)` 下**会自锁**（连接池只有 1 条且被占），须从池外开一条连接 |
| **C 释放已删除 inode 的连接池** | ❌ **不用改** | ⚠️ **但有一个它自己诚实标出的前置**：`skeleton/scc/db.go` 用 `_pragma=foreign_keys(1)` 写在 DSN 上，`sql.Open` **惰性连接** ⇒ 池真正建连时 db 文件已不在，`PRAGMA` 静默不生效 ⇒ 修完 reset 反而**让外键静默失效**。正解是把 PRAGMA 移到首次连接时执行 |

⚠️ **修法 C 有一个静默失效陷阱**——若照它实施，reset 会「看起来好了」但**外键保护消失**，
那比现在的显式失败更坏。**这是本轮最值得记住的一条**：修一个显式缺陷时，
要问「它是否把某个约束从『显式失败』变成『静默通过』」。

⇒ **建议 owner：选 C（不改 target 声明，成本最低），但必须同批处理 PRAGMA 时机**。
⚠️ 即便如此，**b 仍独立阻塞**（两个场景的 tinker 造数在 gin 无等价物），仍需先解b 才能翻 `scenarios: true`。

#### `own-merge` 的 golden 归因（lead 亲自逐行归类 `git show 0511476 -- testdata/v2ir/*`）

```
8 +        required_owner: true      ← 8 空格缩进（frontend IR）
8 +        ownership_target: User
6 -    - ownership:required-owner-decision    ← 每份文件各删 1 行 pending
6 +            required_owner: true           ← 12 空格缩进（backend IR）
6 +            ownership_target: User
```

⇒ **6 份 golden × 2 字段 + 6 份 × 1 pending 删除，零无关漂移。判据 4 核实通过。**

#### lead 复核 `merge.go:216-243` 的四处关键设计

| 设计 | 核实结果 |
|---|---|
| 字段搬运在 `OwnershipField != ""` 块**之内** | ✅ `:209` 是既有条件，`:230-243` 在其内 |
| 二次守卫防「借用默认决策」 | ✅ `if src.Permissions.OwnershipTarget != ""`（`:230`）——纯 rbac policy 走不到 |
| 冲突 fail-closed | ✅ target 与 required_owner 各有冲突检测（`:232-239`），发 `PAT-CONFLICT-001` |
| 哨兵用非空 target 而非 bool 零值 | ✅ `:226-229` 注释说明理由：**`false` 是合法作者决策，不能当「未设置」标志** |

**「rbac-only 不得伪造决策」有真守卫**（`internal/pattern/merge_ownership_test.go:63-81`）：
构造只有 `Roles`、无 `OwnershipField` 的 policy 过 `ExpandEntity`，断言 `OwnershipTarget=="" && !RequiredOwner`。
⇒ 这正是 lead 在派发 prompt 里强调的最高风险点（把「丢失的决策」变成「伪造的决策」比原缺陷更坏）。

#### ⚠️ 两处自我更正（互相补位，都值得记）

1. **判据 6 的前提是 lead 给错的**（见 §16.2 更正块）。agent 实测推翻而不是照做，**正确**。
2. **`own-merge` 首轮把失败面报小了**（报 1 个 golden 测试红，实跑 2 个），第二轮主动更正。
   ⇒ 与 lead 同批踩同一类坑（lead 写错前提、agent 报不全清单），**两边都靠对方/实跑补上**。

### 16.9 由此产生的两个新待办（需 owner）

| # | 事项 | 来源 | lead 建议 |
|---|---|---|---|
| **6** | `cmd/scc/analytics.go:15` import `internal/pass` —— **B 批删 v1 时它会编译失败** | `s3d-prep` 推翻 lead 的「cmd/scc 不碰 v1」 | 需决定：给 analytics 产物层找 v2 等价物，还是删该子命令。**必须在 B 批前定**，否则 B 批必然中断 |
| **7** | 任务书 `S3d-pipeline-cutover.md:48` 的改名表**漏了 `gin.v2`** | `s3d-prep` | 需 owner 追认任务书该行。C 批不改则 gin target 直接消失 |
| **8** | gin reset 选哪条修法 | `gin-t2` | **选 C**（不改 target 声明、成本最低），但**必须同批处理 PRAGMA 时机**——否则修完会**让外键静默失效**（`_pragma=foreign_keys(1)` 在DSN 上 + `sql.Open` 惰性连接 ⇒ 建连时文件已不在，pragma 不生效）。⚠️ 即便如此 **b 仍独立阻塞**，仍需先给两个场景补 gin 造数步骤才能翻 `scenarios: true` |

### 16.10 R5 回收复核（lead 亲跑，2026-10-11 20:5x）

**最终闸门**：七包 `regress.sh test -count=1` **全 PASS**
（`compile` / `lower` / `pattern` / `conformance` / `presentation` / `analytics` / `diagnostic`）。
工作区干净，**无 `zz_*` 探针残留**。

**派发 prompt 里五个「hard 禁止」逐条核实，全部守住**：

| 禁止项 | 核实方式 | 结果 |
|---|---|---|
| `gin-t2` 不得改 `targetlayer.go` | `git show 94d035f --stat` 仅 3 文件 | ✅ 未碰 |
| `gin-t2` 不得改 `templates/gin.v2/**` | 同上 | ✅ 未碰 |
| `gin-t2` 不得跑容器 | 提交信息自述 + 无容器产物 | ✅ 未跑 |
| `s3d-prep` 不得改 `closedset.go`/`closedset_test.go` | `47e5d25` 仅 1 文件（新建） | ✅ 未碰 |
| `own-merge` 不得越界改他人域 | golden regen 越界时**主动停下请求授权**而非自行处理 | ✅ 判断正确 |

**「只改注释」与「纯追加」实测**（注意：lead 第一次的过滤脚本用了 `\s`，
BSD grep 的 ERE 无此扩展 ⇒ 过滤器静默失效；改用 POSIX 的 `[[:space:]]` 后）：

| 文件 | 检查 | 结果 |
|---|---|---|
| `conformance/targets.yaml` | 非注释改动行 | **空** ⇒ 41 行全是注释 |
| `gap.md` | 删除行数 | **0** ⇒ 纯追加 |

**三处 agent 推翻 lead，全部成立**：`s3d-prep` 推翻依赖面数字 / `cmd/scc` 依赖 / C 批性质；
`own-merge` 推翻判据 6 前提。**两批都在被授权的范围内选择了「如实报告」而非「照做」——
这是本轮最实质的收获：纪律写进 prompt 有效，但前提写错时 agent 的独立复核才是最后一道防线。**

**三批共同的一处表现**：都在 30–45 分钟预算内完成并**主动提交**，
未出现 `sr-fix` 那种「写完报告却不提交 / 写完又重跑长命令」的循环。**`max_turns` 硬上限有效。**

### 16.11 R5 遗留（下一步建议）

| 顺序 | 事项 | 依赖 |
|---|---|---|
| 1 | **owner 回答 §16.9 的 4 条**（6/7/8 + gin T2 归类） | — |
| 2 | 按裁决实施 **§16.9 #8 的 gin reset 修法 C + PRAGMA 时机** | owner 点头 |
| 3 | **B 批前置**：把 `cmd/scc/analytics.go` 的 `internal/pass` 依赖迁走（§16.9 #6） | owner 定「迁还是删」 |
| 4 | **A 批**（`--pipeline` 默认翻 v2，不删任何东西） | owner 明确放行 |
| 5 | **B 批**（删 v1 三目录 + 13 处外部引用） | 3 完成 +快照就绪 |
| 6 | **C 批**（先改 `.v2` 发现协议，再改 5 个目录名） | 任务书改名表已追认 |

---

## 17. R6/R7 落地：A 批已执行、red 灯全清、B 批收敛到单一动作（2026-10-11 22:1x）

> **本节是当前唯一有效的进度依据。** §16 的待决清单已被本节取代。
> 本节所有数字均为 lead 亲跑，非采信 agent 自报。
>
> **本节回答了 §16.5 悬置的两个问题**：
> 「v1 是否可以删了」⇒ **仍不可**，但阻塞项从 5 类收敛到**1 个工程动作**；
> 「v2 是否可以升级」⇒ **已升级**，`scc compile` 默认走 v2。

### 17.1 终态快照（lead 实测，HEAD=`55b11da`，工作区干净）

| 项 | 实测结果 |
|---|---|
| **默认管线** |✅ **已是 v2**：`scc compile examples/crm` 不带 `--pipeline` ⇒ `endpoints: 3 (v2)` / `pages: 9 (v2)` / `pending: 2 (v2)` |
| **回归** | 五包 `PASS`：`compile` / `conformance` / `lower` / `pattern` / `render/v2` |
| **v1 golden** |✅ **零漂移**（`git diff --stat 99b5c83..HEAD -- testdata/` 空） |
| **v1 目录** | 仍在：`internal/tir`(1) / `internal/pass`（**14 个非测试文件，未删任何一个**，另加新建的 `bridge_bir.go`）/ `internal/render/pipeline`(11) |
| **v2 目录** | `internal/tir2`(7) / `internal/lower`(10)；`templates/*.v2` **5 个** |
| **`internal/pass` 对 `tir` 的依赖** | ⛔ **仍存在**（`go list -deps` 命中 1）⇒ 阻塞 B 批 |

### 17.2 本阶段提交（按序）

```
55b11da docs(gap): 登记 GAP-009+ R7 阶段总结
92537ed docs(memory): 记录 A 批红灯全清与两处 lead 前提错误
fb44024 fix(conformance): 把 presentation 负例族显式钉到 v1
695590b test(compile): 补齐显式管线契约，修复 A 批 7 红中的 5 个
222fbcf docs(reports): R7-2 pass 拆分实施报告
fc6ebc6 refactor(pass): 搬移 3 个纯 BIR 桥接函数到 bridge_bir.go
43d7ed1 feat(cutover-A): --pipeline 默认值翻 v2（仅改 2 行）
```

### 17.3 ✅ 已闭合

| # | 事项 | 证据 |
|---|---|---|
| 1 | **`prohibited` 写入侧拒绝能力移植到 v2** | `6badef2`。v2 原本对裁剪字段 `continue` 跳过 ⇒ 值通过校验、insert 时静默丢弃、请求却报成功。**反向证有牙**：分支改回 `continue` ⇒ 2 条测试红。**端到端**：`StoreCustomerRequest.php:26` = `'ssn' => ['prohibited'],` |
| 2 | **`gin.v2` 注册 `prohibited`**（`8466ae6`） | 我的 `6badef2` 让 gin 从能编译变成不能编译。片段形态与 laravel 不同（Go 表达式 vs 框架规则名），需自带 `scc.Prohibited` 检查 |
| 3 | **A 批：默认管线翻 v2** | `43d7ed1`（2 行）+ `695590b` + `fb44024`（补显式契约）。**反向证**：改回 v1 后 v2 标注全消失 |
| 4 | **`internal/pass` 桥接函数搬移** | `fc6ebc6`。3 样例 v2 IR `diff -r` **逐字节一致**（含 `derive_mappings` 非空的 `led-erp-full`，证明桥接函数真被走到）；`KERN-011` 两负例实跑仍抛 `SeverityError` |
| 5 | **`v2 对 tir 的依赖` 的成因已定位** | 3 个纯 BIR 函数物理住在待删 v1 文件里（`lineFieldMap` / `findField` / `integerStored`）⇒ 已搬至 `bridge_bir.go` |
| 6 | **GAP-009 登记** | v2 的 once 路径缺越界校验，当前无可利用面 |

### 17.4 ⛔ 唯一剩余的工程阻塞（B 批）

**删v1 四文件必须与摘 `compile.go` 的 v1 路径同一次提交** —— 中间态不可编译是必然的。

`go build ./...` 实测撞红 **5 处，全在 `internal/compile/compile.go`（全是 v1 路径）**：

| 位置 | 缺失符号 |
|---|---|
| `:130`（`Run` 的 `case PipelineV1`） | `pass.LowerOptions` |
| `:532`（`LowerOnlyWithTargets`） | `pass.LowerOptions` |
| `:542`（`ProjectionOnly`） | `pass.LowerOptions` |
| `:546`（`runPasses` 参数类型） | `pass.LowerOptions` |
| `:582`（`runPasses` 函数体） | `pass.LowerToTargetPass` |

⚠️ **v1 四文件是互相纠缠的簇**（只删三个会让 `lower.go` 报 7 个 undefined）⇒ 必须四个一起删。

### 17.5 ⚠️ 本阶段推翻的三个错误结论（防回退）

#### (1) `internal/pass` 保留集：**11 文件 /约 1370 行**，不是 7 文件 / 389 行
R6-3 在 `runV2` 函数体内扫 `pass.` 前缀 ⇒ 得出「v2 依赖面 = 1 个符号」。
**该方法结构上查不到传递依赖**：`runV2`(`:239`) → `:256 Check()` → `:477 pass.RelationPass` /
`:483 pass.ExpandPass`（+ `Normalize` → `:518 pass.NormalizePass`）。
⇒ R6-3 §5.1 划为「删」的 6 个文件**删掉立刻红**，且 `compile.go:483` 更是 **v2 路径**。
**勘误已写入** `reports/R6-cutover-B-prereq.md` 顶部。

#### (2) `Enrichment` **不能全删**
只能删 `ColumnFor` / `TableFor`；结构体须留（`RelationPass` 产出它）。
且 `RelationPass` 产出 **`KERN-011`**（`relation.go:138`，`codes.go:60` = `SeverityError`）并在
v2 路径执行 ⇒ 误删是**静默丢校验**（少报诊断，不是报错）。

#### (3) 🔴 **「验证范围窄于被验证物」第 3 次同型**
R6-3 只 `go vet ./internal/pass/`（单包）；**R7-1 批评它之后自己也只 vet 了单包**，
得出「7 个文件可删且全仓均绿」—— 实际 `go build ./...` 撞红 5 处。

⇒ **固化纪律：判定删除清单一律以 `go build ./...` 为准，`go vet` 单包永远不算证据。**

### 17.6 🔴 三条方法论教训（本项目反复踩坑，逐条已付出代价）

#### (a) **负向断言测不出「从未支持」**（R6，第四例同型）
`pipeline_test.go:254` 用 fixture target 断言「未注册的 kind **必须报错**」——
**负向**断言，而 `gin.v2` 的状态**恰好就是未注册** ⇒ 该测试**对 gin 永远绿**。
加上 conformance 用的 `examples/crm` 不声明字段级授权（走不到被裁分支），
以及 `go test` **不编译模板目标** ⇒ **三道闸门全绿而缺陷正在其未覆盖的路上**。
⇒ **「每个 target 都注册了 K」必须是正向遍历断言。** R6-1 已补（`57873a3`）。

#### (b) 🔴 **lead 给 agent 的判据前提错了两次，都是 agent 纠正的**
1. 「失败用例在 manifest 里」——**错**。`x6.negative.unknown-field` 来自
   `internal/conformance/runner.go:727`的**硬编码 Go 表**（manifest grep 计数 0）
   ⇒ **不受 manifest 的 `pipeline:` 字段控制**，域内manifest 改动修不好。
2. 「期望码是 `PRES-PROJ-001`」——**错**。`unknown-field` 期望 **`PRES-001`**。
⇒ **派发前 lead 必须先确认「这条失败走哪条代码路径」。**

#### (c) **补 `PipelineV1` ≠ 掩盖缺口 —— 判据是「能否构造等价输入让 v2 也失败」**
- **契约**（补v1 正确）：3 个 compile 测试（被测对象**就是** v1 产物）；
  `TestOnceDeclarationValidation` 越界拒绝（v2 的 `paths` 表**无字面量槽位**
  可承载 `/etc/passwd` ⇒ **构造不出等价输入** ⇒ 形态差异，非缺口）。
- **真缺口**（钉 v1 而非 skip）：manifest 10 条 patch —— skip 会掩盖 B 批前的真实阻塞。

### 17.7 A 批红灯的根因（一句话版）

**`compile.go:89` 翻的是「库 API 兜底默认值」，不是 CLI 默认值。**
大量测试与 manifest 依赖「`Pipeline` 留空 = v1」这个**隐式契约**。
⇒ A1（`compile.go:89`）与 A2（`main.go:33`）**不是同一个默认值的两个入口，而是两种语义**。

### 17.8 待owner 裁决（3 项，比 §16.5 的 5 项少 2 项）

| # | 事项 | lead 建议 | 阻塞 |
|---|---|---|---|
| 1 | **gin T2 空洞归类**（§16.5 #2） | 维持 GAP-008 登记**不阻断**。改主意会立刻把 `targets.x6` 变红且无法转绿 | 只阻塞「A 批放行」—— **已放行，此项已无阻塞** |
| 2 | **`laravel-cap` 报告口径**（R6-3 §3.2 的 `soft_deletes.php.jet`） | 经复核是**GAP-004 死文件**，非缺口 ⇒ 登记不阻断 | 不阻塞 |
| 3 | **S3-0 行为矩阵 14 项逐档裁决** | 需你定逐档口径 | B 批前置（文档类） |

### 17.9 下一轮建议（唯一动作）

**执行 §17.4 的合并提交**：`internal/compile/compile.go` 摘掉 v1 路径（`Run` 的 `case PipelineV1`
分支 + `LowerOnly` / `LowerOnlyWithTargets` / `ProjectionOnly` / `runPasses`）
**与** `internal/pass` 四文件删除**放在同一次提交**。

判据：
1. `go build ./...` 绿
2. `go list -deps ./internal/pass | grep 'internal/tir$'` **无命中** ← 本批的**核心目标**
3. 五包回归 `PASS`
4. v1 + v2 golden **零漂移**
5. 反向证：把某个桥接函数搬回 v1 文件 ⇒ 必须红

⚠️ **注意**：`runPasses` 是 v1 专用函数，摘掉它会连带 `deriveProjection`（`:615`）与
`presentation.Project`（`:593`）—— 后者是 §17.6(b) 那族负例的唯一诊断来源。
⇒ 摘 v1 路径时须同时处理 `runner.go:809`（已钉 v1，B 批须回访）。

### 17.10 派发单与报告索引

| 文件 | 用途 |
|---|---|
| `R6-dispatch.md` | R6 派发单（自包含） |
| `R6-summary.md` | R6 阶段总结 |
| `R7-summary.md` | R7 阶段总结 + 复用知识 |
| `reports/R6-cutover-B-prereq.md` | B 批前置收敛（**顶部有勘误，先读勘误**） |
| `reports/R7-pass-split-plan.md` | pass 拆分方案 A 施工图 |
| `reports/R7-pass-split-executed.md` | 拆分实施报告（删除部分被阻塞） |
| `reports/R7-explicit-contract.md` | 显式契约补齐（纠正了 lead 两处前提错误） |
| `reports/R6-prohibited.md` | `prohibited` 全 target 闸门 |
