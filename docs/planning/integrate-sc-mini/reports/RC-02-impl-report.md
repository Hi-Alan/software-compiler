# RC-02 实施报告 — RFC-0021 声明式累计 effect

- 分支：`integrate/sc-mini`，基线 HEAD `fb7423b`
- 目标：OTC 最后一条红项 RC-02 转绿（4/5 → 5/5），M1 保持 10/10，两条后端轨道一致，conformance 不回归
- 落地依据：`docs/rfcs/RFC-0021-accumulating-effect.md`（§3/§4/§7 形态与码、§10 范围、§13 Q1/Q8）；`docs/rfcs/RFC-0021-decision-brief.md`（Q1 安全默认、Q8 必须带分区作用域）

---

## ① 落地链路（逐层改了什么，file:line）

声明层到模板渲染，一条 accumulate effect 走完整链路；每一层都保留原 service 变体的行为。

| 层 | 文件 | 改动 |
| --- | --- | --- |
| BIR 类型 | `internal/bir/types.go:208-241` | `ActionEffect` 由 `{Service,Mode}` 改为判别联合：新增 `Accumulate *ActionAccumulate`；新增 `ActionAccumulate{Target, Via, Op, Value}` / `AccumulateTarget{Entity,Field}` / `AccumulateValue{Field}` |
| BIR 校验 | `internal/bir/actions.go:97-128` | effect 循环改为 switch（两变体同给 → CAP-019；都缺 → CAP-005；service → 原 mode 检查；accumulate → `validateAccumulate`，且 `kind==command` 报 CAP-006） |
| BIR 校验 | `internal/bir/actions.go:202-275` | `validateAccumulate`：op ∉ `{add}` → CAP-019；目标实体/字段未声明、`via` 非宿主指向目标的 reference、value 字段未声明 → CAP-024；数值操作数类型非数值 → CAP-019 |
| BIR 词表 | `internal/bir/actions.go:47-57` | `accumulateOps = {add}`（closed set）；`accumulateNumericTypes = {integer,decimal,money,quantity}`（无浮点） |
| CapIR | `internal/capir/action.go:140-155` | `ActionEffectCap` 加 `Accumulate *ActionAccumulateCap`；新 `ActionAccumulateCap{TargetEntity,TargetField,Via,Op,ValueField}` |
| 契约投影 | `internal/pass/contract.go:219-226` | effect 循环先把 accumulate 投影进 CapIR 契约（`continue`），再走原 CAP-018 service 查链 |
| wire 投影 | `internal/projection/wire/actions.go:72-78,160-166` | `ActionEffectWire` 加 `Accumulate *ActionAccumulateWire`；shape 投影同时支持两变体 |
| 渲染门 | `internal/render/v2/actiongate.go:125-133,279,366-372` | 门视图侧 `ActionAccumulateCap`；`ExecuteCommandEffects` 跳过 accumulate（命令本轮不得挂）；`NewActionGateContract` 透传 |
| 渲染 VM | `internal/render/v2/context_actions.go:117-135,210,285-325` | `ActionGateView.Effects` 由 wire 结构改为 `[]ActionGateEffect`；新增 `attachEffects` 把逻辑名解析为物理列/模型类/分区列（Q8）；新增 `findEntity`/`fieldByLogicalName` |
| 模板 (plain) | `templates/laravel.v2/overlays/action_controller.php.jet:87-95` | registry 按 kind 产出两套数组；accumulate 行带 `model/target_field/via_column/value_column/partition_column/host_partition_column` |
| 模板 (plain) | `templates/laravel.v2/overlays/action_controller.php.jet:143-211` | 新 `public static applyEffects($actionId,$request,$record)`：唯一 effect 执行器；service 变体原样，accumulate 变体做分区作用域的原子自增 |
| 模板 (plain) | `templates/laravel.v2/overlays/action_controller.php.jet:127-131` | `run()` 内 `self::applyEffects($actionId,$request,null)` 包在 `DB::transaction` 里 |
| 模板 (plain) | `templates/laravel.v2/overlays/action_controller.php.jet:213-224` | `subjectTenantId()`：读 subject 的 `tenant_id`，无则回落宿主行分区列 |
| 模板 (plain) | `templates/laravel.v2/overlays/controller.php.jet:169-172` | 资源控制器 transition 在 `$locked->update([...])` 后同事务调 `ActionController::applyEffects('{{Model.Name}}.' . $action, request(), $locked)` |
| 模板 (cap) | `templates/laravel-cap.v2/overlays/action_controller.php.jet` | 与 plain 逐字节一致（含 COALESCE 修复后已重新 `cp` 同步） |
| 模板 (cap) | `templates/laravel-cap.v2/overlays/controller.php.jet:147-150` | 同 plain；cap 六环门 `ActionController::gate(...)`（模板 117 行）原样保留，未被触碰 |

示例声明（`examples/led-erp-full/business.ir.yaml` 尾部）：`Receipt.complete` 派生 transition 上挂 accumulate，`target=SalesOrder.received_cents`、`via=sales_order`、`op=add`、`value=amount_cents`。enrichment 条目省略 `kind`，`name: complete` 命中 Receipt 的 lifecycle transition。

golden：`internal/compile/testdata/v2ir/led-erp-full/data.projection.yaml` 重新生成，仅 +7 行 = accumulate 的 wire 面（`accumulate: {target_entity: SalesOrder, target_field: received_cents, via: sales_order, op: add, value_field: amount_cents}`），其余产物零变化。

**关键设计点 — COALESCE 的承重性**：v2 目标 schema 里 `received_cents` 是 **nullable**（见生成迁移 `$table->integer('received_cents')->nullable();`，而 v1 手写基线是 `default(0)`）。MySQL `col = col + n` 对 NULL 求值仍为 NULL，故若用 Laravel `increment` 会永远留 NULL、RC-02 依旧红。实现改为 `COALESCE(target_field, 0) + (int) $record->{value_column}` 的 raw 更新（`action_controller.php.jet:191-195`）；列名由编译器派生、增量是 int 强制转换，raw 子句不含作者输入。

---

## ② 判据结果

| 判据 | 结果 |
| --- | --- |
| `acceptance.sh --pipeline v2 --backend laravel --backend-only --keep led-erp-full` | **5 通过 / 0 失败 / 0 skipped**；`Tests: 4 passed (181 assertions)`。修复前同一命令为 `OTC 4/5，failed: RC-02`（M1 10/10 保持） |
| `acceptance.sh --pipeline v2 --backend laravel-cap --backend-only --keep led-erp-full` | **5 通过 / 0 失败 / 0 skipped**；`Tests: 4 passed (181 assertions)` |
| `$R conformance actions.x6` | **PASS**：`checks: 99 / T0 83 / T1 3 / T2 13 / 0 skipped`。基线 PASS 95 全部保留（T0 79→83 恰为新增 4 例：3 负 + 1 正），无回归。证据 `/tmp/scc-regress/conformance.log:10-115` |
| `$R conformance targets.x6` | **PASS**：`checks: 84 / T0 50 / T1 20 / T2 14 / 0 skipped`，与基线逐项一致（无回归）。证据 `/tmp/scc-regress/conformance.log` |
| `$R test ./internal/...`（bir/pass/render-v2/diagnostic/capir/projection/compile/lower） | PASS |

RC-02 语义：收货单 `complete` 命中后，本张 `amount_cents` 累加到其指向的 `SalesOrder.received_cents`，与状态变更同事务；断言期望 3000（原为 NULL）。两条后端轨道均转绿。

---

## ③ Q8 分区作用域是否真落地（编译产物片段证据）

**是。** 目标行解析编译为 `whereKey(...)` 后再叠分区谓词，未分区实体不追加。

编译产物 registry 行（plain 与 cap 相同，产物路径见下）：

```
['kind' => 'accumulate', 'model' => 'App\Models\SalesOrder', 'target_field' => 'received_cents',
 'via_column' => 'sales_order_id', 'value_column' => 'amount_cents',
 'partition_column' => 'tenant_id', 'host_partition_column' => 'tenant_id'],
```
（`/tmp/scc-acceptance.39gILj/out/led-erp-full/backend/app/Http/Controllers/Generated/ActionController.php:1503`；cap 为 `/tmp/scc-acceptance.Qcsf3R/...:1503`）

执行体（生成产物 `ActionController.php:2024-2035`，模板对应 `action_controller.php.jet:172-184`）：

```php
$query = $effect['model']::query()->whereKey($record->{$effect['via_column']});
if (($effect['partition_column'] ?? '') !== '') {
    $tenant = self::subjectTenantId($request);
    if (($tenant === null || $tenant === '')
        && ($effect['host_partition_column'] ?? '') !== '') {
        $tenant = $record->{$effect['host_partition_column']};
    }
    if ($tenant === null || $tenant === '') {
        $query->whereRaw('1 = 0');          // 两条锚都不可得 → 拒绝（0 行），绝不放宽
    } else {
        $query->where($effect['partition_column'], $tenant);
    }
}
```

`partition_column` 来自 `attachEffects` 里目标实体的 `Endpoint.Partition.PrimaryPartitionColumn`（`context_actions.go:308`）；该列为空（未分区实体）时不追加任何分区谓词。`host_partition_column` 取宿主实体同名列（`context_actions.go:312`）。因此：分区实体上，跨租户构造 `receipt{sales_order: <B 的 order id>}` 不会命中 B 的行（0 rows），关掉了 RFC-0021 §13 Q8 指出的新跨租户写路径。

**"未分区不追加"的证据**：门视图里 `PartitionColumn` 只有在目标实体 Endpoint 声明了 `PrimaryPartitionColumn` 时才有值；本样例 SalesOrder 有 `tenant_id`，故取到值。`whereRaw('1 = 0')` 兜底路径保证：即便宿主和 subject 都拿不到锚，也只会 0 行、不会全表命中。

---

## ④ Q1 编译期检查是否有牙（负例证明）

**有。** Q1=A 要求 accumulate 本轮只能挂 lifecycle transition，挂 command 必须在编译期报错，不能只是文档约定。

实现：`internal/bir/actions.go:120-128` —— 当 `a.Kind == "command"` 且带 accumulate 时 `add("CAP-006", SeverityError, ...)`，错误信息含 RFC-0021 §5.2/§13 Q1 依据（command 无 case_allowed 环，重放会重复计数）。这是编译期（BIR 校验）拒绝，`expect_no_publish` 语义因此自动成立。

**负例（仓内回归保护，非 /tmp）**：

- Go 单测 `internal/bir/actions_test.go:233-247`：`"CAP-006 accumulate on a declared command"`，断言恰好产出 `CAP-006`。同批 `TestAccumulateEffectNegatives`（`:226-372`）还覆盖 CAP-024 × 4（目标实体未声明/目标字段不在目标实体/`via` 非 reference/value 字段不在宿主）与 CAP-019 × 3（op 超出 closed set / 非数值操作数 / 同条目两变体），另一条 `TestAccumulateEffectPositive`（`:374`）证明合法 transition 挂载干净编译。
- conformance `conformance/extensions/actions.x6/manifest.yaml` 新增 4 例：`act.cap006_accumulate_on_command`（expect CAP-006）、`act.cap024_accumulate_target_undeclared`（expect CAP-024）、`act.cap019_accumulate_op_outside_closed_set`（expect CAP-019）、`act.acc001_accumulate_on_transition_compiles`（正向）。
- 号位纪律：CAP-024 先查 `docs/planning/integrate-sc-mini/code-mapping.md` 映射表为空号（CAP-008/009/010 为 reserved 不可挪用），已登记（code-mapping.md 「新增号（2026-10-11…）」段）；`internal/diagnostic/codes.go:406` 注册；同批记录 CAP-005/006/019 的语义修订（`codes.go:356-357,395`）。`internal/diagnostic/codes_lockstep_test.go` 的码字面量锁步检查随 `$R test ./internal/diagnostic` 通过。

---

## ⑤ 未完成项与被排除的可能

**未完成 / 未执行**

- 无。全部判据（两条 acceptance 轨道 + actions.x6 + targets.x6 + 相关 Go 单测）均已实跑通过。

**本轮范围内明确不做（RFC-0021 §10）**

- `sub` / `set` 操作符：`accumulateOps` 只含 `add`，其余报 CAP-019。ADR D5 的业务决策，推迟。
- `idempotency` 机制：Q1=A 下 accumulate 只挂 transition，transition 的 `case_allowed` 环本身即重放守卫（`from` 必须匹配当前态），Q2 的重放保护随之消解，无需本轮实现。
- 浮点/舍入：舍入归目标列（RFC §6），只做类型兼容检查（`accumulateNumericTypes` 不含 float/double），无浮点路径；类型不符报 CAP-019。

**已排除的可能**

- **"plain laravel.v2 无租户基建，分区作用域无处落地"** — 排除。用 `subjectTenantId()`（读 `user->tenant_id`）+ 宿主行分区列回落 + `whereRaw('1=0')` 兜底三点，使裸 v2 也能表达分区谓词；证据见 ③ 的生成产物。
- **"transition 路径本来就会执行 effects"** — 排除。改动前 `controller.php.jet` 的 transition 只做状态 `update`、不调 effect 执行器；RFC-0021 §4 要求同事务执行，故新增调用点（`controller.php.jet:169`）。
- **"用 Laravel `increment` 即可"** — 排除。目标列 nullable，`increment` 对 NULL 仍是 NULL（见 ① COALESCE 段），故改 raw COALESCE。

**附注（耗时）**

本机重负载下 targets.x6 实跑约 50min（高于早前 ~30min 的估计），但全程无 SIGTERM（exit 137）发生，未触发"三次连续 SIGTERM 即如实标注未能执行"的纪律；acceptance 两条轨道各约 10min，actions.x6 约 12min。所有命令均经 `$R` 脚本执行，未手工 `go test ./...`。
