# 能力审计 batch 4.8 closeout — 分层符合性（T0/T1/T2）与产物所有权

- **日期**：2026-10-19
- **任务**：`tasks/capability-audit-wb-prompt-4.8.txt`（GAP-INFRA-4/5/8/9/10、STALE-INFRA-1）
- **执行者**：WorkBuddy 主会话
- **性质**：纯文本；不改 Go、不改 `templates/*/target.yaml`、不改 `conformance/**` 与 golden、不新增诊断号、不 commit

## 1. 必读与取证

| 材料 | 用途 |
|------|------|
| `tasks/capability-audit-rulings-workbuddy.md` | 全局禁令；批次边界（纯文本、不 regen golden、不 commit） |
| `reports/sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md` §2、§4 | GAP-INFRA-4/5/8/9/10 的最小 MUST 与证据行 |
| `spec/07-conformance.md` §2、§4、§5、§7 | 现行声明、测试结构、extension 术语、`CONF-*` |
| `internal/conformance/targetlayer.go` | runner/target 分工、`SkippedCheck`、required 组合、T1/T2 执行 |
| `internal/conformance/runner.go` | 三层计数、`tierOfCheck`、`compareDeclaration` |
| `conformance/targets.yaml` | 注册项、required、`scenarios: false` 的 gin 覆盖缺口 |
| `internal/conformance/onceabi.go`、`internal/render/v2/{emit,onceabi,registry}.go`、`internal/compile/manifest.go` | once/ABI 所有权、kind 闭集、missing-once 报告 |
| `internal/conformance/negativepatch.go`、`scenario.go`、`derived.go` | 补丁清单断言、T2 断言闭集、派生期望 |
| `docs/rfcs/README.md` 规范落点台账 | RFC-0019「accepted 未吸收」；RFC-0032 登记 |

**取证口径**：静态读码 + 审计报告；本批**未跑** `targets.x6`、`scc conformance` 或任何 `go test`。
因此本文所有「实现现状」均为源码事实，不是运行结果。

## 2. 产出

| 文件 | 变更 |
|------|------|
| `docs/rfcs/RFC-0032-layered-conformance.md` | **新建**（draft，499 行，19 节）：T0/T1/T2、target 委托、skip/`not_run` 计分、Level 与 buildinfo、once/ABI、扩展清单、scenario、CLI、替代方案、迁移与测试计划 |
| `spec/07-conformance.md` | §2 增 Level 推导一句；§4.2 勘误目录树；新增 §4.4（含 §4.4.1 五条现行边界、§4.4.2 映射摘要）；新增 §5.1 术语、原 §5 改为 §5.2；§7 增 `CONF-*` 定性一句 |
| `docs/rfcs/README.md` | Index 增 RFC-0032 行；规范落点台账增 0032 行（draft / RFC 决策 / `spec/07 §4.4` 指针） |
| `reports/cap-audit-batch4-8-closeout.md` | 本文件 |

**未改动**：`internal/**`、`templates/**`、`conformance/**`（含 `targets.yaml` 与 golden）、`spec/` 其余章节、`.workbuddy/memory/**`。

## 3. 关键裁决

1. **术语二选一（GAP-INFRA-4 (4)）**。不带限定的 **extensions** 一律指**能力扩展**
   （`conformance.extensions`）；检查资产一律称**扩展检查套件**（suite，
   `conformance/extensions/<id>.x6`，`--extension <id>` 选择）。执行套件不增删声明；
   声明能力不表示套件已执行；报告必须分列。选择此侧的理由：改名 `conformance.extensions`
   会同时改 `conformance.yaml`、`buildinfo`、`ExtensionIDs` 与已发布声明，迁移面最大。
2. **三层与 ID 前缀**（GAP-INFRA-4）。T0 = target 无关、不可 skip；T1 = target 产物静态检查
   （`verify:` + once-ABI）；T2 = target 行为检查（`runtime:` + scenarios + derived smoke）。
   层由 Check ID 前缀决定，不由目录决定。`actions.x6` 同时贡献 T0/T1/T2 是正确形态，不是
   目录污染。
   **权威口径**：`spec/README §1.1` 的权威链不含 draft RFC。因此 `spec/07 §4.4` 只把
   RFC-0032 作**指针与提案档案**，现行边界写成 L1–L5 五条；RFC 的其余 MUST 待
   `accepted` 后回写。这样避免 `spec/` 与 draft 并列成第二份法律（D-47 Q1 口径）。
3. **target 委托**（GAP-INFRA-4）。语言工具链命令只出现在 target manifest；runner 可调用
   通用执行载体（`/bin/sh`、容器运行时），但命令载荷必须来自 manifest。环境缺前置 = skip；
   产物缺失 = fail。两者不得互换。
4. **skip 计分新增第四态 `not_run`**（GAP-INFRA-4 的 skipped 计分）。`scenarios: false`
   的 required 条目不会产生 pass 或 skip，报告会显示干净的零。本文把它定义为
   **manifest 主动关闭**的 `not_run`，必须按条目与层枚举，且不得被描述为「已覆盖」。
   这直接回应 `conformance/targets.yaml:66-70` 的自述「The number looks clean; the
   behavioural coverage is zero」。
5. **Level 与 buildinfo**（GAP-INFRA-4 (5)）。Level 必须由同一次套件结果推导；`buildinfo`
   只能缓存。`Level N`（T0 核心）与「Level N + 条目 X 的 T1/T2」必须分开声称：T1/T2 是
   target 能力，不得抬高编译器 Level。Level 3 仍 Unspecified。
6. **once/ABI 最小 MUST**（GAP-INFRA-8）。每次编译发布所有权清单（`generated` /
   `written_once` / `preserved`）；清单外文件发布时清除；once 文件不被覆盖；`abi` 只许
   声明在 once 条目；kind 闭集；golden 从 IR 提取而非 once 文件；缺失 golden 是失败；
   declared-once-not-produced 必须可见。RFC-0019 保持 **accepted 未吸收**，本文只收
   符合性侧所有权，不收 service 声明形状。
7. **扩展清单与 T2 闭集**（GAP-INFRA-5/9）。`type` / `op` / `pipeline` 闭集；未知值必须
   是清单错误；`expect_codes` 包含、`absent_codes` 排除、`exactly_codes` 计数；补丁断言
   的 severity 域成文为 error；`status` 无消费方，必须标 informative 或移除。Scenario
   断言闭集为 `literal` / `{regex}` / `{exists}` / `{absent}`；期望来自 wire contract、
   TIR 与 smoke 矩阵；缺参拒绝必须在授权之后判定。
8. **CLI 最小契约**（GAP-INFRA-10）。`scc conformance` 参数、未知/重复套件拒绝、退出码
   语义、报告五项信息、`--level all` 取声称值。其余子命令不列为作者面契约；`scc codes`
   完备性回指 `spec/06` §5.3 D6。

## 4. 验收

```sh
wc -l docs/rfcs/RFC-0032-layered-conformance.md
# 499

grep -c '^## ' docs/rfcs/RFC-0032-layered-conformance.md
# 19

grep -n '^### 4\.4\|^#### 4\.4\|^### 5\.1' spec/07-conformance.md
# 129:### 4.4 分层符合性（T0/T1/T2）与 target 委托
# 137:#### 4.4.1 现行 Normative 边界
# 147:#### 4.4.2 目录与检查类映射
# 168:### 5.1 术语：能力扩展与扩展检查套件

grep -n '0032' docs/rfcs/README.md
# 41: Index 行（draft）
# 83: 规范落点台账行（RFC 决策；spec/07 §4.4 指针）

grep -n 'CONF-\*' spec/07-conformance.md
# 214: CONF-* 是 runner 结果码，不是结构化诊断码（见 spec/06 §5.3.6）

git status --short -- docs/rfcs/RFC-0032-layered-conformance.md docs/rfcs/README.md spec/07-conformance.md
#  M docs/rfcs/README.md
#  M spec/07-conformance.md
# ?? docs/rfcs/RFC-0032-layered-conformance.md
```

**改动面**：本批只写上述 3 个规范/RFC 文件 + 本 closeout。工作树中 `internal/**` 与
`templates/**` 的 `M` 标记来自批次 3/3b 的既有基线，本批未写入（可对照
`cap-audit-batch3-closeout.md`、`cap-audit-batch3b-closeout.md`）。

**禁令核对**：

- 未改任何 `.go`；未跑 `go test` / `scc conformance` / `targets.x6`。
- 未改 `templates/*/target.yaml`、`conformance/targets.yaml`、`conformance/goldens/**`。
- 未新增诊断号、未改码表、未 regen golden。
- 未 commit。

## 5. 残余与后续

| 项 | 类型 | 处置 |
|----|------|------|
| RFC-0032 仍为 `draft` | 流程 | 需 owner 裁决后升 `accepted`，再把 §6 Level 推导、§7 once/ABI、§8 manifest、§9 scenario、§10 CLI 回写 `spec/07 §4.4`（或 `spec/06 §2.2`） |
| required skip 不改变退出码 | 代码批 | `cmd/scc/main.go:196-220` 无条件打印 `conformant`；按 RFC §5 S4 / §10 C3 收敛 |
| Level 由常量决定 | 代码批 | `buildinfo.ConformanceLevel` 与 `compareDeclaration` 自比较；按 RFC §6.1 L3/L4 改为「运行结果 → 声明」 |
| `CONF-002` 零实现 | 代码/规范批 | `spec/07 §7` 保留 warning 条件，参考实现不产出；是否保留由 owner 定 |
| `status` 字段无消费方 | 代码/规范批 | 146 处 `status: pass`；按 RFC §8 M7 标 informative 或移除 |
| `presentation.x6` 双重角色 | 命名 | 本批用 E3 区分“能力声明 / 套件执行”；若改名需同步 `conformance.yaml`、`buildinfo`、`ExtensionIDs`、CLI |
| gin `scenarios: false` | 已登记缺口 | 保持 `required: true`；按 RFC §5.4 报 `not_run`，不伪装为零 skip；翻转条件见 `targets.yaml` 注释与 `gap.md` GAP-008 |
| once 所有权条款落点 | 规范批 | RFC-0019 仍 accepted 未吸收；`spec/06 §2.2`（Render）或 `spec/07 §4.4` 待 acceptance 后回写 |
| T1/T2 未实跑 | 取证缺口 | 本机 `targets.x6` 可能 OOM；本批为静态取证，执行批应用负例（P1–P16）钉住 |
| `spec/07 §4.2` 的 Level-3 树 | 观察 | 实际 `conformance/level-3/` 内容未核；本批只把 `manifest.yaml` 留在树中，不新增字段声明 |
| `spec/06 §5.3.6` 与 §7 的 `CONF-*` 定性 | 跨章一致性 | 本批已在 §7 补一句并回指 §5.3.6；无新增码位 |
