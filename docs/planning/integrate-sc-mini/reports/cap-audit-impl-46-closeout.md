# 能力审计 · impl-46 closeout（GAP-KERN-TYPES-1：schema `unique`、L2-FTS-008、语料勘误）

- **日期**：2026-10-20
- **批次**：波次 7 / impl-46（M/S 面：schema 契约 + Profile 正文 + 语料勘误）
- **依据**：`spec/02-kernel.md` §3.1（标量 `unique: true`、每实体≤1、`KERN-009`、
  MUST 产物理唯一约束）；`internal/bir/types.go` `Field.Unique`；
  `internal/bir/validate.go:285-291,396-411`（已有判定）；
  `reports/cap-audit-index-reconciliation-2026-10-19.md:52`（残余三项）
- **范围**：`schemas/business.ir.schema.yaml`、`spec/level-2-profile.md`、
  `docs/examples/led-erp-full/` 两份注册表、`internal/bir/{schema_consistency_test.go,field_types_test.go}`。
  未开新诊断号、未 commit、未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `schemas/business.ir.schema.yaml` field 对象 | 无 `unique` 属性，且 `additionalProperties: false` | 设计与运行期对同一份文档给出相反结论：`validate.go` 接受 `unique: true`，schema 判它非法。**已随树的 `examples/led-erp-full/business.ir.yaml:18,41` 就声明了 `unique: true`**，即 schema 当时与自家正例矛盾 |
| `spec/level-2-profile.md` | 无 `L2-FTS-008` | §3.1 的「MUST 产物理唯一约束」在 Level 2 没有落点：`Field.unique` → TIR `Field.Unique` → 入参 `tir.Constraint{Kind:"unique"}` 的传递链没有被成文 |
| `docs/examples/led-erp-full/out-of-model-registry.yaml:20` | 「BIR 字段与 constraints 词汇均无 unique 语义」 | 语料仍把 BR-09 当模型外能力缺口 |
| `docs/examples/led-erp-full/business-rules-registry.yaml:101,181` | `track_b` 称 unique 缺 BIR 语义 | 同上，且 BR-17 把 unique 与 sequence 混为一条缺失 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| schema 属性 | `schemas/business.ir.schema.yaml`（field `properties.unique`） | `type: boolean`（optional），描述对齐 §3.1：标量 `string\|integer\|enum`、每实体≤1、违反 `KERN-009`、MUST 产物理唯一约束、不是呈现提示、复合唯一本版本不可表达 |
| schema 类型守卫 | 同文件 field `allOf` 末条 | `if type ∈ {string,integer,enum} then 允许 else not required unique`，与 `validate.go:287` 的闭集同形（JSON Schema 原来会让 `money`/`reference` 的 `unique` 通过） |
| Profile 正文 | `spec/level-2-profile.md` `L2-FTS-008` | 声明面只引用 §3.1（明写「不制造第二份真值」）；四行义务表：三处载体同值 / 入参契约 422 / 物理唯一约束 / 复合卫星列不继承；补三条边界（标量闭集、实体级而非文档级、无复合/条件唯一） |
| 语料勘误 ① | `out-of-model-registry.yaml` BR-09 + 顶部复核声明 | BR-09 就地勘误为「已由 BIR 闭合」，保留 M1 计数不重算；复核声明补一句 M1 快照的处理规则 |
| 语料勘误 ② | `business-rules-registry.yaml` BR-09 / BR-17 `track_b` + evidence | 改为「M1 时点缺失；现可表达」，并把 unique 与 sequence 的缺失拆开（后者仍归 M3） |
| 测试 | `internal/bir/schema_consistency_test.go` | 新增 `TestSchemaDeclaresUniqueFieldFlag`：schema `fields[].unique` 必须是 boolean、`Field` 必须有同名 yaml tag、带 `unique: true` 的文档必须解码且 `Field.Unique == true` |
| 测试 | `internal/bir/field_types_test.go` `TestUniqueFieldValidation` | 扩为三面：① `string`/`integer`/`enum` 均合法且解码后位为真；② 两个实体各一个 unique 合法（**每实体**≤1，非文档级）；③ 原有两条负例（reference 上 unique、同实体两个 unique → `KERN-009`）保持不变 |

## 3. 验证

```
$ GOMODCACHE=/Users/edo/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off \
    go test ./internal/bir/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/bir	0.560s
```

未 regen golden：schema 是设计契约（`load.go` 明确不加载），Profile 与语料是文本，
运行期判定逻辑一行未改。

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | **物理唯一约束的渲染未接线**：`templates/*/overlays/constraints/unique.rule.jet` 只产出写路径查重（Laravel `unique:table,column`、gin `scc.UniqueVal`），migration/model 模板不消费 `TIR.Field.Unique`（`internal/lower/fields.go:202` 之后无消费者）⇒ §3.1 / `L2-FTS-008` 的「MUST 产物理唯一约束」当前只满足应用层半边 | 投影面（lower 契约已到 TIR；渲染侧需按 target 生成 unique index / `UNIQUE` 子句），另派 |
| R2 | `internal/pass/input_contract.go:75` 与 `internal/lower/endpoint.go:295` 各自从 BIR 取位，`capir.InputField.Unique` 的注释仍写「Level-2 only」但无版本门控（`unique` 在 0.1/0.2 也接受，`examples/led-erp-full` 即 0.2） | 版本门控是独立决策（§3.1 未声明版本），本批不擅加 |
| R3 | `docs/examples/led-erp-full/diff-m1.md:66,88` 仍写「BIR 无 unique 语义」。这是 M1-9 的**历史快照报告**（其结论、分子分母与 git sha 绑定），改动会伪造历史 | 语料治理：如要重算 M1 指标，须整份重出（连同 `freeze.md` 的基线 sha） |

## 5. 自评

- 只新增一个 schema 属性 + 一条类型守卫、一段 Profile 正文、两处语料勘误、两个测试面。
  `validate.go` 未改（判定早已存在），未借机重构 `unique` 的版本语义。
- `L2-FTS-008` 的写法刻意把 §3.1 保持为唯一真值源：Profile 只写「拿到已通过的声明
  之后必须怎么落地」，避免 audit 反复点名的「同一条 MUST 两份真值」。
- R1 是真实缺口且**未**以文字掩盖：Profile 写 MUST，交付侧只到 TIR/入参契约，
  render 的最后一段明确登记为下一批。
