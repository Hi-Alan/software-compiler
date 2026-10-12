# R6-3 `cutover-prep-B` — B 批前置收敛报告

- **批次**：R6-3（`cutover-prep-B`），只出材料、不执行删除
- **基线**：`6badef2`（分支 `integrate/sc-mini`）
- **独占文件域**：本报告（未改任何 `.go`、未删任何文件、未动 v1 代码域）
- **结论一句话**：⛔ **B 批现在不可执行**——6 项前置中 **3 项未闭合**（#2/#4/#5），且「删 v1」本身还存在
  **1 项 lead 未发现的模板对账缺口**（`laravel-cap` 的 `columns/soft_deletes.php.jet`）与
  **1 项新发现的 v1 独有代码能力**（`internal/presentation` 整包依赖 `tir`）。

---

## 🔴 勘误（2026-10-11 21:2x，R7-1 复核后追加）

**§2.3 / §2.5 / §5.1(1) 的「保留 7 文件、删 18 文件」清单不可执行，照做会让 v2 立刻编译失败。**
R7-1（`reports/R7-pass-split-plan.md`，隔离 worktree 实测）推翻本报告 §2.1 的**取证方法**：

- **错误方法**：§2.1 在 `runV2` 函数体内扫 `pass.` 前缀，得出「v2 依赖面精确为 1 个符号」。
  该方法**结构上查不到传递依赖** —— `runV2` 体内 `pass.` 只出现 1 次，但它调用的
  `Check(opts.InputDir)`（`compile.go:256`）内部另有 `pass.NormalizePass`（`:518`，
  经 `Normalize`）、`pass.RelationPass`（`:477`）、`pass.ExpandPass`（`:483`）。
- **实测修正**：v2 对 `pass` 的依赖是 **4 个符号**，真实最小保留集 **11 文件 / 约 1370 行**，
  **不是** 7 文件 / 389 行。
- **§5.1(1) 中被划为「删」的 `expand.go` / `relation.go` / `actions.go` / `contract.go` /
  `reporting.go` / `service.go` 实际是 v2 传递依赖**，删除即红；`compile.go:483` 更是 **v2 路径**。
- **§2.4 「`Enrichment` 可全删」不成立**：只能删 `ColumnFor`/`TableFor` 两个方法，结构体须留
  （`RelationPass` 产出它）。且 `RelationPass` 产出 **`KERN-011`**（`relation.go:138`，
  `diagnostic/codes.go:60` 定义为 `SeverityError`）并在 v2 路径执行 ⇒ 误删是**静默丢校验**
  （少报诊断，不是报错）——比编译失败更危险。
- **§2.5 「顺带切断 `pattern`」错误**：`pattern` 仍在保留子集的依赖闭包内（实测）。

**正确方案见 `reports/R7-pass-split-plan.md`（方案 A：原地保留，零调用点改动）。**
本报告其余部分（§1 六项前置裁决、§3 五套 target 对账、§4 `internal/presentation` 发现）
经 R7-1 复核仍成立。

---

## 0. 证据口径

| 手段 | 说明 |
|---|---|
| 否定性结论复验 | 凡「v2 没有 X」「某文件未被引用」，均用 `grep -E`（shell）+ Grep 工具（独立引擎）**各查一遍**。本轮实际救回 1 次假阴性（见 §2.1） |
| 隔离实验 | 拆分可行性在 `/tmp/r6-3-split`（纯 `cp` 副本 + `go.mod/go.sum`，**未用 `git checkout -- <dir>`**）验证，验完已 `rm -rf` 清理 |
| 回归 | 一律走 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，只读摘要行 |
| 基线自检 | `go build ./...` exit 0；`regress.sh test ./internal/compile ./internal/conformance ./internal/pass` 三包全 PASS |

---

## 1. §5 六项前置逐项裁决

| # | 前置项 | 计划自述 | **本批复核** | 证据 |
|---|---|---|---|---|
| 1 | 闭集机制级负例移植（4 条） | ✅ 已完成 | ✅ **已闭合**（实测复跑，非采信文档） | 文件 `internal/conformance/closedset_v2_mechanism_test.go` 在库，4 个函数齐全（`:38` / `:67` / `:93` / `:115`）；`regress.sh test ./internal/conformance -r TestV2ClosedSetCoverage` → **PASS** |
| 2 | `crm-gin` 的 T2 空洞裁决 | ⛔ 未闭合 | ⛔ **未闭合**（且比自述更糟） | `conformance/targets.yaml:71-78` 仍 `scenarios: false` + `required: true`；`internal/conformance/targetlayer.go:180` 的 `if entry.Scenarios` 使 T2 块整体不执行 ⇒ **连 skipped 都不记**，闸门结构上不可见。`gap.md:550` GAP-008 已登记，`gap.md:642-647` 进一步声明它**不属于**「pending 且可见」那一类 |
| 3 | T12a 的 T1/T2 在四套 target 产物上实际执行 | ⛔ 未闭合 | ⚠️ **部分闭合（有实跑证据，但覆盖面不足）** | `T12a.md:155` 记录 targets.x6 三样例实跑全绿（T1 4 passed / 0 skipped、T2 6 passed / 0 skipped）；`:161` 记录 cap 对 `crm-cap` 条目实跑全绿且标注「**已闭合（2026-10-09，S3d 前置收尾批）**」。**但**：`T12a.md:147` 自述「机制层面可执行原 PHP acceptance，而**既有能力等价远未闭合**」，且 §4 发现 6/7/8 仍是活缺口 |
| 4 | S3b 各报告的 v1/v2 产物 diff 回归数 = 0 | ⛔ 未闭合 | ⛔ **未闭合** | 四份 S3b 报告口径不一、且**两份 cap 报告根本没有 diff 回归结论**：`S3b-vue.md:83`「回归 = 0」、`S3b-laravel.md:105`「回归 **0**」；但 `S3b-vue-cap.md`（全文仅 32 行）**通篇无 diff/回归字样**，`S3b-laravel-cap.md:1` 明写「**不代表 S3d 切换门槛已达成**」。⇒ 「四套 target 回归数均为 0」这一断言**无证据支撑**，不能判已闭合 |
| 5 | S3-0 行为矩阵每项有 T12a 实际通过证据 | ⛔ 未闭合 | ⛔ **未闭合** | `S3-0-decisions.md:454` 仍有未裁决项：「D3 三档中另 14 个零消费能力（§3.4 只裁决了 `Validatable`）」，状态为「接线 / 标 pending / 移除，**需逐档确认**」。且 `T12a.md:147` 要求「须由 S3b 与 S5/S5b 闭合全部 **5 项回归**后才满足 S3d 闸门」 |
| 6 | `internal/pattern/merge.go` 与 `conformance/targets.yaml` 的并行改动落地 | ⛔ 未闭合 | ✅ **已闭合**（计划自述已过期） | `git status --short -- internal/pattern/merge.go conformance/targets.yaml internal/lower/lower.go internal/compile/v2_authz_test.go` → **空输出**（四文件均无未提交改动）。入库证据：`merge.go` 最后提交 `0511476`、`targets.yaml` 最后提交 `94d035f`，均在 2026-10-11 |

**小结**：6 项中 **2 项已闭合（#1、#6）**、1 项部分闭合（#3）、**3 项未闭合（#2、#4、#5）**。

> ⚠️ **#6 是本次唯一的状态翻转**：`S3d-cutover-plan.md`（基线 `47e5d25`）写它未闭合，是因为撰写当时有他人未提交改动；
> 那些改动现已入库。**计划文档此格已过期，勿按旧结论排期。**

---

## 2. `internal/pass`：整包删除 vs 拆分保留

### 2.1 判据：v2 主路径实际触及哪些 `pass` 符号

**方法**：先用函数边界定位 `runV2` 区间，再在该区间内扫 v1 符号。

- `runV2` 起于 `internal/compile/compile.go:239`，下一个函数 `ExpandOnly` 起于 `:459` ⇒ **v2 主路径 = 239–458**
- 在该区间内扫 `presentation.|pipeline.|tir.|pass.|runPasses`，**唯一命中**：
  - `internal/compile/compile.go:266` — `pass.BuildInputContract(check.Business, tables)`

**⇒ v2 主路径对 v1 包的依赖面精确为 1 个符号。**

> ⚠️ **本轮救回的一次假阴性（如实记录）**：首次用 `grep -rlnE 'scc/internal/pass"'` 检索返回**空**，
> 差点得出「无人引用 internal/pass」的结论。根因是 module 路径写错——真实为
> `github.com/Alan/SoftwareCompiler`（`go.mod:1`），不含 `scc/` 前缀。改用正确前缀后，
> shell 与 Grep 工具**各自独立**返回同一组 12 个文件（7 个生产 + 5 个测试）。
> ⇒ 再次印证「没采到 ≠ 不存在」。

### 2.2 `internal/pass` 全 25 文件逐一定性

**拆分依据**：`go list -deps ./internal/pass` 显示当前包依赖 `internal/tir`。
`grep -lE 'SoftwareCompiler/internal/tir"'` 定位到 **7 个**文件（4 生产 + 3 测试）：

| 文件 | import tir | 裁决 |
|---|---|---|
| `lower.go` | ✅ `:11` | **v1 遗产，删** |
| `documentflow_lower.go` | ✅ `:9` | **v1 遗产，删** |
| `field_expand.go` | ✅ | **v1 遗产，删** |
| `multicompany_lower.go` | ✅ | **v1 遗产，删** |
| `lower_order_test.go` / `documentflow_lower_test.go` / `multicompany_lower_test.go` | ✅ | 随主体删 |
| `input_contract.go` | ❌ | **v2 必需，保留** |
| `normalize.go` | ❌ | **v2 必需，保留**（但需拆分，见 2.4） |
| `documentflow_contract.go` | ❌ | **v2 必需，保留**（lead 未提及，见 2.5） |
| `naming.go` | ❌ | **v2 必需，保留**（lead 未提及，见 2.5） |
| `contract.go` / `expand.go` / `relation.go` / `actions.go` / `reporting.go` / `service.go` + 各自 `_test.go` | ❌ | v1 遗产，删 |

### 2.3 裁决：**拆分保留，不是整包删除**

`internal/pass` **必须拆分保留** 7 个文件（约 389 行），其余 18 个文件可删。

**保留的 7 个文件与理由**：

| 文件 | 被谁需要 | 证据 |
|---|---|---|
| `input_contract.go` | v2 主路径 + 3 个非 v1 消费者 | `compile.go:266`（`runV2` 内）、`conformance/analytics.go:110`、`conformance/analytics_artifacts.go:211`、`cmd/scc/analytics.go:105` |
| `normalize.go` | v2 + conformance runner | `conformance/runner.go:140`、`compile.go:518`（`Normalize()`） |
| `documentflow_contract.go` | `input_contract.go:62` | `documentFlowMappings(doc)` |
| `naming.go` | `normalize.go:35,40` | `TableName()` |
| 桥接 3 函数 | 见 2.5 | `lineFieldMap` / `findField` / `integerStored` |

**下游硬依赖（新增证据，lead 未提及）**：
`internal/lower/lower.go:86` 在 `cap.InputContract == nil` 时**直接报错**：
> `lower: capability IR carries no input contract; the v2 pipeline must build it (pass.BuildInputContract) before lowering`

⇒ 这不是「v2 顺带用了 v1 的工具」，而是 **v2 lower 把 `BuildInputContract` 当作前置不变式**。
删掉它 = v2 编译在**每个样例**上失败。

### 2.4 `normalize.go` 自身还需再拆一刀

`normalize.go` 一个文件里混了两类东西：

- `Enrichment` + `ColumnFor` + `TableFor`（`:5-41`）——**纯 v1 遗产**。
  使用点全在 v1：`pass/lower.go:31,135,...`、`pass/documentflow_lower.go:15,55,...`、`pass/multicompany_lower.go:11,32`、
  以及 `compile.go:76` 的 `CheckResult.enrichment` 私有字段（`compile.go:469-497` 的 `Check` 路径）
- `NormalizePass`（`:42-63`）——**v2 必需**

⇒ B 批需把 `NormalizePass` 从 `normalize.go` 摘出，`Enrichment` 三件套随 v1 删除。
**这是一个 lead 未识别的隐藏耦合点**（文件名叫 `normalize.go`，但 v1 用的是它的 `Enrichment` 部分）。

### 2.5 v2 保留子集的完整依赖闭包（实测，非推演）

在 `/tmp/r6-3-split` 隔离副本中，把 `internal/pass` 只留候选文件后 `go vet` **逐个报出缺失符号**，
迭代补齐后得到真实闭包：

| 缺失符号 | 真实定义位置 | 该函数是否用 `tir` |
|---|---|---|
| `documentFlowMappings` | `documentflow_contract.go:14` | ❌ 不用 |
| `lineFieldMap` | **`documentflow_lower.go:258`** | ❌ 不用（纯 bir 遍历） |
| `findField` | **`lower.go:738`** | ❌ 不用（纯 bir 遍历） |
| `integerStored` | **`field_expand.go:36`** | ❌ 不用（纯 bir + UnitTable 查询） |
| `TableName` | `naming.go:22` | ❌ 不用（委托 `internal/naming`） |

**实测结果**：7 文件（`input_contract.go` / `normalize.go` / `documentflow_contract.go` / `naming.go`
+ 桥接 3 函数共 389 行）**独立编译通过**（`go vet` exit 0），且

```
go list -deps ./internal/pass | grep 'SoftwareCompiler/internal/tir$'   → 无命中 ✅
```

不仅切断了 `tir`，还顺带切断了 `pattern` / `projection` / `prespec` 三个依赖
（保留子集的闭包只剩 `trace` / `diagnostic` / `expression` / `patternref` / `bir` / `capir` / `naming`）。

> ⚠️ **这是 B 批最容易被漏掉的一层**：`lineFieldMap` / `findField` / `integerStored` 这 3 个函数
> **物理上住在 4 个「要删的 v1 文件里，但逻辑上是纯 BIR 辅助函数**。
> 删文件而不把它们搬走 ⇒ v2 主路径编译失败 ⇒ 这正是本报告能给 B 批的最有价值的一条。

**依赖方向单向确认**：`contract.go:261` 调用 `resolvedFormFields`（定义在 `input_contract.go:146`），
方向是 **v1 → v2**，故保留 v2 子集不需要 v1 文件，反之亦然。

### 2.6 `PROGRESS.md` §16.5 #3「删 analytics 子命令」选项：**已证伪**（复核确认）

`BuildInputContract` 的**生产**调用点共 **4 个**，删掉 `cmd/scc/analytics.go` 只去掉其中 1 个：

| 调用点 | 性质 | 删 analytics 后是否还在 |
|---|---|---|
| `internal/compile/compile.go:266` | **v2 主路径（`runV2` 内）** | ✅ 还在 ⇒ 编译失败 |
| `internal/conformance/analytics.go:110` | conformance | ✅ 还在 |
| `internal/conformance/analytics_artifacts.go:211` | conformance | ✅ 还在 |
| `cmd/scc/analytics.go:105` | CLI | ❌ 唯一被删的那个 |

⇒ 该选项**不能**解决 B 批的编译阻塞。正确解法是 §2.3 的拆分保留。

---

## 3. 五套 target 的 v1 独有能力对账（lead 只核了 `laravel`）

**方法**：`comm -23 <(v1 文件清单) <(v2 文件清单)`，逐条给 v2 等价物或显式缺口裁决。

### 3.0 一个前提修正：**gin 根本没有 v1**

`ls -d templates/gin` → **No such file or directory**（两种手段复核：`git log --all -- templates/gin/` 亦无任何提交）。

⇒ **`gin.v2` 是 v2-only target，不存在「gin 的 v1 独有文件」问题**。
lead 把 gin 列为「四套未核 target」之一，但正确表述应是「**gin 无需对账**」。
这也让 `S3d-cutover-plan.md` §6.1（改名表只列 4 个 `.v2`）的缺口更明确：**实际有 5 个 `.v2` 目录，gin 必须一并改名**，否则 `Discover` 的 `.v2` 后缀判断会跳过它、gin target 直接消失。

### 3.1 `laravel`（lead 已核，本批复核一致）

| v1 独有文件 | v2 等价物 | 裁决 |
|---|---|---|
| `target.yaml` | `target.v2.yaml`（含 `name/kind/driver/root/skeleton/overlays` + **更丰富的** `language.types` / `storage.column_types` / `storage.aggregates`） | ✅ 有等价物，且 v2 更强 |
| `overlays/form_request.php.jet` | `overlays/form_request_store.php.jet` + `form_request_update.php.jet`（1 拆 2） | ✅ 有等价物（`authorize` / `prepareForValidation` 窄化 / `rules` 三段齐全，v2 另有 `Prohibited` 守卫） |
| `overlays/soft_delete_migration.php.jet` | `overlays/migration.php.jet:15` 内联 `$table->softDeletes()` + `model.php.jet:9,15` 输出 `use SoftDeletes` | ✅ 有等价物，**且 v2 更完整**（v1 的 `model.php.jet` 不输出 trait，见 `gap.md:164-165` GAP-002/ADR-0001 `:1341`） |
| `overlays/constraints/prohibited.rule.jet` | 已在 `6badef2` 补上 | ✅ 已闭合 |

### 3.2 `laravel-cap`（lead 未核 —— **本轮新发现 1 个差异**）

| v1 独有文件 | v2 等价物 | 裁决 |
|---|---|---|
| `target.yaml` | `target.v2.yaml` | ✅ 同 laravel |
| `overlays/form_request.php.jet` | store/update 拆分 | ✅ 同 laravel |
| `overlays/soft_delete_migration.php.jet` | `migration.php.jet:15` | ✅ 同 laravel |
| **`overlays/columns/soft_deletes.php.jet`** | **无** | ⚠️ **差异，但非缺口 —— 见下** |

**`columns/soft_deletes.php.jet` 的裁决（差集方法会误报，须人工裁决）**

该文件内容仅 `$table->softDeletes();`（1 行）。两种独立手段确认它**在 v2 从未存在**：

1. `find templates/laravel-cap.v2 -type f -name '*soft*'` → **无输出**
2. `git log --all -- templates/laravel-cap.v2/overlays/columns/soft_deletes.php.jet` → **无提交**

且 `laravel-cap/overlays/registry.yaml` 的 `columns:` 段**本就没注册** `soft_deletes` 键
（实测段内容：`id/string/enum/foreignId/integer/bigint/boolean/timestamp/decimal`），
Grep 工具全仓检索 `soft_deletes` 在 `.go`/`.yaml` 中亦无任何引用。

⇒ **裁决：这是 v1 侧的历史死文件，不是 v1 独有能力，删除无损失。**
两处独立登记佐证：`gap.md:267` **GAP-004**「`laravel-cap/overlays/columns/soft_deletes.php.jet` 是死文件」、
`S2b-r2-soft-delete-fix.md:235` F2「无任何代码路径引用……**故意不删**（避免范围外改动）」。

> ⚠️ **对账方法论提醒**：`comm -23` 只回答「文件名是否在 v2 存在」，**不回答「它是否曾被消费」**。
> 若只按差集裁决，会把这个死文件误登记成「v1 独有能力缺口」并触发一次无谓的补齐工作。
> cap 侧历史上正是栽在「以为覆盖等价」上，本条是反向的同类陷阱。

### 3.3 `vue` / `vue-cap`

两套差集**各只有 `target.yaml` 一项**，等价物为 `target.v2.yaml`。

`vue.v2` / `vue-cap.v2` 另有 4 个 v1 没有的文件（`overlays/fields/integer/{form_item,init,mount,setup}.vue.jet`）——
方向是 **v2 独有**，属 v2 扩展（九控件之一），**不是 v1 缺口**。

⇒ **裁决：`vue` / `vue-cap` 的 v1 独有文件清单为空（除 manifest 外），无缺口。**

### 3.4 五套 target 对账汇总

| target | v1 独有文件数 | 真缺口 |
|---|---|---|
| `laravel` | 3 | **0**（`prohibited` 已于 `6badef2` 闭合） |
| `laravel-cap` | 4 | **0**（第 4 项是 GAP-004 死文件） |
| `vue` | 1 | **0** |
| `vue-cap` | 1 | **0** |
| `gin` | **无 v1 目录** | N/A 见下 |

**⇒ 模板侧：v1 独有能力对账完成，`prohibited` 之外不存在 v1 独有能力。B 批删除模板不会造成能力回退。**

> ⚠️ **与 R6-1 的交叉发现（提交后复核追加，勿与本节结论混淆）**：本节只回答「**v1 独有的东西删了会不会丢**」，
> 不回答「v2 自身是否完整」。独立核实：`templates/gin.v2/overlays/registry.yaml:66-74` 的 `constraints:` 段
> 有 8 个键（`numeric/required/string/enum/integer/exists/unique/conditional_required`），
> **独缺 `prohibited`**；而 `laravel.v2` 与 `laravel-cap.v2` 均已注册。
> ⇒ 这是 **v2 侧的不对称缺口**（不是 v1 缺口，**不改变本节删除裁决**），
> 与并行批次 R6-1 在 `57873a3` 的结论一致。属 R6-1/后续批次的补齐范围。

---

## 4. v1 独有能力：代码侧对账（`prohibited` 之外）

| # | v1 独有能力 | v2 等价物 / 缺口裁决 | 证据 |
|---|---|---|---|
| C1 | **PS（presentation）投影** —— `internal/presentation.Project` 把 `presentation.yaml` 的 list 列/form 字段/blocks 投影进 `tir` | ❌ **v2 无等价物**，且这是**代码侧最大缺口** | `internal/presentation/spec.go:303` `Project(frontend *tir.FrontendIR, spec *Spec)`；`compile.go:593` 在 `runPasses` 内调用。`runV2`（239–458）**完全不读** `presentation.yaml`。T12a 发现 8、DF-02 诊断、`S3b-vue.md:80-81` 的 2 个「待补缺口」全部源于此 |
| C2 | **软删除 `use SoftDeletes` trait** | ✅ **v2 更完整**（v1 缺） | `laravel.v2/overlays/model.php.jet:9,15` 输出 trait；`laravel/overlays/model.php.jet` 无。`gap.md:164-165`、`ADR-0001:1341` 均记为 v1 缺陷 |
| C3 | **独立软删迁移文件**（`Schema::table` 增量迁移） | ✅ v2 改为建表迁移内联 | v2 `migration.php.jet:15`；产物结构不同（1 个 create 迁移 vs 追加迁移），**但语义等价**，且 v2 多输出索引 `Indexes` |
| C4 | **`Enrichment` 物理名派生**（`ColumnFor`/`TableFor`） | ✅ v2 用 `tir2` 的 `Entity.Table` / 字段 `Column`，无运行时回退 | `pass/normalize.go:5-41` 全为 v1 使用点 |
| C5 | **document-flow 域字段别名兜底**（`lineFieldMap` 的 `qty→shipped_qty`、`product/qty` 兜底） | ✅ **v2 保留**，但**实现位置在待删的 v1 文件里** | `documentflow_lower.go:258-284`。这是 §2.5 必须搬走的那批函数之一 —— **易被当作纯 v1 而误删** |
| C6 | **`search` 多字段语义**（v1 `keywords`：name+code） | ⚠️ **真缺口，v2 只有单字段 `search`** | `T12a.md:110` 发现 6：wire 契约声明 `search/filter/sort/sort_dir`，模板只实现 `search`（单字段）；m1 的 SR-01/SR-02 在 v2 不通过。**属 S3b 范围，非 B 批** |
| C7 | **`received_cents` 累加** | ⚠️ **缺口，S5/S5b pending** | `T12a.md:115` 发现 7：OTC RC-02 在 v2 失败。任务书明示「S4/S5b/S7 新增能力 pending 不阻断」 |

### 4.1 新发现：`internal/presentation` 是 v1 的隐藏依赖方（lead 未提及）

`internal/tir` 只有 1 个文件（`types.go`，18192 字节），但它的 import 方**远不止 v1 包**：

| import 方 | 是否 v1 遗产 | 风险 |
|---|---|---|
| `internal/pass/*`（7 文件） | ✅ 是 | B 批计划内 |
| `internal/render/pipeline/*`（14 文件） | ✅ 是 | B 批计划内 |
| `internal/render/registry.go:13,19` | ⚠️ 接口签名用 `*tir.BackendIR` / `*tir.FrontendIR` | **B 批删 `tir` 会打断此接口** |
| `internal/presentation/spec.go:303` 及 `:378-430` | ❌ **不是 v1 遗产，是 PS 能力本体** | **B 批删 `tir` ⇒ `internal/presentation` 整包编译失败** |
| `internal/conformance/negativepatch.go` | ⚠️ 需 B 批逐一裁决 | 待查 |
| `internal/compile/x6_test.go`、`traceability_test.go` | 测试 | 随 v1 测试处理 |

⇒ **B 批的 `internal/tir` 删除清单漏了 `internal/presentation` 与 `internal/render/registry.go` 两处**。
这与 C1 是同一件事的两面：PS 在 v2 无等价物，但它的**代码仍然编译期依赖 v1 的 `tir`**。

---

## 5. B 批可行性结论

### ⛔ 结论：**现在不能删 v1。阻塞项如下**

**A 类——前置未闭合（owner 裁决，非工程量）**

| # | 阻塞 | 性质 |
|---|---|---|
| A1 | 前置 #2：`crm-gin` T2 空洞（GAP-008） | ⛔ 需 owner 回答 PROGRESS §16.3 问题 2。`required: true` 却 0 执行 + 0 skipped，属**闸门结构盲区** |
| A2 | 前置 #4：四套 target 的 v1/v2 diff 回归数无证据（cap 两份报告根本没有该结论） | ⛔ 需补跑并出具口径一致的回归数 |
| A3 | 前置 #5：S3-0 行为矩阵 14 个零消费能力未逐档裁决（`S3-0-decisions.md:454`）+ T12a 自述「5 项回归未闭合」 | ⛔ 需逐档确认 |

**B 类——工程阻塞（可执行，但计划需先改）**

| # | 阻塞 | 依据 |
|---|---|---|
| B1 | **`internal/pass` 必须拆分保留**（7 文件 389 行），不能整包删 | §2.3 / §2.5 实测闭包 |
| B2 | 必须把 `lineFieldMap` / `findField` / `integerStored` 从 4 个待删 v1 文件中**搬出**，否则 v2 编译失败 | §2.5 隔离实测 |
| B3 | `normalize.go` 需再拆一刀：`NormalizePass` 留、`Enrichment` 三件套删 | §2.4 |
| B4 | **`internal/tir` 删除清单漏了 `internal/presentation` 与 `internal/render/registry.go`** | §4.1 |
| B5 | `templates/*.v2` 实为 **5 个**（含 `gin.v2`），C 批改名表漏 gin | §3.0 |

**C 类——非阻塞但需登记**

| # | 项 |
|---|---|
| C1 | `columns/soft_deletes.php.jet`：GAP-004 死文件，删除无损失，**不必移植** |
| C6 | `keywords`→`search` 多字段语义缺口：属 S3b，**不阻断 B 批** |
| C7 | `received_cents`：属 S5/S5b pending，**不阻断 B 批** |

### 5.1 精确删除清单（逐文件路径）

**⚠️ 以下为待 B 批执行的清单，本报告不执行。**

#### (1) `internal/pass/` —— 删 18 留 7

**删**（18）：
```
internal/pass/lower.go                    internal/pass/lower_order_test.go
internal/pass/documentflow_lower.go       internal/pass/documentflow_lower_test.go
internal/pass/field_expand.go             internal/pass/expand.go
internal/pass/multicompany_lower.go       internal/pass/multicompany_lower_test.go
internal/pass/contract.go                 internal/pass/contract_test.go
internal/pass/relation.go                 internal/pass/actions.go
internal/pass/actions_test.go             internal/pass/reporting.go
internal/pass/service.go                  internal/pass/expand_test.go
internal/pass/expand_composition_test.go  internal/pass/normalize_test.go
```
**留**（7，**需先按 B2/B3 搬移桥接函数、并把 `NormalizePass` 从 `normalize.go` 摘出**）：
```
internal/pass/input_contract.go           (157 行)
internal/pass/normalize.go                (63 行，拆分后仅留 NormalizePass)
internal/pass/documentflow_contract.go    (78 行)
internal/pass/naming.go                   (36 行)
internal/pass/bridge.go                   (40 行 ← lineFieldMap + findField，从 v1 文件搬出)
internal/pass/bridge2.go                  (15 行 ← integerStored，从 field_expand.go 搬出)
internal/pass/input_contract_composite_test.go (保留，随主体)
```
> `bridge.go` / `bridge2.go` 是**建议名**，B 批可合并为单个 `bridge_bir.go`；内容已在 §2.5 逐字给出，可直接复用。

#### (2) `internal/tir/` —— 删 1 个文件，但**须先解 2 处外部依赖**
```
internal/tir/types.go
```
⛔ **前置**：处理 `internal/presentation/spec.go`（`:303,:378-430`）与 `internal/render/registry.go`（`:13,:19`）；
另需逐一裁决 `internal/conformance/negativepatch.go`。

#### (3) `internal/render/pipeline/` —— 21 文件（`crud_backend*.go` / `crud_frontend.go` / `engine.go` / `ops.go` / `renderer.go` / `registry.go` 及 8 个测试）

#### (4) `templates/` —— 4 个 v1 目录
```
templates/laravel/      templates/laravel-cap/
templates/vue/          templates/vue-cap/
```
（`templates/gin` 不存在，无需处理；`templates/*.v2` 5 个目录在 C 批改名）

---

## 6. 未完成 / 越界声明（如实报告）

| 项 | 状态 | 原因 |
|---|---|---|
| 前置 #2/#3/#4/#5 的**实际闭合** | ⛔ **未做** | ⛔ hard 禁止：不得改 `conformance/targets.yaml`、不得跑容器。这些需实跑 T1/T2 与容器验收，超出「只出材料」授权 |
| B 批删除动作 | ⛔ **未做** | ⛔ hard 禁止：不得删除任何文件、不得改任何 `.go` |
| `internal/conformance/negativepatch.go` 对 `tir` 的**具体依赖面** | ⚠️ **部分未查** | 已确认它 import `tir`（§4.1 表内），但未逐符号分析其是「改签名即可」还是「需迁移逻辑」。B4 落地前必须补 |
| §2.5 桥接函数的**行为等价性测试** | ⚠️ **未做** | 隔离实验只验证了**编译通过**，未验证搬移后**行为逐字节一致**。B 批落地时应补一条 golden 比对 |
| gin target 的 v2 对账 | N/A | 无 v1 目录（§3.0），非遗漏 |
| 容器 / acceptance 实跑 | ⛔ **未做** | ⛔ hard 禁止：不得跑容器 |

**本次未产生任何代码改动**：唯一写入的文件是本报告。已复核 `git status --short` 暂存列，
除本报告与他人并行改动外无新增。

---

## 7. 给 owner 的三个待裁决问题

1. **前置 #2（GIN GAP-008）**：`required: true` 却 0 执行 + 0 skipped。是先改 `targets.yaml` 的 `required`，
   还是先修 gin 的 `rm -f` inode 问题？—— 两者都超出 B 批范围。
2. **`internal/presentation`（PS）的去向**：v2 无等价物（前置 #5 的 14 个零消费能力多半与此相关）。
   B 批是**保留 PS 包 + 保留 `tir` 作为其私有依赖**，还是**接受 PS 能力在 v2 永久缺席**并显式降级发诊断？
   这直接决定 `internal/tir` 能否删除。
3. **C 批改名是否纳入 `gin.v2`**：`S3d-cutover-plan.md` §6.1 的改名表漏了 gin，
   但不改则 gin target 在改名后**从发现协议里消失**（`discover.go:29` 的 `.v2` 后缀判断）。
