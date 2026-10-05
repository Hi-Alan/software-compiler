# `entityId()` 的 null 收敛契约

任务：给 `SubjectAttribute::entityId()`（`:168`，返回 `?string`）补契约测试，
并让「调用点必须收敛」从 docblock 变成可检查的规则。

新增文件：`packages/sra-laravel/tests/Phase5/EntityIdContractTest.php`
**`src/` 未改动一个字节**（见「硬闸门」一节的 `git diff` 证据）。

---

## 0. 先纠正任务书里的一个事实错误

任务书写「当前 4 处调用点各自写 `?? ''`」。实测不是这样，这直接改变了方案选择：

| # | 文件 | 实际形态 | 是否 `?? ''` |
|---|---|---|---|
| 1 | `src/Support/SubjectAttribute.php:140` | `self::entityId($user) ?? ''` | ✅ |
| 2 | `src/Stakeholders/TableStakeholderResolver.php:85` | `SubjectAttribute::entityId($resource) ?? ''` | ✅ |
| 3 | `src/Parent/ControlledByParent.php:72` | `SubjectAttribute::entityId($parent) ?? ''` | ✅ |
| 4 | `src/GrantSources/OrgEdgeMatrixGrantSource.php:198` | `return SubjectAttribute::entityId($resource);`（`?string` 透传） | ❌ |
| 5 | `src/GrantSources/ArrayGrantSource.php:116` | `$id = SubjectAttribute::entityId($resource);`（赋值后在三元里收敛） | ❌ |

即：**5 处，不是 4 处；其中 2 处根本不写 `?? ''`，而且它们是安全的。**

这个事实否决了「用 `?? ''` 的字面形态做检查」这条路 —— 那样的检查会在
**当前正确的代码上立刻误报 2 处**。按任务书自己的判据「会误报的检查比没有检查更坏」，
这条路必须放弃。改用「分类 + 枚举」，见第 3 节。

---

## 1. `entityId()` 完整行为矩阵（27 行，全部实测）

下表**不是从 docblock 抄的**，是逐条跑出来的（`assertSame` 钉死）。
完整数据Provider见 `EntityIdContractTest::entityShapes()`。

### Eloquent Model（读原始 attribute）

| 主体 | 返回 | 备注 |
|---|---|---|
| `new ProbeSubject(['id' => 7])` | `'7'` | |
| `new ProbeSubject(['id' => '7'])` | `'7'` | 数字字符串归一 |
| `new ProbeSubject(['id' => 'u_zhang'])` | `'u_zhang'` | **keyType 仍是默认 `'int'`**——`getKey()` 会给 `int(0)` |
| `ProbeSubject::withStringKey(['id' => 'u_li'])` | `'u_li'` | 已声明 `keyType='string'` |
| `new ProbeSubject(['id' => 0])` | `'0'` | |
| `new ProbeSubject(['id' => '0'])` | `'0'` | **主键为 `'0'` 可区分**，不是空串 |
| `new ProbeSubject(['id' => ''])` | `''` | |
| `new ProbeSubject(['id' => false])` | `''` | `(string) false === ''` |
| `new ProbeSubject(['name' => 'no id'])` | `null` | |
| `new ProbeSubject(['id' => null])` | `null` | |
| `new ProbeSubject(['uid' => 'u_1'])` | `null` | 只有别的键 |

### 其它主体

| 主体 | 返回 | 备注 |
|---|---|---|
| `(object)['id' => 'so-1']` | `'so-1'` | |
| `(object)['id' => '0']` | `'0'` | |
| `(object)['id' => '']` | `''` | |
| `(object)['id' => new Stringable('sy-1')]` | `'sy-1'` | `Stringable` 被接受 |
| `(object)['name' => 'x']` | `null` | |
| `(object)['id' => null]` | `null` | |
| `(object)['id' => ['a']]` | `null` | **不可读/非标量属性 → null**，不是 `Array to string` |
| `new GenericUser(['id' => 'gu-1'])` | `'gu-1'` | |
| `new GenericUser(['name' => 'x'])` | `null` | |
| 仅通过 `getKey()` 命名的对象 | `'gk-9'` | 文档化的 fallback |
| `public string $id = 'io-7'` | `'io-7'` | 声明的 public 属性可读 |
| `private string $id = 'p-1'` | `null` | **private 属性不可读 → null** |
| `'a-plain-string'` / `123` / `null` / `true` | `null` | 非对象不是 resource |

**「不可读属性」有两类，答案都是 `null` 而不是编造一个 id**：
非标量的 `id`（数组）、以及 PHP 层面根本读不到的 `private $id`。
第二类正是当年 `property_exists` 探针搞反方向的那个case。

---

## 2. 「无 id」与「id 为空串」可区分吗？—— **可区分，设计成立**

这是 `?string` 的全部意义，所以单独钉一个用例
（`entityId_distinguishes_no_id_from_the_empty_string`）：

```
entityId(new ProbeSubject(['name' => 'no id']))  === null   // 无 id
entityId(new ProbeSubject(['id' => '']))         === ''     // id 就是空串
```

`assertNotSame` 断言两者不同；非 Model 路径同样成立
（`(object)['name'=>'x']` → `null`，`(object)['id'=>'']` → `''`）。

**并且调用点两侧刻意「花掉」这个区分**：`userId()` 对两者都返回 `''`。
即：事实保留在 reader，收敛发生在调用点。**停止条件未触发。**

顺带钉住一个易退化点：两个不同 string-key 资源必须可区分
（`entityId_keeps_two_string_keyed_resources_apart`）——
若在 `getKey()` 上「简化」回去，两者都变 `'0'`，即跨资源授权。

---

## 3. 四个候选的评估与推荐

| 候选 | 可行性（实测） | 结论 |
|---|---|---|
| **A. 静态检查** | **可行，但必须换判据** | ✅ **采纳（已实现）** |
| **B. 改签名让 `entityId()` 返回 `string`** | 可行 | ❌ 否决，**且我已就此停下报告，未擅自改** |
| **C. 加 `entityIdOrEmpty()`** | 可行 | ❌ 否决 |
| **D. 其它** | —— | 不需要，A 已足够 |

### A —— 采纳，但判据必须从「有没有 `?? ''`」换成「分类 + 枚举」

任务书假设「解析 `entityId(` 的调用表达式形态」即可判定。实测**不可靠**：
5 处里2 处的 null 在**调用点之外**收敛（一个透传给调用者、一个先赋值再在三元里收敛），
表达式形态根本区分不出安全与不安全。按此误写，第一个用例就会红在**正确的代码**上。

所以 A 的真正可行形式是：**不判定「安全/不安全」，而是把每个调用点归类并全部枚举**，
新增或变形即红。判据从「模式匹配」降级为「清单核对」——这是诚实的弱化，
但它**真的能挡住两类改动**（见第 5 节实测）。

实现用 PHP 自带 `token_get_all`，**不用正则**：
正则分不清调用/声明/字符串/注释，而会对这些误报的检查比没有检查更坏；
tokenizer 另附赠括号配对，于是「下一个 token 是不是 `??`」成为**语法树问题**而非文本问题。

三种分类：
- `coalesced` —— 紧跟 `??`，null 出不了表达式
- `raw-assigned` —— `$id = entityId(...)`，token 取 `(` **之前**的 `=` 判定
- `raw-passthrough` —— 裸 `return entityId(...)`

（实现中此处踩了两个坑并已修正：`$tokens[$i-1][1]` 取到的是文本 `'::'` 而非常量 `T_DOUBLE_COLON`；
以及 `dirname(__DIR__,2).'/src'` 未 realpath 导致相对键全带 `../..`。两者都是先红后修，不是猜对的。）

### B —— 否决，且**必须先报告**：它会改变上一轮的 API 契约

B 有真实优点：从根上消除误用可能。但：

1. **它改变 `entityId()` 的返回类型**，即上一轮 `ac5f4e0` 刚刚定下的契约。
   按硬性要求 3，这需要**先停下报告**——本报告即该报告，**我没有改**。
2. 更实质的反对理由：**B 会砸掉第 2 节那个区分。**
   `entityId(): string` 之后「无 id」与「id 是空串」不可区分，
   `?string` 携带的信息归零。而这个区分正是本轮要钉的东西。
3. B 还需要「另给方法」表达可空语义 ⇒ 实际是 C 叠加改名，收益并未更干净。

**若团队仍要 B，建议路径**：新增 `entityIdOrNull(): ?string` 承载现语义、
把 `entityId()` 收窄为 `string`，并**同步改第 4、5 两个调用点**——
这是一次独立的、有自身风险的 API 变更，应当单独一轮做，不应搭在契约测试里。

### C —— 否决

弱约定，仍可绕过：`$id = SubjectAttribute::entityId($r)` 照样能写。
它没有增加任何「写错就红」的能力，只是给了一个更好记的名字。
在已有 A 的情况下 C 是纯增量成本、零增量保障。

---

## 4. 「必须收敛」如何变得可检查

两层，第二层是第一层的兜底：

**第一层——清单核对**（`every_entity_id_call_site_is_reviewed_for_null_collapsing`）
`src/` 下每个 `entityId()` 调用点按文件分组、按形态枚举，与
`expectedEntityIdCallSites()` 逐项 `assertSame`。
清单里每条 raw 形态都**写明为何安全**（例如 OrgEdgeMatrix 的两个调用者都比 null 后提前返回，
`orgEdges()` 再收 `string`），所以新增一条 raw 必须先证明它的接收方会收敛。

⚠️ **一个已修的弱点**：最初按「文件 → 单个形态」映射并用 `??=` 填充，
结果**同文件内第二个调用点会藏在第一个背后**。
注入第 6 处时它确实被「抓到」，但抓的原因是形态错位而非新增被识别——**这是侥幸，不是保障**。
已改为「文件 → **形态列表**」，一个文件有几处调用点就有几个条目。

**第二层——真实 SQL**（`resolver_never_compiles_a_null_entity_id_to_is_null` 等）
清单是静态的，行为是动态的。这一层不依赖任何解析，直接断言后果。

⚠️ **夹具的关键决定**：`sra_stakeholders.entity_id` 是 **NOT NULL**
（`database/migrations/2026_07_16_000001_...php:12`），
所以在包自己的表上 `IS NULL` 必然匹配 0 行，fail-open **不可达**，
针对它的任何断言都会**恒真**（判据 7）。
因此新建可空的 `host_entities` 表，并**先断言它确实容得下那一行 NULL**
（`the_fixture_really_does_admit_a_null_entity_row`），
让 fail-open 变得**可达**，断言才有意义。

---

## 5. 变异验证证据（走真实 SQL）

判据：把某处 `?? ''` 改掉 ⇒ 对应测试必须红。全部实测。

### 变异 A：`TableStakeholderResolver.php:85` 去掉 `?? ''`

真实 SQL 后果（非推断，容器内实跑）：

```
1) resolver_never_compiles_a_null_entity_id_to_is_null (Eloquent without id)
   -Array &0 []
   +Array &0 [ 0 => 'u_null' ]          ← 无 id 的资源收到了无主行的授权

3) the_resolver_query_text_carries_an_equality_never_is_null
   'select * from "host_entities" where "entity_id" is null'
     does not contain "is null"
```

即：去掉 `?? ''` ⇒ 生成的 SQL 从 `"entity_id" = ?`（绑定 `[""]`，命中 0 行）
变成 `"entity_id" is null`（**无绑定**，命中所有 NULL 行）——**fail-OPEN 复现**。
同时清单层报 `coalesced ⇒ raw-passthrough`。`EntityIdContractTest` 共 **8 处红**。

### 变异 B：`ControlledByParent.php:72` 去掉 `?? ''`

清单层报该文件 `['coalesced'] ⇒ ['raw-passthrough']`。全量 **194 tests / 5 处红**。

### 变异 C：同文件内新增第 6 处调用点

注入 `private function sixThSite(): ?string { return SubjectAttribute::entityId($resource); }`
到 `ArrayGrantSource`。清单层报该文件形态列表多出一项。**修好「列表化」之后，
这次是被明确识别为「新增」而非侥幸错位。**

### 恢复

三次变异全部还原。`git diff --stat -- packages/sra-laravel/src/` **输出为空**
⇒ 生产代码与基线逐字节一致。

### 夹具能否让「偷懒实现」失败？

- **不能靠非法内容**。这里用的是**合法但错的值**：seed 进去的 `entity_id = NULL`
  是完全合法的列值，而过滤器拿它**做比较**。判据 1 要求「合法但错 > 非法垃圾」，满足。
- **双向断言**（判据 3）：`resolver_...` 同时断言「无 id 收不到任何行」
  **和**「可读 id 仍能找到自己那一行」。只有前者的话，一个永不匹配的死夹具也能通过。
- **排除恒真**：`a_bare_null_entity_id_would_match_the_unowned_row` 反向断言
  「裸 `?string` 确实会收到 `['u_null']`」。这条断言**证明这个夹具有能力失败**——
  若哪天 null 不再能 fail-open，它会先红。

---

## 6. 已实测 vs 仍是推断

**已实测（容器 `php:8.4` / `scc-acceptance-php:8.4` 内实跑）**
- 27 行行为矩阵的每一个返回值
- 「无 id」/「空串」可区分，及 `userId()` 对两者都返回 `''`
- `where(col, null)` ⇒ `"col" is null`、**绑定为空**、命中 NULL 行
- `where(col, '')` ⇒ `"col" = ?`、绑定 `[""]`、命中 0 行
- 5 处调用点的位置与形态（`token_get_all` 独立复现，与人工阅读一致）
- 三次变异的红/绿，含真实 SQL 文本与结果集差异
- `sra_stakeholders.entity_id` 为 NOT NULL（读迁移）
- 硬闸门四项

**仍是推断**
- `OrgEdgeMatrixGrantSource` / `ArrayGrantSource` 两个 raw 形态「安全」，
  依据是**读代码**（调用者比 null 后提前返回 / 三元收敛），
  **没有专门的变异测试逐个击穿它们**。清单层只钉住形态不变，不钉住行为正确。
  若要补，应对这两处各做一次「去掉接收方收敛 ⇒ 红」的变异。**列为未完成项。**
- PHP 8.2（本包 `composer.json` 声明的下界）下的 tokenizer 行为未测，只测了 8.4。

---

## 7. 硬闸门（实测）

| 闸门 | 基线 | 现在 |
|---|---|---|
| `go build -o /tmp/scc-ei ./cmd/scc` | OK | **OK** |
| `/tmp/scc-ei conformance` | 50 ✓ / exit 0 | **50 ✓ / exit 0，0 失败** |
| `go test ./...` | 见下 | **14 个包全 ok，0 失败** |
| phpunit（容器） | 147 tests / 339 assertions | **194 tests / 414 assertions** |

PHP：**+47 tests / +75 assertions**，既**未减少**也**未放宽**
（原 147 项全部仍在且仍绿；无任何既有断言被改动——本任务只新增文件）。

⚠️ `go test ./...` 在我开工时曾红过一次：
`internal/conformance.TestZZMessageStability`（`zz_stability_test.go:139`，
golden `unknown-field/expected/diagnostics.json[0]` 的 message 含类型名）。
该文件属**另一位 worker** 在改的 `internal/conformance/`，本任务**未触碰**；
后续复跑已全绿。**记录在此以免被误记为我的改动或我的修复。**

**工作区隔离**：`git status` 中属于我的只有
`packages/sra-laravel/tests/Phase5/EntityIdContractTest.php`（新增）。
`AGENTS.md` · `docs/patterns/i18n.md` · `AGENTS-01.md` · `spec/03-rfc/` ·
另两份 report 均为他人在途，**未卷入**。
未触碰 `conformance/` 与 `internal/conformance/`。

---

## 8. 发现（范围外，未动手）

1. **`sra_stakeholders.entity_id` NOT NULL 与代码的 fail-closed 意图存在张力。**
   包自己的表上 `IS NULL` 恒匹配 0 行，所以真正的 fail-open 风险**只存在于宿主自己的表**
   （如可空的 `owner_id` / `entity_id`）。这不是 bug（0 行仍是否决），
   但它意味着**包内表上的同类测试全是恒真**。若日后有人想给 `entity_id` 加
   `IS NULL` 类断言，须先确认列可空。

2. **`value()` 与 `entityId()` 对同一个模型给不同答案，且都正确。**
   `value($m,'id')` 给 `'0'`（走 `getAttribute()`，带 cast），
   `entityId($m)` 给 `'u_zhang'`（读原始 attribute）。
   两者已在既有测试里钉住，但**名字看不出这个区别**，后来者容易误用。

3. **`?string` 有两种收敛写法并存**（`?? ''` 与先赋值再三元），
   使「调用点形态」无法机械判定安全与否——这正是第 3 节否决「按 `?? ''` 检查」的原因。
   若要统一，属重构，需独立一轮。

---

## 9. 未完成项

1. **两个 raw 调用点缺行为级变异测试**（第 6 节）。清单钉住形态，行为只靠读代码。
2. **PHP 8.2 未测**（本包声明的下界），只测了 8.4。
3. **候选 B 未执行**，按要求已停下并在本报告第 3 节说明理由与迁移路径，等决策。
4. **清单式检查的固有上限**：它保证「每个调用点都被登记过、且登记的形态没变」，
   **不保证**登记为 `raw` 的那些在行为上确实收敛。那部分靠第 5 节的 SQL 层与人工评审。