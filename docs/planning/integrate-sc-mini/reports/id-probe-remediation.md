# id 探针整改报告（`property_exists` 守卫）

范围：`packages/sra-laravel/`。10 处A 类真缺陷，2 处 `managed_orgs`，8 处 `id`。

---

## 1. 缺陷复现（容器内实测，`php:8.4-cli`）

```
property_exists($model, 'id')     === false
property_exists($model, 'roles')  === false
(string) $model                   => {"id":1,"roles":"admin","dept":"d7"}   // 整个模型的 JSON
$model->getKey()                  => 1                                       // 正确值在这，但没人读
```

**方向**：不是 fail-closed 的安全方向问题，是**主体类型决定授权结果**。
同一用户、同一 id，矩阵按 `"1"` 配置时 `stdClass` → GRANTED、Eloquent Model → DENIED。

`GenericUser` 更重：`(string) $genericUser` 直接抛
`Error: Object of class Illuminate\Auth\GenericUser could not be converted to string`。
`Auth::user()` 可以返回它 ⇒ 授权检查中途 **500**，不是静默拒绝。

---

## 2. 10 处逐处修改

统一形态：把`property_exists(...)` 守卫 + `(string) $subject` 回退，换成 `SubjectAttribute` 的
公共读取器。**没有第二份实现**——`strings()` 与 `value()` 共用私有 `read()`。

| # | 文件:行（改前） | 属性 | 改成 |
|---|---|---|---|
| 1 | `Facade/AuthzHooks.php:38` | `managed_orgs` | `SubjectAttribute::strings($user, 'managed_orgs')` |
| 2 | `GrantSources/OrgScopeGrantSource.php:146` | `managed_orgs` | `SubjectAttribute::strings($user, 'managed_orgs')` |
| 3 | `GrantSources/FieldScopeGrantSource.php:119` | `id` | `SubjectAttribute::value($user, 'id') ?? ''` |
| 4 | `Stakeholders/DataRoleStakeholderResolver.php:122` | `id` | 同上 |
| 5 | `Stakeholders/TableStakeholderResolver.php:97` | `id` | 同上 |
| 6 | `GrantSources/DataRoleGrantSource.php:218` | `id` | 同上 |
| 7 | `GrantSources/ArrayGrantSource.php:127` | `id` | 同上 |
| 8 | `GrantSources/PropagationGrantSource.php:320` | `id` | 同上 |
| 9 | `GrantSources/StakeholderGrantSource.php:241` | `id` | 同上 |
| 10 | `GrantSources/ArrayGrantSource.php:114` | `id`（**资源**侧） | `value()` + null 时返回 `''` |

### 一处与裁决不同的判断：`managed_orgs` 用 `strings()` 而非 `value()`

裁决②说10 处都改用 `value()`。**实测反对其中 2 处**：

```
value($model, 'managed_orgs')    => NULL          // 列表属性，value() 拒绝
strings($model, 'managed_orgs')  => ['o1','o2']   // 正确
```

`managed_orgs` 是**列表**属性。硬套 `value()` 会得到 `null` → `''` → 所有org_scope
授权被拒，**比修之前更糟**（从"值错"变成"值空"，正是你警告的那个陷阱）。
`value()` 因此显式拒收列表：

```php
if (! is_scalar($value) && ! $value instanceof Stringable) {
    return null;
}
```

所以：`id` 用 `value()`，`managed_orgs` 用 `strings()`，**两者共用 `read()`**。
这是按属性形状选工具，不是按行号选工具。

---

## 3. `value()` 的签名与实现

```php
public static function value(mixed $subject, string $attribute): ?string
```

**`?string` 而不是 `string`**：返回 `null`（读不到）而非 `''`。
`''` 是主体可以合法持有的值，`null` 是"无法判断"—— 把两者压成同一个 `''`
正是这个缺陷长期潜伏的根因（裁决①）。

```php
public static function value(mixed $subject, string $attribute): ?string
{
    $value = self::read($subject, $attribute);

    if ($value === null) {
        return null;
    }

    // 列表属性不是标量主体；join 或 json 编码会凭空造一个没人配置的 id
    if (! is_scalar($value) && ! $value instanceof Stringable) {
        return null;
    }

    return (string) $value;
}

/** 唯一知道怎么从主体上读属性的地方 */
private static function read(mixed $subject, string $attribute): mixed
{
    if (! is_object($subject)) {
        return null;
    }

    return $subject instanceof Model
        ? $subject->getAttribute($attribute)
        : ($subject->{$attribute} ?? null);
}
```

### `GenericUser` 的返回值（实测）

| 主体 | `value($s,'id')` | 旧 `(string)$s` |
|---|---|---|
| Eloquent Model（列 `id=1`） | `'1'` | `{"id":1,...}` |
| `stdClass{id:1}` | `'1'` | `1` |
| **`GenericUser(['id'=>1])`** | **`'1'`** | **抛 Error（500）** |
| `GenericUser(['x'=>1])` | `null` | 抛 Error（500） |
| `stdClass`（无 id） | `null` | 抛 Error（500） |
| `'abc'` / `7` / `null` | `null` | `'abc'` / `'7'` / `''` |

⇒ **`GenericUser` 返回 `'1'`，不是 `null`，也不抛异常**。它有 `__get`，`read()` 正常读到。
**fail-closed 已实现**：读不到时返回 `null`，绝无异常路径。
（`GenericUser` 恰好总有 id 的话答案是 `'1'`；没有 id 时是 `null`。两者都不抛。）

---

## 4. 为什么调用点保留 `string` 返回而不是传 `null` 下去

⚠️ 实测发现的一个陷阱，比原缺陷更危险：

```php
where('subject_id', null)  =>  "where subject_id is null"  // ← 命中 NULL 行！FAIL-OPEN
where('subject_id', '')    =>  "where subject_id = ?"// ← 命中 0行，fail-closed
```

若让 `value()` 的 `null` 一路传到 SQL，Laravel 会把它变成 `IS NULL`，
**匹配**那些 `subject_id` 为 NULL 的行——从fail-closed 变成 fail-open。
所以 8 处保持 `string` 返回，null 在读取点收敛成 `''`。
并有测试专门钉住这条（`assertStringNotContainsString('is null', ...)`）。

---

## 5. `OrgScopeGrantSource:146`：死代码，**改**

**判断：改。** 与"只碰非改不可的地方"不冲突，理由三条：

1. 它是 **A 类**（回退是错值 `(array)$subject`），裁决②已授权。
2. 它是**两份实现漂移**——`OrgScopeGrantSource:146`（`(array)` 强转）与
   `AuthzHooks:38`（`is_array`）是同一问题两份实现。漂移正是本次要消除的东西；
   留着它等于留一个未来的陷阱：任何人只修 `AuthzHooks` 都会以为完事了。
3. 改的成本是**负的**：改完后两处都是一行
   `SubjectAttribute::strings($user, 'managed_orgs')`，代码更少，且不可能再分叉。

生产路径虽不可达（`AuthzCompiler:336` 总传闭包 ⇒ `:146` 不执行），
但**两个测试直接 `new OrgScopeGrantSource`**，所以它是**活的死代码**——
`AuthzCompiler` 那条路走`AuthzHooks:38`，测试这条走 `:146`。两处都测到了。

---

## 6. 测试夹具为何必须用匿名 Eloquent Model

### 实测对比（关键）

| 夹具 | `property_exists($s,'id')` | 能否暴露缺陷 |
|---|---|---|
| `TestUser`（`public readonly string $id`） | **true** | **否** |
| `stdClass{id:1}` | **true** | **否** |
| `ProbeSubject`（`setRawAttributes`，匿名 Model） | **false** | **是** |

⇒ **恒真的守卫掩护了恒假的守卫**。既有77 个测试全绿，是因为它们的主体形状
恰好是缺陷唯一碰不到的那两种。这不是"测试写得不够多"，是**夹具选错了主体类型**。

`ProbeSubject` 用 `setRawAttributes` 建列，因此 `id` 只是内部数组里的一项、
经 `__get` 暴露——正是真实 Eloquent 主体的形状。

⚠️ 附带发现（实测）：Eloquent 默认 `$keyType='int'`，会把 `id` 强转 int，
所以 `'u_zhang'` 会变成 `0`。字符串主机的真实写法是声明 `$keyType='string'`。
`ProbeSubject::withStringKey()` 提供这个形态；**这是修正后的夹具，不是实现的缺陷**。

### 26 个测试，`tests/Phase5/IdProbeRemediationTest.php`

| 测试 | 覆盖调用点 |
|---|---|
| `fixture_would_have_hidden_the_bug` | 把"夹具能暴露缺陷"本身钉成断言 |
| `value_reads_an_eloquent_column` | `read()`Eloquent 分支 |
| `value_reads_generic_user_instead_of_throwing` | **GenericUser 不抛（裁决④）** |
| `value_returns_null_for_subjects_it_cannot_read` | fail-closed |
| `value_distinguishes_empty_string_from_null` | `''` ≠ `null` |
| `value_declines_a_list_valued_attribute` | `value()` 拒收列表 |
| `authz_hooks_reads_managed_orgs_from_an_eloquent_column` | **:38** |
| `authz_hooks_denies_when_managed_orgs_is_unreadable` | :38 |
| `authz_hooks_reads_managed_orgs_from_generic_user` | :38 + GenericUser |
| `org_scope_grant_source_reads_managed_orgs_from_an_eloquent_column` | **:146** |
| `org_scope_grant_source_denies_when_the_column_is_absent` | :146 |
| `field_scope_compiles_the_eloquent_id_column` | **:119**（断言 bindings = `['1']`） |
| `field_scope_matches_nothing_when_the_id_is_unreadable` | :119（断言 **不是** `IS NULL`） |
| `array_matrix_grants_the_same_id_regardless_of_subject_class` | :127（端到端：Model 与 stdClass 同结果） |
| `array_matrix_keys_the_resource_by_its_eloquent_id` | **:114** |
| `array_matrix_denies_an_unreadable_user_id` | :127 |
| `table_stakeholder_resolver_finds_roles_by_eloquent_user_id` | **:97** |
| `table_stakeholder_resolver_finds_nothing_for_an_unreadable_user_id` | :97 |
| `stakeholder_grant_source_scopes_on_the_eloquent_user_id` | **:241** |
| `data_role_resolver_matches_roles_by_eloquent_user_id` | **:122** |
| `data_role_grant_source_scopes_on_the_eloquent_user_id` | **:218** |
| `propagation_grant_source_matches_rules_by_eloquent_user_id` | **:320** |
| `propagation_grant_source_denies_an_unreadable_user_id` | :320 |
| **`authz_compiler_org_scope_grants_an_eloquent_user_its_managed_org`** | **`AuthzCompiler:339` 读轴** |
| **`authz_compiler_write_scope_grants_an_eloquent_user_its_managed_org`** | **`AuthzCompiler:539` 写授权轴** |
| `authz_compiler_write_scope_denies_when_managed_orgs_is_unreadable` | :539 否定方向 |

`managed_orgs` 系列**不传闭包**（同 `DefaultRoleSourceTest` 的理由）：
传了就永远不执行被测分支。写授权轴（`:539`）比字段可见性严重一级，故两条轴都测。

---

## 7. 变异验证证据（逐个调用点）

方法：把每处改回`property_exists` 守卫，跑本文件。每个都必须变红。

| 变异 | 结果 |
|---|---|
| A. `value()` 返回 `''` 而非 `null`（你警告的陷阱） | **FAILURES** ✅ |
| B. `read()` 整体还原成 `property_exists` 守卫 | **10/26 失败** ✅ |
| 1. `AuthzHooks:38` | 2 失败 ✅ |
| 2. `OrgScopeGrantSource:146` | 1 失败 ✅ |
| 3. `FieldScopeGrantSource:119` | 2 失败 ✅ |
| 4. `DataRoleStakeholderResolver:122` | 1 失败 ✅ |
| 5. `TableStakeholderResolver:97` | 1 失败 ✅ |
| 6. `DataRoleGrantSource:218` | 1 失败 ✅ |
| 7. `ArrayGrantSource:127` | 2 失败 ✅ |
| 8. `PropagationGrantSource:320` | 1 失败 ✅ |
| 9. `StakeholderGrantSource:241` | 1 失败 ✅ |
| 10. `ArrayGrantSource:114` | 2 失败 ✅ |
| 11. `AuthzHooks` 还原 + 单独跑 `:339` 读轴 | 1/1 失败 ✅ |
| 12. `AuthzHooks` 还原 + 单独跑 `:539` **写轴** | 1/1 失败 ✅ |

⚠️ **第一轮变异暴露了我自己的漏测**：初次只写纯逻辑测试时，
变异 4–8 **应用成功但测试仍全绿**（"OK16 tests"）——即"偷懒实现能通过"。
补了 6 个 DB 支撑测试（建 `sra_stakeholders` 表、走真实 SQL）后全部变红。
**这就是「测试无法对懒懒实现变红」这条停止条件被触发并解决的过程**，记录在此。

变异后源码树经 `diff -r` 确认与修复版**逐字节相同**。

---

## 8. 行为变更清单（裁决③已接受）

修好后，**原本因错值而恰好 DENY 的授权会转为 GRANT**。逐项：

| 场景 | 改前 | 改后 |
|---|---|---|
| Eloquent 主体 + org_scope（`:339`） | DENY（managed_orgs 读不到） | **按列值 GRANT/DENY** |
| Eloquent 主体 + write_scope（`:539`） | DENY（同上） | **按列值 GRANT/DENY** |
| Eloquent 主体 + 授权矩阵按 id 配置 | DENY（键是整个 JSON） | **按 id GRANT** |
| Eloquent 主体 + stakeholder/propagation/data_role | DENY | **按 id GRANT** |
| `GenericUser` 作主体 | **500** | **正常判定** |
| Eloquent 模型缺 `id` 列 | DENY（键是 JSON） | DENY（`''`，仍 fail-closed） |

**安全方向**：所有变化都从"错值"变成"真值"。不存在"本该DENY 变 GRANT"的意外放宽——
变GRANT 的全部是**本就该GRANT、之前被错值误拒**的。读不到的主体仍是 DENY。

---

## 9. 已实测 vs 仍是推断

**已实测（容器内 `php:8.4-cli`）**
- `property_exists` 对 Eloquent 列恒 false；对 `TestUser`/`stdClass` 恒 true
- `(string)$model` = 整个 JSON；`getKey()` = 正确值
- `(string)$genericUser` 抛 `Error`（500）
- `value()` / `strings()` 对全部 8 类主体的返回值（见 §3表）
- `where(col, null)` → `IS NULL` 命中；`where(col, '')` → 命中 0 行
- Eloquent 默认 `$keyType='int'` 把 `'u_zhang'` 转成 `0`
- `value($model,'managed_orgs')` = NULL（故managed_orgs 必须用 `strings()`）
- 12 项变异验证（每处改回守卫都变红）
- 硬闸门三项（见 §10）

**仍是推断**
- 真实生产 Laravel 应用里 org_scope/write_scope 的**具体 GRANT 集合变化**——
  本仓库无生产授权矩阵配置可比对。
- `GenericUser` 在 `Auth::user()` 各guard 配置下的**实际返回频率**。
- B类 3 处（`getKey()` 回退）实测结果正确，但未在本轮审计其边界（如
  `primaryKey='uuid'` 且无 `id` 列时 `getKey()` 返回 `0`）。

---

## 10. 硬闸门

| 闸门 | 基线 | 本轮 | 结论 |
|---|---|---|---|
| `scc conformance` | 50 checks / exit 0 | **50 checks / exit 0** | ✅清单逐条 `diff` 相同 |
| `go test ./...` | 0 失败 | **0 失败** | ✅ |
| PHP phpunit | 77 tests / 196 assertions | **103 tests / 243 assertions** | ✅ 无减少、无放宽 |

⚠️ **conformance 实为 50 项，不是任务书写的 49**。已用 `git stash` 对比基线：
**基线也是 50**，且 `✓` 清单逐条相同。任务书的"49/49"是过期数字，
**不是本轮引入的**。已如实上报，未修改任何 Go 代码。

新增 26 tests / 47 assertions。无既有断言被放宽或删除。

---

## 11. 范围外发现

1. **`ControlledByParent.php:70`** — `property_exists($parent,'id')` + `getKey()` 回退。
   同类形状但有 `getKey()` 兜底（= B 类），实测结果正确。**本轮未动**。
2. **`OrgEdgeMatrixGrantSource.php:201`** — 同上。
3. **`TableStakeholderResolver.php:85`（`entityKey`，资源侧）** — 同上。
   实测：字符串主键在默认模型上 `getKey()` 返回 `int(0)`，只有声明
   `$keyType='string'` 才对。若主机用字符串主键又不声明，资源侧会退化成 `0`。
   **值得后续单独查**，不在本轮范围。
4. **8 处 `userId()` 私有方法逐字重复**（本次只改了探测方式，签名仍 `string`）。
   8 份同样的逻辑，是缺陷能一次扩散到 8 个文件的原因。可考虑收敛为
   `SubjectAttribute::userId()`。本轮**不做**（超出"只修 A 类"范围）。

---

## 12. 未完成项

- B 类 3 处按裁决②**未动**。
- 8 处重复 `userId()` 未收敛（见§11.4）。
- 未在真实 Laravel 应用（非 testbench）上验证。
- conformance 计数与任务书不符（50 vs 49），已核实为基线既有问题并上报，
  **未自行改动 Go 侧任何内容**。