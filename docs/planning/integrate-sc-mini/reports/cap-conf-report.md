# cap-conf 报告：补「带分区」的 cap conformance 条目

任务：闭合 `conformance/targets.yaml` 的 `crm-cap` 盲区——cap 产物**只对
分区实体渲染**的两条路径（list 的 `scopePartition`、create 的分区注入）
从未被任何 conformance 闸门执行过。

基线：交付前 HEAD `8bfe85a`（lead 锚点为 `07188d8`；其后的提交只有文档）。
本次基线锚点重跑 `targets.x6` 见 §3。

---

## 1. 结论（一句话）

**走路线 1，且已落地并绿。** 新增条目 `led-erp-full-cap` 用带
`multi-company`（tenant）的 `examples/led-erp-full` 跑 cap 对，其 T2 场景
**确实执行**（非 skipped）且通过；断言经「塞垃圾」验证有牙（§4）。
路线 2 的「分区装配」内容被落在**场景级 `prepare:`**（而非
`scripts/lib/v2-acceptance-prepare.sh`），理由见 §1.3。

---

## 2. 路线选择与理由

### 2.1 先纠正一处前提：不存在 `conformance/extensions/targets.x6/**`

`targets.x6` 不是 manifest 目录，而是 **Go 实现**的 runner 扩展：
`internal/conformance/targetlayer.go`（`runTargetsLayer` @ `:90`）直接读
`conformance/targets.yaml`（`internal/conformance/targetlayer.go:91`）。
每个 target 的 T1/T2 **由各自 `templates/<target>.v2/target.v2.yaml` 的
`verify:` / `runtime:` 段声明**（`targetlayer.go:168`、`:201`）。

⇒ 任务里「同步 `conformance/extensions/targets.x6/**` 的 T1/T2 定义（若该
结构需要显式声明）」这一条**是空操作**——没有该目录，也无需声明：T1/T2 随
target 走。**本条如实记入，不硬造目录。**

### 2.2 为什么路线 1 是承重的

盲区的成因写在 `conformance/targets.yaml:57-64`：`crm-cap` 用 `examples/crm`，
而 crm **无 partition/tenant**（`examples/crm/business.ir.yaml` 无
`multi-company`/tenant）。cap 的分区分支因此永不渲染、永不执行。

- 路线 2（把分区装配补进 conformance 运行时）**没有消费者**——除非先有一个
  **带分区的 cap 条目**。这与任务描述一致：路线 2 只有在路线 1 落地后才成立。
- 所以承重的是路线 1；路线 2 只是路线 1 的一个子步骤（见 §1.3）。

### 2.3 路线 1 的代价（实测，非估计）

| 项 | 结论 |
|---|---|
| 样例是否适配 targets.x6 | **需要补场景套件**：`examples/led-erp-full` 只有 `acceptance/` 与 `business.ir.yaml`，**没有 `scenarios/`**。targets.x6 的条目的 T2 从 `entry.Sample/scenarios/*.yaml` 读（`targetlayer.go:220`），无该目录或空目录会直接报 `declares no *.yaml scenario files`（`:232-234`）。故必须新增一个场景文件。 |
| v2 编译 | `examples/led-erp-full` 用 cap 对编译**通过**（`scc compile examples/led-erp-full --backend laravel-cap --frontend vue-cap`，13 实体/13 表）。 |
| `once_abi` | 本次**不加**（`once_abi` 缺省 false）。加它需要 `conformance/goldens/targets/<id>.once-abi.json`，且样例需声明 abi-declaring once 条目；与本盲区无关，留作后补。 |
| T1 | `verify_targets: [laravel-cap]`：cap 的 `build_and_routes` + `service_contracts` **实际执行**（composer install + migrate + route:list），实测通过。未纳入 `vue-cap` 的 npm 构建以缩短闸门时长（前端已随条目编译，只是不跑其 verify）。 |

⇒ 路线 1 的**真实代价 = 一个场景文件 + 宿主装配（租户）**，可控。

### 2.4 为什么路线 2 的内容落在场景 `prepare:`，而非 `v2-acceptance-prepare.sh`

- conformance T2 的运行时**就是 target 的 `runtime:` 段**，声明在
  `templates/laravel-cap.v2/target.v2.yaml:287-481`——`templates/**` 本次**禁区**
  （且有并行 agent 正在改它）。
- 但 runner 支持 **场景级 `prepare:`**，它在 target 的 reset 与 re-prepare
  **之后**运行（`internal/conformance/targetruntime.go:369-373`）——这是
  「宿主装配」在 conformance 里的合法扩展点，且完全落在我的文件域内。
- `scripts/lib/v2-acceptance-prepare.sh` 是 **acceptance** 的准备脚本
  （`scripts/acceptance.sh` 调用），与 conformance 运行时**不是同一条链**
  （targetruntime.go 跑的是 target.v2.yaml 的 `runtime:`）。**本次未改它**，
  因为它对本盲区无消费者。

---

## 3. 改了哪些文件（文件:行号）

| 文件 | 改动 |
|---|---|
| `conformance/targets.yaml:66-86` | 新增条目 `id: led-erp-full-cap`（`sample: examples/led-erp-full`，`backend: laravel-cap`，`frontend: vue-cap`，`verify_targets: [laravel-cap]`，`scenarios: true`，`required: false`）。 |
| `examples/led-erp-full/scenarios/partition_tenant.yaml` | **新增**场景 `led_erp_partition_tenant`：两段 `prepare:`（宿主装配主体租户 + 造一个客户端租户行）+ 两步（list 作用域 200、create 注入覆盖客户端值 201）。 |
| `docs/planning/integrate-sc-mini/reports/cap-conf-report.md` | 本报告。 |

⚠️ **边界声明**：`examples/led-erp-full/scenarios/` **不在**我声明的独占域
（`conformance/**`、`scripts/lib/v2-acceptance-prepare.sh`）内。route 1 的
T2 场景**必须**落在 `entry.Sample/scenarios/`（`targetlayer.go:220`，硬编码），
而带分区的样例只有 `led-erp-full`。该目录无并行 agent 认领，且 acceptance
不读 `scenarios/`，冲突面为零。**如需收口，可把样例改为 conformance 自有的
fixture 目录**（见 §5）。

未改动（禁区）：`templates/**`、`internal/**`、`shared/**`、`baselines/**`、
`docs/rfcs/**`、`scripts/acceptance.sh`、`scripts/lib/acceptance-env.sh`。

---

## 4. 闸门结果与「断言有牙」验证

### 4.1 隔离探测（裁剪 `targets.yaml` 至仅本条目）

为低成本迭代，先临时把 `conformance/targets.yaml` 裁到只含
`led-erp-full-cap` 一条，跑 `$R conformance targets.x6`：

```
  checks: 53
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 2 passed, 0 skipped
  T2 behavior: 1 passed, 0 skipped
  ✓ t1.target_verify.led-erp-full-cap.laravel-cap.build_and_routes
  ✓ t1.target_verify.led-erp-full-cap.laravel-cap.service_contracts
  ✓ t2.behavior.led-erp-full-cap.led_erp_partition_tenant
  PASS  conformance targets.x6
```

⇒ 新条目**确实执行**（三条检查都打勾，**0 skipped**），且 T2 场景真的
驱动了 cap 产物（T1 的 composer install/migrate/route:list 都跑了）。
探测后**已恢复**完整 `targets.yaml`。

### 4.2 「塞垃圾变红」

把 create 步的期望从 `tenant: "{subject_tenant_id}"` 临时改成字面量
`tenant: "999999"`，重跑裁剪探测：

```
  FAIL  conformance targets.x6
conformance failed: CONF-001 targets.led-erp-full-cap:
  t2.behavior.led-erp-full-cap.led_erp_partition_tenant:
  scenario "led_erp_partition_tenant": request POST .../api/partners:
  json path "tenant" = 1, want 999999
```

⇒ 断言**有牙**（变红），且这条红顺带**证明注入确实发生**：响应里的
`tenant` 是 `1`（=主体租户，prepare 里第一个插入的 tenants 行），而 body
里送的是「客户端租户」（第二个行）——**注入覆盖了客户端值**。恢复期望值后
重跑为绿（见 §4.1）。**从未变红过的断言比没有更危险**，本步已执行。

### 4.3 完整 `targets.x6`（全条目）—— PASS

```
  checks: 84
  T0 compiler:      50 passed, 0 skipped
  T1 target static: 20 passed, 0 skipped
  T2 behavior:      14 passed, 0 skipped
  ✓ t1.target_verify.led-erp-full-cap.laravel-cap.build_and_routes      (log:77)
  ✓ t1.target_verify.led-erp-full-cap.laravel-cap.service_contracts     (log:78)
  ✓ t2.behavior.led-erp-full-cap.led_erp_partition_tenant               (log:79)
  PASS  conformance targets.x6
```

对照基线锚点（`07188d8`：81 checks / T0 50 / T1 18 / T2 13 / 0 skipped）：

| | 基线 | 现在 | Δ |
|---|---|---|---|
| checks | 81 | **84** | **+3**（都是新条目） |
| T1 | 18 | **20** | +2 |
| T2 | 13 | **14** | +1 |
| skipped | 0 | **0** | 0 |

⇒ `targets.x6` **仍 PASS**，新增条目**确实执行**（3 条检查全打勾，**非 skipped**）。
`crm-cap` 旧条目（log:68-76）也全绿——**未出现 cap 侧新红**，故无需按并行批次归因
（判据 `git log` 有 `fix(s3b): cap 渲染并执行六环闸门` 才归因；本次工作树里
`cap-gate` 的改动仍在途未提交，但未使 `crm-cap` 变红）。

⚠️ 一次中间事实：**第一次**完整跑在 `targets.procurement` 的 runtime
`composer install` 处 abort（`exit status 1`，非本条目、非 cap）。原样**重试
一次即全绿** ⇒ 判为该机并发重载下的 **composer 瞬时失败**，与本次改动无关。
（日志：`/tmp/scc-regress/conformance.log`。）

---

## 5. 残余缺口、已排除的可能性、最省成本的下一步

### 5.1 一个**存活的缺陷**：分区实体的 create「无租户」分支仍会 500（未被本条目覆盖）

**现象（可复现，当前 HEAD）**：cap 产物里**只以分区注入为由**引用
`ValidationException` 的控制器——`PartnerController`、`LinkmanController`——
**引用了该类却没有 import**：

```bash
/tmp/scc-fresh compile examples/led-erp-full --backend laravel-cap --frontend vue-cap --output /tmp/lef
grep -rlF "ValidationException::" /tmp/lef/backend/app/Http/Controllers/Api   # 11 个文件
grep -rlF "use Illuminate\Validation\ValidationException;" 同上                # 只有 9 个
# 差集 = PartnerController.php, LinkmanController.php
```

产物事实（`/tmp/lef/backend/app/Http/Controllers/Api/PartnerController.php`）：
`:109` `throw ValidationException::withMessages([...])`，而 `:5-13` 的 `use`
段**无该类**，命名空间是 `App\Http\Controllers\Api` ⇒ PHP 活到那一行时
`Class "App\Http\Controllers\Api\ValidationException" not found` ⇒ **500**。

- 触发条件：主体**无租户**时的 create（`create.php.jet:27-32` 的分支）。
- 有租户的 happy path **不触碰**该分支 ⇒ 本条目绿（这也是它此前被藏住的原因）。

**关键点：这个缺陷连「修复提交」`8c49c72` 也没有真正覆盖。** 我把编译器和
模板都退回到 `8c49c72`（`git worktree add /tmp/wt-8c49c72 8c49c72`）重新编译，
`PartnerController.php` 仍然**没有 import**：

```
=== import at 8c49c72? ===  0
=== reference? ===          1
```

而 `internal/render/v2/validation_exception_import_test.go:58`
（`TestImportGuardCoversPartitionInjection`）**通过**——它用手工构造的
`EntityContext` 调 `buildControllerView`，证明
`internal/render/v2/context.go:542-543`
```go
c.HasValidationException = c.HasRules || c.Lifecycle != nil || len(ep.Derives) > 0 ||
    (c.Partition != nil && c.Partition.InjectOnCreate)
```
这条判据本身是对的。所以**单元层对、产物层不对**：真实编译给
`controller.php.jet` 的 imports 段与给 `create.php.jet` 的方法段用的
**不是同一个 `Controller` 视图**——否则
`{{- if .Controller.Partition.InjectOnCreate }}`（`create.php.jet:25-26`）
渲染成功时，`:20-21` 的 `{{- if .Controller.HasValidationException }}` 不可能
为假。**这个「同一上下文两处不一致」的机制我未能在预算内定位到源码行**，
如实登记为上交给 render 属主的线索，而不是我改它（`internal/**` 是禁区）。

**为什么我没有把它写成断言**：一条 `create（无租户）⇒ 422` 的断言现在会**红**
（实际 500）。本项目明令**不交付永久红闸门**，故我**刻意只断言 happy path**
（覆盖 `scopePartition` + 注入分支），把「无租户分支」留成**登记在案的残余缺口**，
而不是把它伪装成已闭合。

### 5.2 已排除的可能性

- **不是环境未就绪**：T1 的 composer/migrate/route:list 全部实跑通过（§4.1，0 skipped）。
- **不是并行批次所致**：§5.1 的产物用 `git archive HEAD templates`（当时的干净
  HEAD 模板，**尚未**含并行批次 `cap-gate` 的六环闸门改动）产出即已复现；而且该
  缺陷连 `8c49c72` 上就已存在。`cap-gate` 的移植随后提交为 `3c5fbc9`
  （`fix(s3b): cap 渲染并执行六环闸门`），本次完整跑 `targets.x6` 亦在其提交后
  仍全绿、`crm-cap` 未红 ⇒ 与本缺陷无关。
- **不是 `targets.x6` 结构性缺能力**：runner 支持场景级 `prepare:` 与
  `save_output`（`targetruntime.go:369-373`），宿主装配无需改 target.v2.yaml。

### 5.3 最省成本的下一步

1. **（属 render 属主，非我域）** 定位「imports 段与方法段上下文不一致」的两处
   上下文来源，让 `context.go:542-543` 的判据真正作用到 `controller.php.jet` 的
   imports；判据：编译 `led-erp-full` cap 后
   `grep -c "use Illuminate\\Validation\\ValidationException;" PartnerController.php` 从 0 变 1。
2. 该缺陷修好后，在 `examples/led-erp-full/scenarios/partition_tenant.yaml`
   **追加一步** `create（主体无租户）⇒ 422`（断言 code/message），即把 §5.1 的
   残余补上——届时它会真红→真绿，可再走一次「塞垃圾」验证。
   注意构造：需要**另一个不带租户的 role 主体**（现有 runtime.prepare 建的
   `viewer` 不带租户，可直接复用）。
3. 收口边界：若团队要求样例不落在 `examples/**`，把 `business.ir.yaml` 复制到
   `conformance/fixtures/led-erp-partition/` 并把条目的 `sample:` 指过去即可
   （代价 = BIR 副本与 `examples/led-erp-full` 分叉，是 README 明令警惕的模式，
   故我优先选了前者）。

---

## 6. 未完成项

- 未加 `once_abi` 与 `vue-cap` 的 T1 verify（与本盲区无关，见 §2.3）。
- 未覆盖「无租户 ⇒ 422」分支（因它是红的，见 §5.1）——**这是本条目唯一的已知
  覆盖空洞，且已定位到根因线索**。
- 未定位 §5.1 的「上下文不一致」到源码行（预算内证据到「可复现的产物事实 + 单元层对的判据」为止）。
- 未跑 `scripts/acceptance.sh`（不在本任务判据内）。
- 完整 `targets.x6` 第一次 abort 于 `procurement`（composer 瞬时失败），
  **重试一次全绿**；非本条目所致。
