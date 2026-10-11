# RB-02 诊断报告 — 越权改报价得 422 而非 403

状态：**只读诊断完成，未改任何产品代码 / spec / 模板**。
工作区：`integrate-sc-mini`（分支 integrate/sc-mini），HEAD `be40f32`。
本报告文件是本次唯一被写入的文件。

---

## 0. 结论（一句话）

这次的 422 **不是 Form Request 抛的**，而是 v2 laravel 产物**自己调用的六环闸门
`ActionController::gate('Quotation.update', ...)` 的第 2 环 `parameters_valid`** 抛的：
RB-02 的 hack 请求体带了 `tenant` 字段，而 `Quotation.update` 契约的 input face
（write_projection）只有 `[quote_no, partner]`——`tenant` 不在其中，于是第 2 环判定
"field tenant is not in the input contract" 并返回 **422 `parameters_invalid`**，在第 5 环
`ownership_deny`（本应给出 403 的那一环）执行**之前**短路。

**根因是产物契约自相矛盾**：`Quotation` 实体的 `tenant` 被声明为 `required: true`（所以
Form Request 与 seed 都必须带它），但同一实体的 `form_fields` 只有 `[quote_no, partner]`
（所以闸门第 2 环禁止它）。**「必须带 tenant 才能过校验」与「带了 tenant 就被闸门拒」同时成立
⇒ 该请求在任何主体下都不可能成功**。这是**模板/编译器缺陷，不是 spec 缺陷**。

---

## 1. 这次的 422 是谁返回的？（问题 1）

### 1.1 精确来源

`templates/laravel.v2/overlays/action_controller.php.jet:228-246` —
`ringParametersValid()`：

```php
$allowed = $action['input'];                       // = [quote_no, partner]
...
foreach (array_keys($request->all()) as $key) {
    if (!in_array($key, $allowed, true)) {
        return 'field ' . $key . ' is not in the input contract of '
            . $action['kind'] . ' ' . $action['name'] . ' ...';   // ← 422 parameters_invalid
    }
}
```

调用点在 `templates/laravel.v2/overlays/methods/update.php.jet:9-19`：
`update()` 方法体的**第一件事**就是 `ActionController::gate('Quotation.update', request(), $record)`。

### 1.2 触发字段：`tenant`

`$action['input']` 来自 `internal/render/v2/context_actions.go:361-365`
（`attachInput`，kind=update → `shape.WriteProjection`），而 WriteProjection 来自
`internal/pass/contract.go:245-250`（`resolvedFormFields(birEntity)` → `e.FormFields`）。

`examples/led-erp-full/business.ir.yaml:190`：
```yaml
form_fields: [quote_no, partner]      # ← 不含 tenant
```

编译期 golden 落盘证据（`internal/compile/testdata/v2ir/led-erp-full/data.projection.yaml:2171-2181`）：
```yaml
- entity: Quotation
  name: update
  kind: update
  method: PUT
  path: /api/quotations/:id
  bindings: [{param: id, from: path}]
  write_projection:
    - quote_no
    - partner                      # ← 闸门第 2 环的 allowed 白名单
```

而 RB-02 的 hack 请求体（`shared/acceptance/led-erp-m1.yaml:62`）：
```yaml
data: { tenant: $tenant, quote_no: HACK-01, partner: $partner }
```
`tenant` ∉ `[quote_no, partner]` ⇒ 第 2 环拒绝 ⇒ **422 `parameters_invalid`**。

### 1.3 为什么 Form Request 没有先返回 422（关键区分）

Form Request 的 update 规则里**确实有** `tenant`，且是 `required`：
`internal/compile/testdata/v2ir/led-erp-full/backend.ir.v2.yaml:1962-1980`
（`update: - field: tenant / constraints: [required, integer, exists:tenants,id] ...`）。
RB-02 的 body **满足**它（`tenant`、`quote_no`、`partner` 三者齐备），
所以 `UpdateQuotationRequest` 校验**通过**，422 不来自它。

⇒ **T12a §4.1 发现 1 的那个 422（Form Request 因缺 tenant 拒绝）确实已被 0733aa4 修掉了。
本次的 422 是完全不同的第二个遮蔽点，来自闸门第 2 环。**

### 1.4 与 v1 的行为差异

v1 baseline `RB-02 pass`（证据 `reports/evidence/v1-led-erp-m1.spec-report.json`，
summary = `{total:10, passed:9, failed:1, failed_ids:["RB-03"]}`）。
v1 Go 产物不存在"input contract 白名单"这层概念——它只有字段级校验，
不会因为 body 携带了一个未在表单面中声明的字段而拒绝整个请求，因此 v1 直接走到 ownership
判定并返回 403。**v2 新增的六环第 2 环引入了这个 v1 没有的拒绝面 ⇒ v2 回归成立。**

---

## 2. 授权判定（403）为什么没先执行？（问题 2）

### 2.1 执行路径：走的是标准 CRUD update，不是 action 端点

- spec 动作 `call: update` → `shared/acceptance/CompilerDialect.php:78-84`
  → `PUT /api/quotations/{id}`。
- 路由是 Laravel `apiResource` 的标准 update 路由，**不是** `ActionController::run()`
  那个统一 action 端点。
- 落到 `templates/laravel.v2/overlays/methods/update.php.jet:1` 的 `update()` 方法。

### 2.2 关键事实：update 路径**主动**调了闸门，且调在方法体最前面

`templates/laravel.v2/overlays/methods/update.php.jet:9-19`（方法体第一段）：
```php
$denial = \App\Http\Controllers\Generated\ActionController::gate(
    '{{ .Model.Name }}.update', request(), ${{ .Controller.Parameter }}
);
if ($denial !== null) { throw new HttpResponseException(... $denial['http']); }
```

### 2.3 闸门内六环的固定顺序（403 只可能来自第 1 环）

`templates/laravel.v2/overlays/action_controller.php.jet:37-44`（同源定义
`internal/render/v2/actiongate.go:63-74` `SixRingSpec`）：

| 环 | code | HTTP |
|---|---|---|
| 1 authorization | `authorization_denied` | **403** |
| 2 parameters_valid | `parameters_invalid` | 422 |
| 3 case_allowed | `case_not_allowed` | 422 |
| 4 preconditions | `precondition_failed` | 422 |
| 5 action_guards（含 ownership_deny） | `guard_failed` | 422 |
| 6 binding_complete | `binding_incomplete` | 422 |

`gate()` 按此顺序短路（`action_controller.php.jet:168-186`）：**第一个失败的环决定响应**。

### 2.4 为什么 ownership 那一环够不着 403

**双重原因**，缺一不可：

**(a) ownership 的"身份半边"被放在第 5 环，不是第 1 环。**
第 1 环 `ringAuthorization`（`action_controller.php.jet:202-220`）对 ownership 只做
**存在性**检查（"记录是否带 owner"），不做**身份**检查（"owner 是否等于当前主体"）。
源码注释 `:196-201` 明说身份半边由 ring 5 的 `ownership_deny` 结构化守卫承担：
> "the identity half (the record must belong to the subject) is the ownership_deny
> structured guard of ring 5"

而 ring 5 的 HTTP 是 **422 `guard_failed`**（`action_controller.php.jet:42`）。
`ownership_deny` 的判定在 `action_controller.php.jet:314-322`，命中时返回
`'... requires the record to belong to the current subject'` → 被第 5 环包装成 422。

⇒ **即使第 2 环不存在，RB-02 也只会从 422 变成另一个 422（`guard_failed`），仍然不是 403。**

**(b) 第 2 环在第 5 环之前就短路了。**
第 2 环因 `tenant` 不在白名单而拒绝，闸门立即返回，第 5 环根本不执行。

### 2.5 那个本该给出 403 的正确判定在哪

`templates/laravel.v2/overlays/controller.php.jet:97-107` 的
`authorizeRecord($record, 'update')` — 它做的是**正确的** ownership 身份判定
（`OWNER_ACTIONS` + `hasWideGrant` ⇒ `abort(403)`）。

但在 update 方法里，它的调用位置在**闸门之后**：
`update.php.jet:9-19`（闸门，抛 422）→ `update.php.jet:20-22`
（`{{- if .Controller.HasPermissions }} $this->authorizeRecord(...); {{- end }}`，抛 403）。

⇒ **闸门先执行且已短路，403 分支永远到不了。**

### 2.6 与 create 的不对称（解释为什么只有 RB-02 挂）

实测模板调用次数（`grep -c 'ActionController::gate'`）：

| 方法 | 调闸门 |
|---|---|
| create | **0** |
| update | 1 |
| delete | 1 |
| get | 0 |

create 走的是 `authorizeObject('create')`（`create.php.jet:4`，纯角色判定），
**不经过六环**，所以 seed 阶段（都是 create）从不触发第 2 环。
只有 update/delete 会撞上它。RB-02 是 M1 里**唯一**的 `call: update`（实测
`grep -n "call: update" shared/acceptance/*.yaml` 仅命中 m1:62 与 led-erp-tenant.yaml:54），
所以它是唯一暴露此缺陷的场景。

### 2.7 执行顺序总览（Laravel 实际时序）

```
PUT /api/quotations/{id}
  → 路由模型绑定 Quotation $quotation
  → UpdateQuotationRequest::rules() 校验  ← 本次通过（tenant/quote_no/partner 齐备）
  → QuotationController::update()
      → ActionController::gate('Quotation.update')   ← 422 在此产生
          ring1 authorization  : PASS（sales 角色被授予 update；记录带 owner）
          ring2 parameters_valid: DENY → 422 parameters_invalid（tenant 不在 input face）
          ring3..6             : 未执行
      → authorizeRecord(...)   ← 未到达（403 分支被遮蔽）
      → $request->validated() / ->update($data)  ← 未到达
```

---

## 3. 与 T12a §4.1 发现 1 的关系：**不同根因**（结论）

| | T12a §4.1 发现 1 | 本次 |
|---|---|---|
| 现象 | RB-02 得 422 | RB-02 得 422 |
| 抛出者 | `UpdateQuotationRequest`（Form Request） | `ActionController::ringParametersValid`（六环第 2 环） |
| 触发条件 | 请求**缺** `tenant` | 请求**带了** `tenant` |
| 修复 | 改 spec 补 tenant 前提（`0733aa4`） | **不是 spec 问题**，spec 现状是正确的 |
| 性质 | spec 前提缺失 | 产物契约自相矛盾 |

**⇒ 0733aa4 的修复本身是正确的、也确实生效了**（Form Request 现在放行了）。
本次是**暴露在它之后的下游第二个遮蔽点**——不是"没修到根因"，而是"修完第一层后暴露了第二层"。
T12a §4 发现 8（`reports/T12a.md:115`）把它记为"同一类问题的残留"是**过于简化**的判断，
应更正为"不同层的第二个遮蔽点"。

---

## 4. 最小修法建议（**未实施**）

### 4.1 问题定性

**这是产物（模板/编译器）缺陷，不是 spec 缺陷。禁止改 spec 掩盖。**
证据：`Quotation.tenant` 同时是 `required: true`（business.ir.yaml:128）
且被排除在 `form_fields` 之外（business.ir.yaml:190），
而这两个声明在同一个编译单元内被分别投影到"校验契约"与"闸门 input face"两处，
**产出自相矛盾**。若改 spec（从 hack body 里删掉 `tenant`），
则 Form Request 的 `required` 会立刻反向失败——**spec 无解**。
换言之：**当前 `shared/acceptance/led-erp-m1.yaml:62` 的写法是唯一能满足 Form Request 的写法，
而它恰好被闸门拒绝。该场景在 v2 产物下不存在任何可通过的请求体。**

### 4.2 推荐的最小修法（首选）：让 input face 与校验契约对齐

**改一处**：`internal/pass/input_contract.go:146-157` `resolvedFormFields()`
在返回 `e.FormFields` 时，把**该实体 required 且非 computed/非 principal 的 reference 字段**
并入返回面（保持既有顺序 + 稳定去重）。

对 `Quotation` 即得到 `[quote_no, partner, tenant]` ⇒ 第 2 环放行 `tenant`
⇒ 请求抵达第 5 环 ownership 判定。

- **风险**：`form_fields` 是**前端表单面**语义，把 required 字段并进去会让 vue 产物的
  `/quotations/create` 与 `/quotations/:id/edit` 表单多出 tenant 输入框
  （见 `data.projection.yaml:1056-1058` / `1081-1083` 的 `input_fields`）。
  **副作用面比看上去大**，建议实施前先确认是否要一并影响前端，或改为只在闸门侧合并。
- **更窄的替代**（不动前端）：在 `internal/render/v2/context_actions.go:361-365`
  `attachInput()` 里，对 kind=create/update 把 `ep.Validation.Create/Update`
  中 required 的字段名并入 `g.Input`。**只影响闸门第 2 环的 `input`，不碰前端表单面**
  ——影响面最小，推荐这条。

### 4.3 必须同时修的第二处（否则 §2.4(a) 仍然 422）

**ownership 身份判定应产生 403，但它现在在第 5 环（422）。**

推荐改法：`templates/laravel.v2/overlays/action_controller.php.jet:213-218`
`ringAuthorization()` 内，在存在性检查之后**补上身份半边**：

```php
if ($action['ownership'] && $action['ownership_field'] !== '') {
    $owner = self::valueOf($action['ownership_field'], $record, $request);
    if ($owner === null || $owner === '') { return '...'; }        // 既有存在性检查
    // 新增：身份半边上移到 ring 1，使越权访问回到 403
    if (array_intersect($action['wide_roles'], self::subjectRoles($request)) === []
        && (string) $owner !== self::subjectId($request)) {
        return $action['name'] . ' requires the record to belong to the current subject';
    }
}
```

- **必须同步改** `internal/render/v2/actiongate.go` 的 Go 侧语义与
  `templates/laravel.v2/overlays/action_controller.php.jet:37-44` 的 GATE 常量注释
  （"ring 1 is the only 403" 这条不变，但 ownership 身份半边要归 ring 1）。
- **风险（高，须评审）**：这是 RFC-0020 §11 的**契约语义变更**——
  `docs/rfcs/RFC-0020-action-contract.md:104` 明确把 ownership_deny 归入**第 5 环**。
  改它需要走 RFC 修订，且 `internal/render/v2/action_vocab_test.go` 与
  `actions.x6` conformance 里可能有钉住"双违规返回 authorization_denied/403"的用例，
  需先跑 `scripts/regress.sh test ./internal/render/v2` 验证。

### 4.4 不推荐的修法（列出以免下一个人重走）

- ❌ **改 spec 删掉 hack body 的 `tenant`** → Form Request `required` 立即反向失败，
  且属于"改 spec 掩盖产物缺陷"，本项目明令禁止。
- ❌ **放宽 Form Request 让 `tenant` 变 nullable** → 削弱产物校验，
  且 §2.4(a) 的 422 依旧存在。
- ❌ **把 `update.php.jet` 里 `authorizeRecord` 提到闸门之前** →
  能让 RB-02 得到 403，但违反 RFC-0020 §11「闸门是唯一权威、顺序固定」的约定，
  且 `authorizeRecord` 不知道 `$request` 的 input face，无法承担第 2 环职责。
  这是绕过契约，不是修契约。

---

## 5. 我排除了哪些可能性（避免重复排查）

| 可能性 | 排除依据 |
|---|---|
| **Form Request 的 `required` 规则触发 422**（即 T12a 老的那个） | `backend.ir.v2.yaml:1962-1980` 的 update 规则含 tenant/quote_no/partner；RB-02 body 三者齐备 ⇒ 校验通过。且 0733aa4 已修。 |
| **`owner` 字段（`type: principal, required: true`）缺失触发 422** | principal 字段在校验契约里被显式跳过：`internal/lower/endpoint.go:230` `if f.Computed != "" \|\| f.Type == "principal" { continue }`；owner 由 `create.php.jet:22` 在创建时注入主体 id。 |
| **seed 阶段就 422 了**（导致 hack 请求打在不存在的行上） | RunnerEngine 每个 seed/action 独立 try（`RunnerEngine.php:174-188`）；若 seed 失败会额外产出 "seed quotation: ..." 错误行。实跑 detail **只有 assert hack 一行** ⇒ seed 全绿。 |
| **`tenant` 越权（跨租户）触发 partition 拒绝** | `internal/render/v2/context.go:345-347` `partitioned()` 只置 `HasPartition` 标志；laravel.v2 模板中 `Partition` 零引用（实测 grep 无命中）⇒ 无运行时分区校验。 |
| **路由模型绑定失败 / 404** | 若 404，`specRecordOutcome` 会因 `expect_error` 断言通过而拿到 404，不是 422。 |
| **`unique` 规则命中**（quote_no） | `internal/lower/endpoint.go:282-288` 仅在 `f.Unique` 时产出 unique；`business.ir.yaml:129` 的 quote_no **未声明 unique** ⇒ 规则集中无 `'unique:quotations,...'`。 |
| **`case_not_allowed` / `precondition_failed`（第 3/4 环）** | 二者都在第 2 环之后；第 2 环已短路。且 `Quotation` 的 constraints 只作用于 QuotationLine（business.ir.yaml:219-221），Quotation 自身无 precondition。 |
| **闸门里没有 `Quotation.update` 这个 actionId（`gate()` 在 :161-163 直接 return null）** | 若真 return null 则不会抛 422，后续 `authorizeRecord` 会给 403。实测得 422 ⇒ **反证 `Quotation.update` 确实在 ACTIONS 册内**（由 `context_actions.go:150-243` 从 wire actions 派生，golden 见 `data.projection.yaml:2171-2181`）。 |
| **这是 spec 前提问题**（T12a §4.1 发现 1 同款） | 见 §3 与 §4.1：该 body 是**唯一**能满足 Form Request 的写法，被闸门拒绝 ⇒ spec 无解。**是产物缺陷。** |
| **v1 也应该失败** | v1 baseline 实跑 `RB-02 pass`（`v1-led-erp-m1.spec-report.json` summary: passed=9, failed_ids=[RB-03]）。 |
| **RB-02 失败导致后续场景未执行** | `RunnerEngine.php:79-88` 改为跑完全部再聚合；v2 报告 `executed:10, passed:7`，SR-01/SR-02 是**独立**失败（症状不同：查询条件未生效），与 RB-02 无因果。 |

---

## 6. 证据链（文件:行号汇总）

**规格与现象**
- `shared/acceptance/led-erp-m1.yaml:54-64` — RB-02 场景定义（hack 动作 :62）
- `shared/acceptance/led-erp-m1.yaml:62` — hack body `{tenant, quote_no, partner}`
- `reports/evidence/v2-led-erp-m1.spec-report.json:46` — 实跑 detail「expected 403, got 422」
- `reports/evidence/v1-led-erp-m1.spec-report.json` — v1 baseline RB-02 pass
- `docs/planning/integrate-sc-mini/reports/T12a.md:104` — §4.1 发现 1（旧的 422，spec 前提）
- `docs/planning/integrate-sc-mini/reports/T12a.md:115` — §4 发现 8（本次新发现）
- commit `0733aa4`（2026-10-08，spec 前提修复）→ commit `8455915`（2026-10-09，六环闸门）**时序在后**

**422 的产生点**
- `templates/laravel.v2/overlays/action_controller.php.jet:228-246` — `ringParametersValid()`
- `templates/laravel.v2/overlays/action_controller.php.jet:37-44` — GATE 常量（第 2 环 = 422）
- `templates/laravel.v2/overlays/action_controller.php.jet:168-186` — `gate()` 短路循环
- `templates/laravel.v2/overlays/methods/update.php.jet:9-19` — update 方法体第一段即调闸门

**input face 的来源链**
- `templates/laravel.v2/overlays/methods/update.php.jet:20-22` — `authorizeRecord`（403）在闸门之后
- `internal/render/v2/context_actions.go:361-365` — `attachInput()` 取 WriteProjection
- `internal/pass/contract.go:245-250` — WriteProjection ← `resolvedFormFields`
- `internal/pass/input_contract.go:146-157` — `resolvedFormFields()` 原样返回 `e.FormFields`
- `examples/led-erp-full/business.ir.yaml:190` — `form_fields: [quote_no, partner]`（**缺 tenant**）
- `examples/led-erp-full/business.ir.yaml:128` — `tenant` 却是 `required: true`（**矛盾点**）
- `internal/compile/testdata/v2ir/led-erp-full/data.projection.yaml:2171-2181` — 编译期 golden：write_projection 只两项

**403 为何够不着**
- `templates/laravel.v2/overlays/action_controller.php.jet:202-220` — ring 1 只做存在性检查
- `templates/laravel.v2/overlays/action_controller.php.jet:314-322` — ownership_deny 在 ring 5
- `templates/laravel.v2/overlays/action_controller.php.jet:42` — ring 5 HTTP = 422
- `templates/laravel.v2/overlays/controller.php.jet:97-107` — `authorizeRecord()` 才是正确的 403 判定
- `internal/render/v2/actiongate.go:63-74` — Go 侧同构定义 `SixRingSpec`
- `docs/rfcs/RFC-0020-action-contract.md:104` — RFC 把 ownership_deny 定义在第 5 环（语义变更需走 RFC）

**不对称与排除**
- `templates/laravel.v2/overlays/methods/create.php.jet:4` — create 只调 `authorizeObject`，**不调闸门**
- `internal/lower/endpoint.go:230` — principal 字段跳过校验（排除 owner 假设）
- `internal/lower/endpoint.go:282-288` — unique 仅在 `f.Unique` 时产出（排除 quote_no 冲突）
- `internal/render/v2/context.go:345-347` — `partitioned()` 仅置标志（排除分区拒绝）
- `shared/acceptance/RunnerEngine.php:79-88` — 跑完全部再聚合（排除"后续未执行"）
- `shared/acceptance/CompilerDialect.php:78-84` — `call: update` → `PUT /api/{resource}/{id}`