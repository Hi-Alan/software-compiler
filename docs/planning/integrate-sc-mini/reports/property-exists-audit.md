# property_exists 探针审计 —— 停下报告

**结论先行：任务书里的一个前提被实测推翻了。**
`property_exists($model, 'id')` 对 Eloquent 模型**返回 false**。
⇒ **`id` 类探针与 `roles`/`managed_orgs` 是同一个缺陷，不是「不是缺陷」。**
⇒命中任务书的第一条停止条件（「`id` 类探针实测为假阴性……停下报告」）。
⇒ **本轮没有修改任何源码**（`git status packages/sra-laravel/` 为空）。

---

## 0. 为什么停下而不是直接修

任务书把 14 处探针分成「10 处 `id` 大概率安全 / 4 处是真缺陷」，
并明确警告「盲目把 14 处全换成 `SubjectAttribute` 会误伤那 10 处 `id` 探针」。

**实测把这个前提反过来��** 那 10 处 `id` 探针才是缺陷所在，而且是**更糟**的形态：

| | `roles` / `managed_orgs`（F3 已修） | `id`（本轮实测） |
|---|---|---|
| 探针返回值 | false | **false（同样恒假）** |
| 回退分支 | 返回 `[]` | 返回 `(string) $subject` |
| 回退得到什么 | 空列表（语义上「无」） | **整个模型的 JSON**，如 `{"dept":"d7","id":1}` |
| 后果 | 该字段轴对所有人关闭 | **授权键被污染成一段 JSON 字符串，永远匹配不上任何授权矩阵** |

`id` 类不是「误伤」，而是同一缺陷在更关键位置的表现。修它需要新增
`SubjectAttribute` 的标量 API（`strings()` 对 `id` 返回 `[]`，实测已确认），
这超出「委派给现有方法」的范围，属于 API 设计决策——按任务书要求先报。

---

## 1. 容器实测：`property_exists` 对 Eloquent 的真实行为

环境：`scc-acceptance-php:8.4`，PHP 8.4.26，illuminate/database（`composer.lock`），
sqlite `:memory:`，Capsule 真实 boot Eloquent。

```
### property_exists($x,'id') and property_exists($x,'roles')
subject                        pe(id)       pe(roles)    (string) cast used as FALLBACK
Eloquent Model (default)       false        false        {"roles":"admin,editor","managed_orgs":"["acm...
Eloquent Model (declares $id)  TRUE         false        []
stdClass                       TRUE         false        <UNCOLLECTABLE: Error>
GenericUser                    false        false        <UNCOLLECTABLE: Error>
```

**逐条读法：**

1. **`pe(id) = false`**（第1 行）——这是本报告的核心事实。`id` 与 `roles` 一样，
   住在 `$attributes` 里、经 `__get` 供给。**任务书的 B 类前提不成立。**
2. **只有「模型自己声明了 `public $id`」才为 true**（第 2 行）。这是**改写出来的**
   形状，不是任何真实 Eloquent 模型的默认形状——Eloquent 从不声明 `id` 属性。
3. **`stdClass` 为 true**（第 3 行）——**这才是既有测试全绿的原因**：
   整个 test suite 的主体是 `tests/Support/TestUser.php`（`public readonly string $id`）
   和 `new \stdClass`，二者`pe(id)` 都为 true ⇒ **旧守卫在测试里永远返回 true**，
   缺陷被测试夹具本身遮住了。
4. **`GenericUser` 双重受害**（第 4 行）：`pe(id)=false`，且回退 `(string)$genericUser`
   **直接抛 fatal**：
   ```
   Error: Object of class Illuminate\Auth\GenericUser could not be converted to string
   ```
   ⇒ `Auth::user()` 返回 `GenericUser` 的宿主不是「静默拒绝」，是**500**。
   `Illuminate\Auth\GenericUser` 是 Laravel 默认的 `Auth::user()` 返回类型之一。
5. **反射佐证**：`Model` 类声明的属性里**没有 `id`**（只有 `$primaryKey='id'` 这个
   *字符串*配置和 `$incrementing` 等），`$attributes`/`$original` 是 protected 数组。

### 端到端：它确实改变了授权判定（不是"返回 false 但无害"）

复刻 `ArrayGrantSource::userId` 现行代码，授权矩阵按用户 id `"1"` 配置：

```
== who does the matrix key become? ==
  stdClass          -> '1'
  Eloquent Model    -> '{"dept":"d7","org":"acme","id":1}'

== consequence: a grant written for user id "1" ==
  stdClass       -> GRANTED
  Eloquent Model -> DENIED
```

**同一个用户、同一个 id，换成 Eloquent 主体就从 GRANTED 变DENIED。**
这不是 fail-closed 的安全方向问题——**这是主体类型决定授权结果**，
两条代码路径对同一个业务事实给出不同答案。

---

## 2. 14 处探针逐处分类

任务书给的分布（`grep -rhoE "property_exists\(\$x, 'y'\)"`）与我的 Grep 结果一致，
共 **14 处/ 12 个文件**。

| # | 文件:行 | 探针 | 分类 | 判据 |
|---|---|---|---|---|
| 1 | `Facade/AuthzHooks.php:38` | `$user,'managed_orgs'` | **A 真缺陷** | 实测 `pe=false`；`$u->managed_orgs` 可读却返回 `[]` |
| 2 | `GrantSources/OrgScopeGrantSource.php:146` | `$user,'managed_orgs'` | **A 真缺陷** | 同上，同一列|
| 3 | `GrantSources/FieldScopeGrantSource.php:119` | `$user,'id'` | **A 真缺陷** | 回退 `(string)$user` = 整个模型 JSON |
| 4 | `Stakeholders/DataRoleStakeholderResolver.php:122` | `$user,'id'` | **A** | 同上形态 |
| 5 | `Stakeholders/TableStakeholderResolver.php:97` | `$user,'id'` | **A** | 同上形态 |
| 6 | `GrantSources/DataRoleGrantSource.php:218` | `$user,'id'` | **A** | 同上形态 |
| 7 | `GrantSources/ArrayGrantSource.php:127` | `$user,'id'` | **A** | 同上形态 |
| 8 | `GrantSources/ArrayGrantSource.php:114` | `$resource,'id'` | **A** | 同上形态（`$resource` 侧） |
| 9 | `GrantSources/PropagationGrantSource.php:320` | `$user,'id'` | **A** | 同上形态 |
| 10 | `GrantSources/StakeholderGrantSource.php:241` | `$user,'id'` | **A** | 同上形态 |
| 11 | `GrantSources/OrgEdgeMatrixGrantSource.php:201` | `$resource,'id'` | **B（有救）** | 回退是 `method_exists($r,'getKey')`，**能救 Eloquent** |
| 12 | `Stakeholders/TableStakeholderResolver.php:85` | `$resource,'id'` | **B（有救）** | 同上，`getKey()` 回退 |
| 13 | `Parent/ControlledByParent.php:70` | `$parent,'id'` | **B（有救）** | 同上，`getKey()` 回退 |
| 14 | `roles`（F3 已改） | `$user,'roles'` | **已修** | 核实：`AuthzHooks:54` / `RoleGrantSource:148` / `SraAuthorizer:265` 三处均已是 `SubjectAttribute::strings`，**任务书要求的核实通过** |

**A = 10 处（#1–#10）；B = 3 处（#11–#13）；C = 0 处。**

### B 类的证据（不是"想当然"，是实测）

B 类的共同形态是 **三元回退到 `getKey()`**：

```php
$id = property_exists($r, 'id') ? (string) $r->id
                                : (method_exists($r, 'getKey') ? (string) $r->getKey() : '');
```

`Illuminate\Database\Eloquent\Model::getKey()` 存在且返回主键 ⇒
即使第一分支恒假，**结果仍然正确**。实测：

```
== the 3 'B' sites: does the getKey() fallback rescue them? ==
  TableStakeholderResolver::entityKey(Eloquent) = ["U","7"]   <-- 正确
```

**但 B 类仍不是"没问题"**，两点必须记录：

1. 第一分支是**死代码**（对 Eloquent 永假），只在「模型自带 `public $id`」和
   非 Eloquent 主体上才活。属于**误导性代码**：它看起来在用 `id` 属性。
2. ⚠️ **若非 Eloquent 主体没有 `getKey()`**，`entityId` 返回 `null`，
   `entityKey` 返回 `''` —— 与 A 类的"错值"不同，是"空值"，同样静默。
   ⇒ B 类是**当前正确**，不是**结构正确**。

---

## 3. `AuthzCompiler` 实际落点核实（任务书 ③ 的要求）

任务书问：`AuthzHooks` 两条路径并存，编译器是否仍有一条走旧守卫？

**核实结果：旧守卫的 `managedOrgs` 有两个活跃落点，`userRoles` 只有一个且已修。**

```
Facade/AuthzCompiler.php:179  userRoles:    fn => $hooks->userRoles($user, $resource)     [已修 → SubjectAttribute]
Facade/AuthzCompiler.php:377  userRoles:    fn => $hooks->userRoles($user, $resource)     [已修 → SubjectAttribute]
Facade/AuthzCompiler.php:339  managedOrgs:  fn => $hooks->managedOrgs($user)               [仍走旧守卫 ← 缺陷]
Facade/AuthzCompiler.php:539  managedOrgs:  fn => $hooks->managedOrgs($user)               [仍走旧守卫 ← 缺陷]
```

- **`userRoles` 路径**：`AuthzHooks:54` 已委派 `SubjectAttribute`⇒ **无残留缺陷**。✅
- **`managedOrgs` 路径**：`AuthzHooks:38` **仍是 `property_exists`** ⇒
  `AuthzCompiler:339`（`org_scope`，行级授权）和 `:539`（`write_scope`，写授权）
  **两条都落到旧守卫**。⚠️ 且 `:539` 是**写授权**——比F3 的字段可见性更严重一级
  （F3 是"看不到字段"，这里是"写不进/被拒"）。

**可达性实测**（不是静态推测）：

```
== the org_scope default path, with an Eloquent subject ==
  property_exists($u,'managed_orgs') = false
  $u->managed_orgs                 = ["acme"]   <-- 完美可读
  is_array($u->managed_orgs)        = true
  AuthzHooks::managedOrgs($u) TODAY = []   <-- 守卫挡掉
  OrgScope::resolveManagedOrgs TODAY= []
```

⇒ **守卫挡掉了一个完全可读的值**。这正是F3 缺陷的**同一形态**，
只是发生在 org 轴和写授权轴上，而非字段轴上。

**一个结构性观察**：`OrgScopeGrantSource.php:146` 与 `AuthzHooks:38` 是
**同一个问题的两份实现**（前者多一层 `(array)` 强转）。经查
`new OrgScopeGrantSource` 只有 3 处，`AuthzCompiler:336` 那处**总是**传
`managedOrgs:` 闭包 ⇒ **`:146` 在生产路径上不可达**，只有两个测试直接 `new` 它。
但它仍是**活的死代码**，且与 `AuthzHooks:38` 语义不一致（一处要 `is_array`，
一处 `(array)` 强转）⇒ **两份实现已经开始漂移**，正是任务书警告的"两份必然漂移"。

---

## 4. `SubjectAttribute` API 设计（是否需新增方法）

**结论：需要。`strings()` 无法服务 10 处 `id` 探针中的任何一处。**

实测：

```
== is strings() usable for the id probes? ==
  strings($u,'id')           = []     <-- 空！id 是标量，不是列表
  strings($u,'managed_orgs') = ["acme"]
  getAttribute('id')         = 7      <-- 真正想要的
  getKey()                   = 7
```

`strings()` 对标量 `id` 返回 `[]`（第 51–61 行的 `is_array` 门把它滤掉）。
**若照任务书原话把这 10 处换成 `strings()`，会把"错值"变成"空值"——
看起来修好了，实际上 `userId()` 会全部返回 `''`，比现在更糟（授权矩阵全空键）。**

**建议的 API（DRY，单一实现，10 处与3 处 B 类共用同一读取器）：**

```php
/**
 * The subject's value for one attribute, read as a scalar string.
 * For a subject that has none, or that this cannot read one for: null.
 */
public static function value(mixed $subject, string $attribute): ?string
```

设计理由：

| 决策 | 理由 |
|---|---|
| 返回 `?string` 而非 `string` | 现有 `userId(): string` 的签名把「无id」和「id 为空」压成同一个 `''`。返回 `null` 才能让调用点**区分**「读不到」与「读到空」——这是 A 类缺陷能长期潜伏的根因（判据⑦：断言恒真的近亲是恒假的沉默）。|
| 内部与 `strings()` **共用同一段读取逻辑** | 判据 DRY。`strings()` 和 `value()` 必须从同一个私有 `read()` 取值，否则会漂移。 |
| `id` 优先 `getKey()` 还是 `getAttribute('id')`？ | **建议 `getAttribute($attribute)`**，理由：库里 3 处 B 类已经用 `getKey()` 且行为正确；`getAttribute` 对自定义主键名（`$primaryKey='uuid'`）同样正确，而 `getKey()` 天然跟随 `$primaryKey` ⇒ **两者都需要**。最小设计：`value()` 读 `getAttribute()`，B 类保留其 `getKey()` 优先（它已正确），不去动。|
| 是否提供 `has()`？ | **不提供（YAGNI）**。10 处 `id` 探针的实际用法**不是**"判断有没有 id"，而是"**取 id 拿来查矩阵**"（`(string)$user->id` 紧跟其后）。加一个 `has()` 只会诱导写出两段式代码，而两段式正是当前 bug 的形态。|

**KISS 结论**：只加`value()` 一个方法。`strings()` 保持不变（它服务
`roles`/`managed_orgs`，语义正确）。10 处 `id` 改用 `value()`，
2 处 `managed_orgs` 改用 `strings()`。

---

## 5. 测试覆盖与变异验证证据

**当前覆盖：0。** 这是判据⑧的直接例证。

```
$ grep -rn 'managedOrgs|managed_orgs' tests/
(无输出)          <-- org 轴默认路径零覆盖

$ grep -rln 'extends Model' tests/   （排除DefaultRoleSourceTest.php）
(无输出)          <-- 没有任何测试把 Eloquent 模型当 id 类探针的主体
```

**为什么 77 tests / 196 assertions 全绿却没发现**：
所有 id 类探针的测试主体都是 `TestUser`（`public readonly string $id`）
或 `new \stdClass` ⇒ 实测第1 行表格显示这两者 `pe(id)=TRUE`
⇒ **守卫在测试里恒真 ⇒ 恒真的守卫掩护了恒假的守卫**。
这正是任务书判据⑦反向版本的镜像：**恒真的断言在坏实现上也 PASS**。

⚠️ **我没有写测试，也没有做变异验证**——因为按停止条件，
在缺陷范围尚未与team-lead 对齐（尤其 #11–#13 是否一并重构、
`GenericUser` 的 fatal 是否属本次范围）之前写测试，
会把未经确认的 API 设计固化成断言。

**变异验证方案（待批准后执行）**：对 10 处 A 类逐处改回`property_exists`，
每一处都必须使其对应测试转红。夹具必须用
`new class extends Model { public $timestamps=false; }` +
`setRawAttributes(['id'=>...])`，**不能用 `TestUser`/`stdClass`**——
否则夹具会让"偷懒实现"（保留旧守卫）也通过，违反判据④。

---

## 6. 八条判据逐条自证

| 判据 | 本轮自证 |
|---|---|
| ①塞垃圾验证 | ✅ 登记"已保护"前实测了闸门。**结论是反的：现有 77 个测试对 A 类全部无效**，不是"闸门会红"，是"闸门根本不测这条"。 |
| ② 只让闸门变绿而没让产物正确 | ✅ 核心发现就是这个：`pe(id)=false` 曾被推定为"安全（因为 id 是主键）"，而产物实际是"授权键变成模型 JSON"。**闸门绿 ≠ 产物对**。|
| ③ target 形态拼写不进编译器 | ➖ 本轮无 target 形态改动，不适用。|
| ④ 断言对了还不够，夹具必须让偷懒实现失败 | ✅ 已定位夹具缺陷：`TestUser`/`stdClass` 让旧守卫恒真。已写入第 5 节的变异方案。|
| ⑤ 涉及框架行为必须容器实跑 | ✅ **全部结论来自容器实跑**（`scc-acceptance-php:8.4`，真实 Capsule + sqlite），零静态推测。`pe(id)=false`、`(string)$model` 的返回、`GenericUser` 的 fatal 均是实跑输出。|
| ⑥ 概率性缺陷不能用概率性断言 | ✅ 缺陷是确定性的（对Eloquent 恒假），断言可用确定性形式。|
| ⑦ 断言可能因输入为空而恒真；太弱与恒红都要排除 | ✅ **发现恒真的守卫**：`TestUser` 使 `pe(id)` 恒真。**并发现 `strings($u,'id')=[]`**——这正是"照原话替换会把错值变空值"的证据，若不实测就会写入一个恒空断言。|
| ⑧ 规则被记录了但无用例走过它 | ✅ **本报告的靶心**。`SubjectAttribute` 的类注释详述了 `property_exists` 为何错，但 `managed_orgs`（2 处）与全部 10 处 `id` 探针**无任何用例**。规则记录了，一条用例也没走过。|

---

## 7. 已实测 vs 仍是推断

**已实测（容器实跑，scc-acceptance-php:8.4 / PHP 8.4.26 / 真实 Eloquent）**
- `property_exists($eloquentModel, 'id') === false`
- `property_exists` 仅当模型**自定义声明** `public $id` 时为 true
- `property_exists($stdClass,'id') === true`；`$user->roles` 同理
- `Illuminate\Auth\GenericUser`：`pe(id)=false` **且** `(string)$g` 抛 fatal `Error`
- `strings($model,'id') === []`（`strings()` 不能服务标量用途）
- `getAttribute('id') === 7`、`getKey() === 7`
- 回退 `(string)$model` 返回**整个模型 JSON** `{"dept":"d7","org":"acme","id":1}`
- 端到端：同 id 同矩阵，`stdClass → GRANTED`、`Eloquent → DENIED`
- B 类 3 处的 `getKey()` 回退实测返回正确值 `["U","7"]`
- `AuthzCompiler` 的 4 个落点行号；`userRoles` 两处已修、`managedOrgs` 两处未修
- `AuthzHooks:38` 与 `OrgScope:146` 在 Eloquent 主体上都返回 `[]`
- `Model` 类反射：无 `id` 声明属性
- 测试基线：77 tests / 196 assertions PASS；`managed_orgs` 零测试覆盖；无 Eloquent 主体测试

**仍是推断（未实测，需批准范围后验证）**
- 各A 类探针在**真实宿主**中的调用频率（我证明了形态会产生错值，未证明每个宿主都真的
  把 Eloquent 模型传到这些点）
- `GenericUser` 的 fatal 是否已在某个宿主发生（`Auth::user()` 可返回它，但未找到宿主代码）
- 修`id` 后是否**暴露**出此前被掩盖的上游配置错误（矩阵里配的键本来就不对）—— 修好探针
  可能让一批原本"恰好 DENY"的授权变成 GRANT，这属于**行为变更风险**，需 team-lead 判断
- B 类 3 处「结构正确性」改造是否值得（当前结果已对）

---

## 8. 硬闸门

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-pe ./cmd/scc` | ✅ 通过 |
| `/tmp/scc-pe conformance` |✅ **49/49，exit 0** |
| `go test ./...` | ✅ **0 失败** |
| PHP `vendor/bin/phpunit`（容器内） | ✅ **OK (77 tests, 196 assertions)** |

本轮**未改任何源码**，上述为改动前的基线复核（我实测确认，非引用任务书数字）。
无新增失败，无放宽断言，无新增诊断码。

---

## 9. 发现（范围外，仅登记不处理）

1. **`GenericUser` 的 fatal 500**（`ArrayGrantSource.php:127` 等 7 处 `userId` 回退）
   —— `(string)$genericUser` 抛 `Error`。若宿主用 `Auth::user()` 的默认返回类型，
   这是**500 而非静默拒绝**。比 A 类的静默错值更响，但同样源自这一个根因。
2. **`OrgScopeGrantSource:146` 与 `AuthzHooks:38` 是同一问题的两份实现，且已开始漂移**
   （一处要 `is_array`、一处 `(array)` 强转）。`:146` 在生产路径不可达
   （`AuthzCompiler:336` 总是传闭包），但测试直接 `new` 它⇒ 活的死代码。
3. **B 类 3 处的第一分支对 Eloquent 是死代码** —— 结果正确，但代码在假装读`id` 属性。

---

## 10. 未完成项 / 请team-lead 决策

**未完成（因命中停止条件而刻意未做）**
- ❌ 修 A 类 10 处（需先定`value()` 的返回类型，见第 4 节）
- ❌ 逐调用点测试 + 变异验证（需先定夹具与 API）
- ❌ B 类 3 处的死代码清理

**请决策三个问题**
1. **是否授权新增 `SubjectAttribute::value(): ?string`？** 返回 `?string` 会让
   `userId(): string` 等现存签名需要处理 `null`，改动面比"直接替换"大。
   备选：保持 `string` 但内部把 `null` 映射为 `''`（改动小，但把两个语义继续压平，
   我不推荐——那正是缺陷能潜伏的原因）。
2. **B 类 3 处一并重构，还是只修 A 类 10 处？** 我倾向只修 A 类（KISS），
   B 类结果已正确，重构属范围外。
3. **⚠️ 行为变更风险**：修好`id` 探针后，那些**原本因错值而恰好 DENY** 的授权
   可能转为 GRANT。这是修正，但会让"看起来安全的 deny"变成"真的 deny 或 grant"。
   需确认接受。
4. **`GenericUser` fatal（发现 1）是否属本次范围？** 它与 A 类同根，
   但表现形式是 500 而非静默拒绝。
