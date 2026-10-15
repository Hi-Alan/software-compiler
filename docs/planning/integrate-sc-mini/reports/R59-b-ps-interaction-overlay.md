# R59-b：`ps:interaction` / `ps:overlay` 落地状态取证（只读）

- 批次：`r59-b2-ps-interaction-overlay`（**只读 · 无副作用**；前身 `r59-b` 因基础设施 500 于 68s 死亡）
- 日期：2026-10-14
- 基线：`integrate-sc-mini` 工作树 HEAD（**未改任何既有文件**，未 `git add`/`commit`）
- 低成本回归：`regress.sh test internal/lower internal/compile internal/conformance` ⇒ **3/3 PASS**（基线绿，说明 §1.2 的 pending 断言是承重的、会变红）

## 0. 一句话结论
`ps:interaction` / `ps:overlay` 在本仓**没有任何能力承载体**：**v1 与 v2 都没有 PS 语法可声明它们，v1 端连 `Pending` 字段都不存在**。二者唯一存在形态 = `internal/lower/lower.go:258-261` 把两个字符串 append 进 `frontend.Pending`，再由它序列化进 `frontend.ir.v2.yaml` 的 `pending[]` 段。⇒ **把这两条列为「可信删除 v1」的前置是范畴错误**（见 §2 / §5）。

---

## 1. 事实取证（消费点 `file:line`）

### 1.1 唯一生产点（两种独立手段一致）
- 手段① `git log -S'"ps:overlay"' -- internal/lower/lower.go`：首次出现于 `99fb4ca`（S3a-1，v2 首个 lower 批次）。
- 手段② 生产字符串字面量（排除 `_test.go`）：全仓**仅** `internal/lower/lower.go:259-260`。
- 落地形态：`internal/lower/lower.go:258-261`
  `frontend.Pending = append(frontend.Pending, "ps:interaction", "ps:overlay")` —— append 到 **frontend 侧**（非 `l.pend`）。
- 注释自述：`internal/lower/lower.go:182-183` 逐字 `the pre-existing registration, kept.` —— 与其余 5 条「带逐能力测量」不同，这两条**从未被单独测量**。

### 1.2 承载体 / 消费点
- 序列化载体：`tir2.Frontend.Pending []string`（`internal/tir2/frontend.go:13`，yaml tag `pending`）。生产即写入 `.v2` 产物。
- 产物 golden（`frontend.ir.v2.yaml` 的 `pending:` 段），共 **11 个**：
  - `internal/compile/testdata/v2ir/**/frontend.ir.v2.yaml`（10 个样本）
  - `internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml:121-122`（1）
- 会变红的断言：
  - `internal/compile/v2_ir_test.go:142-149` **正向**：前端 IR 必含 `dp:l1, dp:l4, ps:interaction, ps:overlay`
  - `internal/compile/v2_ir_test.go:159-166` **负向**：backend IR **不得**含 7 条 `ps:*`（含这两条）
  - `internal/conformance/v2_conformance_golden_test.go:184-186` 正向 / `:193-196` 负向（同构）
  - `internal/compile/capabilities_probe_test.go:35-58` backend pending 精确集（注释明确这两条只挂 frontend）
- ⛔ **无任何 IR 字段 / 模板 / 渲染 / 产物语义承载**（否定性结论，**两手段复验**）：
  - 手段①：`grep -rnE '^\s*(interaction|overlay)\s*:' {conformance,examples,internal}/**/*.yaml` ⇒ **命中 0**。
  - 手段②：`templates/**` 内 `interaction` 命中仅 composer 的 `--no-interaction` 参数（无关）；`grep -rniE 'interaction|overlay' internal/prespec internal/tir` ⇒ **命中 0**。
  - ⇒「承载」仅指 `pending[]` 里的一个**字符串**：没有对应 tir2 字段、没有模板分支、没有 golden 语义段。

### 1.3 v1 落地状态 = **未落地**（两手段一致）
- v1 `internal/tir/types.go`（`FrontendIR`）**无 `Pending` 字段**；`grep -rniE 'pending|interaction|overlay' internal/tir/` ⇒ **命中 0**。（v1 连「登记机制」都没有）
- v1 唯一 PS 消费点 = `presentation.Project`（`internal/presentation/spec.go:341`），只覆盖 **label / emphasis / compose / form-order / blocks** 五类（`projectListColumns:425`、`projectForm:458`），**无** interaction/overlay 分支。
- **PS 语法层根本不支持声明**：`schemas/presentation.spec.schema.yaml` 无 `interaction`/`overlay` 关键字；`internal/prespec/types.go` 的 `View` 无对应字段；`LoadFromDir` 用 `KnownFields(true)`（`internal/presentation/spec.go:52`）⇒ 写了也报 `PRES-001`。
- 权威对照（结论性）：`docs/planning/integrate-sc-mini/reports/R49-v2-frontend-proj-plan.md:90-98` 映射表 —— `ps:overlay` / `ps:interaction` 的「PS 源字段 = **—**」「不在本次范围（**预置登记**）」，而其余 5 条均标注源字段与目标 tir2 字段。
- 理论侧同证：`theory/PRESENTATION.md:285` `interaction → pages[].interaction`（**设计态，未接线**）；`:122`「`interaction` 语法与 Expand 未接线」；`:310` 列入开放问题；其实现计划即 `tasks/S6a-presentation-interaction.md`（L 规模、先改文档**停下等人审**）。

⇒ **v1 从未落地这两项**（源码读 `tir` 类型 + `spec.go`；grep 计数 0）。

---

## 2. 「纳入前置」的语义

**(a) 若 v1 从未落地 ⇒ 删 v1 是否失去能力？** —— **否。**
v1 没有 `Pending` 通道、没有 `interaction`/`overlay` 语法、`Project` 无对应分支、任何 v1 产物无该键（上述 0 命中）。删除 v1 不会移除任何 interaction/overlay 行为——**它本就不存在**。

**(b) 「纳入前置」具体意味着什么工作？** —— 对这两个名字，**「纳入前置」是范畴错误**：
- 「删除 v1 的前置」本意 = 「v2 覆盖了 v1 的能力」。而 interaction/overlay **不是 v1 的能力**，无从「覆盖」⇒ 作为删除前置**不成立**。
- 唯一有意义的解释是把它当作 **v2 的「新增能力」backlog**（与删 v1 解耦）：
  - `ps:interaction` = 实现 Interaction Pattern Expand ⇒ 工作量 = **实现新能力**（S6a 批次，L）。
  - `ps:overlay` = **无任何已定义语义**（R49:97 源字段为「—」）⇒ 要么由 owner 现定义（invent），要么作为「PS overlay 类别」的冗余占位**退休**。**不存在「补一条断言」可做**——没有承载物可断言。

---

## 3. 最小可行定义（若 owner 要落地）

- **`ps:interaction`**：PS 在 `views[]` 增 `interaction: <Name>`（INTERACTION.md 原子壳/组合 Name）；预设 `Expand` 把 Name 展开为 `pages[].interaction`（前端页壳）。载体：`prespec.View.Interaction string` → `tir2.Page.Interaction`。消费：vue 页壳模板。**当前两端皆无此载体**，属新建。
- **`ps:overlay`**：**无既有语义可最小化**。若指「整条 PS overlay 机制」，它已由 5 条具体能力覆盖（label/emphasis/compose/form-order/blocks），此名**应退休**；若 owner 另有所指，须先给出「PS 声明形状 + 目标 tir2 字段 + 消费者」三件套，否则「最小定义」写不出。

---

## 4. 代价清点（按「改动拖拽谁」切）

### 4.1 真要落地 `ps:interaction`（= S6a 规模，非本议题可闭环）
从「定义」到「有会变红的闸门」需动：`internal/prespec/types.go`（+字段）· `schemas/presentation.spec.schema.yaml` · `internal/presentation/spec_v2.go`（ProjectV2 投影）· `internal/tir2/*.go`（Page 新字段）· `internal/lower/lower.go:258-261`（从 pending 移除）· `templates/**`（vue 页壳）· 测试 `v2_ir_test.go` / `v2_conformance_golden_test.go` · golden 重生成。
**golden 重生成入口（本仓有且仅有三类，已核）**：
- `S3A3_REGEN_V2IR`（`internal/compile/v2_ir_test.go:62`，7 样本）
- `R9B1_REGEN_V2CONF`（`internal/conformance/v2_conformance_golden_test.go:44`，3 样本：level-1/quote-to-cash、level-2/lifecycle、level-2/unit-conversion）
- `R17_REGEN_PS_NARROW`（`internal/lower/ps_narrow_list_columns_golden_test.go:70`，1）

### 4.2 「退休」这两个 pending 名（推荐的最小动作，与落地无关）
仅需动：`internal/lower/lower.go:258-261`（删两行 append）· `internal/compile/v2_ir_test.go:144`（正向名单）· `internal/conformance/v2_conformance_golden_test.go:185`（正向名单）；**负向名单**（`:161` / `:195`）**可保留**（其语义是「backend 不得声明前端侧 pending」，仍成立）。+ 11 个 golden 的 `pending:` 段重生成（上面三类入口）。
⇒ **零 tir2 字段改动、零模板改动**。

---

## 5. 建议（取舍）

**建议：不将 `ps:interaction` / `ps:overlay` 纳入「可信删除 v1」的前置。**

- 取舍依据：二者**不是 v1 的能力**（v1 无 `Pending`、无语法、`Project` 无分支、产物无该键，两手段 0 命中）。列为「删除前置」= 把**删除时点**绑到一个**从未存在的 v1 能力**上。
- 对「若纳入，会不会推远删除时点」的**直接回答：会**。`ps:interaction` 需新建 PS 语法 + Expand + tir2 载体 + 模板 + golden，规模 L，且 `S6a` 明文「先改理论文档停下等人审」；把它前置 = 让删 v1 去等一个**与 v1 无关**的新特性。

**可选最小动作（二选一，owner 裁）**：
1. **退休**这两条 pending（§4.2）；`ps:overlay` 语义本为「—」、不诚实；`ps:interaction` 转登到 S6a backlog。删 v1 不受影响。
2. 或**保留**（现状），但**只在文档登记为「v2 新增能力 backlog」**，明确其**不构成删除 v1 的前置/拦路石**（与 `PROGRESS.md:1096` C 类「不阻塞」一致）。

---

## 未完成 / 不确定项
- **未做**：跨 worktree 实验（无需——结论由只读源码 + grep 计数 + 回归 PASS 支持）。
- **不确定**：`ps:overlay` 的**原始意图**（S3a-1 处只有 append、无注释；R49:97 记「—」）。本报告「退休」建议基于「无已定义语义」；若 owner 另有定义，结论需重估。
- **未逐行复核**：`tasks/S6a-presentation-interaction.md` 的规模估算，仅核其为 L + 人审门。
- **证据强度边界**：以上为静态阅读 + grep 计数，支持「v1 未落地 / 零语义承载」的**强否定**；「删除时点推远」是**推断**（S6a 为 L 且有人审门）。
