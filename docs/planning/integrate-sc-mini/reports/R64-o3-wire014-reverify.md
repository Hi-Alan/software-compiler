# R64 — `O3` schema 漂移 5 点 / `WIRE-014` 只读复验 + `GAP-008` 归档

**性质**：只读复验 + `gap.md` 追加归档标记。⛔ 未动任何 `.go`；⛔ 未改 `PROGRESS.md`；⛔ 未 `git add`/`commit`；⛔ 未触碰 `internal/conformance/targetlayer.go`（兄弟在途）、`.workbuddy/**`、`RFC-0021*`、`DECISION-JOURNAL.md`、`reports/R64-rfc0021-adjudication.md`、`PROGRESS.md`、`reports/DECISION-R63-owner-packet.md`（并行 agent / lead 在改）。

## 1. 基线与出处

| 项 | 值 |
|---|---|
| 本仓 HEAD | **`86dbe01c68e7e5cb3f36e13ef8b8691e2ec6f109`**（branch `integrate/sc-mini`） |
| 出处报告 | `docs/planning/integrate-sc-mini/reports/R36-O3-consumer-design.md`（其自身行号锚点 `be5aa00`） |
| §6 实际行号 | 标题 **`:262`**；5 个编号点 = **`:264` `:265` `:266` `:267` `:268`** |
| `§3 #8` 登记行 | `docs/planning/integrate-sc-mini/PROGRESS.md:106`（`| 8 | **`O3` schema 漂移 5 点** · `WIRE-014` · `SKILL.md` once 策略 | 遗留 | 低 | `reports/R36-*.md` §6 |`） |

⚠️ **命名 vs 原文**：`§3 #8` 的「`O3` **schema 漂移 5 点**」是 `PROGRESS.md:106` 的**概括**；`R36 §6` 原文标题是「owner 需要二次拍板的点（按优先级）」，列 **5 条**。二者**逐条对应**已由本仓旁证钉住 —— `PROGRESS-ARCHIVE-R20-R47.md:3448` 原文写「`R36` §6 列 **5 个待拍板点**」并逐条复述；`§47.6`（`:3410`）/ 登记表（`:3184`）把该问题命名为 `O3`「schema 4 个列属性无消费者无校验器」。**本报告按 `R36 §6` 原文列点**（与 `DECISION-R63-owner-packet.md:26` #14「请以 `reports/R36-*.md` §6 原文为准」一致）。

**漂移本体（供判读，非 5 点之一）**：`cmd/agui-emit/analytics.schema.json` 声明 4 个列属性（`bucket`:134 `per`:138 `link_days`:142 `duration`:146）+ `additionalProperties:false`:155；而产出实例 `conformance/extensions/analytics.x6/expected/analytics.json` **只携带 `bucket`（:331）**，无 `per`/`link_days`/`duration`。

---

## 2. 逐点表（R36 §6 五点 → 今日状态）

| # | 原文列点（逐字引一段，行号 = `R36:264`…`268`） | R36 时状态 | 今日状态 | 证据（`文件:行号` / SHA） | 判定 |
|---|---|---|---|---|---|
| 1 | 「**「谁读它」是否接受「测试为唯一消费者」？** 本仓无产品级下游（§D2）。…若接受测试闭环，可执行 D1 落点 A/B。」 | 待 owner 拍板 | 仍 open（政策未裁） | 本仓内消费者仅 `internal/conformance/agui_e2e_test.go:327/333/348/470/524`（诸断言）；`analytics.columns` 生产者 = `cmd/agui-emit/main.go`；本仓无前端消费者 | **仍 open** |
| 2 | 「**是否批准改动 `cmd/agui-emit/main.go`（破 R25 逐字节移植不变量）？** 这等价于 R25 §6 的选项 (b)。不批准则只能走落点 B…」 | 待 owner 拍板 | 仍 open（**未批改**；emitter 仍不读 `bucket`） | `cmd/agui-emit/main.go:50-55` `column` 结构体只有 `Name/Role/Agg/Label`；`:223-238` `columnsPayload` 仅投影 name/role/agg/label | **仍 open** |
| 3 | 「**O3 的「补消费者」是否重新定义为「补产出端 + 读端」？** …实际是 T-F2(`per`)/T-F3(`duration`)/link-surface(`link_days`) 的合并批次…」 | 待 owner 拍板 | 仍 open（**本体未收口**）；但「产出端」的 lowering 已由 T-F1/T-F2(及 duration) **另批**落地 | IR 已建模：`internal/analytics/compile.go` `Per`:190 / `PerColumn`:197 / `Duration *DurationIR`:204 / `LinkIR.Days`:139；lowering 已实现：`internal/analytics/sqlgen.go` `buildPerAvg`:725 / `buildDuration`:785；**然而 manifest 载体 `SQLColumn`（`sqlgen.go:173-194`）仍无 `Per`/`link_days`/`Duration` 字段，`columnsOf`（`:406-419`）不投影它们** | **仍 open** |
| 4 | 「**schema 的 `additionalProperties:false` 与「产不出的声明」这对矛盾如何处置？** 是要「声明必须可产出」（则须删/标注 3 条死声明，并加产出-声明一致性闸门），还是维持现状…」 | open（核心漂移） | 仍 open（**漂移原样存在**） | schema 仍声明 `per`:138 / `link_days`:142 / `duration`:146 且 `additionalProperties:false`:155；产出实例 `expected/analytics.json` 仅 `bucket`:331，三键零命中 | **仍 open** |
| 5 | 「**是否重开 PROGRESS §47.5 对 `link_days` 的 (a) 裁定？** §47.5 已写明重开条件正是「给 `column` 结构体加读端」…」 | 待 owner 拍板 | 重开条件**未触发**（§47.5(a) 维持） | §47.5 = `PROGRESS-ARCHIVE-R20-R47.md:3400`；`column` 结构体（`main.go:50-55`）仍未加任何读端 | **仍 open（未触发）** |

**附：R36 §C2 的机制性前提今日已失效（前提消失，非结论翻转）**
R36 §C2 记「`per`：`generateQuery` 对含 `per` 的 query **直接报错拒绝**（`sqlgen.go:328-332`「S7a-2 pending」）」、`link_days` 类似拒绝。**今日**：`sqlgen.go` 已有 `buildPerAvg`(:725)/`buildDuration`(:785)，R33(T-F1) 把 link 拒绝分支换成 `LinkExpr` 真实现；全仓 `"S7a-2 pending"` 仅剩 `sqlgen.go:1147`（`filter op` 的 `storage.column_types`，**与 `per` 无关**）。⇒ R36 对 `per`/`link_days` 的「报错拒绝」**理由**已不成立，但 §C2 的**结论**（`SQLColumn` 不携带三键 ⇒ manifest/consumer 契约里没有它们）**今日仍成立**（见逐点表 #3/#4 证据）。

---

## 3. 仍 open 项的「影响面 / 最小动作 / 可否上门控」

| # | 影响面（产物错 vs 文档/契约漂移） | 修它的最小动作 | 能否用「会变红」的闸门钉住 |
|---|---|---|---|
| 1 | **政策**，不改产物；决定是否花工接 read 端 | owner 一句话：接受「测试为唯一消费者」或记为「本仓无法闭环」 | ⛔ 不可（政策选择，非可观测不变量） |
| 2 | 改 emitter 会与 sc-mini 源**分叉**（产物层面一致性，非错值） | owner 批准落点 A（改 `main.go`）或落点 B（加投影包） | ⚠️ **本仓无**自动门控钉 `main.go == sc-mini 源`；R25/R26 仅**手工** `diff`（5964 B）记录（`R25-agui-emit.md:26,359`；`R26-agui-e2e.md:344-345`）。若要钉须依赖仓外 sc-mini 路径，一般不做 |
| 3 | **范围界定**（政策）+ 其子前提 lowering 已完成 | owner 界定「补消费者」的实际范围 | ⛔ 不可（范围问题） |
| 4 | **契约 vs 实际产出的漂移**：消费者按 schema 会以为 `per`/`link_days`/`duration` 是合法输入，**读到的恒为空** ⇒ 可能致消费端误判（**是契约承诺错，非编译器产物错**） | 二选一：**(i) 补产出端**（`SQLColumn` 加三字段 + `columnsOf` 投影 + 再生 golden）；**(ii) 降级 schema**（给三条死声明加 `"$comment":"documentation only"` 或删）并加「产出-声明一致性」闸门 | ✅ **能**（`R36 §6.4` 已提出）。**今日无该闸门**：全仓无测试消费 `analytics.schema.json`，仅 2 条规则被**手工移植**到 `agui_e2e_test.go:445-447`（`PROGRESS-ARCHIVE-R20-R47.md:3396`）。落点建议：`cmd/agui-emit/` 新增测试，断言「schema 声明的每个 column 属性，产出实例里至少有一个载体」 |
| 5 | 「`link_days` surface」的取舍（政策） | owner 裁是否重开 §47.5 | ⛔ 不可（政策）；但**重开条件本身可观测**（= `column` 结构体加读端，`main.go:50-55` 今日未加） |

---

## 4. `WIRE-014`（单列 —— 其性质**不是**「schema 漂移」）

**按原文定性**：`WIRE-014` = 「分析查询消费 `write_only`/`sensitive`/当前 subject 不可读字段」的**诊断码**，登记于 `internal/diagnostic/codes.go:305`，`Status: StatusReserved`（注释 `:292-303`）。本仓对该项的原始表述是「**`WIRE-014` 翻 Active**」—— 即：S7a-1 把授权拒绝做成了**结构化 `Rejection`**（`CompileResult.Failed`）而**非诊断码**，故当无 raiser；S7a-2 计划把拒绝接到该码并翻 `Active`，属**语义变更**（S3c 记「随 PS 接入启用」）。出处：`PROGRESS-ARCHIVE-R20-R47.md:1481/1510/1766`、`README.md:132`、`R25-analytics-negative.md:234`、`code-mapping.md:378`、`S7a-1.md:168`。

| 项 | 今日实测 |
|---|---|
| 登记状态 | `internal/diagnostic/codes.go:305` 仍 `StatusReserved` |
| raiser | 非测试 Go 源码中**无** `WIRE-014` 发出点（`git grep` 仅命中该登记行与注释）；授权拒绝仍以结构化 `Rejection` 返回 |
| 旁证 | `reports/R63-active-raiser-gate.md:60` 记「`WIRE-014`(`codes.go:304`) 为 `StatusReserved`」 |
| **判定** | **仍 open（未翻 `Active`、未接线）** |

- **影响面**：拒绝以结构化数据返回，消费者拿不到 `WIRE-014` 诊断码 ⇒ 属**契约/覆盖完整性**，**不是产物错**。
- **最小动作**：把授权拒绝接到该码并改 `Status` 为 `Active`（一条接线 + 一处状态），或 owner 裁「维持 `Reserved`」。
- **门控**：✅ **能，且已存在** —— `internal/diagnostic/analysis_codes_test.go:256` `TestActiveAnalysisCodesHaveARaisingSite`（`:261-265` 在 `StatusActive` 时把 `wire014` 纳入集合）⇒ 若「翻 `Active` 而无 raiser」会**变红**；反向 `:160` `TestReservedAnalysisCodesHaveNoRaisingSite`（`:172-175` 纳入 `wire014`）钉「`Reserved` 不许偷跑 raiser」。⚠️ 现有闸门钉的是**一致性**，**不能替 owner 决定「是否翻」**。

---

## 5. `GAP-008` 归档

**原条目**：`gap.md` 标题 **`:550`**（`## GAP-008：`crm-gin` 的 T2 完全不执行，而该条目声明 `required: true``）；原「**状态**」行 `:552`。全文另有引用行 `:642`/`:647`（归档前）。

**追加方式**（遵 `AGENTS-02-decision-model.md:106` §5 **S2**：「改写为「已推翻 + 出处」，⛔ 不删除」）：在原 `:552` 状态行**之后**插入一行归档标记；**原述、编号、问题描述一律未删未改**。

**归档标记落点**：`gap.md` **`:553`**（工作区，已 edit）。其后行整体 **+1**（原 `:642`→`:643`、`:647`→`:648`）。

**追加原文逐字**：

> - **🔴 已归档（owner 裁决 2026-10-15）**：**登记为已知缺口，不阻断删除**（原述保留于上，⛔ 不改写、不改编号）。归档证据：`docs/planning/integrate-sc-mini/PROGRESS.md` **§86.7**（「更正：GAP-008 仍为 hollow（实跑证据推翻 §86.6 的静态误判）」）＋ **§86.8(f)**（「GAP-008 归档（crm-gin T2 hollow，已登记不阻断）」）；版本锚点 `86dbe01c68e7e5cb3f36e13ef8b8691e2ec6f109`（⛔ 不写裸行号，小节号随版本漂移）。实证：实跑 `scc conformance --extension targets.x6` 中 `t2.behavior.crm-gin` 命中 **0**（§86.7）；即「已注册条目（`required: true`）的 T2 从未执行」这一空洞**不再阻断 S3d/v1 删除**（v1 管线已于 `5a6c19b` 删除）。

**两种独立手段证明「条目存在且标记已落」**（均报命中总数）：

| 手段 | 命令 / 工具 | 结果 | 命中总数 |
|---|---|---|---|
| 1 | `/usr/bin/grep -nE 'GAP-008' gap.md`（及 `-c`） | 行 `550` / `553` / `643` / `648`；归档标记 `已归档（owner 裁决 2026-10-15）` 命 **1** | `GAP-008` **4**；标记 **1** |
| 2 | Grep 工具（ripgrep）`GAP-008\|已归档（owner 裁决 2026-10-15）` | 行 `550` / `553` / `643` / `648`（与手段 1 逐行一致） | **4** |

⇒ 两手段一致：`GAP-008` 条目**存在**（`gap.md:550`），归档标记**已落**（`gap.md:553`）。

**小节号核实**：`git show HEAD:docs/planning/integrate-sc-mini/PROGRESS.md | /usr/bin/grep -n '86\.7'` ⇒ 命中 `:520`（`### 86.7 更正：GAP-008 仍为 hollow…`）。§86.7 **存在**；另 §86.8(f)（`:598`）原文即「**GAP-008 归档**（crm-gin T2 hollow，已登记不阻断）| §86.7」。写小节号 + SHA 锚点，⛔ 未写裸行号。

---

## 6. 未核实 / 存疑（如实列，⛔ 不猜）

1. **命名 vs 原文**：「`O3` schema 漂移 5 点」＝ `PROGRESS.md:106` 的概括；`R36 §6` 原文实为「owner 二次拍板点」5 条（其中仅 #4 是纯 schema 漂移，其余为政策/范围）。本报告按 §6 原文列点（与 `DECISION-R63-owner-packet.md:26` 指引一致）。此为**术语存疑**，非事实不明。
2. **R25「`main.go` 逐字节 = sc-mini 源（5964 B）」今日未复验**：需仓外 sc-mini 源，**不在本轮只读范围**。仅据 `main.go:50-55` 无 `bucket` 读端 ⇒ **倾向**「未改动」，但**未做字节 `diff`** ⇒ 不确定是否仍逐字节相同。
3. **`duration`(T-F3) 是否已作为**正式批次**落地**：`sqlgen.go` `buildDuration`:785 与 `compile.go` `DurationIR`:153/`Duration *DurationIR`:204 今日在 HEAD **存在**（直证「lowering 已实现」）；但其对应 owner 裁决/提交批次**未核**（`reports/R39-TF3-scout.md` 本身标注为**只读 scout**）。故「duration 产出端 lowering 已落地」是今日事实，「T-F3 已作为正式批次收入主线」**未核实**。
4. **「本仓无产品级下游」**：R36 §D2 的断言；我今日复验的是**本仓内**消费者仅 `agui_e2e_test.go`（`git grep`）。**仓外**（sc-mini AG-UI host / 前端 / `agui_stub.sh`）**未查**，不能排除仓外存在读端 ⇒ 逐点表 #1 的判定仍为「政策待裁」而非「确证无下游」。

---

## 7. 一句话总结：`§3 #8` 本轮之后的剩余真实工作量

`O3 §6` 五点今日**均仍 open**（T-F1/T-F2 仅消除了 R36 引用的两个「报错拒绝」**前提**，**未**补 manifest 键与读端），`WIRE-014` 仍 `Reserved` 未翻 `Active` ⇒ **`§3 #8` 剩余真实工作量 = ① `O3` 的 schema-产出漂移收口（点 4 为核心，含新增一条「产出-声明一致性」闸门）；② `WIRE-014` 是否翻 `Active`/接线** —— 两件都等 **owner 一句话**，均属**非错值类**（产物不会因此错误输出），优先级**维持「低」**；`SKILL.md` once 策略**已由另批收尾**（`R64-s7a2b-skill-once`），不在本轮范围。
