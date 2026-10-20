# 能力审计 · impl-39 closeout（GAP-KERN-TYPES-4：系统列与保留名）

- **日期**：2026-10-19
- **批次**：波次 5 / impl-39（M 面）
- **依据**：`internal/lower/fields.go` 系统列注入；
  `spec/02-kernel.md` §3.1 `unique` 先例；
  `code-mapping.md` `BIR-025`；
  `reports/cap-audit-index-reconciliation-2026-10-19.md` P1 `GAP-KERN-TYPES-4`
- **范围**：只补保留名的规范 MUST 与 BIR 校验；未改 Lower 注入行为、
  未注册新 KERN 号、未改动 `deleted_at` 语义、未 commit、未写 memory

## 1. 事实基线（改动前）

Lower 对每个实体无条件注入三列：

| 注入点 | 列名 | Type |
|--------|------|------|
| `internal/lower/fields.go:26-28` | `id` | `id` |
| `internal/lower/fields.go:46-49` | `created_at` | `timestamp` |
| `internal/lower/fields.go:46-49` | `updated_at` | `timestamp` |

`internal/bir/` 没有保留名校验，作者声明同名 Field 时没有任何拒绝路径；
`spec/02-kernel.md` 也无对应条款。`deleted_at` 只在 `soft_delete` 实体上
设置 `DeletedAtColumn`，不是无条件注入列，故不进入本次保留集。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 规范 MUST | `spec/02-kernel.md` §3.1 | 作者 `Field.name` MUST NOT 与 Lower 无条件注入的系统列名冲突（至少 `id`、`created_at`、`updated_at`）；违反 MUST 报 `KERN-002` |
| 诊断条件 | `spec/02-kernel.md` §5 | `KERN-002` 条件扩为「重复 Field 名，或与系统列冲突」 |
| 保留名集合 | `internal/bir/validate.go` | `reservedSystemFieldNames`：`id`、`created_at`、`updated_at` |
| 结构化诊断 | `internal/bir/validate.go` 实体字段循环 | 命中保留名 → `KERN-002`，Location `entities[i].fields[j].name`，message 点名冲突列 |
| 码义同步 | `internal/diagnostic/codes.go` | `KERN-002` meaning 增加 system-column 冲突语义；号位、severity、status 不变 |
| 映射回写 | `docs/planning/integrate-sc-mini/code-mapping.md` | `BIR-025` 由「暂不迁移」改为映射既有 `KERN-002`；统计 205/26 → 206/25 |

### 2.1 号位选择

审计原文建议新开 `KERN-015`，本次任务禁止注册新 KERN 号，故复用已有码：

- **选 `KERN-002`（未选 `KERN-006`）**：`KERN-006` 是「标识符格式非法」，
  而 `id`/`created_at`/`updated_at` 本身符合 snake_case，格式并未非法；
  冲突对象是编译器注入的同名列，语义上属于「实体内字段名冲突」，与
  `KERN-002` 一致。
- 重复声明同名保留字段时只发一条冲突诊断（`else if` 分支不叠加 duplicate），
  避免同一根因出两条同码诊断。

## 3. 测试

| 用例 | 断言 |
|------|------|
| `TestValidateRejectsSystemColumnFieldNames/id` | `id` 字段 → `KERN-002` @ `entities[0].fields[0].name` |
| `TestValidateRejectsSystemColumnFieldNames/created_at` | `created_at` 字段 → 同上 |
| `TestValidateRejectsSystemColumnFieldNames/updated_at` | `updated_at` 字段 → 同上 |
| 既有 `TestValidate*` | 无回归 |

## 4. 验收

```bash
GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off \
  go test ./internal/bir/... -count=1 -run Validate
# ok github.com/Alan/SoftwareCompiler/internal/bir

GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off \
  go test ./internal/bir/... ./internal/diagnostic/... -count=1
# 两个包均 ok
```

> 本机沙箱默认 `GOMODCACHE` 指向临时目录且无法访问 proxy.golang.org；
> 上列命令显式使用本机模块缓存并关闭网络。

## 5. 残余

1. `spec/06` §5.3.1 的诊断族说明未逐码展开，`KERN-002` 的扩展语义只落在
   `spec/02` §5 与 `codes.go`；不影响符合性判定。
2. `schemas/business.ir.schema.yaml` 未把保留名写进 `name` 约束。schema 只能
   表达格式，不能表达「与注入列冲突」；运行时校验是权威路径。
3. Lower 的三处注入点与 `readShape` 物理索引仍是各自字面量，未收敛为单点
   常量表（审计最小 MUST ③）。本任务明确禁止改 Lower 注入行为，留待后续。
4. `deleted_at` 的保留名归属未立法：它只对 `soft_delete` 实体生效，本次
   MUST 用「无条件注入」限定，未扩大范围。

## 6. 边界遵守

- 未改 `internal/lower/**`。
- 未新增 KERN 号位；`KERN-002` 复用既有注册项。
- 未 commit、未写 memory、未 regen golden、未跑全量 x6。
- 改动仅：`spec/02-kernel.md`、`internal/bir/validate.go`、
  `internal/bir/validate_test.go`、`internal/diagnostic/codes.go`、
  `docs/planning/integrate-sc-mini/code-mapping.md`、本 closeout、
  对账报告附录。
