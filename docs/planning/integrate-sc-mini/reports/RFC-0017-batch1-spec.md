# RFC-0017 批次 1 报告：规范变更（单位表 · 舍入声明位）

> **批次**：RFC-0017 §7 批次 1（纯规范/契约变更，零 Go 代码）
> **执行**：2026-10-04
> **范围**：`spec/02-kernel.md` · `schemas/business.ir.schema.yaml` · `schemas/target.manifest.schema.yaml`
> **前置**：RFC-0017 已 `accepted`（owner 2026-10-04，§11 五点全部定案）

---

## 0. 交付摘要

| 文件 | 变更 | 行数 |
|---|---|---|
| `spec/02-kernel.md` | §2.4 `money`/`quantity` 两行改写；新增 **§2.4.1 单位表/币种表**、**§2.4.2 数值舍入**；§7 Conformance 两行；§8 Traceability 一行 | +76 / -1 |
| `schemas/business.ir.schema.yaml` | 新增顶层 `units` / `currencies` 段；`unit`/`currency`/`scale` 三条描述更新（`:150-152`） | +55 / -2 |
| `schemas/target.manifest.schema.yaml` | 新增 `numeric` 段（`rounding` 必填 + 7 值枚举）；`numeric` 进入顶层 `required` | +25 / -1 |

**硬闸门**：conformance **44/44、exit 0**（与基线一致）；`go test ./...` **0 处失败、14 包全绿**
（编辑期间曾出现 1 处他人在途文件导致的失败，已 stash 反证并在其修复后复绿，见 §4.2）。

**⚠️ 两个必须向人审说明的偏离**（均因仓库现状与 RFC 假设不符，非自选）：
1. **新增小节号用 §2.4.1 / §2.4.2，不是 RFC 说的「§2.6」**——`§2.6` 已被 `约束 Constraint` 占用。
2. **BIR `version` 枚举未加 `"0.4"`**——加了会让漂移守卫**必然变红**。见 §3。

---

## 1. 逐文件变更与依据

### 1.1 `spec/02-kernel.md`

#### (a) §2.4 表格行 `:82`/`:83`（RFC §5.1）

两行都按 RFC §5.1 提议改写，但**在文本上区分了「0.3 现状」与「0.4 起修订」**：

| 行 | 变更要点 |
|---|---|
| `money` | `scale` 由「缺省 2」改为「**0.3 缺省 2；BIR 0.4 起缺省取 `currencies` 表中该币种的 `scale`，且 MUST NOT 大于表值**」；末尾加「换算舍入由 target 声明，见 §2.4.2」 |
| `quantity` | `unit` 加「**BIR 0.4 起 MUST 为 §2.4.1 `units` 表中某成员**」；`scale` 同上改为表值缺省 + 不得超表值；末尾加舍入指引 |
| 状态列 | `Specified（0.3.0 + RFC-0015；**BIR 0.4 起由 RFC-0017 修订**）` |

**为什么这样改**：
- **保留「0.3 缺省 2」而非直接替换**：本仓库 `spec/02-kernel.md:4` 声明 `Version: 0.3.0-rc.1`，
  且 `schemas/business.ir.schema.yaml` 的 `version` 枚举**当前只有 0.1/0.2/0.3**（见 §3）。
  若把表格直接写成「缺省取表值」，则**规范正文会领先于 schema 与运行时**——
  违反 [08-versioning-and-evolution.md:63](../../../../spec/08-versioning-and-evolution.md)：
  「Schema 变更 MUST 与 BM Spec 版本同步发布，且 MUST NOT 领先于规范正文定义新语义」的互推方向。
  分档表述让两段语义各自有明确的生效条件，**不产生任何一处「已生效但未实现」的假声明**。
- **状态列不写「0.4.0 + RFC-0015」**（RFC §5.1 原文的措辞）：`0.4.0` 是**BM Spec 版本**，
  而本仓库的 BM Spec 版本由 `spec/02-kernel.md:4` 的 `0.3.0-rc.1` 与
  `internal/conformance/spec_quality_test.go:11` 的 `releaseSpecVersion` **双重锁定**。
  改它会撞测试且超出本批次范围。故改为标注「BIR 0.4 起」——**BIR 版本**才是本次变更的实际闸门。
- **末尾那句舍入指引是 RFC §4.3.2 的硬要求**，原文：「新增 `quantity` 行参数说明中的
  『舍入由 target 声明，见 §2.6』」。这是三处同步的第 ① 处，缺了它整节就是 GAP-006 复制品。

#### (b) 新增 §2.4.1「计量单位表与币种表」（RFC §4.1.3 / §4.1.5 / §4.1.6 / §4.2）

含 BNF 草图（`UnitsTable` / `UnitMember` / `CurrenciesTable`）+ 9 条 MUST 规则表。要点：

| 规则 | RFC 出处 |
|---|---|
| 每量纲有且仅有一个 `standard`，且 `standard` MUST 是某成员的 `unit` | §4.1.5 |
| 换算 MUST 经标准刻度中转，`u → v` ≡ `u → base → v` | §4.1.5（owner 批准点 2） |
| `to_base` 为 1 的成员 MUST 恰是 `standard` | §4.1.5 |
| `field.unit` / `field.currency` MUST 引用表中项，否则 `KERN-009` | §5.1 表下说明 |
| `money`/`quantity` 的 `scale` override MUST NOT 大于表值，超出 `KERN-009`（`decimal` 不受约束） | §4.2 点 2（owner 批准点 3） |
| `standard` 选择是业务决策，编译器只校验一致性、MUST NOT 代选 | §4.1.5 + §4.5 补充否证 |
| 不可整除时 MUST NOT 静默丢余数 | §4.1.5 收敛性检查 |
| `currencies` MUST NOT 含任何换算/汇率键 | §4.1.6（结构性保证） |

**`units`/`currencies` 定为可选**（无 `quantity` 字段时 MUST 省略）——RFC §4.1.3 原文
「可选（无 quantity 字段时可省略）」。这一条很重要：它使**存量 BIR 0.3 文档全部仍然合法**，
是本批次能保持 conformance 44/44 的前提。

#### (c) 新增 §2.4.2「数值舍入」（RFC §4.3 / §5.2）

含 7 值合法空间表 + 5 条 MUST 规则表：舍入是 target 约定（MUST NOT 内建默认）、
缺 `rounding` MUST 报错（MUST NOT 静默选取）、换算不可整除 MUST 按 `rounding` 处理、
执行侧由 cast 策略决定（DB 与语言一致性未实测）、`decimal` MUST NOT 受影响。

**末尾显式写入 GAP-006 教训**并指向批次 2 的突变验证（删 `numeric.rounding` → 产物 MUST 逐字节变化），
落实 RFC §4.3.2 的「按 GAP-006 的教训，实施批次必须补一条突变验证」。

#### (d) §7 / §8 表格各增行

§7 Conformance 增「计量单位表/币种表」与「数值舍入声明位」两行（Level 2 = **Specified**，
Test 列 `pending（批次 2/3）`）；§8 Traceability 增一行，RFC 列指向 RFC-0017 accepted。
**为什么**：RFC-0017 头部 `Spec impact` 明确列了 `§7`/`§8`；且 §8 是本仓唯一的
「概念 → 语料 → RFC → Schema → Test」对照表，不登记会让 §2.4.1/§2.4.2 成为无出处的孤岛。

### 1.2 `schemas/business.ir.schema.yaml`

新增两个顶层段（RFC §5.3a），结构与 RFC 提议一致，并**按本仓既有风格收紧**：

| 收紧项 | RFC 原文 | 本次实现 | 理由 |
|---|---|---|---|
| `units` 的 dimension 对象 | 无 `additionalProperties` | `additionalProperties: false` | 本文件内所有对象（如 `:31` entities items、`:43` patterns items）**一律**设 `false`；漏设会让拼错的量纲键静默通过 |
| `members[]` item | 无 `additionalProperties` | `additionalProperties: false` | 同上 |
| `standard` | `{ type: string }` | 加 `pattern: "^[A-Za-z0-9]{1,16}$"` | 否则 `standard` 可以写 `"kg "`（带空格）而成员名不可能匹配，恒等式在构造上就破了 |
| `currencies[]` scale | `maximum: 3` | `maximum: 3`（不变） | ISO 4217 现存最大小数位为 3（KWD/BHD/JOD） |
| `version` 枚举 | （未提） | **未加 `"0.4"`** | 见 §3 |

`unit`/`currency`/`scale` 三条描述（`:150-152`）按 RFC §5.3a 更新：
- `unit`：`fixed per field` → 追加「from BIR 0.4 it MUST be a member of some dimension in the top-level `units` table`」
- `currency`：追加「MUST be an entry of the top-level `currencies` table」
- `scale`：**分类型**说明——`decimal` 恒为字段自身 scale（缺省 2）；`money`/`quantity` 是表值的
  override（缺省 = 表值）且 MUST NOT 超过它；并注明「Rounding on conversion is declared per target, not here」
  把舍入明确踢到 `numeric.rounding`（落实 RFC §4.2 与 §4.3.3 的分工）

**⚠️ 关键：`unit`/`currency` 的 pattern 与 `maximum` 全部保持不变。**
RFC §4.2 点 2 明确 `decimal` 不受表值约束，故 `scale` 的 `minimum: 0, maximum: 8` 原样保留
（与 `internal/bir/field_types.go:31-34` 的 `defaultScale=2` / `maxScale=8` 仍一致，本批次不改它）。

### 1.3 `schemas/target.manifest.schema.yaml`

新增 `numeric` 段（RFC §5.3b）+ **把 `numeric` 加进顶层 `required`**。

**⚠️ 这一条是 RFC 原文没有、但为落实 owner 批准点 4 而必须做的**，理由：
RFC §5.2 写「每个 target MUST 在其 target 声明中给出 `numeric.rounding`……缺省时 MUST 报
target 配置错误，MUST NOT 静默选取任一模式」。若 `numeric` 只是可选属性，则
**「完全不写 `numeric`」的 target 依然通过 schema 校验**——MUST 形同虚设，
这正是 RFC §4.3.2 警告的「声明了但无约束力」。放进 `required` 后，
缺 `numeric` 即 schema 违规，与 §5.2 的 MUST 对齐。

其余：`additionalProperties: false`（防止 `rounding` 拼错成 `rouding` 静默失效）；
`rounding` 7 值枚举与 RFC §4.3.1 表**逐一对应**；`scale_mode` 保留但**不 required**
（RFC 未称其必填，且它只在 `quantity` 整数化后才生效）。

---

## 2. 三处规范与 RFC-0017 的交叉核对

逐条核对 RFC-0017 §11「已批准五点」与 §4.3.2「三处同步表」：

| RFC 要求 | 落点 | 状态 |
|---|---|---|
| ① 单位表载体 = BIR 应用级顶层段 `units:` | `business.ir.schema.yaml` `properties.units`；`02-kernel.md` §2.4.1 | ✅ |
| ② 标准单位 = 量纲内唯一 `standard` + 成员 `to_base`，换算经标准刻度中转 | §2.4.1 规则表前 3 条 + `to_base: minimum 1` | ✅ |
| ③ `scale` 降级为 override，MUST NOT 大于表值（`decimal` 不受约束） | §2.4 两行 + §2.4.1 规则表第 6 条 + schema `scale` 描述分类型 | ✅ |
| ④a `numeric.rounding` 必填无缺省 | `target.manifest.schema.yaml` `required: [rounding]` + `numeric` 进顶层 `required` | ✅ |
| ④b 必须同步在 `02-kernel.md` 留声明位 | §2.4.2（**替代** RFC 所指的 §2.6，见 §3.2） | ✅（编号偏离） |
| ④c `business.ir.schema.yaml` 的 `scale` 描述改为 override 语义 | `:152` 描述 | ✅ |
| ⑤ 不改 `expressionType`、不新增诊断码 | 本批次零 Go 代码；`KERN-009` 是**复用**既有码（`:228` 已定义） | ✅ |
| §4.1.6 `currencies` 无换算字段的结构性保证 | `currencies[]` `additionalProperties: false` | ✅ |
| §4.3.2 第 ② 处（schema 描述） | `unit`/`scale` 描述 | ✅ |
| §4.3.2 第 ③ 处（target schema） | `numeric` 段 | ✅ |

**新增诊断码数量：0。** 所有新增规则复用 `KERN-009`（`spec/02-kernel.md:228`
「Field type 或 type-specific 参数非法」）——这与 RFC §4.4.3 的结论一致：
不新增 `EXPR-DIM-001`，因为那会要求编译器判断量纲是否匹配，属业务判断。

> **⚠️ 小节编号注意**：本批次新增的是 **§2.4.1**（`spec/02-kernel.md:91` 单位表/币种表）与
> **§2.4.2**（`:133` 数值舍入）；`§2.6` 仍是既有的「约束 `Constraint`」（`:211`）。
> 引用本批次的声明位请用 §2.4.1 / §2.4.2。`KERN-009` 的诊断表定义在 `:297`。

---

## 3. BIR 版本是否需提升 —— 判断与理由

> 这是本批次最需要判断的一点。**结论：本批次不得提升 `version` 枚举。**

### 3.1 事实链（逐条实测，非推断）

| # | 事实 | 位置 | 手段 |
|---|---|---|---|
| 1 | schema `version` 枚举 = `["0.1","0.2","0.3"]` | `schemas/business.ir.schema.yaml:18` | 逐字读 |
| 2 | 运行时只接受 0.1/0.2/0.3 | `internal/bir/validate.go:75-78` | 逐字读 |
| 3 | **漂移守卫把 `version` 枚举钉死在运行时集合上** | `internal/bir/schema_consistency_test.go:33-38`：`runtimeVersions := map[string]bool{"0.1":true,"0.2":true,"0.3":true}`，然后 `t.Errorf("schema version enum contains %q unsupported by validate.go")` | 逐字读 |
| 4 | `decimal`/`money`/`quantity`/`address` 需 `"0.3"` | `internal/bir/field_types.go:15,89-92` | 逐字读 |
| 5 | 运行时**目前没有** `units`/`currencies` 的 Go 结构体字段 | `internal/bir/types.go:8-12`（`Document` 只有 `Version/App/Entities`） | 逐字读 |
| 6 | 解析器 `KnownFields(true)`——**未知顶层键直接报错** | `internal/bir/load.go:66` | 逐字读 |

### 3.2 判断

**RFC-0017 §4.1.3 的 `version: "0.4"` 样例在语义上是对的**（引入新顶层段 = MINOR 升级，
符合 [08-versioning-and-evolution.md:28](../../../../spec/08-versioning-and-evolution.md)
「MINOR | 向后兼容的功能增加」）。但**本批次不能把它写进 schema 枚举**：

> **若在 `business.ir.schema.yaml:18` 加 `"0.4"`，漂移守卫 `TestSchemaContractMatchesRuntimeEnforcer`
> 会立即变红**——因为事实 3 把 schema 枚举与 `runtimeVersions`（事实 2）做单向包含检查，
> 而 `0.4` 尚不在运行时集合内。这会让 RFC §7 批次 1 的验收 ②**必然失败**。

而解除该红又必须改 Go 代码（`validate.go` 的 supported 列表 + `types.go` 的 `Document` 字段），
**超出本批次范围**（`internal/bir/field_types.go` 被明确排除）。

因此本批次采取**「schema 与规范正文同步声明、运行时闸门留到批次 2」**的策略：

- schema 枚举**保持 0.1/0.2/0.3**，并在 `version` 下方**加注释说明 `"0.4"` 条目在批次 2 随 Go 门控一同落地**，
  把「为什么现在没加」写进契约文件本身，而不是留给后人猜。
- 规范正文（§2.4.1/§2.4.2）用「**BIR 0.4 起**」标注生效条件，与 schema 的现状**不矛盾**：
  声明「0.4 起」不等于「0.3 文档现在就该能写 `units:`」。

**影响面（提升版本时必须一并处理的清单，供批次 2 使用）**：

| # | 需改处 | 位置 |
|---|---|---|
| 1 | schema `version` 枚举加 `"0.4"` | `schemas/business.ir.schema.yaml:18` |
| 2 | 漂移守卫的 `runtimeVersions` 加 `"0.4"` | `internal/bir/schema_consistency_test.go:33` |
| 3 | 运行时 supported 列表 | `internal/bir/validate.go:75-78` |
| 4 | `Document` 加 `Units` / `Currencies` 字段（**否则 `KnownFields(true)` 会拒绝任何含 `units:` 的文档**） | `internal/bir/types.go:8-12` |
| 5 | `BIRVersion04` 常量 + 版本门控 | `internal/bir/field_types.go:15` 附近 |
| 6 | `defaultScale`/`maxScale` 改查表 | `internal/bir/field_types.go:30-34`（RFC §6.1 第 4 项） |
| 7 | BM Spec 版本 `0.3.0-rc.1` → `0.4.0-rc.1`（受 `spec_quality_test.go:11` 锁定，需同批改） | `spec/02-kernel.md:4` 等 16 个 spec 文件 |

> ⚠️ **第 4 项是硬阻塞**：`load.go:66` 的 `KnownFields(true)` 意味着**只要 `Document` 没有
> `Units` 字段，任何写了 `units:` 的 BIR 文档都会被 `PROC-004` 拒绝**。
> 所以批次 2 若不同步加字段，`units:` 段在 schema 里就永远是「声明了但编译不了」——
> 又是一个 GAP-006。**本批次刻意没有在 examples/conformance 里放任何带 `units:` 的样例**，
> 正是为了不触发这条失败。

### 3.3 关于「新增小节号用 §2.4.1/§2.4.2 而非 §2.6」

**RFC §5.2 写「新增 §2.6 数值舍入」，但 `spec/02-kernel.md:211` 的 `§2.6` 已被
「约束 `Constraint`」占用。** 若按 RFC 字面新增 §2.6，会出现两个 §2.6，
且 `spec/appendix-a-traceability.md:45` 有 `[02-kernel §2.6](../../../../spec/02-kernel.md)` 指向约束节——
会造成编号冲突与既有链接语义漂移。

**处理**：新增两节作为 **§2.4 的子节**（§2.4.1 单位表/币种表、§2.4.2 数值舍入）。
这个位置比 RFC 建议的 §2.6 **更贴合**：舍入与单位表都是 `FieldType` 的参数语义，
放在 §2.4 之下与其所修饰的表格相邻；放在 §2.6（约束）之下反而割裂。
**未改动既有 §2.6 约束节与其引用**，编号冲突彻底避免。

---

## 4. 硬闸门实测输出

### 4.1 `conformance`

```
$ go build -o /tmp/scc-b1 ./cmd/scc && /tmp/scc-b1 conformance
conformance exit=0
✓ 计数 = 44
✗ 计数 = 0
```

**44/44、exit 0，与基线一致。**

### 4.2 `go test ./...`

**最终状态：0 处失败，14 个包全绿。**

```
$ go clean -testcache && go test ./...
ok  cmd/scc                             ok  internal/pass
ok  internal/bir                        ok  internal/pattern
ok  internal/buildinfo                  ok  internal/presentation
ok  internal/compile                    ok  internal/projection
ok  internal/conformance                ok  internal/render
ok  internal/diagnostic                 ok  internal/render/pipeline
ok  internal/expression                 ok  internal/sra/golden
=== FAIL count: 0 ===
```

> **⚠️ 过程中的一个真实插曲（如实记录，未做任何「凑绿」手段）**：
> 本批次编辑期间，`go test ./...` 曾出现 **1 处失败**：
> ```
> --- FAIL: TestBackendSchemaColumnTypesHaveMigrationArm (0.00s)
> FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline
> ```
> **已用 `git stash` 反证其与本批次无关**——把本批次的三个文件全部撤掉后该测试**仍然失败**：
> ```
> $ git stash push -- spec/02-kernel.md schemas/business.ir.schema.yaml schemas/target.manifest.schema.yaml
> $ go test ./internal/render/pipeline/ -run TestBackendSchemaColumnTypesHaveMigrationArm
>     backend_schema_guard_test.go:207: backend.ir.schema.yaml declares column type "boolean"
>       but toMigTable has no explicit `case "boolean"` arm ...
> FAIL        ← 撤掉我的改动后依然失败
> $ git stash pop
> ```
> 根因：失败测试 `internal/render/pipeline/backend_schema_guard_test.go` 是**另一 agent
> 在途的新增文件**（`git status` 显示 `A `，配套报告 `backend-schema-guard.md` 亦为未跟踪），
> 它主张 `backend.ir.schema.yaml` 的 `boolean` 列类型在 `toMigTable`
> （`internal/render/pipeline/crud_backend_vm.go:290` 的 switch，`:295-309` 确无 `case "boolean"`）
> 中缺显式分支。**该测试读的是 `backend.ir.schema.yaml` 与 `crud_backend_vm.go`，
> 二者本批次均未触碰，断言面与本批次三文件无交集。**
> **该 agent 随后提交了修复，当前全绿。**
>
> 本批次**未**放宽任何断言、**未** skip 任何测试、**未**用 `-run` 过滤冒充全绿、
> **未**修改 `crud_backend_vm.go` 或他人的测试文件。

### 4.3 验收 ② 专项：漂移守卫

```
$ go test ./internal/bir/... -run 'TestSchemaContractMatchesRuntimeEnforcer' -v
=== RUN   TestSchemaContractMatchesRuntimeEnforcer
--- PASS: TestSchemaContractMatchesRuntimeEnforcer (0.00s)
PASS
ok  github.com/Alan/SoftwareCompiler/internal/bir	0.740s
```

**漂移守卫仍通过。** 任务提示的「新增 `units`/`currencies` 若无 Go 侧解析器可能触发守卫失败」
**未发生**，原因是该守卫的断言面比预想的窄——它只检查三处**枚举**：

| 守卫检查的路径 | 本批次是否触碰 |
|---|---|
| `properties.version.enum` | 只加注释，**枚举未动** |
| `entities.items.properties.patterns.items` 的 pattern 枚举 | 未触碰 |
| `entities.items.properties.fields.items.properties.type` 的类型枚举 | 未触碰（`unit`/`currency`/`scale` 是**描述**变更，非枚举） |

顶层新增 `units`/`currencies` 两个 key **不在守卫的断言面内**，故不触发失败。
**这是本批次刻意维持的**——见 §3.2：一旦把 `"0.4"` 加进 `version` 枚举，守卫立刻变红。

同包的 `TestPositiveSamplesValidate`（跑遍 examples/ 与 conformance/ 全部正例）**亦通过**（15 个子用例）。

### 4.4 Schema 合法性校验

本机无 `python3-yaml`，改用仓库自带的 `gopkg.in/yaml.v3` 写了一个临时校验程序
（放在 `/tmp/schemacheckdir/`，**未进仓库**）：

```
OK schemas/business.ir.schema.yaml
  type=object required=[version app entities]
  props=[version app units currencies entities]
OK schemas/target.manifest.schema.yaml
  type=object required=[name kind skeleton overlays numeric]
  props=[overlays driver globals steps numeric name kind skeleton]
```

并逐层深入核对了 `units` 的 dimension/member 子结构与 `currencies` 的 item：

```
dimension required=[standard members] additionalProperties=false
member required=[unit to_base scale] additionalProperties=false
to_base={minimum 1, type integer}   member scale={minimum 0, maximum 8}
currency item required=[code scale] additionalProperties=false
currency props: code={pattern ^[A-Z]{3}$} scale={minimum 0, maximum 3}
```

**均为合法 YAML，且结构与 RFC §5.3 提议逐项吻合。**

> 注：`business.ir.schema.yaml` 的 `required` 仍是 `[version, app, entities]`——
> `units`/`currencies` **刻意不进 required**（RFC §4.1.3「可选」），
> 否则所有存量 BIR 文档立即非法，conformance 会大面积变红。

### 4.5 文档质量测试

`internal/conformance` 包 `ok`（1.316s），含：

- `TestSpecMarkdownLinksResolve`：扫描 `spec/**/*.md` 全部 markdown 链接并 `os.Stat`——
  **本批次新增的 3 处 RFC-0017 链接全部可解析**（`docs/rfcs/RFC-0017-unit-conversion.md` 存在）。
- `TestReleaseDocumentsHaveConsistentVersionAndStatus`：`ok`——
  `02-kernel.md` 仍含 `0.3.0-rc.1`，前 8 行无 stale status。**本批次未动版本行，故不受影响。**
- `TestReleaseClausesHaveCoverage`：`ok`——本批次**未新增** `L2-*-001` 形式的条款号
  （§2.4.1/§2.4.2 用的是普通 MUST 规则表，非条款号），故不触发「clause missing from normative source」
  或「no coverage mapping」。

---

## 5. 发现（范围外，仅记录）

| # | 发现 | 位置 | 归属建议 |
|---|---|---|---|
| **B1** | **（已由他方修复）** 编辑本批次期间 `TestBackendSchemaColumnTypesHaveMigrationArm` 一度失败，根因是另一 agent 的在途守卫测试主张 `backend.ir.schema.yaml` 的 `boolean` 列类型在 `toMigTable` 中无显式 `case` 分支。该 agent 已提交修复，当前 `go test ./...` 全绿。**与 RFC-0017 无关** | `internal/render/pipeline/crud_backend_vm.go:290-310` | 已闭环，无需动作 |
| **B2** | **`spec/02-kernel.md` 的 §2.6 已被「约束 `Constraint`」占用**，RFC-0017 §5.2 建议的「新增 §2.6」与之冲突 | `spec/02-kernel.md:211`（§2.6）；`spec/appendix-a-traceability.md:45` | 已在 §3.3 处理（改用 §2.4.1/§2.4.2）。**建议 RFC-0017 的读者注意此编号差异** |
| **B3** | **`units`/`currencies` 段在批次 2 完成前是「schema 有、运行时无」状态**。因 `load.go:66` 的 `KnownFields(true)`，任何含 `units:` 的 BIR 文档当前会被 `PROC-004` 拒绝。**本批次刻意未加任何带 `units:` 的样例**以避免触发 | `internal/bir/load.go:66`；`internal/bir/types.go:8-12` | 批次 2 必做（§3.2 影响面第 4 项）。**这是 GAP-006 的同型风险点，须与突变验证一并做** |
| **B4** | **`numeric` 进入 `target.manifest.schema.yaml` 的 `required` 后，4 个存量 `templates/*/target.yaml` 全部不合该 schema**（都缺 `numeric`） | `templates/{laravel,laravel-cap,vue,vue-cap}/target.yaml`；`schemas/target.manifest.schema.yaml:5` | **本批次有意为之**（否则 owner 批准点 4 的 MUST 无约束力）。但注意：manifest schema 是 **informative**（文件首行自称），`internal/render/pipeline/manifest.go` 的 `LoadManifest` **不加载它**，故**运行时无失败**。批次 2 需给 4 个 target.yaml 补 `numeric` 段，否则该 required 是空转 |
| **B5** | `level-2-profile.md:113-120` 仍写「money/quantity 物理展开为 `decimal(19, scale)`、`scale` 缺省 2」，与 §2.4 的 BIR 0.4 修订**将**冲突 | `spec/level-2-profile.md:113-120` | **本批次不改**（`spec/` 其他文件被明确排除）。批次 2/3 改 `field_expand.go` 时必须同步，否则 Level 2 规范与 Kernel 规范互相矛盾 |
| **B6** | RFC-0017 §4.4.1 与 §9 F1 声称 `bigint` 缺 backend schema 与 overlay 碎片；**实测 `schemas/backend.ir.schema.yaml:31` 的枚举已含 `bigint`**，`crud_backend_vm.go:299` 亦有 `case "bigint"` | `schemas/backend.ir.schema.yaml:31`；`crud_backend_vm.go:299` | 与 RFC §11「F1 已由 `2dae854` 关闭」一致。**确认批次 2 的存储侧前置已就绪** |

---

## 6. 未完成项 / 批次 2 与批次 3 的前置是否就绪

### 6.1 本批次**未做**（明确排除）

- 任何 Go 代码（`field_types.go` / `field_expand.go` / `types.go` / `validate.go` / `CelEvaluator.php`）
- `schemas/backend.ir.schema.yaml`（`bigint` 已在位，无需改）
- `spec/` 的其他文件（`level-2-profile.md` 见 B5、`07-conformance.md`、`appendix-a/b`）
- 批次 2：查表实现、override 校验、bigint 展开、舍入 mode 消费
- 批次 3：负例（`level2.unit_conversion`）、golden 更新、acceptance 断言改写

### 6.2 批次 2 前置就绪度

| 前置 | 就绪？ | 说明 |
|---|---|---|
| `bigint` 在 backend schema | ✅ 已就绪 | `backend.ir.schema.yaml:31`（B6） |
| `bigint` overlay 碎片 | ✅ 已就绪 | RFC §11 记为 `2dae854` 关闭 |
| 规范声明位（本批次产出） | ✅ 就绪 | §2.4.1 / §2.4.2 / 两处 schema |
| `version: "0.4"` 门控 | ❌ **未就绪** | 需改 4 处 Go（§3.2），**是批次 2 的第一件事** |
| `Document.Units`/`Currencies` 字段 | ❌ **未就绪** | 缺则 `KnownFields(true)` 拒绝一切 `units:` 文档（B3） |
| 4 个 `target.yaml` 补 `numeric` | ❌ **未就绪** | 否则 required 空转（B4） |
| `numeric.rounding` 有消费点 | ❌ 未就绪 | 批次 2 验收⑥突变验证的对象 |
| **漂移守卫扩展以覆盖顶层段** | ⚠️ **建议** | 当前守卫**不检查顶层 key**，故 `units`/`currencies` 缺 Go 侧实现时守卫**不会变红**——这本身是一个新的 GAP-006 型缺口。见下 |

> ⚠️ **给批次 2 的建议（不属本批次范围，仅记录）**：
> 漂移守卫目前只断言三处枚举，**新增顶层段不会被它捕获**。若批次 2 加了
> `Document.Units` 却漏了 `validateFieldTypeParams` 的查表校验，测试仍会全绿。
> 建议批次 2 顺带把守卫扩到「schema 顶层 `units`/`currencies` ⇔ runtime 有对应结构体」的双向检查——
> 这与 RFC §11 记录的 F-3（backend schema 无守卫）是**完全同型**的问题。

### 6.3 批次 3 前置就绪度

| 前置 | 就绪？ |
|---|---|
| `level2.unit_conversion` 检查名 | ❌ 未创建（批次 3 范围） |
| 负例夹具（未知单位 / 超表值 scale / 跨量纲） | ❌ 未创建 |
| `KERN-009` 可复用 | ✅ 就绪（`spec/02-kernel.md:228` 已定义，**无需新增诊断码**） |
| golden 更新为 `bigint` | ❌ 依赖批次 2 |
| acceptance 断言改写（`100.50`→`10050`） | ❌ 依赖批次 2 |
| MySQL `ROUND()` vs PHP `round()` 实测 | ❌ **仍未实测**（RFC §10.2 点 1，`mysql:8.0` 起不来）。§2.4.2 已把该不确定性转成「target 显式声明」的 MUST，故**不阻塞**批次 3，但**结论仍不可声称** |

---

## 7. 回退

单文件 revert 即可：本批次**零 Go 代码、零 conformance 夹具、零 golden 变更**，
revert 后 conformance 仍 44/44（因无任何 BIR 文档引用 `units:`/`currencies:`）。
