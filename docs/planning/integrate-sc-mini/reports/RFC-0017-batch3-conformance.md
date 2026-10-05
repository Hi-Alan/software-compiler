# RFC-0017 批次 3 报告：负例与 golden

> **批次**：RFC-0017 §7 批次 3（负例夹具 + `level2.unit_conversion` golden + acceptance 影响面核实）
> **执行**：2026-10-04
> **硬闸门**：conformance **49/49、exit 0**（改前 44）；`go test ./...` **0 处失败、14 包全绿**
> **不新增诊断码**：4 个负例全部复用 `KERN-009`

---

## 0. 交付摘要

| 项 | 状态 | 落点 |
|---|---|---|
| ① 负例夹具 | ✅ **4 个** | `conformance/level-2/negative/{unknown-unit, scale-exceeds-unit, unknown-currency, cross-dimension}/` |
| ② golden 检查 | ✅ `level2.unit_conversion` | `conformance/level-2/unit-conversion/` + `runUnitConversionGolden` |
| ③ 检查数 | ✅ 44 → **49** | 4 负例各 +1，golden +1 |
| ④ 突变验证 | ✅ **6 项**全部红/绿 | §2 |
| ⑤ acceptance 影响面 | ✅ **零破坏**（已实测证明） | §5 |
| ⑥ MySQL 7 mode | ✅ **已实测**（关闭批次 2 未完成项 7） | §6 |

**⚠️ 三个与任务预设不同的实测结论**（详见 §3、§4、§7）：

1. **`conformance/level-2/procurement/` 是死夹具**——runner 从不加载该路径。
   RFC §7 批次 3 把 golden 范围写在该目录，但**放在那里不会被执行**。已改立新套件。
2. **`cross-dimension` 不能断言「跨量纲换算 → 拒绝」**——本编译器不生成换算表达式，
   该算式在 IR 里没有语法载体。已改为断言**换算的前置条件**（单位码跨量纲重名），并如实登记。
3. **`AGENTS.md` 等 4 个文件不是本批次的改动**——提交时已逐个 pathspec 排除。

---

## 1. 负例清单（4 个）

全部为 BIR 0.4 文档 + `units:`/`currencies:` 段，格式沿用既有惯例
（`input/business.ir.yaml` + `expected/diagnostics.json`，**无 `manifest.yaml`**，与
`crud-search` 一致）。`runDiagnosticCases`（`internal/conformance/runner.go:508`）
对每个目录调 `compile.Check`，**必须返回错误**，再比对 `code` + `severity`。

| # | 目录 | 断言的 MUST（`spec/02-kernel.md` §2.4.1） | 诊断 | 位置 |
|---|---|---|---|---|
| 1 | `unknown-unit` | 「`field.unit` MUST 引用 `units` 中某成员；引用未定义的单位 MUST 报 `KERN-009`」 | `KERN-009` × 1 | `entities[0].fields[0].unit` |
| 2 | `scale-exceeds-unit` | 「`money`/`quantity` 的 `scale` override MUST NOT 大于表值，超过 MUST 报 `KERN-009`」 | `KERN-009` × 1 | `entities[0].fields[0].scale` |
| 3 | `unknown-currency` | 「`field.currency` MUST 引用 `currencies` 中某项；引用未定义的币种 MUST 报 `KERN-009`」 | `KERN-009` × 1 | `entities[0].fields[0].currency` |
| 4 | `cross-dimension` | 「成员 `unit` MUST 在所属量纲内唯一；跨量纲同名 MUST 报 `KERN-009`」 | `KERN-009` × 1 | `units.mass.members[1].unit` |

**每个负例只产生 1 条诊断**（已实测，`compareDiagnosticsFile` 会比 `len`），
`expected/diagnostics.json` 均为：

```json
[{ "code": "KERN-009", "severity": "error" }]
```

**输入的区分度设计**：4 个负例的 BIR 文档**互不相同**（表内容与被测字段都不同），
不存在「一个 fixture 复制四份」的空转。

---

## 2. 突变验证（6 项，全部红/绿）

**方法论**：改坏实现 → 必须变红；恢复 → 必须变绿。每项都实测执行并记录输出。
（沿用 GAP-006 的方法：不接受「跑通即通过」。）

### 2.1 四个负例的校验删除突变

| 突变 | 改动的实现 | conformance 的反应 | 结论 |
|---|---|---|---|
| **A** | 删 `field_types.go:311-315`（`unit` 查表校验分支） | `CONF-001 negative.unknown-unit: negative case unexpectedly passed` | ✅ 红 |
| **B** | 删 `field_types.go:291-295`（`currency` 查表校验分支） | `CONF-001 negative.unknown-currency: negative case unexpectedly passed` | ✅ 红 |
| **C** | `field_types.go:353` 的 `scale` override 上限校验改为 `if false` | `CONF-001 negative.scale-exceeds-unit: negative case unexpectedly passed` | ✅ 红 |
| **D** | 删 `field_types.go:171-176`（跨量纲同名单位校验，含 `continue`） | `CONF-001 negative.cross-dimension: negative case unexpectedly passed` | ✅ 红 |

**A 突变下的交叉验证**（证明 4 个负例各自独立、不是同一个总开关）：

```
cross-dimension        仍拒绝 ✓
scale-exceeds-unit     仍拒绝 ✓
unknown-currency       仍拒绝 ✓
```

⇒ 删掉 `unit` 查表校验**不会**让另外三个负例通过。四个负例分别守住四条独立规则。

### 2.2 golden 的两处突变

| 突变 | 改动的实现 | conformance 的反应 | 结论 |
|---|---|---|---|
| **E** | `field_expand.go:36` `integerStored` 开头加 `if true { return false }`（取消整数化） | `CONF-001 level2.unit_conversion: golden mismatch for …/backend.ir.yaml` | ✅ 红 |
| **F** | `field_types.go:72` `FieldScaleTables` 删掉 `effectiveTableScale` 查询，恒返回 `defaultScale` | `CONF-001 level2.unit_conversion: golden mismatch for …/backend.ir.yaml` | ✅ 红 |

**F 是本 golden 最关键的一条**：它证明「scale 来自表值」这一 MUST **被真实保护**，
而不是恰好与旧常量 2 一致。若输入只有一个 2 位币种，该突变**不会**让 golden 变红。

**恢复验证**：6 项突变全部还原后 `git diff --stat` 对 `field_types.go` 与
`field_expand.go` 均为空 ⇒ 源码回到批次 2 状态，本批次**未改动任何实现代码**。

---

## 3. golden 的断言范围与取舍理由

### 3.1 ⚠️ 为什么**不**放在 `conformance/level-2/procurement/`

RFC §7 批次 3 把 golden 范围写为 `conformance/level-2/procurement/`。
**实测该目录是死夹具**：

```
$ grep -n '"level-2"' internal/conformance/runner.go
167:  root := filepath.Join(opts.SuiteDir, "level-2", "quote-to-cash")
206:  negativeRoot := filepath.Join(opts.SuiteDir, "level-2", "negative")
247:  root := filepath.Join(opts.SuiteDir, "level-2", "lifecycle")
305:  root := filepath.Join(opts.SuiteDir, "level-2", "crud-search")
```

`runLevel2` 只硬编码 4 个路径，**`procurement/` 不在其中**；
`grep -rn "procurement" --include="*.go"` 仅 2 处命中，均为测试里的 `AppMeta{Name: "procurement"}`
字符串，**无路径引用**。

**突变验证（决定性证据）**：向 `procurement/expected/backend.ir.yaml` 追加一行垃圾后，
conformance 仍 **49/49、exit 0** ⇒ 该 golden 的比较路径**从未被执行**。
这同时解释了批次 2 报告的 B11（「golden 与产物有 `search_fields` 差异但仍全绿」）：
**根因就是这个套件没被加载，不是比较维度不同。**

⇒ 若按 RFC 字面把 golden 放进 `procurement/`，本批次会交付一个**永不执行的断言**，
且看不出任何区别（闸门照样绿）。**故改立新套件 `conformance/level-2/unit-conversion/`**
并接线到 `runLevel2`。这是 RFC §7「`procurement/` 内扩或新套件，实施批次决定」
所授权的第二个选项，且是唯一会产生实际约束力的选项。

### 3.2 golden 断言什么（4 条，逐条对应 MUST）

| # | 断言 | 对应 §2.4.1 MUST | golden 位置 |
|---|---|---|---|
| 1 | `money`/`quantity` → `bigint` | 物理展开（§4.4.1） | `backend.ir.yaml` |
| 2 | 卫星列保留 + `const_value` 不变 | `_unit` 语义变更（§4.4.2） | `backend.ir.yaml` |
| 3 | `scale` 缺省取表值（0/2/3 三档） | `scale` 降级为 override（§4.2） | `backend.ir.yaml` 的 `numeric.scale` |
| 4 | `decimal` 仍 `decimal(19,2)`、无 `numeric` 描述符 | `decimal` 不受影响（§4.4.4） | `backend.ir.yaml` |

**输入为何是 6 个字段而不是 1 个**——这是本 golden 的核心设计：

| 字段 | 表值 | 目的 |
|---|---|---|
| `price` (CNY) | scale 2 | 旧 `defaultScale` 也是 2 ⇒ **单独看它无法区分** |
| `yen_price` (JPY) | scale 0 | 「无小币种」，旧实现会错成 2 |
| `kwd_price` (KWD) | scale 3 | 「三小数」，旧实现会错成 2 |
| `weight` (kg) | scale 0 | quantity 侧 |
| `pieces` (cs) | scale 0 | `to_base: 12` 但 `scale: 0`（**证明 scale 与 to_base 是两个独立概念**） |
| `ratio` (decimal) | 无表 | 负向对照：整数化不得波及 `decimal` |

⇒ **三档 scale（0/2/3）同时在场**，使「读表」与「恒为 2」在产物上不可区分不了。
这正是突变 F 能被抓住的原因。

**实测的表值驱动力**（非推断）：

```
$ 把 KWD 的 scale 从 3 改成 1，重新编译
IR diff:        226c226  scale: 3 → 1
                297c297  scale: 3 → 1
FormRequest diff: * 1000) → * 10)
```

### 3.3 golden **不**断言什么，及理由

| 不断言 | 理由 |
|---|---|
| **换算结果**（`1 kg = 1000 g`） | **无产物承载物**。本编译器不生成换算表达式，`to_base` 无执行点（批次 2 报告 B8，已复核 grep 确认 0 命中）。断言它等于把编译器没有的能力编码成「预期行为」 |
| **`numeric.rounding` 的 7 个 mode** | 已由 `internal/render/pipeline/numeric_rounding_test.go` 覆盖（含 GAP-006 突变验证与 7 mode 逐一断言）。**重复即 DRY 违规** |
| **PHP 产物的 golden 文件** | 既有惯例中 conformance 只 golden IR（`lifecycle/acceptance/TestLifecycle.php` 是**不被 runner 读取**的说明性文件）。新增 PHP golden 属新惯例，超范围 |
| **`to_base` 本身的数值** | 它出现在 `business.ir.normalized.yaml` 里，但那是**被校验的输入回显**，不是换算的执行。断言它等于给「输入被正确解析」而非「换算正确」提供假象 |

**一句话取舍**：**断言「表被正确读取并改变了产物」，不断言「换算被执行」**——
后者编译器尚不具备。

---

## 4. B8 的处理（能验证 / 不能验证的明确划分）

lead 已实测 `to_base` 在 `internal/pass/`、`internal/render/` 中 0 命中（非测试）。
本批次复核确认，并据此划分：

### ✅ 能验证的（已验证）

| # | 事实 | 验证手段 |
|---|---|---|
| 1 | 表值驱动 `scale`（0/2/3 三档） | golden 突变 F（恒为 2 → 红） |
| 2 | 表值驱动 PHP 收窄的乘数（×100 / ×1000 / 不乘） | 实测 diff（§3.2） |
| 3 | `money`/`quantity` → `bigint` | golden 突变 E（取消整数化 → 红） |
| 4 | `decimal` 不受影响 | golden 断言 4 |
| 5 | 单位/币种必须能解析（否则 `KERN-009`） | 4 个负例 + 突变 A/B |
| 6 | `scale` override 不得超表值 | 负例 2 + 突变 C |
| 7 | 单位码不得跨量纲重名 | 负例 4 + 突变 D |
| 8 | `numeric.rounding` 缺失即加载失败 | 批次 2 已验（manifest `required`） |

### ❌ 不能验证的（**未**断言，理由如下）

| # | 不能验证的 | 根因 | 为何不补 |
|---|---|---|---|
| 1 | 「换算结果正确」 | 编译器不生成换算表达式，无执行点 | 补它 = **设计换算 API**（函数？DSL？），属新设计，超本批次范围 |
| 2 | 「换算不可整除时按 `rounding` 处理」 | 同上——没有换算就没有不可整除的余数 | 同上 |
| 3 | 「跨量纲换算被拒绝」 | 同上——`kg + ea` 在 IR 里无语法载体 | **故负例 4 改为断言前置条件**（单位码重名），见 §1 |
| 4 | `to_base` 的收敛性（两两可整除） | RFC §4.1.5 提「实施时必须校验」，但**当前无换算，故无可校验对象** | 登记为待换算 API 就绪后的任务 |

**我没有做的事**（明确声明）：**未**为 `to_base` 造任何产物消费点，
**未**新增换算表达式、换算函数或换算 DSL。那是批次 2 未完成的新增能力，不是本批次的验收项。

**若 owner 认为「换算结果的产物验证」是必须项**——请注意这是一个**设计决策**
（换算 API 该长什么样：`_convert(field, to_unit)` 函数？CEL 扩展？snapshot？），
不是本批次能自行选定的实现细节。**建议独立 RFC。**

---

## 5. acceptance 断言改写的破坏性影响面（实测：零破坏）

RFC §6.1 第 9、10 项要求把 `examples/procurement/acceptance/` 的
`100.50 → 10050`、`50.00 → 50`。**实测结论：本批次无需改写，且不应改写。**

### 5.1 根因：整数化的门控是「表能否解析」，不是版本号

`examples/procurement/business.ir.yaml:9` 是 `version: "0.3"`，**不含 `units:`/`currencies:`**
⇒ `integerStored`（`field_expand.go:36`）返回 false ⇒ 走原 `decimal(19, scale)` 分支。

### 5.2 实测证据一：产物逐字节零变化

```
$ git worktree add --detach /tmp/wt-pre02 ea717a8   # 批次 2 之前
$ /tmp/scc-pre02 compile examples/procurement -o /tmp/attr-pre02 …
$ /tmp/scc-b3     compile examples/procurement -o /tmp/attr03-now  …

$ diff -rq /tmp/attr-pre02/ir      /tmp/attr03-now/ir       # → 空
$ diff -rq /tmp/attr-pre02/backend /tmp/attr03-now/backend  # → 空
```

⇒ **IR 与 PHP 产物均逐字节一致。**

### 5.3 实测证据二：DB 列类型未变，故断言仍字面为真

```php
// /tmp/attr03-now/backend/database/migrations/…_create_suppliers_table.php:32
$table->decimal('credit_limit', 19, 2)->nullable();
// …_create_products_table.php:19,21,25
$table->decimal('list_price', 19, 2)->nullable();
$table->decimal('stock_level', 19, 2)->nullable();
$table->decimal('safety_stock', 19, 2)->nullable();
```

| acceptance 断言 | 列类型 | 状态 |
|---|---|---|
| `:37 assertJsonPath('credit_limit', 10000.50)` | `decimal(19,2)` | ✅ 仍为真 |
| `:45 assertEquals(10000.50, $supplier->credit_limit)` | `decimal(19,2)` | ✅ 仍为真 |
| `:101 assertJsonPath('stock_level', 50.00)` | `decimal(19,2)` | ✅ 仍为真 |
| `:108 assertEquals(50.00, $product->stock_level)` | `decimal(19,2)` | ✅ 仍为真 |
| `:178 assertEquals(42.42, $product->safety_stock)` | `decimal(19,2)` | ✅ 仍为真 |
| `:288 assertEquals(10.00, $line->qty)` / `:292 assertEquals(25.50, $line->unit_price)` | `decimal(19,2)` | ✅ 仍为真 |

### 5.4 结论与登记

**本批次对 `examples/procurement/acceptance/GeneratedProcurementTest.php` 零改动。**

⚠️ **如实登记的时序事实**：RFC §6.1 第 9、10 项描述的破坏性契约变化
（`100.50 → 10050`）**尚未在 acceptance 层落地**——因为整数化只对 BIR 0.4 生效，
而现有 acceptance 样例是 BIR 0.3。**该契约变化将在 `examples/procurement` 升级到
BIR 0.4 时才发生**，届时这 6 条断言必须改写（不是放宽）。
**本批次不提前改写**：提前改会使断言对当前产物**变成假的**，
那是「放宽断言换绿」的镜像形式——**用另一种方式破坏断言**。

> **未完成项**：把 `examples/procurement` 升到 BIR 0.4 并改写 acceptance 断言，
> 需先决定该样例是否要保留 `decimal` 字段（`safety_stock` 是 `decimal`，
> 不受整数化影响）。属独立任务。

---

## 6. MySQL 侧 7 个 mode 的逐项等价（**已实测**，关闭批次 2 未完成项 7）

**工具**：`mysql:8.0` 容器（`VERSION() = 8.0.46`，本批次实测启动成功）
+ `scc-acceptance-php:8.4`（PHP 8.4.26）。
**输入集**：`0.5, 2.5, -0.5, -2.5, 2.2, 2.7`（覆盖五成两侧与非五成）。

### 6.1 两侧实测输出

| `numeric.rounding` | PHP 实现 | PHP 实测 | MySQL 实现 | MySQL 实测 | 逐项一致 |
|---|---|---|---|---|---|
| `half_up` | `round($x,0,PHP_ROUND_HALF_UP)` | `1 3 -1 -3 2 3` | `ROUND(x)` | `1 3 -1 -3 2 3` | ✅ **6/6** |
| `half_even` | `round($x,0,PHP_ROUND_HALF_EVEN)` | `0 2 0 -2 2 3` | **无等价**（见 6.2） | — | ❌ **不可实现** |
| `half_down` | `round($x,0,PHP_ROUND_HALF_DOWN)` | `0 2 0 -2 2 3` | **无等价**（见 6.2） | — | ❌ **不可实现** |
| `toward_zero` | `(int) $x` | `0 2 0 -2 2 2` | `TRUNCATE(x,0)` | `0 2 0 -2 2 2` | ✅ **6/6** |
| `away_from_zero` | `$x<0?floor:ceil` | `1 3 -1 -3 3 3` | `IF(x=TRUNCATE,x,IF(x>0,CEIL,FLOOR))` | `1 3 -1 -3 3 3` | ✅ **6/6** |
| `floor` | `(int) floor($x)` | `0 2 -1 -3 2 2` | `FLOOR(x)` | `0 2 -1 -3 2 2` | ✅ **6/6** |
| `ceiling` | `(int) ceil($x)` | `1 3 0 -2 3 3` | `CEIL(x)` | `1 3 0 -2 3 3` | ✅ **6/6** |

### 6.2 ⚠️ `half_even` 与 `half_down` 在 MySQL 侧**不存在等价实现**（实测确认）

`half_even`（银行家舍入）候选穷举：

```sql
SELECT ROUND(0.5), ROUND(2.5), ROUND(1.5), ROUND(3.5), ROUND(-0.5);
-- 1, 3, 2, 4, -1     ← 这是 half_up，不是 half_even
```

**MySQL 8.0.46 的 `ROUND()` 是 half-up，无银行家模式。**
`half_even` 的期望输出（`0.5→0, 2.5→2`）与之不符，**任何 `ROUND` 变体都达不到**。
`half_down`（`0.5→0, 2.5→2, 2.7→3`）同样无单一函数对应——
`TRUNCATE` 给 `2.7→2`（错），`ROUND` 给 `0.5→1`（错）。

⇒ **这两个 mode 若要落到 DB 侧，必须自行构造表达式**（如
`IF(MOD(x,1)=0.5, IF(MOD(CAST(x AS SIGNED),2)=0, x, x+SIGN(x)), ROUND(x))`），
**且该表达式未被实测**。这正是 RFC §10.2 第 2/3 项与 §10.3 第 4 项的实测确认。

### 6.3 `away_from_zero` 的 MySQL 侧需组合式（但已逐项实测一致）

MySQL 无单一函数对应「远离零进位」，需组合：

```sql
CAST(IF(x = TRUNCATE(x,0), x, IF(x > 0, CEIL(x), FLOOR(x))) AS SIGNED)
```

**6 个输入点逐项实测**（补测完成）：

| 输入 | 0.5 | 2.5 | -0.5 | -2.5 | 2.2 | 2.7 |
|---|---|---|---|---|---|---|
| PHP `$x<0?floor:ceil` | 1 | 3 | -1 | -3 | 3 | 3 |
| MySQL 组合式 | 1 | 3 | -1 | -3 | 3 | 3 |

⇒ **6/6 一致**。但**该组合式是本报告构造的**，不是 MySQL 内置，
且**未在极端值（大数、极小小数）上验证** ⇒ 记为「6 个输入点一致」，**不声称完全等价**。

### 6.4 结论

- **5 个 mode（`half_up` / `toward_zero` / `floor` / `ceiling` / `away_from_zero`）在 MySQL 与 PHP 两侧逐项一致（6/6）**；
  其中 `away_from_zero` 需组合式（MySQL 无内置），且未在极端值上验证。
- **`half_even` / `half_down` 在 MySQL 侧不可实现**——**新实测发现**。
- ⇒ **「舍入必须由 target 显式声明」这一决策得到本轮实测的再次支持**：
  若在 DB 侧舍入，`half_even` 无路可走；若在语言侧舍入，须逐 mode 验证。
- **对本批次实现的影响：无。** 当前舍入的唯一消费点是 PHP 侧的
  `prepareForValidation()`（批次 2 结论），7 个 mode 全部实测有 PHP 等价。
  本报告不改变任何实现。

---

## 7. 检查数：改前改后

| 项 | 改前 | 改后 | 增量 |
|---|---|---|---|
| **核心累计检查（`TestLevel2CumulativeSuite`）** | 44 | **49** | **+5** |
| **扩展合计（`TestPresentationExtensionSuite`）** | 62（44+18） | **67**（49+18） | +5 |
| `runner.go` 中的 `recordPass` | 9 处 `level2.*` | 10 处 | +1 |
| `conformance/level-2/negative/` 目录数 | 10 | **14** | +4 |

**增量的构成**（每项都实测确认会真的计数）：

```
$ ls conformance/level-2/negative/ | wc -l          → 14
$ /tmp/scc-b3 conformance | grep -c "✓ negative\."  → 29   (14 + 15 个 level-1)
$ /tmp/scc-b3 conformance | grep -c "✓"            → 49
```

⚠️ **一个容易漏算的事实**：`runDiagnosticCases`（`runner.go:566`）对
**每个**负例目录调一次 `pass(name)` ⇒ **每个负例目录各贡献一个检查**。
故 4 个负例 = +4，不是 +1。lead 的任务描述预期「44 + 1 = 45」，
**实际是 44 + 4 + 1 = 49**。这是核对后的修正，不是偏差。

---

## 8. 硬闸门（提交前实测输出）

```
$ go build -o /tmp/scc-b3 ./cmd/scc
$ /tmp/scc-b3 conformance
conformant: BM Spec 0.3.0-rc.1 Level 2
  checks: 49
  ✓ declaration
  …
  ✓ level2.lifecycle
  ✓ level2.unit_conversion
exit=0
```

✅ **49/49、exit 0**（改前 44/44、exit 0；**未新增失败，未改变既有失败原因**）。

```
$ go clean -testcache && go test ./...
ok  cmd/scc                      ok  internal/pass
ok  internal/bir                 ok  internal/pattern
ok  internal/buildinfo           ok  internal/presentation
ok  internal/compile             ok  internal/projection
ok  internal/conformance         ok  internal/render
ok  internal/diagnostic          ok  internal/render/pipeline
ok  internal/expression          ok  internal/sra/golden
=== FAIL count: 0 ===
```

✅ **14 包全绿、0 处失败**（与基线一致）。

**漂移守卫专项**（批次 1 验收②）：
`TestSchemaContractMatchesRuntimeEnforcer`、`TestPositiveSamplesValidate`、
`TestReleaseClausesHaveCoverage`、`TestSpecMarkdownLinksResolve` 均 `ok`
——新套件的 `business.ir.yaml` 被 `TestPositiveSamplesValidate` 扫描并通过；
`spec/02-kernel.md` 的链接与 COVERAGE 映射仍自洽。

**gofmt**：只对改过的两个文件核验，**改前改后均干净**：

| 文件 | 改前 | 改后 |
|---|---|---|
| `internal/conformance/runner.go` | 干净 | 干净 |
| `internal/conformance/runner_test.go` | 干净 | 干净 |

`internal/render/pipeline/crud_backend_vm.go` 与 `internal/tir/types.go`
（HEAD 上本就不干净）**本批次完全未触碰**。

---

## 9. 发现

| # | 发现 | 归属 / 处置 |
|---|---|---|
| **B13** | **`conformance/level-2/procurement/` 是死夹具**：runner 从不加载该路径，**其 golden 从未被比较**。突变验证：往其 `expected/backend.ir.yaml` 追加垃圾后 conformance 仍 49/49。**这解释了批次 2 报告 B11 的根因**（不是「比较维度不同」，而是「根本没比较」） | ✅ 本批次**已绕过**（另立并接线新套件）。**建议独立短任务**：要么把 `procurement/` 接线，要么删掉它与 `spec/02-kernel.md:353` / `docs/field-type-system.md:51` 的虚假引用。⚠️ **`spec/02-kernel.md:353` 的 Traceability 行把 `conformance/level-2/procurement/` 列为 RFC-0015 的 Test 证据——那也是不生效的** |
| **B14** | **负例目录中的 `manifest.yaml` 不被 runner 读取**：`negative/procurement-version-mismatch/manifest.yaml` 存在但 `runDiagnosticCases` 只读 `input/` 与 `expected/diagnostics.json`。**它是说明性文件，不构成断言** | **如实登记**。本批次的 4 个负例**不建** `manifest.yaml`（与 `crud-search` 一致，YAGNI）。建议独立短任务核实它是否曾生效 |
| **B15** | **MySQL 侧 `half_even` 与 `half_down` 无等价实现**（本轮实测，§6.2）。批次 2 只登记了 `half_even`，**`half_down` 是新发现** | **回填 `RFC-0017 §10.2/§10.3`** 第 2/3/4 项可标注为「已实测：不可实现」。**对本批次实现无影响**（唯一消费点在 PHP 侧，7 mode 均有 PHP 等价） |
| **B16** | **`internal/pass` 对 `integerStored` 门控零测试**：`grep -rn "integerStored\|bigint\|BIRVersion04" internal/pass/*_test.go` → **0 命中**。批次 2 的 Go 测试覆盖的是「给定已构造的 BackendIR，renderer 是否渲染 bigint」，**未覆盖「BIR 0.4 文本 → BackendIR 的门控判定」** | ✅ 本批次的 golden 突变 E **恰好补上了这一段**（取消整数化 → golden 红）。这是本 golden 除 conformance 计数外的额外价值 |
| **B17** | `internal/render/pipeline/numeric_rounding_test.go:44` 的 `AppMeta{Name: "procurement"}` 与 `examples/procurement` 同名，易被误读为「该测试基于 procurement 样例」。**实际是手构的 `narrowingBackendIR()`**，与样例无关 | 仅记录，不改（改名会扩大 diff） |

---

## 10. 未完成项

| # | 未完成 | 原因 / 归属 |
|---|---|---|
| 1 | **`to_base` 的产物级消费点** | 批次 2 的 B8。需先设计换算 API（函数 / DSL / snapshot），**建议独立 RFC**。本批次**未越界实现** |
| 2 | **「换算结果正确」与「跨量纲换算被拒绝」的断言** | 同上。**故负例 4 改为断言前置条件**（单位码跨量纲重名），已在 §1/§4 说明 |
| 3 | **`examples/procurement` 升 BIR 0.4 + acceptance 断言改写** | 本批次实测其产物逐字节未变（§5），**提前改写会使断言变假**。需先决定 `safety_stock`（`decimal`）等字段的归属。属独立任务 |
| 4 | **`procurement/` 死夹具的处置** | 见 B13。建议独立短任务 |
| 5 | **前端（`vue` / `vue-cap`）的 `numeric.rounding` 消费点** | 批次 2 的 B7。需先定前端金额输入契约（用户输 `100.50` 还是 `10050`？），**产品决策** |
| 6 | **`away_from_zero` 在 MySQL 侧的构造式** | 已补测 6 个输入点，与 PHP **6/6 一致**（§6.3），但该组合式是本报告构造的而非内置，**未在极端值上验证**。当前无 target 在 DB 侧舍入，故无实际影响 |
| 7 | **`half_even` / `half_down` 的 MySQL 侧构造式** | 见 B15。已确认**不存在单一函数等价**；若日后需要，须自行构造并实测 |

---

## 11. 回退

单个 commit 可 revert：

- **revert 后**：`conformance/level-2/negative/` 少 4 个目录、`unit-conversion/` 消失，
  `level2.unit_conversion` 检查消失 ⇒ 检查数回到 **44**。
- **revert 后仍需改**：`runner_test.go` 的两个计数（否则测试红——这是**有意的耦合**，
  与批次 2 的 `numeric.rounding`↔`required` 耦合同型）。
- **revert 不影响**任何 BIR 0.3 产物（本批次**未改任何实现代码**，§2.2 已证）。

---

## 12. 提交

单个 commit，**逐个 pathspec**（绝不用目录或 `-A`）：

```
conformance/level-2/COVERAGE.md
conformance/level-2/negative/cross-dimension/expected/diagnostics.json
conformance/level-2/negative/cross-dimension/input/business.ir.yaml
conformance/level-2/negative/scale-exceeds-unit/expected/diagnostics.json
conformance/level-2/negative/scale-exceeds-unit/input/business.ir.yaml
conformance/level-2/negative/unknown-currency/expected/diagnostics.json
conformance/level-2/negative/unknown-currency/input/business.ir.yaml
conformance/level-2/negative/unknown-unit/expected/diagnostics.json
conformance/level-2/negative/unknown-unit/input/business.ir.yaml
conformance/level-2/unit-conversion/expected/backend.ir.yaml
conformance/level-2/unit-conversion/expected/business.ir.normalized.yaml
conformance/level-2/unit-conversion/expected/capability.ir.yaml
conformance/level-2/unit-conversion/expected/diagnostics.json
conformance/level-2/unit-conversion/expected/frontend.ir.yaml
conformance/level-2/unit-conversion/input/business.ir.yaml
internal/conformance/runner.go
internal/conformance/runner_test.go
spec/02-kernel.md
docs/planning/integrate-sc-mini/reports/RFC-0017-batch3-conformance.md
```

⚠️ **明确排除**（工作区中存在但**不属于本批次**）：
`AGENTS.md`（M）、`docs/patterns/i18n.md`（M）、`AGENTS-01.md`（??）、
`docs/planning/integrate-sc-mini/reports/RESOURCES-field-probe.md`（??）、
`docs/planning/integrate-sc-mini/reports/S3-0-search-crud-merge-analysis.md`（??）
—— 前三项是并行的 memory/i18n 工作，末两项是其他 worker 的报告。
