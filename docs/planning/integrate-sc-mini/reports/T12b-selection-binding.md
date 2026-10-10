# T12b-selection-binding — selection 绑定投递给单值 service 入参的缺陷修复

工作区 `integrate-sc-mini`。SC / PARENT 只读。

**一句话**：`bindInputs` 会把 `selection`（行集，数组）原样投递给签名是单值（如 `int`）
的 service 入参，产物 PHP 抛 `TypeError`。修法是**声明层显式拒绝 + 新诊断码 CAP-023**，
外加运行时的同义跳过；上一轮用来绕开它的 PHP 参数逆变 `int|array` 已全部改回严格签名。

---

## 1. 先证真（按派发要求，未直接改）

两处实跑，容器 `scc-acceptance-php:8.4`，`--pull=never`。

**(a) 语言层**（最小复现）：契约 `execute(int $order, ?string $note = null)`，实现不逆变，
以 `bindInputs` 的输出 `[["3"], "x"]` 调用 →
```
TypeError: RecordApprovalNotification::execute(): Argument #1 ($order) must be of type int, array given
```

**(b) 产物层**（用编译器生成的两个文件，未改一字）：
`conformance/extensions/actions.x6/input` 经 v2 + laravel 编译，在容器里
`require` 生成的 `RecordApprovalNotificationContract.php` 与 `RecordApprovalNotification.php`
（seeded once 实现），以同一组实参调用 →
```
TypeError: App\Services\RecordApprovalNotification::execute(): Argument #1 ($order) must be of type int, array given
```

⇒ 缺陷成立。**没有**出现「实跑证明不抛」的情形。

## 2. 修法：声明层显式拒绝（CAP-023）

按裁决，**不做**「绑定时静默取首元素」。

### 2.1 规则

> 一个以 `selection` 为来源的 action 绑定，若其 `param` 正是该 action 某个 effect service
> 声明的入参 → **CAP-023**（error）。

理由：selection 携带行集，service 入参携带单值，声明层没有「值集」这一形态。可选答案只有
两个——拒绝声明，或运行时取首元素。后者会把**建模错误**变成**不可观测的运行时数据错误**
（丢掉除首行以外的所有行且不报错），正是本项目最忌讳的失败形态。

**该绑定不投喂任何 service 入参时仍然合法**（`TestActionSelectionBindingFeedsNoServiceInput`）：
binding_complete 环需要 selection（批量命令未选中任何行即为不完整），**门与调用是两个不同的
消费者**。没有这一半，CAP-023 可以被「一律拒绝 selection 绑定」满足，那就删掉了 ring 6 的
selection 面而不是守住它。

### 2.2 号位

`CAP-023`。查重：CAP-001..022 已占（008/009/010 为 reserved，按 PAT-RPT-006 先例不挪用），
023 为空号。已登记进 `internal/diagnostic/codes.go` 与
`docs/planning/integrate-sc-mini/code-mapping.md` §4.7 末尾「新增号」段。

### 2.3 运行时的一半

`templates/laravel.v2/overlays/action_controller.php.jet` 的 `bindInputs` 增加
`if ($b['from'] === 'selection') { continue; }`：selection 是门的事实，不是调用的实参。
声明层已经拒绝「selection → service 入参」，所以能到达这里的 selection 一定是 service
没要的那个；再投递出去就是这条守卫要防的实参类型失败。

**这一半是可观测的**（§4.2 的证伪）：样例把 `rows`（selection）**声明在第一个**，紧随其后
才是 service 消费的 `order`（body）。运行时按绑定顺序映射实参，所以「被投递而非跳过」的
selection 会正好落进 `order` 的参数位。

## 3. 改动清单

| 文件 | 改动 |
|---|---|
| `internal/bir/actions.go` | 新增 CAP-023 判定 + `serviceInputNames` 助手 |
| `internal/diagnostic/codes.go` | 注册 CAP-023（lockstep 要求：Go 里出现的码必须注册） |
| `internal/bir/actions_test.go` | 负例入表 + 正例 `TestActionSelectionBindingFeedsNoServiceInput` |
| `templates/laravel.v2/overlays/action_controller.php.jet` | `bindInputs` 跳过 selection |
| `conformance/extensions/actions.x6/input/business.ir.yaml` | 绑定改为 `rows`(selection) / `order`(body) / `note`(body)，selection 置于首位 |
| `conformance/extensions/actions.x6/manifest.yaml` | 新增 `act.cap023_...` 负例；base 正例 `absent_codes` 增 CAP-023 |
| `conformance/extensions/actions.x6/scenarios/610_…yaml`、`620_…yaml` | **逆变改回严格 `int $order`**；请求体补 `rows` |
| `conformance/extensions/actions.x6/scenarios/600_…yaml` | 注释随绑定改名（`order`→`rows`） |
| `docs/planning/integrate-sc-mini/code-mapping.md` | §4.7 追加 CAP-023 号位说明 |

## 4. 验收（全部实跑）

### 4.1 最终

```
go build -o /tmp/scc-t12b/scc ./cmd/scc                                  → OK
scc conformance --level all --extension actions.x6                       → exit 0
  T0 compiler:      74 passed, 0 skipped   (73 → 74：新增 CAP-023 负例)
  T1 target static:  3 passed, 0 skipped
  T2 behavior:      13 passed, 0 skipped   (610/620 已用严格 int 签名)
```
`go test -count=1 ./internal/bir ./internal/diagnostic ./internal/pass ./internal/compile ./internal/conformance` 全绿。

### 4.2 证伪（三条，全部实测变红）

1. **负例先行**：CAP-023 入表后先跑 ——
   `expected the case to fail validation, got nil error`（实现前不触发）；实现后转绿。
2. **运行时守卫是承重的**：删掉 `bindInputs` 里的 `continue` → 610 变红
   `request POST /api/orders/commands/archive_orders (role "sales") returned 422, want 200`
   （selection 数组落进 `order` 参数位 → TypeError → `service_error`）。
   **这条同时第二次证真了原缺陷**：不改签名、不改场景，只去掉运行时的跳过就复现。
   恢复后转绿（§4.1）。
3. **conformance 负例不是恒真**：一次中间态里 patch 路径指向了 `bindings[0]`（本来就是
   `selection`，替换后无分歧）→ 该 case 报
   `negative case unexpectedly compiled` 而红。说明它真的依赖「`order` 的来源是 selection」
   这一分歧，不是写上去就绿。
   另：`scc validate` 双态确认 —— base 无 CAP-023（0 命中）；把 `order` 改成 selection 后
   `error CAP-023 at actions[0].bindings[1].from`。

## 5. 发现 / 移交

1. **selection 至今无法投递给 service**：CAP-023 让「批量命令把选中的行交给 service」在声明层
   不可表达。样例因此只能让 selection 服务门（ring 6），service 从 body 拿单行。
   ⇒ **显式 pending**：需要「值集形态的 service 入参」或「逐行调用 effect」的能力，
   属新增能力，不在本修复批范围。
2. **bindInputs 是按绑定顺序位置映射实参的**，不是按 service 入参名匹配。本次只加了
   selection 跳过，未改成按名匹配——按名匹配会同时改变 `path`/`body` 的既有语义，
   风险高于本批。位置映射的脆弱性登记在此。
3. **`from: path` 对集合级命令不可达**：`attachInput` 会跳过 path 绑定（不进 input 契约），
   而生成路由 `orders/commands/archive_orders` 没有路由参数，于是 path 绑定既不能在 body 里
   带上（ring 2 会拒），也拿不到路由值（ring 6 必拒）。登记：需要「行寻址命令」形态时先解这条。

### 4.3 其它扩展回归

| 扩展 | 本次 | 上一轮（T12b 交付时） |
|---|---|---|
| reporting.x6 | 79 passed, 0 skipped | 77 |
| service.x6 | 66 passed, 0 skipped | 66 |
| wire.x6 | 51 passed, 0 skipped | 51 |

reporting 77 → 79 的 +2 来自 general-purpose-6 在飞的 breakdown 修复批新增的覆盖，
**不是本批引入**（本批未改任何 reporting 相关文件）。

## 6. 未完成

- `targets.x6`（T1 verify + T2 场景）本次**未复跑**（约 32 分钟）。本批改动只在存在
  selection 绑定时改变产物行为，而六个样例均无 `actions:` 块 ⇒ 理论上不受影响；
  如需复跑请单独派。
