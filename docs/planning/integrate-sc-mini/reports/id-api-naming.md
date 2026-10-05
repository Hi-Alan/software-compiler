# value() vs entityId() 命名误导：风险实测与处置

范围：`packages/sra-laravel/`。基线 `5682e10`。

---

## 0. 摘要

| 项 | 结论 |
|---|---|
| 全仓用 `value(..., 'id')` 取主键的调用点 | **`src/` 内 1 处**（`SubjectAttribute.php` 内部，`entityId()` 自己的非 Model 兜底）——**该处安全**，Model 分支已在上方 return |
| `ArrayGrantSource::resourceKey()` | **已修复**，现为 `entityId()`（`:116`）。**未发现其他同类** |
| 是否存在「看起来对但用错方法」的真实调用点 | **不存在**（实测，非推断）——**无 bug，无需停下报告** |
| 选定方案 | **A（改名）+ 清单式守卫**：`value()` → `castedValue()`，并新增 `CastedValueKeyGuardTest` |
| 迁移成本 | **机械替换**，3 个文件（`src` 1 + 测试 2），零处需逐处判断语义 |
| `a8bc8a1` 守卫 | **改后仍通过**（`EntityIdContractTest` 47 tests / 75 assertions 独立复跑绿） |
| 测试 | 194/414 → **208/446**（+14 tests / +32 assertions，**未放宽任何既有断言**） |

---

## 1. 风险实测

### 1.1 有多少调用点用 `value(..., 'id')` 取主键

⚠️ **实测（Grep 工具，非 shell grep）**：`src/` 内 `SubjectAttribute::value(` 的调用点**恰好 1 处**：

```
src/Support/SubjectAttribute.php:189   $id = self::value($entity, 'id');
```

**它在 `entityId()` 方法体内部**，且位于 `if ($entity instanceof Model) { … return …; }` 之后——
Model 已在上方返回，所以此处不存在 `$casts` / `$keyType`，**没有 cast 可施加**。

即：**主键读取全部走 `entityId()`（5 个调用点），无一处经 `value()`。**

其余调用点分布（实测）：`userId()` 8 处 · `entityId()` 5 处 · `strings()` 5 处 · `castedValue()` 1 处。

### 1.2 那些调用点是否都安全

**是。** 逐类核实：

| 调用点 | 读的是什么 | 是否经 cast | 判定 |
|---|---|---|---|
| `entityId()` 内部 `self::value($entity,'id')` | 主键，**非 Model** | 否（Model 已 return） | ✅ 安全 |
| `TableStakeholderResolver:41` | 主体 | — | ✅ `userId()` |
| `TableStakeholderResolver:85` | 主键，实体 | 是（`entityId` 读原值） | ✅ 正确读法 |
| `ArrayGrantSource:116` | 主键，资源 | 是（`entityId` 读原值） | ✅ 已修复 |
| `ControlledByParent:72` | 主键，父 | 是 | ✅ 且有 `?? ''` |
| `OrgEdgeMatrixGrantSource:198` | 主键，资源 | 是 | ✅ |
| 其余 `userId()` / `strings()` | 主体 / 属性值 | — | ✅ 读值非读键 |

### 1.3 是否存在「看起来对但用错方法」的调用点

**不存在。** 已按"主键读取"这一条线索把 `src/` 全部相关调用点走完（见 1.2 表）。

⚠️ **另一类等价错误也已排查**：不经 `SubjectAttribute`、直接在 `src/` 里读 id 的写法。
实测 `src/` 内 `getKey()` 唯一出现在 `SubjectAttribute.php:199`（非 Model 的兜底，
`Model` 分支已在上方 return，故不施加 `$keyType` cast），无 `->id` / `getAttribute(` 直接调用点。

**结论：这是纯命名问题，不是 bug。** 未触发「发现真实调用点用了错方法 ⇒ 停下报告」。

### 1.4 关键发现：docblock 早就存在，且被无视过

**这是本次最重要的实测结论，它直接否掉了候选 C。**

`ArrayGrantSource::resourceKey()` 当年就是用 `value($resource, 'id')` 取主键的——
**而 `entityId()` 那段解释 cast 的 docblock 当时已经在文件里了**，写得很详细
（`:147-162`，逐行列出 `getKey()`/`getAttribute('id')` 的 cast 结果）。
它仍然被误用了。

> **一个被读过并被无视的 docblock，不会因为写得更长而变得 load-bearing。**

所以本次**不能只做 C（加注释）**：那正是已经失败的方案。

---

## 2. 五候选评估与推荐

| 候选 | 评价 | 判定 |
|---|---|---|
| **A. 改方法名** `value()` → `castedValue()` | 让 cast **在调用点可见**——`castedValue($m,'id')` 字面就写着"这里有 cast"，而 `value($m,'id')` 什么都不说。签名与行为零变化 ⇒ 迁移纯机械。**但单独做 A 仍只是"记录"** | ✅ **采用（作为一半）** |
| **B. 让 `value()` 拒收主键参数** | 三条否决理由（详见 2.1） | ❌ 拒绝 |
| **C. 只加 docblock + 测试** | **已被 1.4 实测证伪**：docblock 存在过、详尽过、仍被误用 | ❌ 拒绝 |
| **D. 合并为带 flag 的方法** `read($m,$attr,raw:true)` | 默认参数会**把 `castedValue` 的名字重新藏起来**；两个 flag 值共用一个签名 = 我们正在修的问题本身。违反 KISS/YAGNI | ❌ 拒绝 |
| **E. A + 清单式守卫（选定）** | 改名让误用**在代码里显眼**，守卫让误用**在 CI 里变红**。二者都作用于"下一次"，而这正是唯一剩余的暴露面（当前 0 处误用） | ✅ **推荐** |

### 2.1 为何否决 B（运行时抛错）

三条，任一条都足以否决：

1. **无法区分有害读与正确读。** 一个**正确声明了** `keyType='string'` 的 host，
   `value($m,'id')` 返回的就是对的。抛错 = 为抓错代码而打断对代码。
2. **与本类自身的教义直接矛盾。** `value()` 的 docblock（`:126-130`）说明它返回
   null 而**不抛异常**，正是为了避免"authorization check 中途一个 500，而不是拒绝"。
   加一个抛错 = 把「错但被拒绝」换成「错且致命」，**把 fail-closed 改成 fail-crash**。
3. **它并没有真的阻止**。作者下一步会改用 `entityId()` 或 `getKey()`——错误被搬了个位置，
   而 §1.4 已证明作者本来就会选错方法。

### 2.2 为何 A 必须配守卫

单做 A 是"更响的 docblock"，仍是 C 的一个变体。守卫（`CastedValueKeyGuardTest`）
把它变成**可判定**：新增调用点 = 测试变红并**指名文件**。

守卫本身的取舍：无法从调用**表达式**判定"这个属性名是不是主键"（取决于运行时的 Model），
所以守卫不写"禁止传主键"这种判不了的规则，而是**枚举清单**——
与 `a8bc8a1` 对 `entityId()` 的做法一致，新增站点必须落在清单里并附理由。

---

## 3. 实现与迁移成本

### 3.1 改动清单

| 文件 | 改动 |
|---|---|
| `src/Support/SubjectAttribute.php` | `value()` → `castedValue()`（方法名 + 1 处内部调用 + 7 处 docblock 交叉引用）；新增「为何是改名而非抛错」的取舍说明；给内部那一处补上"为何此处安全"的注释 |
| `tests/Phase5/IdProbeRemediationTest.php` | 14 处调用点机械改名 |
| `tests/Phase5/SubjectIdConsolidationTest.php` | 4 处机械改名 |
| `tests/Phase5/CastedValueKeyGuardTest.php` | **新增**（14 tests） |

⚠️ **刻意不改的部分**：
- **`entityId()` 未改名**。改名会连带改 `a8bc8a1` 守卫里 `expectedEntityIdCallSites()` 的路径清单与
  tokenizer 的匹配串——那是拿掉刚建立的守卫换命名一致性，方向错了。`entityId()` 本身也不像
  `value()` 那样有歧义（`entity` + `Id` 已经说清了"这是标识符"）。
- **`entityId(): ?string` 签名未动**，`a8bc8a1` 的 `?? ''` 清单式守卫一字未改。
- **未新增诊断码，未放宽任何既有断言。**

### 3.2 迁移成本：机械替换（未触发停下条件）

3 个文件，**零处需要逐处判断语义**——因为 `value()` 在 `src/` 里只有 1 个调用点，
其余全是测试里的直接调用，替换与意图无关。
（对比：若 `value()` 有几十个 `src/` 调用点且需逐个核语义，就应停下报告。）

### 3.3 对 `a8bc8a1` 守卫的影响

**无影响，已独立复跑验证：**

```
EntityIdContractTest        OK (47 tests, 75 assertions)
SubjectIdConsolidationTest  OK (44 tests, 96 assertions)
```

⚠️ 一处**需要指出的相互影响**：守卫按 `T_STRING === 'castedValue'` 匹配。
若日后有人把方法名改回，守卫**会**变红（实测，见 §4 变异 2）——
即这个守卫顺带成了"别改回去"的锁。

---

## 4. 变异验证

⚠️ **判据 8：测试红 ≠ 测试因正确原因红。** 每条变异都单独核对了红因。

### 变异 1：新增一个用 `castedValue()` 读主键的调用点（复现 `ArrayGrantSource` 当年的 bug）

注入 `ArrayGrantSource::resourceKey()` 改为 `castedValue($resource, 'id')`：

```
1) CastedValueKeyGuardTest::every_cast_read_call_site_is_enumerated_for_review
   -    'src/Support/SubjectAttribute.php' => ['id']
   +    'src/GrantSources/ArrayGrantSource.php' => ['id']
   +    'src/Support/SubjectAttribute.php'    => ['id']
2-6) EntityIdContractTest::every_entity_id_call_site_is_reviewed...（5 个数据集全红）
7) SubjectIdConsolidationTest::array_matrix_keys_each_string_keyed_resource_separately
   Failed asserting that false is true.
Tests: 208, Assertions: 443, Failures: 7.
```

✅ **三层独立捕获**（新守卫 / `a8bc8a1` 守卫 / 既有行为测试）。
⚠️ **第 7 条特意核对了红因**：它是 `assertTrue(check(...))` 失败，
即**真实的跨资源授权被拒绝**，**不是**清单文本不匹配这种形态错位的假红。
这正是「合法但错的值才证明被比较」的落点。

### 变异 2：改回旧名 `value()`

```
1) every_cast_read_call_site_is_enumerated_for_review
   - Array &0 [ 'src/Support/SubjectAttribute.php' => [0 => ''id''] ]
   + Array &0 []
```

✅ **守卫独立变红**，且 diff 有意义（清单变空），**不是**只靠
`Call to undefined method` 的 fatal 撑红——fatal 是弱信号，故单独确认了守卫的红。

### 变异 3：让 `castedValue()` 静默改读原值（"顺手修好 cast"）

改 `read()` 的 Model 分支 `getAttribute()` → `getAttributes()`：

```
Tests: 14, Assertions: 28, Failures: 3.
```

✅ **3 条前提测试变红**（`'u_other'` → `'u_real'`）。
含义正确：隐患一旦消失，前提必须**报告**它消失，否则前提就成了空转的仪式。

### 三次变异均已还原，全量复跑绿。

---

## 5. 已实测 vs 仍是推断

**已实测：**
- `src/` 内 `value()` 调用点 = 1 处，且在非 Model 兜底分支上（§1.1）
- 无「看起来对但用错方法」的真实调用点（§1.3）
- `ArrayGrantSource` 已用 `entityId()`（`:116`）
- docblock 曾存在且被无视（§1.4，据 `user-id-consolidation.md:17` 记录的修复历史 + 代码现状）
- 三次变异均变红，且红因正确（§4）
- 194/414 → 208/446，`a8bc8a1` 守卫独立复跑通过
- 硬闸门全绿（§6）

**仍是推断（未实测）：**
- 未来作者是否会读新名字。守卫只能保证**误用变红**，不能保证**没有新增误用**。
- `castedValue()` 对 `strings()` 同类问题的暴露面未评估：`strings()` 同样经 `read()`，
  理论上 `strings($m,'id')` 也会吃到 cast。**本次未测**（无该调用点），
  守卫也只枚举 `castedValue()`。列为未完成项。

---

## 6. 硬闸门

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-nm ./cmd/scc` | ✅ BUILD_OK |
| `/tmp/scc-nm conformance` | ✅ exit 0，尾部用例全 ✓ |
| `go test ./...` | ✅ **0 处失败** |
| 容器内 phpunit | ✅ **OK (208 tests, 446 assertions)**（基线 194/414，未减少、未放宽） |

⚠️ 基线数字以实测为准：动手前先跑得 **194 tests / 414 assertions**，与任务书给出的一致。

---

## 7. 发现（范围外，未处理）

1. **`strings()` 有同构隐患，未处置。** `strings()` 与 `castedValue()` 共用 `read()`，
   所以 `strings($m,'id')` 同样会吃到 cast。当前 `src/` 无此调用点（实测），
   故未纳入本次改动；但守卫只枚举 `castedValue()`，若将来有人写
   `strings($model,'id')` 不会被拦。**建议后续把守卫扩展到 `strings()`**——
   本次未做，遵守 YAGNI 与"只解决被指派的问题"。
2. **`internal/bir/zz_probe_test.go`、`internal/expression/zz_probe_test.go`**
   是另一 worker 的在途文件（时间戳 06:45–06:47，与我在 `packages/sra-laravel/` 的改动交错）。
   **非我创建**，我未写入这三个禁改目录。二者在场时 `go test ./...` 仍 0 失败。

---

## 8. 未完成项

1. **守卫未覆盖 `strings()`**（见 §7.1），`strings($model,'id')` 仍无人拦截。
2. **未处理 `SC`（`/Users/edo/Projects/sc-mini`）与 `PARENT`**：按只读/冻结约束，
   只核实了 `WT` 内 `packages/sra-laravel/`。若下游 monorepo 副本有同名调用点，
   本次改名**未同步**——需下游自行跟进。
3. **未验证 PHP 8.2**：`composer.json` 声明 `php: ^8.2`，本地仅容器 `php:8.4`。
   改动本身无版本相关语法，但 8.2 未实测。
