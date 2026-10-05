# S1-F3 — SRA 默认角色来源的静默失败

**范围**：`packages/sra-laravel/`（仅此目录）
**分支**：`integrate/sc-mini`
**结论**：缺陷**已复现**（实测），**已修复**，默认分支**已被测试覆盖**（变异验证 7 条确定性失败）。

---

## 1. 缺陷复现（修复前实测输出）

容器 `scc-acceptance-php:8.4`（PHP 8.4.26），最小脚本：构造角色在 `$attributes` 里的 Eloquent 模型，调 `visibleFields`。

```
== subject state ==
getAttributes(): {"id":1,"roles":["finance"]}
property_exists($subject, roles): false
$subject->roles (Eloquent __get): array ( 0 => 'finance', )
getAttribute('roles'): array ( 0 => 'finance', )

== visibleFields, DEFAULT branch (no userRoles closure) ==
visible: ["id","name"]
REPRODUCED: a finance subject sees NEITHER readable_by field.

== scope: does $fillable / $casts rescue it? ==
property_exists(filled, roles): false
$filled->roles: ["finance"]
visible: ["id","name"]

== visibleFields, injected closure (what existing tests/acceptance do) ==
visible: ["id","name","ssn","cost_price"]

== same roles, but a declared public property ==
visible: ["id","name","ssn","cost_price"]
```

### 1.1 根因比报告的判断更宽

不是「`roles` 未作为可访问属性暴露」，而是**探针问错了问题**：

```php
property_exists($user, 'roles')   // 问「roles 是不是一个已声明的 PHP 属性」
```

Eloquent 把列存在内部数组里、通过 `__get` 供给，因此 `property_exists` 对**任何**列都为 false。
⇒ **即使把 `roles` 写进 `$fillable` + `$casts` 也仍然 false**（上表第二段实测）。
⇒ 只要主体是 Eloquent 模型，**默认分支永远返回 `[]`**，与是否可访问无关。

`$user->roles` 本身可用（`__get` 正常），是**守卫**把它挡掉了。

### 1.2 同一探针在 3 处（修复覆盖面）

| 位置 | 后果 |
|---|---|
| `SraAuthorizer.php:264` `resolveRoles` | 字段轴：所有 `readable_by` 字段对所有人不可见（本单 F3） |
| `RoleGrantSource.php:147` `resolveRoles` | L1 记录轴：`check()` 对所有主体返回 false（**同域，未在 S1-P2 报告中出现**） |
| `AuthzHooks.php:53` `userRoles` | 声明式门面：`AuthzCompiler` 恒注入该闭包，故**所有走 `AuthzCompiler` 的宿主都经此路径** |

⚠️ 关键：`AuthzCompiler.php:179` **恒**注入 `userRoles` 闭包，闭包又委派给 `AuthzHooks::userRoles`。
所以 `SraAuthorizer` 自己的默认分支**只有直接 `new SraAuthorizer` 时可达**；
而 `AuthzCompiler` 的实际落点是 `AuthzHooks:53` —— **同一个错误探针**。
⇒ 只修 `SraAuthorizer` 会漏掉声明式入口。

---

## 2. 修法选择与被排除的选项

**选择：单一共享读取点（正解探针）**，落在 `src/Support/SubjectAttribute.php`，
三处调用点全部改为委派。

```php
$value = $subject instanceof Model
    ? $subject->getAttribute($attribute)     // Eloquent：列 / cast / accessor
    : ($subject->{$attribute} ?? null);      // 其它对象：属性
```

并归一化为 `list<string>`：支持 `array`、标量字符串（单角色 varchar）、`Traversable`；
非标量元素丢弃（relation of models 不会 fatal，且丢弃=拒绝，安全方向）。

| 候选 | 决定 | 理由 |
|---|---|---|
| **A. 只改读 attribute** | ❌ 部分采纳 | 单读 `getAttributes()['roles']` 会**破坏**现有的 declared-property 主体（`TestUser` 等 13 处测试在用）。必须「Eloquent 走 attribute，非 Eloquent 走属性」——即 A 的正确形式 |
| **B. 保持读属性 + fallback** | ✅ **采纳** | 这就是修法本体。关键在于 fallback 必须是**肯定式查找**（`getAttribute`）而非 `property_exists` 否定式守卫。差别看似小，实则是「读角色」与「属性是否已声明」两个不同问题 |
| **C. 默认改为抛错** | ❌ 排除 | 见下 |
| **D. DRY 化** | ✅ **采纳** | 3 处同探针，代码注释还明写两轴「不能对主体有分歧」。两份实现必然漂移，且漂移只在特定 host 暴露。故抽 `SubjectAttribute` 单一来源 |

### 2.1 为何排除 C（认真评估后否决）

C 的直觉是对的：无声的 fail-closed 是最坏组合。但**在此处抛错是错的**，三条理由：

1. **会砸掉 HTTP 验收本身**。`scripts/field-authz-acceptance.sh:293` 的第三个主体
   `viewer@example.test` 是**认证成功但无任何角色**——这是完全合法的业务状态。
   抛错会把「已认证、无授权」变成 500，把授权问题伪装成可用性故障。
2. **把配置错误搬到了最热的路径**。`visibleFields` 由 `toArray()` 调用，每个响应都跑。
   编译期/装配期报错只影响启动；响应期抛错影响**每一次请求**，且 500 的现场离原因极远。
3. **它掩盖而非暴露真因**。宿主若真的漏配角色来源，症状应是「装配期明确报缺 `AuthzHooks::userRoles`」，
   而不是运行期一个字段不显示。C 让人去查响应，而原因在接线。

**fail-closed 本身保留**：`null` / 非对象 / 空角色 → 一律 `[]` → 受限字段对所有人不可见，
并有专门测试锁住（`an_unidentifiable_subject_still_sees_no_restricted_field`）。
**把「响」变响的是装配期（S1-P3 域），不是响应期。** 建议在 S1-P3 的编译器侧加
「声明了 `readable_by` 但未配置 `userRoles` 钩子 ⇒ warning/拒绝」，与本单互补。

---

## 3. 「默认分支」是否真被测试覆盖 —— 是，含 P2 脚本注入闭包的核实

### 3.1 P2 的验收确实注入了闭包（**证据**）

`scripts/field-authz-acceptance.sh:82-93`：

```php
$this->app->singleton(Authorizer::class, function () {
    return new SraAuthorizer(
        userRoles: function (mixed $user): array {      // ← 注入闭包
            $role = $user->getAttribute('role');
            return $role === null || $role === '' ? [] : [(string) $role];
        },
    );
});
```

`VisibleFieldsTest.php:41` 同样：`new SraAuthorizer(userRoles: fn (...) => ...)`。

⇒ **你的判断成立**：P2 的 HTTP 验收**从未进入默认分支**。
验收通过恰恰是因为它注入了正确的读取方式；真实 host 若不注入，就会命中坏探针。
这就是缺陷的藏身处。

### 3.2 新增测试：`tests/Phase5/DefaultRoleSourceTest.php`（11 例）

**全文件无任何 `userRoles:` 参数**——这是刻意的：注入闭包会让下面每条都在不执行目标分支的情况下通过。

| 测试 | 覆盖 |
|---|---|
| `roles_held_in_an_eloquent_attribute_are_honoured` | F3 本体 |
| `an_undeclared_eloquent_attribute_is_still_read` | 无 `$fillable`/`$casts`（生成 app 的真实形状） |
| `roles_held_as_a_cast_json_column_are_honoured` | JSON 列 |
| `a_single_role_stored_as_a_scalar_is_honoured` | 标量 varchar（P2 验收的主体形状） |
| `an_unidentifiable_subject_still_sees_no_restricted_field` | fail-closed 保留（`null`/标量/`stdClass`） |
| `a_subject_with_an_empty_role_attribute_sees_no_restricted_field` | 「无角色」≠「读不到」 |
| `roles_held_in_a_declared_property_are_still_honoured` | 不破坏既有 13 处测试依赖的形状 |
| **`the_field_axis_and_the_l1_record_axis_agree_about_the_subject`** | **两轴一致**（否则会在某 host 才漂移） |
| **`the_facade_hook_agrees_with_the_authorizer_about_the_subject`** | **`AuthzHooks` 路径**（编译器实际落点） |
| `a_configured_hook_overrides_the_default_source` | 宿主显式答案优先（不覆盖既有接线） |
| `non_string_role_values_are_normalised_to_strings` | 整型角色码不会让 `array_flip` 比较落空 |

### 3.3 变异验证（**撤掉修复 → 必须红**）

把 `SubjectAttribute::strings` 的探针改回原样 `property_exists($subject, $attribute)`，
一次即同时回退 3 个调用点（它们都委派给它）：

```
FAILURES!
Tests: 77, Assertions: 194, Failures: 7.
```

**7 条确定性失败**，含 L1 记录轴（`L1 must see the role held in the attribute`）与
`AuthzHooks`（`['finance']` vs `[]`）——证明 3 个调用点**均**被覆盖，非概率红。
恢复修复后：`OK (77 tests, 196 assertions)`。

---

## 4. 既有 host 行为的影响面

**核实结论：无既有测试依赖旧的坏默认行为。**

- 修复前 66 例**全部通过**，且 `Phase5/VisibleFieldsTest.php:41` 恒注入闭包
  ⇒ 旧默认分支在修复前**零覆盖**，没有任何断言依赖它。
- 唯一走 `RoleGrantSource` 默认分支的测试 `Phase0/SubjectLookupTest.php:22`
  用 `TestContract::class` 作 target，其 `subjectCategories`/`subjects` 路径
  不经 `resolveRoles` ⇒ 行为不变（实测该文件仍绿）。
- 行为**变化方向**：Eloquent 主体从「无任何角色」变为「有真实角色」。
  - 记录轴：从**全部拒绝**变为按矩阵放行 —— **修复了过度拒绝**。
  - 字段轴：从**全部隐藏**变为按 `readable_by` 放行 —— **修复了过度隐藏**。
  - 两者都是**从 fail-closed 向正确**；不存在「放宽既有断言」。

**迁移路径**：不需要。旧行为是缺陷本身（把有角色主体当无角色），
任何依赖它的 host 观察到的都是「字段不显示 / 记录不可见」。

---

## 5. F4 核实结论（**只核实，未修**）

**成立，且比 S1-P2 报告描述的更广——是三处耦合的不对称。**

`diff templates/laravel/skeleton/composer.json templates/laravel-cap/skeleton/composer.json`：
两个 skeleton 的 `composer.json` **仅差两处**：关键词数组排版 + `laravel/sanctum: ^4.0`
（`laravel-cap/skeleton/composer.json:16`）。

| 项 | `laravel` | `laravel-cap` |
|---|---|---|
| `laravel/sanctum` | ❌ 无 | ✅ `^4.0`（`:16`） |
| `User` 模型 `HasApiTokens` | ❌ `use HasFactory, Notifiable;`（`:13`） | ✅ `use HasApiTokens, HasFactory, Notifiable;`（`:14`） |
| `personal_access_tokens` 迁移 | ❌ 无 | ✅ `0001_01_01_000003_create_personal_access_tokens_table.php` |

⇒ 三个缺口互相咬合：没有包 → 无 `HasApiTokens` 可用 → 无 token 表。
`laravel` target 生成的 API **只有 session 认证**（`field-authz-acceptance.sh:109-121`
不得不自己补 Sanctum + guard + 迁移 + `HasApiTokens`，共 4 处临时补丁）。
⇒ **两 target 的认证能力不对等，确认为事实**。

**未修**（属 S1-P3 的 `templates/` 范围）。附带影响：S1-P2 的 HTTP 验收虽然对两个 target 都跑了，
但对 `laravel` 的结论建立在**脚本自己打的补丁**之上，不是 skeleton 自带的能力。

---

## 6. 已实测 vs 仍是推断

### 已实测（本机执行，有输出）
- 复现：Eloquent 属性角色在默认分支下不可见（§1 完整输出）
- `$fillable` + `$casts` **不能**挽救（§1 第二段）
- 修复后同一脚本：默认分支 `["id","name","ssn","cost_price"]`
- 变异：还原探针 ⇒ 7 条失败；恢复 ⇒ 77/77
- P2 脚本注入闭包（`:82-93`）、`VisibleFieldsTest.php:41` 恒注入
- 三处同探针（`SraAuthorizer:264` / `RoleGrantSource:147` / `AuthzHooks:53`）
- `AuthzCompiler:179` 恒注入闭包 ⇒ 声明式落点是 `AuthzHooks`
- F4 三处不对称（composer / User / migrations，均已 diff）
- 硬闸门（§7）

### 仍是推断（未在本机跑）
- **未跑 `scripts/field-authz-acceptance.sh` 端到端**（需完整编译 + 建库 + `artisan serve`，
  沙箱内未执行）。故「修复后真实 HTTP 请求下 sales 仍看不到 ssn、finance 能看到」
  是**推断**：由 `visibleFields` 单测 + 闭包路径未改动推得。该脚本注入闭包，
  而闭包路径本次**未改动**，故其行为**按构造不变**。
- 修复后 `laravel` / `laravel-cap` 两 target 的完整编译产物 diff。
- 宿主若用 `AuthzHooks` 但把角色放在**别的列名**（非 `roles`）仍需注入闭包——
  本次未改变这一契约（默认仍只找 `roles`）。

---

## 7. 硬闸门

| 闸门 | 基线 | 修复后 | 结果 |
|---|---|---|---|
| `go build -o /tmp/scc-f3 ./cmd/scc` | — | `build=OK` | ✅ |
| `/tmp/scc-f3 conformance` | 49/49, exit 0 | **49 通过 / 0 失败, exit 0** | ✅ 无新增失败 |
| `go test ./...` | 0 失败 | **exit 0，FAIL 计数 0** | ✅ 无新增失败 |
| PHP `phpunit`（容器 `scc-acceptance-php:8.4`，PHP 8.4.26 / PHPUnit 11.5.57） | 66 tests / 180 assertions | **77 tests / 196 assertions, OK** | ✅ +11 例，无放宽 |

未触碰 `internal/`、`templates/`、`conformance/`、`schemas/`。
`git status` 中另有 `AGENTS.md`、`docs/patterns/i18n.md`、`AGENTS-01.md`、
`RESOURCES-field-probe.md`、`S3-0-search-crud-merge-analysis.md` —— **均非本次改动**
（前两者为 S1-P3 并行改动，未纳入本次提交）。

---

## 8. 发现（范围外，未修）

1. **`RoleGrantSource:147` 是同域同缺陷**（L1 记录轴）。本次一并修了——否则
   `SraAuthorizer` 的注释「两轴不能对主体有分歧」就是假的。但它**独立于 S1-P2 报告**，
   值得记一笔：F3 的记录轴版本此前无人报告。
2. **`property_exists` 探针在 `src/` 内仍余 16 处**（修复前 17 处：本次把 3 处同探针
   收敛为 1 处正确读取）。多数探 `id`
   （`ArrayGrantSource`、`PropagationGrantSource` 等），另有
   `AuthzHooks:37` / `OrgScopeGrantSource:146` 探 `managed_orgs` —— **同一种缺陷**。
   ⚠️ **未修**（超出 F3）。若组织 ID 存在 Eloquent 属性里，L2 组织轴会有同样的静默失效。
   建议下一单专收。
3. **`AuthzCompiler` 恒注入闭包**使 `SraAuthorizer` 默认分支几乎不可达。
   这本身是可议的接口设计（注入点使 fallback 近乎死代码），但改动它会触及装配面，
   **超出本单**。
4. **装配期缺告警**（见 §2.1）：声明了 `readable_by` 却未配 `userRoles` 钩子时，
   编译器应发 warning。属 S1-P3 域。

---

## 9. 未完成项

- 未跑端到端 HTTP 验收（§6 已说明理由与构造性论证）。
- 未做两 target 编译产物 diff。
- `managed_orgs` 探针（发现 2）未修。
- 装配期告警（发现 4）未做，建议并入 S1-P3。

## 10. 改动文件清单

```
packages/sra-laravel/src/Support/SubjectAttribute.php      (新增) 单一角色读取来源
packages/sra-laravel/src/SraAuthorizer.php                 (改)   resolveRoles 委派
packages/sra-laravel/src/GrantSources/RoleGrantSource.php   (改)   resolveRoles 委派
packages/sra-laravel/src/Facade/AuthzHooks.php             (改)   userRoles 委派
packages/sra-laravel/tests/Phase5/DefaultRoleSourceTest.php (新增) 默认分支 11 例
```
