# userId 收敛与 getKey() 主键隐患

范围：`packages/sra-laravel/`。基线 `fb1d0de`。

---

## 0. 摘要（含两处与任务描述不符的实测更正）

| 项 | 任务描述 | 实测 |
|---|---|---|
| `userId()` 私有方法处数 | 8 | **6 处私有方法 + 1 处内联 = 7 个调用点** |
| 三变体归属 | A:5 / B:1 / C:1 | **A:2 / B:1 / C:3**（按方法体实测） |
| `getKey()` 是否隐患 | 待核实 | **是，且比描述更广：4 处，其中 1 处是 `value()` 而非 `getKey()`** |

**为什么是 6+1 而不是 8**：`FieldScopeGrantSource::resolveUserValue()`（`:114`）把同一段逻辑**内联**在方法体里，没有命名为 `userId`。只 grep `function userId` 会漏掉它——这正是"规则被记录了但无用例走过它"的形态：上一轮的报告按方法计数，漏掉了内联的那一处。

**为什么 `getKey()` 隐患范围更大**：除任务列出的 3 处外，`ArrayGrantSource::resourceKey()`（`:116`）用 `SubjectAttribute::value($resource, 'id')` 读资源侧 id。`value()` 走 `getAttribute()`，**施加同一个 cast**，所以它错得和 `getKey()` 一样。已一并修复。

---

## 1. 三变体的行为对照表（八类主体 × 变体，改前 vs 改后）

八类主体 = `string` / `int` / `float` / `bool` / `null` / Eloquent Model / `stdClass` / `GenericUser`，
外加 4 个 Eloquent 键形态（因 `getKey()` 只在这些形态上分叉）。

### 1.1 收敛**本身**是否改变行为

⚠️ **结论：收敛本身零行为变化。** 三变体在全部八类主体上**实测完全一致**（下表 A/B/C 三列相同），
所以"必须停下报告"的条件**未触发**。

| 主体 | 变体 A `is_string` | 变体 B `is_string\|\|is_int` | 变体 C 无前置 | 收敛后（仅合并） | 是否等价 |
|---|---|---|---|---|---|
| `string` `'u_li'` | `'u_li'` | `'u_li'` | `'u_li'` | `'u_li'` | ✅ |
| `int` `123` | `'123'` | `'123'` | `'123'` | `'123'` | ✅ |
| `float` `1.5` | `'1.5'` | `'1.5'` | `'1.5'` | `'1.5'` | ✅ |
| `bool` `true` | `'1'` | `'1'` | `'1'` | `'1'` | ✅ |
| `null` | `''` | `''` | `''` | `''` | ✅ |
| Eloquent（int 键 int 值） | `'7'` | `'7'` | `'7'` | `'7'` | ✅ |
| `stdClass` | `'so-1'` | `'so-1'` | `'so-1'` | `'so-1'` | ✅ |
| `GenericUser` | `'gu-1'` | `'gu-1'` | `'gu-1'` | `'gu-1'` | ✅ |

**任务要求实测的 `bool` / `float` / `null`**：
- `(string) true` → `'1'`，`(string) false` → `''`，`(string) null` → `''`
- 三变体都走同一分支，**无差异**。`false`/`null` 落到 `''` 恰好是 fail-closed 方向。

**变体归属实测**（按方法体，非按报告）：

| 变体 | 文件 |
|---|---|
| A（`is_string`） | `ArrayGrantSource` |
| B（`is_string`+`is_int`） | `DataRoleStakeholderResolver` |
| C（无前置） | `StakeholderGrantSource` · `PropagationGrantSource` · `DataRoleGrantSource` · `TableStakeholderResolver` |

### 1.2 `getKey()` 修复**确实**改变两类主体（这是修复，不是收敛）

| 主体 | 改前 | 改后 | 性质 |
|---|---|---|---|
| Eloquent，字符串主键，`keyType='int'`（默认） | `'0'` | `'u_zhang'` | **修 bug**：消除串号 |
| Eloquent，主键为 `''` | `'0'` | `''` | **修 bug**：`''` 是主体真实持有的值，不该变成 `'0'` |
| Eloquent，`keyType='string'` 已声明 | `'u_zhang'` | `'u_zhang'` | 不变 |
| Eloquent，整数主键 | `'7'` | `'7'` | 不变 |
| 非 Model，只有 `getKey()` 无 `id` 属性 | `'legacy-9'` | `'legacy-9'` | 不变（见 §3 曾经的回归） |

---

## 2. 收敛后的实现与调用点清单

### 2.1 唯一实现

`SubjectAttribute::userId()`（`src/Support/SubjectAttribute.php:131`）

```php
public static function userId(mixed $user): string
{
    if (! is_object($user)) {
        return (string) $user;          // null → ''，false → ''（fail-closed）
    }
    return self::entityId($user) ?? ''; // null 绝不离开这个函数
}
```

**返回 `string` 而非 `?string` 是安全属性，不是风格选择**，理由在 §5。

### 2.2 7 个调用点（6 处私有方法已删除）

| 文件 | 行 | 调用 |
|---|---|---|
| `GrantSources/StakeholderGrantSource.php` | 156 | `SubjectAttribute::userId($user)` |
| `GrantSources/ArrayGrantSource.php` | 104 | 同上 |
| `GrantSources/PropagationGrantSource.php` | 172, 261 | 同上（**2 处**） |
| `GrantSources/DataRoleGrantSource.php` | 123 | 同上 |
| `GrantSources/FieldScopeGrantSource.php` | 121 | 同上（内联点，改为委托） |
| `Stakeholders/TableStakeholderResolver.php` | 41 | 同上 |
| `Stakeholders/DataRoleStakeholderResolver.php` | 52 | 同上 |

**8 个调用表达式，7 个文件，1 个实现，0 份副本。**
`FieldScopeGrantSource` 保留 `resolveUserValue` 这个**名字**——它先走宿主 `$userValue` 闭包，那是另一个问题；
但其 id 读取已委托，不再自建。有测试钉住（`field_scope_delegates_instead_of_re_deriving_the_id`）。

---

## 3. `getKey()` 隐患的实测结论与修法

### 3.1 实测：`int(0)` 确认，且比描述更糟

模型主键存字符串但未声明 `keyType='string'`（Eloquent 默认 `'int'`）：

```
raw attribute            'u_zhang'
getKey()                 0            ← 缺陷
getAttribute('id')       0            ← 同一个 cast
SubjectAttribute::value() '0'          ← 所以 value() 不是出路
(string) getKey()        '0'
```

**串号实测**：两个不同主体 `'u_zhang'` 与 `'u_li'`，`getKey()` 均为 `0`，`identical? => true`。
经真实 DB hydrate 后（走 casts）仍然碰撞：`$fetched->getKey() === $other->getKey() => true`。
SQL 层实测：`where(entity_id, (string)getKey())` 命中 **0 行**；用原始 attribute 命中 `['u_zhang']`。

**⚠️ 对任务描述的修正**：`getKey()` 造成的不是"授权串号"这一种后果，而是**两种**：
- 主体/资源侧 → 键全变 `"0"` ⇒ 不同主体被判同一个 ⇒ 授权键碰撞
- 查询侧 → `where(entity_id, '0')` 命中 0 行 ⇒ 静默全拒绝

方向相反，但同一个根因。测试两个方向都钉住了。

### 3.2 修法：候选 2 无效，选"读原始 attribute"

| 候选 | 实测 | 判定 |
|---|---|---|
| 1. 读 `getAttributes()[getKeyName()]` | `'u_zhang'` | ✅ **采纳** |
| 2. 改用 `SubjectAttribute::value($model, getKeyName())` | `'0'` | ❌ **无效**：`value()` 走 `getAttribute()`，同一个 cast |
| 3. 读 `getKey()` | `0` | ❌ 原缺陷 |

新增 `SubjectAttribute::entityId()`（`:168`），4 处调用点接入：

| 调用点 | 原来 | 现在 |
|---|---|---|
| `TableStakeholderResolver::entityKey` | `property_exists` + `getKey()` | `entityId($resource) ?? ''` |
| `OrgEdgeMatrixGrantSource::entityId` | `property_exists` + `getKey()` | `entityId($resource)` |
| `ControlledByParent::parentLabel` | `property_exists` + `getKey()` | `entityId($parent) ?? ''` |
| `ArrayGrantSource::resourceKey` | `value($resource,'id')` | `entityId($resource)` |

### 3.3 一次被实测抓住的回归（记录在此）

首版 `entityId()` 对非 Model 只读 `id` 属性，导致"只有 `getKey()`、无 `id` 属性"的对象
从 `'legacy-9'` 变成 `''`。**这是我自己引入的行为变化**，由 §1.2 对照表（改前 vs 改后）测出，
已修：非 Model 保留 `id` → `getKey()` 的优先顺序回退。修后该行 `same`。

这也是为什么对照表必须**实测**而非推导——推导不会告诉我我漏了一条路径。

---

## 4. 变异验证证据

全部在 `php:8.4` 容器内实跑，**每个变异都走真实 SQL**（`toSql()` + `getBindings()` +
真实表 `pluck()`），不是纯逻辑断言。

| # | 变异 | 结果 |
|---|---|---|
| M0 | 基线 | **OK (147 tests, 339 assertions)** |
| M1 | `userId()` 退回 `(string) $user` | **35 errors + 18 failures** ✅ 杀死 |
| M2 | `entityId()` 退回 `getKey()` | **1 error + 6 failures** ✅ 杀死 |
| M3 | `userId()` 返回 `?string`（null 传到 SQL） | **4 errors + 15 failures** ✅ 杀死 |
| M4 | `entityId()` 改用 `getAttribute()`（"看似合理的错修法"） | **6 failures** ✅ 杀死 |

### 4.1 M1 杀死证据（节选）

```
'7'  →  '{"id":7}'            // Eloquent 主体变成整个 JSON
''   →  '{"name":"no id"}'    // 不可读主体也变成 JSON
```

### 4.2 M2 杀死的是 4 个 `getKey()` 调用点，不只是那个函数

```
1) entityId_reads_the_raw_key_instead_of_the_cast_one
2) table_resolver_separates_two_string_keyed_resources
3) parent_label_shows_the_real_parent_key
4) org_edge_matrix_separates_two_string_keyed_resources
5) array_matrix_keys_each_string_keyed_resource_separately
```

**关键佐证**：M2 下**既有测试全绿**（`tests/Phase0..4 + Facade` = `OK (56 tests, 169 assertions)`）。
⇒ **`getKey()` 缺陷此前完全无测试覆盖**，是本次新测试首次钉住它。

### 4.3 M3 杀死证据 —— `is null` 守卫生效

变异 3 下真实 SQL 文本变成：

```sql
select * from "sra_stakeholders" where "subject_id" is null
```

断言 `assertStringNotContainsString('is null', ...)` 变红，5 个调用点各一条
（`table` / `data_role` / `stakeholder` / `field_scope` / `propagation`），
外加一条既有测试 `IdProbeRemediationTest::field_scope_matches_nothing_when_the_id_is_unreadable` 也变红。

---

## 5. `is null` 守卫的测试（含"泄漏后果"证明）

### 5.1 ⚠️ 一处必须纠正的前提

任务给的例子是 `where('subject_id', null)` 命中 NULL 行。**在 `sra_stakeholders` 上这不可达**——
生产迁移 `2026_07_16_000001` 里 `subject_id` 是 `string`（**NOT NULL**），插 null 会被数据库拒绝。
我第一次写这个测试时正是这样翻车的（`PDOException: NOT NULL constraint failed`）。

**真正可达的面是 `FieldScopeGrantSource`**：它过滤的是**宿主自己表上的列**（`owner_id`），
没有任何东西强制那列 NOT NULL——`owner_id` 可空是常态。

所以守卫测试分两层：
- **SQL 形状层**（5 个调用点）：断言生成的 SQL 不含 `is null`。对 `sra_stakeholders` 是纵深防御。
- **后果层**（`an_unreadable_subject_cannot_collect_a_null_owner_row`）：建一张**宿主表**，
  `owner_id` 可空，**真插一行 `owner_id = null`**，然后证明不可读主体收集不到它。

### 5.2 后果层在 M3 下实测变红（这是判据 1 的自证）

```
Failed asserting that two arrays are identical.
-Array &0 []
+Array &0 [
+    0 => 'unowned',      ← 不可读主体收集到了无主行
+]
```

**并且带正向方向**（判据 3：防止夹具恰好不匹配任何东西而恒真）：
同一个 `where` 换成可读 id `'u_real'` ⇒ 命中 `['owned']`。

---

## 6. 八条判据逐条自证

| # | 判据 | 自证 |
|---|---|---|
| 1 | 「塞垃圾」——**合法但错**的值才证明被比较 | 5.2 用 `owner_id = null`（**合法**）证明真被比较，且 M3 下实测收集到 `'unowned'`。非法值（`{"id":7}` JSON）只证明被读 |
| 2 | 计数断言按名钉住全部 | 本次无计数断言。既有 `assertContains`/`assertSame` 未被放宽（`git diff` 无测试文件删改） |
| 3 | 夹具必须让偷懒实现失败 | 5.2 每条守卫都配**正向断言**（`'u_real'` ⇒ 命中）。§1.2 夹具表先断言 `getKeyType()==='int'` 且 `getKey()===0`，若 Eloquent 改了默认值则夹具失效并变红 |
| 4 | 测试须走真实 SQL | 5 个 `is null` 守卫断言 `toSql()`/`getBindings()`；`getKey()` 4 处走真实 `sra_stakeholders` 查询；5.2 走真实 `host_rows` 表。M1–M4 四个变异在真实 SQL 下全部被杀 |
| 5 | 涉及框架行为必须容器实跑 | 全部变异与基线在 `scc-acceptance-php:8.4`（PHP 8.4.26）内实跑 |
| 6 | 更精确的类型在边界处可能更危险 | 这正是 M3：`?string` 在 SQL 边界变 `IS NULL` ⇒ fail-**open**。已用真实行证明，并保持 `string` 返回 |
| 7 | 断言可能因输入为空而恒真；太弱与恒红都要排除 | **自查出并删除了 1 条恒真断言**：初版 `the_three_variants_were_genuinely_different_code` 断言一个字符串包含自己的片段（`'variant A guards is_string'` contains `'is_string($user)'` 恒真）⇒ 已删除。5.2 补正向断言排除恒真。恒红排除：M1–M4 全红、基线全绿，无中间态 |
| 8 | 规则被记录了但无用例走过它 | **本条正是本次的起点**：`FieldScopeGrantSource` 内联点按方法名 grep 会漏；`getKey()` 缺陷在 M2 下既有 56 个测试全绿 ⇒ 证明此前无用例走过。新增 `no_class_carries_its_own_user_id_copy`（反射式扫 `src/`，任何文件重新出现 `function userId` 即红）与 `field_scope_delegates_instead_of_re_deriving_the_id` 把规则变成可执行断言 |

---

## 7. 硬闸门

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-ui ./cmd/scc` | ✅ |
| `/tmp/scc-ui conformance` | ✅ **50 checks**，exit 0 |
| `go test ./...` | ✅ **0 处失败** |
| 容器内 phpunit（改前基线） | `OK (103 tests, 243 assertions)` |
| 容器内 phpunit（改后） | ✅ **`OK (147 tests, 339 assertions)`**（+44 tests / +96 assertions，**无既有断言被删或放宽**） |
| `php -l` 全部 10 个改动文件 | ✅ 无语法错误 |
| 改动范围 | ✅ 仅 `packages/sra-laravel/`（10 改 1 增），**未卷入** `AGENTS.md` / `docs/patterns/i18n.md` / `AGENTS-01.md` / `spec/03-rfc/` / `internal/conformance/zz_probe_test.go` |

---

## 8. 发现（范围外，未修）

1. **`DataRoleStakeholderResolver::readField()`（`:104`）仍用 `$resource->{$field} ?? null`**。
   对 Eloquent 资源，`??` 会走 `__isset`/`__get`，通常能取到列；但它与 `subjects()` 里的
   `(string) $value` 组合后，`type: 'scalar'` 分支对 `null` 与 `''` 已做区分，**行为正确**，
   故未动。仅记录：它与已收敛的 id 读取是两条不同的路径。

2. **`ArrayGrantSource::resourceKey()` 对非字符串资源仍返回 `(string) $resource`**（`:121`）。
   若传入数组，PHP 8.4 抛 `Array to string conversion` 警告。属既有行为，未改。

3. **`sra_stakeholders` 迁移里没有 `subject_id` 的索引化 null 讨论**——既然列 NOT NULL，
   §5.1 的结论是生产上该表不可能出现 NULL subject 行。这条**收紧**了任务描述里
   "`where('subject_id', null)` 命中 NULL 行" 的适用范围，值得记录。

4. **`EntityKey` 与 `userId` 的 `?string`/`string` 不对称是刻意的**：
   `entityId` 返回 `?string`（4 个调用点各自 `?? ''` 或返回 `?string`），
   `userId` 返回 `string`（7 个调用点无条件使用）。若将来新增 `entityId` 调用点，
   **必须**自己收敛 null——已在 docblock 注明，但**没有测试钉死这一点**（范围外）。

---

## 9. 未完成项

1. **未修**：`getKey()` 隐患的三处任务指定文件已修，但**未审计** `sra-laravel` 之外是否还有
   `getKey()` 授权键读取（`SC` 与 `PARENT` 为只读/冻结，未查）。

2. **未跑**：`composer` 静态分析（`phpstan`/`larastan` 不在 `vendor/bin`，`composer.json`
   无该依赖），故无静态分析证据。

3. **未做**：`entityId` 的 null 收敛缺乏测试钉死（见 §8.4），属新增 API 的已知缺口。

4. **未覆盖的平台**：仅 `php:8.4` / Laravel 11–12。`composer.json` 允许 `illuminate ^11.0|^12.0`，
   未在 Laravel 11 上实跑。
