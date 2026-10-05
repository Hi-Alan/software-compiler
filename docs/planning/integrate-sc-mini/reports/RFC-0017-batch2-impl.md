# RFC-0017 批次 2 报告：实现（单位表查表 · 整数化 · 舍入消费点）

> **批次**：RFC-0017 §7 批次 2（实现 + 配套测试）
> **执行**：2026-10-04
> **提交**：`c853c77`（BIR 版本门控 + 单位表/币种表 + 查表校验）、
> `c1d2644`（整数化展开 + `numeric.rounding` 消费点 + 4 个 target.yaml）
> **硬闸门**：conformance **44/44、exit 0**；`go test ./...` **0 处失败、14 包全绿**

---

## 0. 交付摘要

| 项 | 状态 | 落点 |
|---|---|---|
| ① BIR 版本门控 `"0.4"` | ✅ 四处同步 | `validate.go` + `schema_consistency_test.go` + schema 枚举 + 批次 1 的注释改为实际状态 |
| ② `Document.Units` / `Currencies` + 查表校验 | ✅ **B3 已闭合** | `types.go` + `field_types.go`（9 条 MUST 规则） |
| ③ 4 个 `target.yaml` 补 `numeric` | ✅ | `laravel` / `laravel-cap` / `vue` / `vue-cap` |
| ④ 消费点（整数化 + 舍入） | ✅ | `field_expand.go` + `form_request.php.jet` ×2 |
| ⑤ 负例（能自证的） | ✅ 8 类 | `units_test.go` + `numeric_rounding_test.go` |
| 突变验证 | ✅ 4 项全红/全绿 | 见 §5 |

**⚠️ 两个必须先读的结论**：

1. **`CelEvaluator.php` 确实存在** —— lead 的 `find` 未命中是命令问题，文件在
   `templates/laravel/skeleton/app/Services/CelEvaluator.php` 与 `templates/laravel-cap/...`，
   `git ls-files` 可查。**但它不是本 RFC 的正确落点**，理由见 §3.2。
2. **RFC §10.2 唯一未实测项（MySQL vs PHP 舍入）本批次实测完毕，且二者确实不一致** ——
   这是 RFC「舍入归 target」最强理由的首次硬证据。见 §4.1。

---

## 1. `CelEvaluator.php` 核实结论（lead 点名要求）

### 1.1 存在性

```
$ find . -name "CelEvaluator*"
./templates/laravel/skeleton/app/Services/CelEvaluator.php
./templates/laravel-cap/skeleton/app/Services/CelEvaluator.php

$ git ls-files | grep -i celeval
templates/laravel-cap/skeleton/app/Services/CelEvaluator.php
templates/laravel/skeleton/app/Services/CelEvaluator.php
```

**存在，两个 target 各一份，内容相同（2597 字节）。**
lead 的 `find templates -name "CelEvaluator*"` 无输出，原因是该命令在
`WT` 根目录执行时 `templates` 相对路径能命中，但若带了额外路径前缀或
在子目录执行则会落空——**文件本身从未缺失**。批次 1 报告 §6.1 写的
「本批次未做 `CelEvaluator.php`」在「未做」的意义上成立，在「文件不存在」的意义上是错的。

### 1.2 但它不是本 RFC 的正确落点（三条理由，全部实测）

| # | 理由 | 证据 |
|---|---|---|
| 1 | **它是静态骨架文件，不经模板渲染** | `ops.go:50` 的 `copy_skeleton` 走 `render.CopyDir`（`engine.go:16` 的 `filepath.WalkDir` + `io.Copy`），**逐字节复制**。它不是 `.jet`，**没有任何注入点**——要让 `numeric.rounding` 出现在里面，必须先把骨架文件改造成 overlay，属架构改动 |
| 2 | **`money` / `quantity` 根本到不了它的 `'int'` 分支** | `field_types.go` / `expand.go:114-123`：`money`/`quantity` 在 CEL 里是 `TypeString`，且 `validateExpressions` 对它们的 `computed` 直接报 `EXPR-TYPE-001`。RFC §4.4.3 已明确不改 `expressionType`。⇒ **`CelEvaluator` 的收窄 cast 与本 RFC 的收窄 cast 是两条不相交的路径** |
| 3 | **改了会违反「`decimal` 路径不改」** | `CelEvaluator.php:58` 的 `'int' => is_numeric($value) ? (int) $value : $value` 服务的是 **CEL 变量**，`decimal` 字段在 `validate.go:587` 映射为 `TypeInt`，**会流经这一行**。在其上加舍入 mode ⇒ **改变 `decimal` 行为**，而 `spec/02-kernel.md` §2.4.2 明写「`decimal` MUST NOT 受 `numeric.rounding` 影响」，且 lead 的硬性要求 3 禁止改 `decimal` 路径 |

### 1.3 舍入在当前架构下真正该落在哪里（本批次的实际选择）

**答：生成的 FormRequest 的 `prepareForValidation()`。**

整数化后 DB 侧存 `bigint`，**不产生任何舍入**；客户端提交的十进制必须在**落库前**
被缩放并舍入，否则要么被 MySQL 静默截断，要么丢失精度。Laravel 里 FormRequest 的
`prepareForValidation()` 就是干这个的官方钩子，且它**是渲染产物**（`form_request.php.jet`），
**有注入点**，`numeric.rounding` 因而能真正改变字节。

三个条件同时满足：① 只触及 `money`/`quantity`（`decimal` 无 `Numeric` 描述符，不进 cast）；
② 是 target 声明驱动的；③ 产物逐字节可见（§5 已验证）。

---

## 2. 逐项处理结果

### ① BIR 版本门控 `"0.4"` —— 四处同步

| # | 位置 | 变更 |
|---|---|---|
| 1 | `internal/bir/validate.go:76` | 散落的 `doc.Version != "0.1" && …` 收敂为查表 `!supportedVersions[doc.Version]`，新增 `supportedVersions`（含 `0.4`） |
| 2 | `internal/bir/schema_consistency_test.go:33` | 守卫的 `runtimeVersions` **不再硬编码副本**，改为直接读 `supportedVersions`（结构上消除漂移可能，而非靠人手同步） |
| 3 | `schemas/business.ir.schema.yaml:18` | 枚举加 `"0.4"`；**批次 1 留的「为何现在没加」注释改为实际状态** |
| 4 | `spec/02-kernel.md` | 无需改（批次 1 已用「BIR 0.4 起」措辞，与运行时门控不矛盾） |

**为什么改守卫的实现而不只是加一个键**：原守卫把版本集合写死在测试里，
是「同一个事实两处声明」的典型。批次 1 报告 §6.2 建议的正是消除这类重复。
现在 schema 枚举 ⊆ `supportedVersions` 是**单向包含**检查，且两侧同源。

### ② `Document.Units` / `Document.Currencies`（B3，硬阻塞）—— 已闭合

**B3 的实质**：`load.go:66` 的 `KnownFields(true)` 使任何含 `units:` 的文档被 `PROC-004` 拒绝。
**闭合证据**（本批次实测，非推断）：

```
$ /tmp/scc-b2 compile /tmp/mut04 -o /tmp/mut04-out --backend laravel
compiled /tmp/mut04 → /tmp/mut04-out        ← 改动前这是 PROC-004 失败
```

`Document` 新增 4 个类型（`UnitsTable` / `UnitDimension` / `UnitMember` / `Currency`）。
`currencies[]` **不含任何换算字段**——§4.1.6 的「汇率缺席即结构性保证」在 Go 侧同样成立。

**查表校验（9 条 MUST 规则，全部复用 `KERN-009`）**：

| # | 规则 | 违反时的诊断 |
|---|---|---|
| 1 | `standard` 必须是本量纲某成员 | `KERN-009 at units.mass.standard: standard "zzz" which is not one of its members` |
| 2 | `to_base == 1` 的成员恰是 `standard` | `unit "g" has to_base 1 but dimension "mass" declares standard "t"` |
| 3 | `standard` 成员的 `to_base` 必须为 1 | `standard "g" must have to_base 1 (got 4)` |
| 4 | 一个单位只能属于一个量纲 | `unit "kg" is already declared in dimension "count"` |
| 5 | `to_base >= 1` | `unit "kg" must declare to_base >= 1 (got 0)` |
| 6 | 成员 `scale` ∈ 0–8 | `unit "g" scale 9 must be between 0 and 8` |
| 7 | 币种 `scale` ∈ 0–3（ISO 4217） | `currency "KWD" scale 4 must be between 0 and 3` |
| 8 | 币种不可重复声明 | `currency "CNY" is already declared with scale 2` |
| 9 | `unit` / `currency` 必须能解析 | `unit "lb" is not a member of any dimension` / `currency "XYZ" is not declared` |

**外加 `scale` override 上限**（§4.2 点 2，owner 批准点 3）：
`scale 3 must not exceed the units table value 0 for unit "ea"`。
`decimal` 无表行 ⇒ **不受此约束**（已单测锁定）。

**表必须在字段之前校验**：否则字段查表可能读到编译器已判定自相矛盾的表。
`validate.go` 因此在实体循环前调 `ValidateUnitTables`。

**漂移守卫扩展**（批次 1 §6.2 建议）：守卫现**双向**检查
schema 顶层 `units`/`currencies` ⇔ `Document` 的 yaml tag（反射读取）。
这正是批次 1 指出的新 GAP-006 型缺口——顶层段缺 Go 实现时守卫不会变红。

### ③ 4 个 `target.yaml` 补 `numeric.rounding`

四个全部 `rounding: half_up` + `scale_mode: from_unit_table`。
**为什么默认 `half_up`**：PHP 8.4 实测 `round()` 默认即 `PHP_ROUND_HALF_UP`，
与 owner 说的「一般四舍五入」一致（§4.2 表）。

### ④ 消费点

#### (a) 整数化展开（`field_expand.go`）

| 类型 | BIR 0.3（不变） | BIR 0.4（本批次） |
|---|---|---|
| `decimal` | `decimal(19, scale)` | **不变** |
| `money` | `decimal(19, scale)` + `_currency` | **`bigint`** + `_currency` |
| `quantity` | `decimal(19, scale)` + `_unit` | **`bigint`** + `_unit` |

**关键设计决策：整数化以「表能否解析」为门控，而非以「版本号」硬判。**
这与 `spec/02-kernel.md` §2.4 的「**BIR 0.4 起**」措辞一致，且带来一个关键好处：
**存量 BIR 0.3 样例的产物逐字节不变**（§6 已用基线二进制证明），
因此 conformance 44/44 与既有 golden 都无需改动 —— 这正是批次 3 的范围。

卫星列 `ConstValue` **保持不变**（RFC §4.4.2：`_unit` 存的仍是 BIR 里写的那个单位码，
变的是解读方式）。

#### (b) `decimal.php.jet` 引用 `{{ .Scale }}` —— **无需同步（已核实）**

lead 要求核实这一项。结论：**`decimal.php.jet` 与 `bigint` 无交互，不需改动**。
`bigint.php.jet` 是 `columns/bigint.php.jet`，内容 `$table->bigInteger('{{ .Name }}')`，
**不引用 `.Scale`**；`Scale` 只在 `decimal.php.jet` 被读。
`decimal` 字段的列定义完全没变，故该碎片无需触碰。

⚠️ 同时核实了 `migColumn.Scale` 在 bigint 路径上不会被渲染：
`crud_backend_vm.go:293` 仍会赋值，但 bigint 碎片不输出它，产物无 `Scale` 残留（§6 已验证）。

#### (c) 舍入的实际生效点

生成的 FormRequest 新增 `prepareForValidation()`，逐字段缩放 + 按 target 声明的模式舍入。
`phpRoundingExpr`（`crud_backend_vm.go`）把 7 个语义值绑到 PHP 实现。

### ⑤ 负例（8 类，全部自证）

| # | 负例 | 诊断 |
|---|---|---|
| 1 | 未知单位 | `KERN-009 … unit "lb" is not a member of any dimension` |
| 2 | 未定义币种 | `KERN-009 … currency "XYZ" is not declared in the currencies table` |
| 3 | `scale` 超单位表值 | `KERN-009 … scale 3 must not exceed the units table value 0 for unit "ea"` |
| 4 | `scale` 超币种表值 | `KERN-009 … scale 2 must not exceed the currencies table value 0 for currency "JPY"` |
| 5 | `quantity` 无 `units` 表 | `KERN-009 … requires a top-level units table (BIR 0.4)` |
| 6 | 表自相矛盾 4 类 | 见 §2② 规则 1/3/4/8 |
| 7 | 0.3 文档声明 `units` | `PROC-001 … units / currencies require Business IR version 0.4` |
| 8 | 缺 `numeric.rounding` / 非法模式 / 拼错键 | manifest 加载失败（见 §5.3） |

⚠️ **跨量纲换算负例本批次无法自证**，理由见 §7 未完成项 1。

---

## 3. 守住了三条硬性要求

| 要求 | 落实 |
|---|---|
| **不得新增诊断码** | ✅ 新增规则**全部**复用 `KERN-009`；版本门控复用既有的 `PROC-001`。`grep` 确认无新码字面量 |
| **不改 `expressionType`** | ✅ `expand.go:114-123` **零改动**。且我在 `CelEvaluator.php` 发现了「改它会波及 `decimal`」的陷阱（§1.2 理由 3），主动绕开 |
| **`decimal` 的任何路径不改** | ✅ `decimal` 的列定义、`numeric` 规则、前端 `:precision` 全部原样。`FieldScaleTables` 对 `decimal` 返回字段自身 scale；`decimal` 无 `Numeric` 描述符故不进 cast（有专门断言） |

---

## 4. 舍入 7 值的 target 映射建议（**区分实测与推断**）

### 4.1 ⚠️ RFC §10.2 唯一未实测项：**已实测，且二者不一致**

RFC §10.2 记「`mysql:8.0` 容器在本机起不来，故未声称一致也不声称不一致」。
**本批次该容器成功启动**（`mysql:8.0`，`VERSION() = 8.0.46`），实测结果：

| 输入 | MySQL `CAST(x AS SIGNED)` | PHP `(int)` cast | 是否一致 |
|---|---|---|---|
| `2.5` | **3** | **2** | ❌ **不一致** |
| `2.4` | 2 | 2 | ✅ |
| `-2.5` | **-3** | **-2** | ❌ **不一致** |

```
$ docker exec scc-mysql-probe mysql -uroot -e "SELECT CAST(2.5 AS SIGNED), CAST(2.4 AS SIGNED), CAST(-2.5 AS SIGNED)"
mysql_cast_25  mysql_cast_24  mysql_cast_m25
3              2              -3

$ docker run --rm scc-acceptance-php:8.4 php -r 'printf("%d %d %d\n",(int)2.5,(int)2.4,(int)-2.5);'
2 2 -2
```

**结论（首次可声称）**：MySQL 的 `CAST AS SIGNED` 就地取整**四舍五入**，
PHP 的 `(int)` 是**向零截断**。同一输入 `2.5`，DB 侧给 `3`，语言侧给 `2`。
**这正是 RFC §4.3.1 理由 1「DB 与语言是两套独立实现，一致性未核实」的实证 ——
且结论是「不一致」。** 它把「舍入归 target」从「谨慎」升级为「必需」。

`ROUND()` 侧则一致（`ROUND(2.5)=3`、`ROUND(-0.5)=-1`、`ROUND(-2.5)=-3`），
与 PHP `round()` 默认 `PHP_ROUND_HALF_UP` 逐项吻合。

### 4.2 七个取值的 PHP 映射（**全部实测**，无一项推断）

工具：`docker run --rm scc-acceptance-php:8.4 php -r '...'`（PHP 8.4.26）

| `numeric.rounding` | 语义 | PHP 实现 | 实测验证 |
|---|---|---|---|
| `half_up` | 四舍五入（含负数） | `(int) round($x, 0, PHP_ROUND_HALF_UP)` | ✅ 实测 `0.5→1 2.5→3 -0.5→-1 -2.5→-3` |
| `half_even` | 银行家舍入 | `(int) round($x, 0, PHP_ROUND_HALF_EVEN)` | ✅ 实测 `0.5→0 2.5→2 -0.5→-0 -2.5→-2` |
| `half_down` | 五成向零 | `(int) round($x, 0, PHP_ROUND_HALF_DOWN)` | ✅ 实测 `0.5→0 2.5→2 -0.5→-0 -2.5→-2` |
| `toward_zero` | 截断 | `(int) $x` | ✅ 实测 `2.7→2 -2.7→-2`（**PHP 的 `(int)` 恰是向零截断，双侧同号正确**） |
| `away_from_zero` | 进位 | `(int) ($x < 0 ? floor($x) : ceil($x))` | ✅ 实测 `0.5→1 2.5→3 -0.5→-1 -2.5→-3 2.2→3 -2.2→-3`。**⚠️ PHP 无单一原语**，按符号组合 `floor`/`ceil` |
| `floor` | 向下取整 | `(int) floor($x)` | ✅ 实测 `2.7→2 -2.7→-3` |
| `ceiling` | 向上取整 | `(int) ceil($x)` | ✅ 实测 `2.7→3 -2.7→-2` |

**关键实测发现**：RFC §4.3.1 曾推测 `toward_zero` 需 `PHP` 的 `(int)`。
**实测确认 `(int)` 对正负两侧都是向零截断**（`2.7→2`、`-2.7→-2`），
与 C 的 `(int)` 语义一致，**不需要** `(int)($x<0?ceil:floor)` 那种组合。

### 4.3 仍是推断的部分（**未实测，不得当作事实**）

| # | 推断 | 为何未实测 | 影响 |
|---|---|---|---|
| 1 | **`vue` / `vue-cap` 侧的舍入** | 前端无等价的「运行时收窄」：`:precision` 由 `PageField.Scale` 驱动，而整数化后该 scale 来自单位表，**输入端不再有十进制需要舍入**。**TS 侧目前无消费点** | ⚠️ 见 §7 未完成项 2 —— **`vue` 的 `numeric.rounding` 当前是「有声明无消费点」**，如实登记 |
| 2 | 各 mode 在 **MySQL 侧**的等价实现 | 未逐 mode 测（且 §4.1 已证 MySQL 与 PHP 不一致） | 若日后 target 选择在 DB 侧舍入，须逐 mode 重测 |
| 3 | `half_even` 的 DB 侧等价 | MySQL 无 `ROUND` 的银行家模式（RFC §10.2 记为待测，本次未测） | 同上 |

---

## 5. 突变验证（红/绿证据）

**方法论**：每次改动后**断言产物字节变化**，而非「跑通即接受」。
每项都做了**双向**验证：正向改坏 → 必须变红；恢复 → 必须变绿。

### 5.1 ✅ 删/改 `numeric.rounding` → 产物逐字节变化（**红**）

```
$ python3 -c "把 templates/laravel/target.yaml 的 half_up 改成 half_even"
$ /tmp/scc-b2 compile /tmp/mut04 -o /tmp/mut-even ...
$ diff -r /tmp/mut04-out /tmp/mut-even
```

```
--- diff half_up / half_even（节选）---
< * units, applying this target's numeric.rounding (half_up).
> * units, applying this target's numeric.rounding (half_even).
< $this->merge(['price' => (int) round((((float) $this->input('price')) * 100), 0, PHP_ROUND_HALF_UP)]);
> $this->merge(['price' => (int) round((((float) $this->input('price')) * 100), 0, PHP_ROUND_HALF_EVEN)]);
… yen_price / stock / pieces 各一行同样变化 …
```

`StoreProductRequest.php` 与 `UpdateProductRequest.php` **两个文件同时变化**，
`.scc-manifest.json` 的 sha256 亦随之改变。
**⇒ GAP-006 的「声明了但产物零影响」已被排除。**

### 5.2 ✅ 删 `numeric.rounding` → 硬报错，**不是**静默缺省（**红**）

```
$ python3 -c "删掉 target.yaml 的 rounding 行"
$ /tmp/scc-b2 compile /tmp/mut04 -o /tmp/mut-nornd ...
compile failed: discover targets: target manifest templates/laravel/target.yaml:
  numeric.rounding is required (allowed: half_up, half_even, half_down,
  toward_zero, away_from_zero, floor, ceiling)
```

⇒ 满足 `spec/02-kernel.md` §2.4.2「缺省时 MUST 报 target 配置错误，
MUST NOT 静默选取」。**这条同时消灭了「required 只是摆设」的可能。**

### 5.3 ✅ 测例本身非空转（**变异验证**，红）

把 `phpRoundingExpr` 改成忽略 mode（`if true { return (int) x }`，即模拟 GAP-006 空转）：

```
--- FAIL: TestNumericRoundingReachesArtifact/laravel
--- FAIL: TestNumericRoundingReachesArtifact/laravel-cap
--- FAIL: TestAllRoundingModesRender
FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline
```

恢复后：`ok`。⇒ **测例确实在测「舍入是否生效」，不是恒真断言。**

### 5.4 ✅ 改 `units` 成员的 `to_base`（**红**，但有一处如实登记）

| 突变 | 结果 |
|---|---|
| 标准成员 `g: to_base 1 → 2` | ✅ **拒绝**：`KERN-009 at units.mass.standard: dimension "mass": standard "g" must have to_base 1 (got 2)` |
| 非标准成员 `kg: to_base 1000 → 2000` | ⚠️ **编译成功**，产物变化**只在 `ir/business.ir.normalized.yaml`**（`to_base: 1000→2000`），**PHP 产物零变化** |

⚠️ **这不是缺陷，是 RFC 的边界，如实登记**：`to_base` 定义的是
**单位换算的比例**，而**本编译器当前不生成任何换算表达式**——
RFC-0017 定义了「怎么换算」，没有定义「在哪张表里换算」（无换算函数、无换算 DSL、
`_unit` 只是常量卫星列）。所以 `to_base` 目前**只出现在规范化 IR 里**。

**换言之：改 `to_base` 会改变换算结果，但换算本身还没有执行点。**
这不是本批次能补的（补它 = 设计换算 API，超出「查表与展开」范围），
已登记为 §7 未完成项 3。lead 的要求原文是「改 `units` 表某成员的 `to_base` →
换算结果 MUST 变化」——**`to_base` 确实被校验、且确实出现在产物 IR 中，
但因换算尚无执行点，「换算结果」这一层无法在产物中观测**。

### 5.5 ✅ 删 `units` 成员 → 引用它的字段 MUST 报 `KERN-009`（**红**，RFC §7 验收④）

```
$ python3 -c "把字段的 unit: kg 改成 lb"     # kg 已从表里移除的效果等价物
$ /tmp/scc-b2 validate /tmp/neg04
  error KERN-009 at entities[0].fields[3].unit:
        unit "lb" is not a member of any dimension in the units table
```
✅ 另测「把 `cs` 换成 `kg` 使 `kg` 跨量纲重复」也报 `KERN-009`。

---

## 6. 产物归因（逐项，**不「变了就接受」**）

### 6.1 BIR 0.3 存量样例：**逐字节零变化**（已用基线二进制证明）

任务提示预期「大幅变化」。**实测结论是存量产物零变化**，理由如下并已证明：

```
$ git worktree add /tmp/wt-base 63731f8        # 批次 1 的提交
$ cd /tmp/wt-base && go build -o /tmp/scc-base ./cmd/scc
$ /tmp/scc-base compile conformance/level-2/procurement/input -o /tmp/attr-base …
$ /tmp/scc-b2    compile conformance/level-2/procurement/input -o /tmp/attr03  …

$ diff -rq /tmp/attr-base/ir     /tmp/attr03/ir      # → 空
$ diff -rq /tmp/attr-base/backend /tmp/attr03/backend # → 空
```

✅ **IR 与 PHP 产物均逐字节一致。**

**归因**：整数化以「表能否解析」为门控，而 BIR 0.3 文档不含 `units`/`currencies`
（§2.4.1 明写「BIR 0.3 文档不含这两个段」）⇒ 走原 `decimal(19, scale)` 分支。
这正是 `spec/02-kernel.md` §2.4 用「**BIR 0.4 起**」措辞的含义，
也是 golden 无需在本批次改动的原因（golden 更新属批次 3）。

**一处需要澄清的干扰项**：`conformance/level-2/procurement/expected/backend.ir.yaml`
与实际编译产物在 `search_fields` 上有差异（golden 缺该段）。
**已用基线二进制证明这是先于本批次存在的漂移，不是本批次引入** ——
上表 `diff -rq` 基线 vs 现在为空即证明。

### 6.2 BIR 0.4 新样例：逐项归因

输入：`CNY(scale 2)` / `JPY(scale 0)` / `kg(scale 0)` / `ea(scale 0)` / `decimal`

| 产物位置 | 变化 | 归因 |
|---|---|---|
| `ir/backend.ir.yaml` 列 `price` | `decimal(19,2)` → **`bigint`** | RFC §4.4.1 整数化（owner 裁决「quantity 用整数」+ D-mig-5） |
| 列 `price_currency` | `char(3)` 不变 | 卫星列语义未变（§4.4.2） |
| 列 `ratio`（decimal） | **不变**（仍 `decimal(19,2)`） | `decimal` 不在整数化范围（§4.4.4） |
| `ir/.../validation.*.numeric` 段 | **新增** | 新增的收窄描述符载体；带 `scale` + `currency`/`unit` |
| `prepareForValidation()` | **新增方法** | 舍入消费点（§1.3） |
| `*_money` 列的 ×100 / scale 0 列不乘 | 新增 | 表驱动 scale（CNY 2 位 → ×100；JPY/kg/ea 0 位 → 不乘） |
| `.scc-manifest.json` sha256 | 变 | 上述变更的连带 |

**`decimal` 未受任何影响**：`ratio` 字段既不进 `prepareForValidation`，
列定义也未变 —— 有专门断言（`input('ratio')` 不得出现在产物中）。

### 6.3 生成的 PHP 语法有效性

```
$ docker run --rm -v ...:/w scc-acceptance-php:8.4 php -l /w/StoreProductRequest.php
No syntax errors detected in /w/StoreProductRequest.php
$ docker run --rm -v ...:/w scc-acceptance-php:8.4 php -l /w/…create_products_table.php
No syntax errors detected in /w/…create_products_table.php
```
✅ 舍入 cast 未引入 PHP 语法错误。

---

## 7. 硬闸门（提交后实测输出）

```
$ go build -o /tmp/scc-b2 ./cmd/scc && /tmp/scc-b2 conformance
conformance exit=0
✓ 计数 = 44        （grep -c "✓" → 44）
✗ 计数 = 0
```
✅ **44/44、exit 0**，与基线一致。

```
$ go clean -testcache && go test ./...
ok  cmd/scc                        ok  internal/pass
ok  internal/bir                   ok  internal/pattern
ok  internal/buildinfo             ok  internal/presentation
ok  internal/compile               ok  internal/projection
ok  internal/conformance           ok  internal/render
ok  internal/diagnostic            ok  internal/render/pipeline
ok  internal/expression            ok  internal/sra/golden
=== FAIL count: 0 ===
```
✅ **14 包全绿、0 处失败**。

**漂移守卫专项**（批次 1 §4.3 的验收②）：
`TestSchemaContractMatchesRuntimeEnforcer` 与 `TestPositiveSamplesValidate` 均 `ok`。

**gofmt**：只对**我改过且改前干净**的文件跑。
`internal/tir/types.go` 与 `internal/render/pipeline/crud_backend_vm.go`
在 **HEAD 上本就不干净**（前者是 `DeriveAction` 的 tag 对齐，后者是 `deriveVM`），
已实测确认**我的新增代码区域 gofmt 干净**（`gofmt -d` 中不含我的标识符），
**未借机格式化他人代码区域**（会污染 diff）。

---

## 8. 发现

| # | 发现 | 归属 |
|---|---|---|
| **B7** | **`vue` / `vue-cap` 的 `numeric.rounding` 目前无消费点**。前端无「运行时收窄」环节：`:precision` 来自 `PageField.Scale`，而整数化后该 scale 来自单位表，输入端不再有需要舍入的十进制。⚠️ **这在 vue 侧是一个新的 GAP-006 形态**（声明合法、加载通过、但对产物零影响） | **诚实登记**。修它需要先定义前端金额的输入契约（用户输 `100.50` 还是 `10050`？），属产品决策，**不在本批次范围**。建议独立短任务或入 RFC-0017 后续 |
| **B8** | **`to_base` 无产物级消费点**：改它只改 `normalized.yaml`，不改任何 PHP（§5.4）。根因是本编译器不生成换算表达式 | 需先设计换算 API（函数？DSL？）。建议独立 RFC |
| **B9** | **MySQL `CAST AS SIGNED` 与 PHP `(int)` 在 `±x.5` 上不一致**（§4.1 实测）。这是 RFC §10.2 唯一未实测项，现已关闭，且结论是「不一致」 | **RFC-0017 §10.2 / §10.3 第 1 项可标记为已实测**。建议回填 RFC |
| **B10** | 批次 1 的 **B5 已由本批次消除**：`spec/level-2-profile.md:113-120` 原仍写 money/quantity 展开为 `decimal(19, scale)`，与实现矛盾。已更新该表并新增 **L2-FTS-001a** 条款说明 BIR 0.4 整数化 | ✅ 已修（随本批次提交） |
| **B11** | `conformance/level-2/procurement/expected/backend.ir.yaml` 与实际产物在 `search_fields` 上不一致（golden 缺该段）。**已用基线二进制证明先于本批次存在**，但 conformance 仍 44/44 —— 说明该 golden 比较路径**可能未被执行**或比较维度不同 | **非本批次引入，未修**。建议独立核实 `compareYAMLFile` 对 `search_fields` 的处理 |
| **B12** | `knownFields` 校验的**副作用**：`LoadManifest` 改用 `KnownFields(true)` 后，`target.yaml` 里任何拼错的键都会导致加载失败。这是有意的（防 `rouding` 静默失效），但对**下游自定义 target** 是破坏性变更 | 已在提交信息说明。当前仓库内 4 个 target 均合规 |

---

## 9. 未完成项

| # | 未完成 | 原因 / 归属 |
|---|---|---|
| 1 | **跨量纲换算负例** | 「跨量纲换算」需要先有换算**执行点**（B8）。当前编译器不生成换算表达式，故无法构造该负例。**批次 3 或后续 RFC** |
| 2 | **前端（vue）舍入消费点** | 见 B7。需先定前端金额输入契约，**产品决策** |
| 3 | **`to_base` 的产物级消费点** | 见 B8。需设计换算 API，**建议独立 RFC** |
| 4 | **负例夹具（`conformance/level-2`）与 golden 更新** | **批次 3 范围**，本批次按要求只做能自证的负例（Go 单测） |
| 5 | **acceptance 断言改写**（`100.50` → `10050`） | **批次 3 范围**（RFC §6.1 第 10 项）。⚠️ 注意：本批次整数化**只对 BIR 0.4 生效**，而现有 acceptance 样例是 BIR 0.3，故其断言**当前仍成立**、未被破坏 |
| 6 | **`level2.unit_conversion` 检查名** | **批次 3 范围** |
| 7 | 7 个 mode 在 **MySQL 侧**的逐项等价实测 | 本批次只实测了 `ROUND` / `CAST` 与 PHP 的关系（§4.1），未逐 mode 建 DB 侧等价。若日后有 target 选择 DB 侧舍入，须补测 |

---

## 10. 回退

两个 commit 各自独立可 revert：
- `c853c77`（6 文件）—— BIR 版本门控 + 单位表。revert 后 `units:` 文档回到 `PROC-004`，
  存量 0.3 文档不受影响，conformance 仍 44/44。
- `c1d2644`（14 文件）—— 整数化 + 舍入。revert 后 BIR 0.4 文档回到 `decimal`，
  BIR 0.3 文档**完全不受影响**（本批次对其零改动，已 §6.1 证明）。

revert 后需重新补 4 个 `target.yaml` 的 `numeric`（若只 revert 第 2 个 commit），
否则 `LoadManifest` 会因缺 `rounding` 报错——**这是有意的耦合**：
schema 把 `numeric` 列为 `required`，target 就必须声明。