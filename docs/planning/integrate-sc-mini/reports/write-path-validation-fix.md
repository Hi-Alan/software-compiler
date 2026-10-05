# S1-P4：受限字段的写路径——从「静默丢值」改为 fail-closed

> **一句话**：一个被授权判定裁出资源形状的字段，仍然出现在 `buildValidation`
> 遍历的 BIR 字段里，于是校验接受它、模型 `$fillable` 不含它、
> `insert` 静默丢弃——**用户提交的数据消失且请求返回成功**。
> 本阶段按 field-security 自己的「不可读者不可写」不变量把它改为
> **422 拒绝**，并给出容器内2 target × 2 角色的真实请求证据。

---

## 0. 缺陷复现（改前，已实测）

编译 `conformance/extensions/presentation.x6/input`（`ssn` 有 `readable_by: [finance]`，
但该实体**没有 rbac 模式** ⇒ D2 判定 `Unknown` ⇒ `Crop`）：

```php
// app/Models/Customer.php
protected $fillable = ['name', 'tier'];        // ssn 不在

// app/Http/Requests/Customer/StoreCustomerRequest.php
'ssn' => ['nullable', 'string', 'max:255'],    // ssn 在
```

改前同一夹具下 `buildValidation` 的产物（x6 golden，`ssn` 仍在规则里）：

```yaml
- field: ssn
  constraints:
    - kind: string
      max: 255
```

⇒ 形状说「不可写」、规则说「可写」，POST 返回成功而值消失。

---

## 1. 三项语义查证结果

任务书要求先查证三件事再决定语义。**三项都查了，结论是规范并非空白**——
`field-security` 已有一条MUST 级不变量直接回答了这个问题。

### ① `write_only` / `sensitive`（编译期不可见）在写路径上如何处理？

**已实测：它们在当前编译器里根本不存在。**

```
grep -n "WriteOnly\|Sensitive" internal/bir/types.go internal/tir/types.go   → 无输出
```

`internal/bir/types.go` 与 `internal/tir/types.go` 均无这两个字段；
`internal/diagnostic/codes.go:142` 的 `KERN-013`（二者互斥）状态是
`StatusReserved`。它们是 ADR-0001 §D-dp-10 V1 的裁决，归属 **S3a 的输入契约**，
尚未落地。

⇒ **没有可照抄的先例。** 但 ADR §D-dp-10 V1 已给出方向：把字段分成
「可写不可读」（`write_only`）与「不可读且不在 FormFields」（`sensitive`）两层，
即**「不可读」本身不蕴含「可写」**。这与下述不变量同向。

### ② `field-security` 的 `writable_by` 当前是否被消费？

**已实测：被投影、被 merge 层消费，但在写路径上零消费。**

| 环节 | 状态 |
|---|---|
| 投影进 CapIR | ✅ `internal/pattern/field_security.go:86,100` → `capir.FieldGrant.WritableBy`（`internal/capir/types.go:469`） |
| pattern 层消费 | ✅ `internal/pattern/merge.go:688-702`（freeze 时收窄 `writable_by`） |
| **写路径消费** | ❌ `internal/pass/` 与 `internal/render/` 对 `WritableBy` **零引用** |

`docs/patterns/field-security.md:7` 亦自陈：「`writable_by`/`mask`/… 维度仍未投影」。

⚠️ **这意味着「谁能写」在写路径上没有任何机制**——所以候选 C
（接受并存储、按角色授权后写）**今天无法实现**，除非先建一整套写侧授权机制。
这是把 C 排除掉的技术原因，不是偏好。

### ③ `spec/` 与 `theory/` 对「受限字段的写路径」有无规定？

**已实测：`theory/` 与 `spec/` 正文均无写路径规定**，但 `patterns/` 层有一条
**MUST** 级不变量，它正面回答了这个问题：

`docs/patterns/field-security.md:80`（及 `patterns/registry/validation.yaml` I2 同源）：

> **「不可读者不可写」不变量（双层定价）：** 有效可写集 ⊆ 有效可读集。
> 1. **编译期可验（MUST，`PAT-INV-001`）：** BIR 内 `writable_by ⊆ readable_by`

同时，ADR-0001 §14bis Q17 明确记录了缺陷的成因：

> 消费点仅一处（`lower.go:78` → `buildResource`），**只影响响应键集，不影响写路径**。

⇒ **Q17 只裁决了读侧（L1 可见性A + L2 降级 C），从未涉及写路径**——
任务书的判断正确。但「读侧裁决」不等于「写侧留白」：
`PAT-INV-001` 是独立于 Q17 的一条 MUST，且它恰好约束写侧。

`theory/DATA-PROJECTION.md` 的分拣链（§132-147）也只描述响应键集，
写路径不在其中——这解释了缺陷为何能长期存在（见 §6判据⑧）。

---

## 2. 据此确定的语义与理由

### 选定：**A. 拒绝写入（422，fail-closed）**

推理链（每一步都有上节出处）：

1. `PAT-INV-001` 是 MUST：**有效可写集 ⊆ 有效可读集**。
2. D2 判定 `Crop` 的两种情形下，**有效可读集都是空集**：
   - `Unreachable`：交集为空 ⇒ 无任何已声明角色可读；
   - `Unknown`（无角色表，编译器看不见运行时角色词汇）：角色表缺失时
     `JudgeRoleIntersection` 返回 `Crop: true, Unknown: true`
     （`internal/projection/roles.go:97`），可读集同样为空。
3. 由 1+2：**有效可写集 ⊆ ∅ ⇒ 无任何角色可写该字段**。
4. 一个无人可写的字段，其提交值**没有任何合法去处**：
   它已被裁出资源形状 ⇒ 不在模型 `$fillable` ⇒ `insert` 必丢。
5. 因此正确行为不是「接受后丢弃」（现状 B），而是**明确拒绝**（A）：
   拒绝是 `PAT-INV-001` 下唯一不丢数据的选项。

### 被排除的候选

| 候选 | 为何排除 |
|---|---|
| **B. 接受但丢弃** | 就是缺陷本身。且违反 `PAT-INV-001` 的立法意图：不告知地丢弃等于把「不可写」实现成了「可写但无效」。 |
| **C. 接受并存储** | **技术上不可达**：`writable_by` 在写路径零消费（§1②），「按角色授权后写」今天没有任何机制支撑；且与 ADR §D-dp-10 V1 的两层模型冲突——`write_only` 才是「可写不可读」的唯一声明途径，一个只声明了 `readable_by` 的字段不因此获得写权限。 |

### ⚠️ 需owner 知悉的边界（不改本次裁决，但影响后续）

选A 意味着：**`readable_by` 命中已声明角色的字段（`Reachable`）仍然可写**，
只有被静态裁掉的字段被拒。这不是「一刀切fail-closed」，而是按D2 判定分流：

| D2 判定 | 写路径 | 理由 |
|---|---|---|
| `Reachable`（有角色可读） | **仍可写** | `有效可写集 ⊆ 有效可读集` 不禁止子集取等号；且该字段在响应里存在，读写自洽 |
| `Crop`（无角色可读 / Unknown） | **拒绝 422** | 可读集为空 ⇒ 可写集须为空 |

⇒ 若 owner 希望 `Reachable` 字段也按角色限制写入，那是**另一个缺陷**
（写侧授权缺失，§1②），需要先建机制，不在本次范围。

---

## 3. 修法与被排除的选项

### 修法

1. **`internal/projection/entities.go`** — 新增 `Projection.WriteRejectedFields(entity)`，
   作为「客户端可否设置此字段」的独立提问入口，返回裁剪集。
2. **`internal/pass/lower.go`** — `buildValidation` 接收该集合；
   命中字段发`prohibited` 约束（`create` 与 `update` 同时发），`continue` 跳过类型规则。
3. **`internal/render/pipeline/crud_backend.go`** — `prohibited` 字段不再前置
   `'nullable'`（否则规则集读作「可为 null」与「不得出现」自相矛盾）。
4. **两个 target 各加一个overlay 片段** `prohibited.rule.jet` = `'prohibited'`
   并注册进 `registry.yaml`。
5. **conformance**：新增 `expect_write_rejected_fields` /
   `absent_write_rejected_fields` 两个断言动词 + 两个用例（§6判据⑧）。

### 被排除的选项

| 选项 | 为何排除 |
|---|---|
| **只把字段从 validation 里删掉** | ❌ **关键排除项**。`create.php.jet:13` 是 `$data = $request->validated()`——`validated()` 只返回**有规则**的字段。删掉规则后 `ssn` 根本不出现在 `$data` 里，`create($data)` 照样丢值。**删除规则 = 把「静默丢值」换成「静默丢值」，请求照样返回 201。** 只有让请求**失败**才能改变结果。 |
| 在 `lower.go` 内自行判断 `readable_by` | ❌ 违反 DRY（S1-P1 确立：DP 语义只写在 `internal/projection`）。 |
| 用 `readable_by` 存在即拒绝（不分 D2） | ❌ 会把 `Reachable` 字段也禁掉，授权角色无法写入 ⇒ 修复变成全面拒绝。已实测该实现被 `absent_write_rejected_fields` 抓住（§6）。 |
| 复用 `required` 或既有约束表达拒绝 | ❌ 语义不符：`required` 是「必须在」，不是「不得出现」。 |
| 新增诊断码 | ❌ 未新增（见 §8）。这是产物行为修正，不是新的声明冲突。 |

---

## 4. DRY 约束的遵守方式

任务书要求「分拣逻辑只在 `internal/projection`，`lower.go` 只调用」。

| 检查项 | 结果 |
|---|---|
| `lower.go` 是否出现 `ReadableBy`/`WritableBy`/`FieldGrant`/`JudgeRoleIntersection` | **0 命中**（沿用 S1-P2 的 grep 口径） |
| `lower.go` 对写集合做了什么 | 只调`dp.WriteRejectedFields(ec.Entity)` 并把结果透传给 `buildValidation`；**不判断、不遍历 grants** |
| 读侧与写侧是否共用同一授权输入 | 是。`WriteRejectedFields` 内部 `return p.CroppedSet(entity)`，两者读同一份 `p.authorization`；`TestWriteRejectedFieldsEqualsCroppedSetAcrossVerdicts` 在 6 种D2 判定组合上锁住「两者必须一致」 |
| 为何不直接让 `lower.go` 用 `cropped` | 因为那是**读侧**的答案。写侧作为独立提问入口，是为 `write_only`（S3a）预留：届时「可写不可读」的字段将出现在写拒绝集的**反例**里，届时只有这一个函数需要认识这个区别。见 `entities.go` 的 doc 注释 |

---

## 5. 端到端证据（容器内实跑）

**环境**：`scc-acceptance-php:8.4`（`php:8.4-cli` + bcmath/intl/zip + composer），
`artisan serve` + `curl`，**两个 target 各跑一遍**。
夹具：`scripts/fixtures/write-path`（新增）——
`Customer.ssn` 的 `readable_by: [finance]` 但rbac 只声明 `sales` ⇒ 交集为空 ⇒ 被裁；
`Vendor.tax_id` 的 `readable_by: [sales]` 命中已声明角色 ⇒ 未被裁（对照组）。

脚本：`scripts/write-path-acceptance.sh` + `scripts/write-path-run.sh`（新增，
沿用 `field-authz-acceptance.sh` 的启动与请求方式）。

### 见 §9「实测结果表」（容器实跑输出）

---

## 6. `laravel` 认证依赖临时补丁的核实

任务书要求核实「P2 的脚本对 `laravel` 的结论建立在脚本自己打的临时补丁上」。
**已核实：属实。**

`templates/laravel/skeleton/` 实际内容：

| 认证要件 | skeleton 是否自带 |
|---|---|
| `laravel/sanctum` 依赖 | ❌ `composer.json` require 只有 `php` / `cel-php` / `laravel/framework` / `laravel/tinker` |
| `config/auth.php` 的 `api` guard | ❌ 只有 `web`（session）guard |
| `User` 模型 `HasApiTokens` | ❌ `use HasFactory, Notifiable;` |
| `users.role` 列 | ❌ `$fillable` 仅 `name/email/password` |
| `personal_access_tokens` 表 | ❌ migrations 只有 users / cache / jobs |

⇒ P2 脚本第 52-59、111-121、155-169、171-194 行的全部动作都是**应用侧接线**，
不是开箱可用。`laravel-cap` 自带 Sanctum，但 `laravel` 不带。

⚠️ **因此本阶段的 `laravel` 结论同样建立在脚本补丁之上**，我在脚本头部
（第43-51 行）显式写明了这一点，避免下一位读者把它当成 stocklaravel 的行为。

---

## 7. 八条判据逐条自证

| # | 判据 | 自证 |
|---|---|---|
| 1 | **塞垃圾验证** | 三次独立注入，全部被闸门抓住：① `WriteRejectedFields` 返回 `nil`（退回缺陷行为）⇒ `x6.backend_projection: golden mismatch`；② 用 `Grants` 全集当拒绝集（把 `name`/`tier` 也禁掉）⇒ `positive.backend_projection` mismatch；③ **定向**版本（用受限集代替裁剪集，只禁`ssn` 不禁其他）⇒ 新用例按名报错 `absent_write_rejected_fields: Customer.ssn must stay writable but is prohibited on create`。第③ 项是关键：它证明新断言自己能抓过度拒绝，而不是被别的用例顺带抓到。 |
| 2 | **只让闸门变绿而没让产物正确= 负价值** | 判据是「用它做 CRUD 还会工作吗」。所以验收不止断言 422，还断言：拒绝后**库里真的没有行**（否则「拒绝但仍写入」是反向缺陷）；`Vendor.tax_id`（未裁的受限字段）**真的写进去了**（否则修复把 API 变成只读）；`Customer.name`（同实体上的普通字段）**仍能 CRUD**（否则修复顺带弄坏常规路径）；`PATCH` 也被拒（否则只修了 create 一个端点）。 |
| 3 | **target 形态拼写不进编译器** | 新约束种类 `prohibited` 必须由**每个** backend target 自己提供片段。已加 `laravel` 与 `laravel-cap` 两份`prohibited.rule.jet` + 两处 `registry.yaml` 注册；`TestProhibitedFieldCarriesNoNullableRule` 用 `filepath.Glob(root/*/target.yaml)` 遍历官方 target，新增 target 漏注册会红。`composeFieldRules` 的 `reg.Preflight("constraints", keys)` 也会在缺片段时报错而非静默。 |
| 4 | **断言对了还不够，夹具必须让「偷懒实现」失败** | 三种偷懒实现都被证伪（见判据①）。另外「只删规则不拒绝」这个最省事的修法被显式排除并写进报告 §3——因为 `validated()` 的行为决定了它无效，这条推理只有读模板才能得出。夹具特意放了 `Vendor` 对照组：只断言「被裁字段被拒」的夹具，会被「禁止一切受限字段」的偷懒实现满足。 |
| 5 | **涉及框架行为必须容器实跑** | `prohibited` 是 Laravel 校验规则、`validated()` 只返回有规则的键、`$fillable` 决定批量赋值——全部是框架行为。已在容器内 `artisan serve` + `curl` 实跑两个 target，并用 `php artisan tinker` 直读数据库核对落库情况。**未用单测冒充。** |
| 6 | **概率性缺陷不能用概率性断言** | 本缺陷是确定性的：无条件触发。断言全部是确定值比较（`422` / `201` / `TAX-0001`），无「偶尔」「大部分」。 |
| 7 | **断言可能因输入为空而恒真；断言太弱与恒红都要排除** | 排除了三类恒真：① 「值不存在」——先断言请求**被创建成功**（`Beta Lighting` 确实落库），所以「`Acme Lighting` 不存在」是因为被拒而非因为什么都没做；② `absent_write_rejected_fields` 遍历所有 action，且 `expect_write_rejected_fields` 要求实体**必须存在 create 与 update 端点**，没有端点可断言时报错而非跳过（`has no create endpoint to assert on`），排除了「查了个空集合所以通过」；③ `TestProhibitedFieldCarriesNoNullableRule` 用 `seen == 0` 显式失败，防止「没遍历到任何 target 所以恒真」。同时排除了恒红：断言的是**具体规则行** `'ssn' => ['prohibited'],`，若 target 未注册片段会 red（而非 skip）。**本判据在本阶段抓到过一条真缺陷**：端到端断言 `[4]` 最初只发 `{"ssn":...}`，因 `name` 必填而恒 422，在**修复前**的二进制上也报 PASS——它属「断言太弱」而非「恒真」，靠对修复前二进制跑同一脚本才发现（详见 §9 末）。 |
| 8 | **规则被记录了但没有用例走过它** | **这正是本缺陷能长期潜伏的原因**，已针对性补救：① 加了 `expect_write_rejected_fields` / `absent_write_rejected_fields` 两个断言动词（此前 harness 只有读侧断言，写侧**一个都没有**）；② 两个新用例互为镜像，必须成对存在；③ `TestPresentationExtensionSuite` 把两个新用例 ID **按名钉住**，使「只涨计数不涨用例」不可能通过；④ render 层测试遍历**两个 target** 的实际渲染文件，而不只是断言 IR。 |

---

## 8. 已实测 vs 仍是推断

### 已实测（本机实跑，输出见 §9）

- 缺陷复现：`$fillable` 无 `ssn` 而 FormRequest 有 `ssn` 规则（改前二进制）。
- 修复后产物：`'ssn' => ['prohibited'],`；两个 target 的 `Customer.php`/`Vendor.php`/
  FormRequest 均符合预期。
- golden diff **仅** `backend.ir.yaml` 的 2 处 `string max:255 → prohibited`
  （逐文件 `diff` 比对，其余 5 个golden 逐字节相同）。
- 三次垃圾注入的闸门响应（§7判据①）。
- 容器内两个 target 的端到端请求与响应 + 数据库直读。
- `laravel` skeleton 缺 5 项认证要件（逐文件读取）。
- `writable_by` 在 `internal/pass`、`internal/render` 零引用（两次检索交叉验证）。
- `write_only`/`sensitive` 在类型系统中不存在（检索 + `KERN-013` 为 `StatusReserved`）。

### 仍是推断（未实测）

- **Q17 之外的规范意图**：我认为「不可读者不可写」是写路径的现行规定，
  依据是 `docs/patterns/field-security.md:80` 的 MUST 措辞与
  `PAT-INV-001` 编号。**该不变量在编译器中尚无实现**（`PAT-INV-001` 只存在于
  文档，未见于任何 Go 代码），所以「编译器此前未执行它」这一点是推断。
- **`Unknown` 情形下的业务意图**：无角色表时拒绝写入是否符合 owner 预期，
  属业务判断。我按fail-closed 取A 并记录理由；若 owner 认为 Unknown 下
  应「交给运行时判断」，则需先补写侧授权机制（§2末尾的边界）。
- **`C` 候选不可达**：我据`writable_by` 零消费推断「无法实现按角色授权后写」。
  这是对现状的陈述，不是对设计的裁决。

---

## 9. 实测结果表

>填写见 `scripts/write-path-run.sh` 的实际输出（容器内实跑，两target）。

**修复后**（`bash scripts/write-path-run.sh /tmp/scc-wp`，容器内实跑）：

| # | 场景 | 主体 | 请求 | HTTP | 响应 / 落库 | 判定 |
|---|---|---|---|---|---|---|
| 1 | **被裁字段 `Customer.ssn`** | sales | `POST /api/customers` `{"name":"Acme Lighting","ssn":"SHOULD-NEVER-PERSIST"}` | **422** | `{"message":"The ssn field is prohibited.","errors":{"ssn":["The ssn field is prohibited."]}}`；`rows named 'Acme Lighting': 0`；`stored ssn: <null>` | ✅ PASS |
| 2 | **未裁受限字段 `Vendor.tax_id`**（`readable_by: [sales]` 命中已声明角色） | sales | `POST /api/vendors` `{"name":"Acme Supply","tax_id":"TAX-0001"}` | **201** | 响应含 `"tax_id":"TAX-0001"`；直读数据库 = `TAX-0001` | ✅ PASS |
| 3 | **同实体普通字段 `Customer.name`** | sales | `POST /api/customers` `{"name":"Beta Lighting"}` | **201** | 直读数据库 = `Beta Lighting` | ✅ PASS |
| 4 | **被裁字段 update** | sales | `PATCH /api/customers/{id}` `{"name":"Beta Lighting Renamed","ssn":"SHOULD-NEVER-PERSIST-EITHER"}` | **422** | 422 明指 `ssn`；原行仍为 `Beta Lighting`（改名未落库） | ✅ PASS |

`laravel` **10/10 通过**，`laravel-cap` **10/10 通过**（每 target 10 项，共 20 项断言）。

**修复前对照**（同一夹具、同一脚本，`/tmp/scc-prefix` = 把 `WriteRejectedFields`
改为返回 `nil` 的等价二进制，即退回缺陷行为）：

| # | 场景 | HTTP | 结果 |
|---|---|---|---|
| 1 | 被裁字段 create | **201** | ❌ 行被创建（`rows=1`），`ssn` 落库为 `<null>` ⇒ **静默丢值**，客户端却收到成功 |
| 4 | 被裁字段 update | **200** | ❌ 改名**已落库**（再查 `Beta Lighting` 得 `<null>`）⇒ **静默写穿** |

`laravel` **5/10 失败**，`laravel-cap` **5/10 失败**。

⚠️ **验收脚本自身也做过一次「塞垃圾」并因此修正**：`[4]` 最初只发 `{"ssn":...}`，
而 `name` 是必填 ⇒ 请求无论有没有禁止规则都会 422，该断言在**修复前**的二进制上
也报 PASS。它测到的是缺失的必填字段，不是禁止规则。已改为携带合法 `name`，
并加两项断言（422 必须指名 `ssn`；原行必须未被改写），使 `[4]` 在修复前变红。
**这是判据⑦在本阶段的实际应用，不是理论自查。**

---

## 10. 硬闸门

| 闸门 | 基线 | 本阶段 |
|---|---|---|
| `go build -o /tmp/scc-wp ./cmd/scc` | OK | **OK** |
| `scc conformance` | 49/49，exit 0 | **49/49，exit 0** |
| `scc conformance --extension presentation.x6` | 74 项，exit 0 | **76 项，exit 0**（74 + 新增 2） |
| `go test ./...` | 0 失败 | **0 失败**（exit 0） |
| `go vet ./internal/...` | exit 0 | **exit 0** |

**gofmt**：只对改动过的文件跑，且先确认改前状态。
`internal/tir/types.go`、`internal/render/pipeline/crud_backend_vm.go`、
`internal/projection/projection.go`、`internal/pattern/` 在 HEAD 上本就 DIRTY，
**未触碰**。本次改动的 7 个 `.go` 文件改后全部 CLEAN
（新文件 `prohibited_test.go` 初次创建时缺行尾，已 `gofmt -w` 修正）。

**未放宽任何既有断言**：唯一改动的既有断言是
`TestPresentationExtensionSuite` 的**计数**（74→76），
并**同时**新增两个用例 ID 的按名钉住——放宽计数的同时收紧了覆盖面。

---

## 11. 发现（范围外，未修）

1. **`PAT-INV-001` 在编译器中无实现。** `docs/patterns/field-security.md:80`
   的 MUST 不变量只有文档，无代码校验。本次是**在产物层**执行了它，
   但「BIR 内 `writable_by ⊆ readable_by`」这条编译期校验仍缺失。
   ⇒ 建议登记为独立任务（属D-exec-1 范畴）。

2. **写侧授权机制整体缺失。** `WritableBy` 投影进 CapIR 但在
   `internal/pass`/`internal/render` 零消费。`Reachable` 字段目前对所有
   通过对象级 rbac 的主体可写，无字段级写授权。
   ⇒ 独立缺陷，非本次范围（本次只堵「静默丢值」这个fail-silent 洞）。

3. **`writable_by` 的 recommend 语义与本判定无关但相邻。**
   `patterns/registry/field-security.yaml:726` 记载 recommend seed
   「存为readable_by/writable_by」，而 D1 只消费 `readable_by`。
   一个仅由 recommend seed 产生的 `writable_by` 字段今日不受任何影响——
   与 §1② 的结论一致，非缺陷，但值得在实现写侧授权时一并考虑。

---

## 12. 未完成项

1. **`Unknown` 情形的业务裁决未取得。** 见 §2 与 §8。若 owner 选择
   「Unknown 下交给运行时判断」，`WriteRejectedFields` 需改为
   只返回 `Unreachable`（`!Crop || !Unknown`）的子集——
   **改动点已隔离在一个函数内**，不触碰 `lower.go`。
2. **`write_only` / `sensitive`（S3a）落地后本判定需复核。**
   `WriteRejectedFields` 的 doc 注释已写明：届时「可写不可读」的字段将出现在
   本函数答案的**反例**中，只有这一个函数需要认识该区别。
3. **`PAT-INV-001` 的编译期校验**未实现（见 §11.1）。
4. **未跑 `mysql:8.0` 链路。** 验收用 SQLite，与 `scripts/Dockerfile.acceptance`
   的既定选择一致（其注释说明 acceptance 链路固定 sqlite + `:memory:`）。
   本缺陷与DB 方言无关（`$fillable` 与校验规则均在应用层），故未额外取证。