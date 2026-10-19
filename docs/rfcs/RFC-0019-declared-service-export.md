# RFC-0019: Declared Service（契约重写 · 实现只写一次）与 export 导出投影

| Field | Value |
|-------|-------|
| **Status** | `accepted`（owner 裁决 2026-10-05，[裁决记录](../planning/integrate-sc-mini/00-decision-rfc0018-0019-review-2026-10-05.md)；CAP-021/022 号位 S5-B 前与 S2a 确认；once 通配最小扩展获认可） |
| **Created** | 2026-10-05 |
| **任务** | [S5-declared-service.md](../planning/integrate-sc-mini/tasks/S5-declared-service.md) 阶段 A |
| **Closes** | [BCT.md](../../theory/BCT.md) §5 第 164 行缺口——「命名扩展点上手写代码如何在重编译中幸存，仍待机制设计」 |
| **依据** | [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §3 · [BM-SPEC.md](../../theory/BM-SPEC.md) §3 · [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) D-exec-2 |
| **Spec impact** | [05-actions-and-capabilities.md](../../spec/05-actions-and-capabilities.md)（capabilities 注册表规范位已存在，本文给 service 条目定形）；[02-kernel.md](../../spec/02-kernel.md) 不改 |
| **下游** | S5-B（代码）· S5b（Action effects 引用）· T12a（abi 比较）· S2a（CAP-021/022 号位确认） |

> **读者注意**：本文只裁决 S5 阶段 A 的 5 个问题，不实现任何代码。每项裁决给出
> **决定 + 理由 + 拒绝的方案**。§8 是写给 S5-B / S5b / T12a 的接口要求（按任务文件
> 要求，once ABI 的机制报告 reports/T12a.md 尚未产生，接口要求以本文为准）。

---

## 1. Summary

两件事：

1. **Declared Service**：BIR 新增应用级 `capabilities:` 注册表（`kind: service`），
   声明白盒、实现黑盒（BM-SPEC §3.2）。编译器生成契约（每次重写），实现文件只写
   一次、此后归开发者（S2b once 机制的首个真实使用者）。本轮服务只能被
   **Action effect** 引用（S5b），不进 Expression、不进 validation。
2. **export 导出投影**：export 不是 Declared Service，是 DP 的导出投影。声明扩展在
   `import-export` Pattern 的 `ImportExportCapabilities` 上（该结构现为零消费，
   本次扩展的每个字段都有消费方）；列取 L1 读投影，过滤归 L3。

sc-mini 侧的两个前提概念被**拆掉重组**：`bir.Service.kind: export|command` 的
export 半边归 import-export 投影（§6），command 半边才是 Declared Service（§4）。

---

## 2. 事实基础（本 RFC 的全部证据，逐条给出位置）

| # | 事实 | 位置 |
|---|---|---|
| F1 | sc-mini `bir.Service`：`{name, kind: export\|command, entity, format, columns, filters, filename, implementation, scope, params}`，注释自述「契约生成、手写实现是唯一 escape hatch，one-way」 | `SC/internal/bir/types.go:289-305` |
| F2 | sc-mini `tir.Service`：`ContractFile` 每次重写、`ImplFile` once；`ScopeRangeField/Column` 是 export 时间窗 | `SC/internal/tir/backend.go:289-312` |
| F3 | sc-mini overlay 注册表：`svc_contract`（scope: service，每次重写）与 `svc_impl`（scope: service，`once: true`）成对；`once` 注释限定「每个 service 恰好一个文件：selection」 | `SC/templates/gin/overlays/registry.yaml:29-30` |
| F4 | WT S2b 已交付的 once 声明是 overlay `registry.yaml` **顶层 `once:` 路径列表**（`OverlayRegistry.Once []string`），不是条目式 `once: true`；「一次归属，终身归属」 | `WT/internal/render/overlay_registry.go:26-44`；`WT/ARCHITECTURE.md:140-156` |
| F5 | sc-mini 契约模板生成 interface（`Execute`/`Select`）+ 类型化入参 + export 编码；实现模板是开发者领地（"THIS FILE IS YOURS"），默认桩返回 nil | `SC/templates/gin/overlays/service_contract.go.tmpl`、`service_impl.go.tmpl` |
| F6 | sc-mini export 的 scope 分发是**编译期枚举的闭集**：逐个声明的命名 row set 生成 case，`default` 拒绝未声明名；测试钉死「拒绝」使分发成为闭集而非部分集合 | `SC/internal/render/pipeline/service_scope_test.go:126-169` |
| F7 | sc-mini export 时间窗按 range 名解析，date/datetime 列各一个 resolver，窗口与统计端点同历法 | `SC/internal/render/pipeline/context_export_scope_test.go:54-105` |
| F8 | WT `ImportExportCapabilities`：`directions/match_on/fields/formats_ceiling/write_modes_ceiling/stream_export`，在 pass/render/templates 中**零消费** | `WT/internal/capir/types.go:545-566` |
| F9 | BIR 0.3 字段类型闭集：`string \| enum \| reference \| integer \| boolean \| principal \| decimal \| money \| quantity \| address`（Level 2 `localized_string`；`date/datetime` 为 0.4 候选 Unspecified） | `WT/spec/02-kernel.md:71-89` |
| F10 | 映射表：SVC-001..010 → `CAP-011..020`；ACT 结构类 → `CAP-001..010`；SCP-*（含 scope 引用校验）整段「暂不迁移」，落点归命名切片 RFC（00-decisions §7，归 S5b） | [code-mapping.md](../planning/integrate-sc-mini/code-mapping.md) §4.7/4.8/4.10 |
| F11 | spec 诊断码现状：`CAP-001`（引用未注册）、`CAP-002`（usable_in 不含当前环节）、`CAP-003`（契约不完整）、`CAP-KIND-001`、`CAP-PROJ-001` 已定义；`CAP-011..020` 在 WT 代码中零出现（未被抢占） | `WT/spec/05-actions-and-capabilities.md:151-159`；Grep 实测 |
| F12 | S2b 报告遗留：「`once:` 字段已可解析，但 schemas/ 下无对应校验……归属 S3b（target 词汇表）或 S5（首个使用者）补齐」 | [S2b.md](../planning/integrate-sc-mini/reports/S2b.md) §遗留 |

---

## 3. 裁决 1：capabilities 注册表的 BIR 写法

### 决定

BIR **应用级顶层段** `capabilities:`（与 `entities` 同级，独立文件亦可）。本轮唯一
可用的条目形状：

```yaml
capabilities:
  - kind: service
    name: sync_erp_order            # ^[a-z][a-z0-9_]*$
    title: 同步 ERP 订单
    description: 推送订单到外部 ERP；同一订单 5 分钟内幂等
    usable_in: [action_effect]      # 本轮闭集，见裁决 2
    inputs:                          # 对标 sc-mini ParamDecl，去 from/field
      - { name: order, type: reference, target: SalesOrder, required: true }
      - { name: note,  type: string,   required: false }
    outputs: []                      # 本轮允许为空；声明时每项 {name, type}
    errors:
      - { code: ERP_UNAVAILABLE, retryable: true }
      - { code: INVALID_STATE,   retryable: false }
```

约束：

- **`inputs`/`outputs` 的 `type` 只能用 BIR 字段类型闭集**（F9 的集合，以
  `schemas/business.ir.schema.yaml` 为权威）。类型集合随 RFC-0015 波次演进自动
  带入，本文不单独扩枚举。`reference` 类型 MUST 附 `target: EntityName` 且该实体
  已声明。
- **禁止 `object` / 嵌套结构类型**。BM-SPEC §3.2 示例中的 `returns.type: object`
  是 informative 示例，不进本轮 BIR；结构化输出待后续 RFC 有真实语料再裁。
- **不设 `entity` 字段**。服务是系统级能力（BM-SPEC §3：调用方是 Action /
  Workflow / Agent，不是实体的附属物）；与实体的挂接由 S5b 的 Action effect
  引用完成（00-decisions §3「通过 Action 挂到实体上」）。
- **不设 `implementation` 字段**。实现绑定（Laravel 类名等）属 Target /
  运行时配置（BM-SPEC §3.2 词法边界、BCT §2.4）；BIR 里出现该字段报 `CAP-017`。
- sc-mini 的 `kind: export|command` **不迁移**：`export` 半边归 import-export
  投影（§6），本轮 capabilities 里只有「command 类」服务，`kind` 取值闭集 =
  `{service}`（`function` 的载体验收归后续 RFC，本轮声明即报 `CAP-013`）。
- sc-mini `ParamDecl` 的 `from: input|row|selection` 与 `field` **不进 BIR**：
  参数取值来源是调用侧 binding，归 S5b 的 Action Contract `bindings`。

### CapIR 落点

- 新增 `capir.ServiceCap`：`{name, title, description, usable_in, inputs, outputs, errors}`。
- **主存放 = CapIR 应用级顶层 `Services []ServiceCap`**。
- 00-decisions §3 写「ServiceCap 放在 `EntityCapabilities.Services`」——本文将其
  **细化为两步**：本轮（S5）无 Action，就没有宿主实体，放实体侧只会造出零消费
  字段（违反「新增字段必须有消费方」纪律）；S5b 的 ActionContract.effects 引用
  服务名时，实体侧的 `EntityCapabilities.Services` 作为**派生引用视图**（只存
  名字引用，不复制契约）由 S5b RFC 裁决并落地。主存放不回流到 BIR。

### 理由

- 应用级注册表与 BM-SPEC §3 的能力目录模型（CapabilityCatalog 按 name 发现）
  直接对齐；挂接点（Action）在 S5b 是显式声明，不需要 BIR 里的 entity 冗余。
- 类型闭集复用字段类型系统：跨 target 重实现（BM-SPEC §3.5「能力实现按 Target
  计费」）时，参数类型已有 TIR 投影规则，不必为服务参数另造一套类型系统。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| `entity` 字段随服务声明（sc-mini 形状） | 服务与实体在 sc-mini 是一对一时成立；父项目挂接归 Action effect，BIR 里的 entity 会与 Action 的引用双轨漂移 |
| `returns.type: object`（BM-SPEC 示例形状） | 本轮无消费方；结构化输出需要逐字段的授权/投影语义（L1），留待后续 RFC |
| `implementation` 字段进 BIR | 技术词汇渗入 BIR，违反 BCT §2.4 与 BM-SPEC §3.2 词法边界 |
| 放 `EntityCapabilities.Services` 作为主存放 | 本轮无 Action ⇒ 无宿主 ⇒ 零消费字段（纪律 5：闭集取值必须改变产物） |

---

## 4. 裁决 2：`usable_in` 本轮闭集

### 决定

`usable_in` 本轮闭集 = **`{action_effect}`**，单元素。

- 声明含闭集外取值（`expression`、`validation`、`computed`、`workflow_step`、
  `agent_tool`……）→ 编译错误（码位见 §7，议题 CAP-021）。**不解析、不预留死
  枚举**：闭集外取值不是「暂不支持」的 warning，而是错误——避免有人声明
  `usable_in: [computed]` 后期待行为出现。
- 引用侧校验（S5b 消费，本文只登记接口）：Action effect 引用服务时，MUST 检查
  该服务 `usable_in` 含 `action_effect`（spec `CAP-002`）且服务已注册
  （spec `CAP-001`；sc-mini 映射 `CAP-018`）。
- `computed` / `validation` 的服务引用与运行时：**留待后续 RFC**，本轮不加进
  闭集、不写解析分支（任务「不做」清单第 2 条）。

### 理由

- BM-SPEC §3.1 的分层失守警告：把 Service 塞进 Expression/validation 会把副作用
  与重试语义带进校验路径。闭集从最小集起步，每扩一个取值都要连着它的运行时与
  投影降级一起交付，这是「新增闭集取值必须改变产物」纪律的反向应用。
- 单元素闭集让 conformance 的 `CheckClosedSetCoverage` 可以直接注册（每个取值
  都改变产物：唯一取值 action_effect 的产物就是「允许被 Action effect 引用」）。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| 闭集 = `{action_effect, computed, validation}` 但后两个先报 warning | 死枚举：声明了却没有运行时，产物不变；且 warning 会被当作「能用」 |
| 闭集照抄 BM-SPEC 示例 `{workflow_step, entity_action, agent_tool}` | Workflow / Agent 载体本轮不存在，全是死枚举；`entity_action` 与 S5b 的术语不一致（S5b 叫 action effect） |

---

## 5. 裁决 3：契约与实现在 overlay 注册表中的写法

### 决定

> **勘误（D-47 Q1 / 审计 D-11，2026-10-19，追加标记）：** 已交付的现行形态是
> overlay 条目式 **`once: true`**（`templates/laravel/overlays/registry.yaml:35`，
> `templates/laravel-cap/overlays/registry.yaml` 同形），不是本节与下方拒绝表所写的
> 顶层 `once:` 路径列表 + 单层通配。本轮**认条目式为现行**，本节「顶层 `once:` +
> 通配」文本与拒绝表中「条目式 `once: true`」一条为历史叙述，**以本节勘误与 §11 为准**。
> 编译器对顶层 `once:` 列表的解析保持不变（兼容路径，非 service 实现的声明方式）。

**复用 S2b 已交付的机制**（F4），不引入第二种 once 语法：

- **契约**：`app/Services/Generated/{Service}Contract.php`——generated，每次编译
  重写。**不需要任何声明**：不在 `once:` 列表里就是每次重写；「`once: false`」
  没有显式语法，也不需要有。
- **实现**：`app/Services/{Service}Service.php`——once。target 的
  `overlays/registry.yaml` 顶层 `once:` 列表追加**单层通配条目**：

  ```yaml
  once:
    - "app/Services/*.php"     # 新增通配语义：仅匹配该目录直接子层的 .php
  ```

  通配是 S5-B 对 S2b `normalizeOncePaths` / 匹配逻辑的**最小扩展**：`*` 只匹配
  单层文件名（不跨 `/`、不递归），故 `app/Services/*.php` 命中实现文件、**不
  命中** `app/Services/Generated/` 子目录下的契约。解析出的具体路径按既有契约
  记入 `.scc-manifest.json`（`written_once` / `preserved`），「一次归属，终身
  归属」三条契约（ARCHITECTURE.md）全部不变。
- **`abi:` 指向契约签名**：abi 声明与比较归 **T12a**（ADR-0001 D-exec-2：S2b
  管写入/保留，T12a 管 abi 声明、TIR 子集提取和比较）。S5-B 的义务是把
  **可比较的对象**准备好：
  - v2 TIR `Service` 暴露 `ContractFile` / `ImplFile`（沿用 sc-mini F2 形状，
    去 `kind` 的 export 取值）；
  - 契约签名 = 契约 interface 的**方法集**：方法名 + 参数名/类型（含 required）
    + errors 码集。该签名是 target 无关的（由 CapIR `ServiceCap` 派生），
    golden 放 TIR 层；「手写实现在新契约下仍能编译」作为 T1 检查，由 target
    `verify:` 里的 PHP 静态检查执行（任务 B.5：修改契约加一个方法后，静态检查
    MUST 报「未实现方法」）。
  - ServiceProvider 绑定是 generated（每次重写），不进 once。
- **模板挂载**：`svc_contract` / `svc_impl` 两个 overlay 按 sc-mini 的
  `scope: service` 形态挂（F3），但条目式 `once: true` **不迁移**——once 归属
  统一走顶层 `once:` 列表。overlay 条目机制（scope/slot/optional）由 S3b 的
  target 词汇表统一交付；S5-B 若先于 S3b 实施，允许以 v2 管线内最小挂载方式
  交付（不新增第三种注册表语法），并在报告里登记与 S3b 的归并点。

### 理由

- 任务文件问 3 写的「实现 `once: true`」是 sc-mini 的条目式措辞；WT 已交付的
  事实是顶层路径列表（F4）。README「已交付机制速查」明确「S5 声明 Laravel
  service impl」复用该机制。RFC 服从已交付事实，不为 S5 引入第二套 once 语义。
- **为什么需要通配**：服务集合是用户声明的（动态），而顶层 `once:` 列表是静态
  路径——target 不可能预知每个服务名。逐服务静态列出不可行；等 S3b 的条目式
  注册表则 S5-B 会被卡死（S5-B 依赖不含 S3b）。单层通配是改动最小、语义可测试
  的桥。
- 契约签名是「手写代码幸存」的可验证半边：once 保证文件不被覆盖（S2b），abi
  保证契约变了能被发现（T12a/T1）。两者合起来才补上 BCT 的缺口，缺一半都是假
  幸存（文件在、但已编译不过）。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| overlay 条目式 `once: true`（sc-mini 形状） | 依赖未交付的 S3b 条目机制；引入第二种 once 语义，两种声明可互相矛盾 |
| `once:` 列表逐服务静态路径 | 服务集合动态，target 无法预知；`declared once but not produced` 提示会噪音化 |
| `once:` 支持递归目录前缀（`app/Services/`） | 会命中 `app/Services/Generated/` 下的契约，把每次重写的契约也 once 掉——正好破坏本机制 |
| S5 自带 abi 比较实现 | 越界：abi 归 T12a（D-exec-2）；S5 只交付可比较对象 |

---

## 6. 裁决 4：export 声明（columns / filters / format / scope.range）

### 决定

export 是 **DP 的导出投影**，不是 Declared Service。声明扩展在
`import-export` Pattern 的 `ImportExportCapabilities` 上（F8 零消费结构的首次
接线；新增的每个字段都有消费方，满足任务验收「rg 证据」）：

```yaml
patterns:
  - name: import-export
    params:
      directions: [export]
      export:
        format: csv                 # 闭集 {csv, xlsx}；MUST 落在 formats_ceiling 家族内
        columns: [code, name]       # 缺省 = 解析后的 fields；每项 MUST ∈ fields ∩ L1 读投影
        filters: [state, channel]   # 引用宿主字段，执行归 L3
        scope:
          range:
            field: visited_on       # MUST 为宿主 date/datetime 字段（其类型可用时）
            from: this_week         # MUST 引用已声明的 ranges 名（S4 交付后接通）
            required: false         # true 时缺参报 422
```

- **columns**：最终列集 = `columns ∩ L1 读投影 ∩ 字段授权`。缺省取
  `fields`（import-export 既有解析结果）。被裁字段不出现在文件头和数据里
  （S5-B T2 负例）。列名不解析报 `CAP-015`；export 专属字段非法报 `CAP-019`。
- **filters**：MUST 解析为宿主字段（`CAP-016`）；操作符与取值形状归 L3 闭集，
  与 list 端点共享同一形状来源。sc-mini 的 `Filters map[string]string` 自由
  map（F5）**不迁移**——那是「手写 selection 决定过滤含义」的钩子。
- **format**：单值闭集 `{csv, xlsx}`（任务问 4 的原文）；MUST 落在
  `formats_ceiling` 解析出的 family 允许集内（csv/xlsx ∈ interchange）。
  S5-B 的 laravel 产物只接 csv（任务 B.4）；声明 xlsx 时 BIR 校验通过、target
  不支持报诊断——unsupported 必须报错（00-decisions §12）。
- **scope.range**：时间窗 `{field, from, required}`。`field` MUST 为宿主
  date/datetime 字段；`from` MUST 引用已声明的 ranges 名。**ranges 的载体归
  S4**（reporting RFC）；S5-B 先于 S4 实施时，声明了 `scope.range.from` 而应用
  无 ranges 声明 ⇒ 编译错误（引用未声明 range）——闭集不空转，S4 交付后自动
  接通。窗口解析语义沿用 sc-mini（F7）：date 列读本地日历日、datetime 列折
  UTC，与统计端点同历法。
- **不迁移手写 selection 钩子**（sc-mini `svc_impl` 的 `Select` 行集逻辑、
  `in.Filters` 自由 map、`scope.set` 分发）。**选择 = 闭集 scope**，判据按
  D-expr：
  1. export 过滤必须与 list 端点共享形状（同一过滤形状同时编进两处 SQL），
     这是多投影位置 ⇒ 闭集谓词；CEL 只在单一运行时求值，无法保证两处一致；
  2. conformance 的闭集覆盖检查（`CheckClosedSetCoverage`）要求每个取值改变
     产物，CEL 自由表达式进不了闭集覆盖；
  3. sc-mini 实测（F6）：其 scope 分发在编译期枚举声明集合并拒绝未声明名——
     已经是闭集形态，只是挂在手写实现里。本轮把它声明化（filters → L3，
     range → ranges 名），手写的部分只剩真正定制的行集逻辑。
- **本轮 export 不新增 Service 引用位置**：export 端点由 import-export CapIR +
  DP 生成（任务 B.4：列来自 L1、过滤来自 L3），`bir.Service`/`ServiceCap` 与
  export 之间零引用。Service 仅由 S5b 的 Action effect 引用。
- **`scope.set`（命名切片引用）本轮不声明**：命名切片落点归 S5b RFC
  （00-decisions §7；映射表 SCP 段「暂不迁移」）。
- L4 **不为 service 生成路由**（任务 B.2）；export 路由由 import-export 投影
  生成，不属于本文 service 部分。

### 理由

- 00-decisions §3 原文：「export（只读）归 DP 的导出投影。列取 L1 读投影
  （声明的列 ∩ 字段授权），过滤归 L3」——本文只是把它落成字段形状。
- 手写 selection 钩子的价值（F5 注释自述「which rows 是唯一真正定制的部分」）
  由两条路承接：声明可表达的行集（L3 + ranges）走投影；表达不了的走 S5b 的
  command service（那才是 escape hatch）。export 不该是第二个 escape hatch。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| export 走 CEL 表达式过滤 | D-expr 判据不满足：同一过滤形状要进 list 与 export 两处 SQL；CEL 无法进闭集覆盖检查，无法保证两处一致 |
| 迁移 sc-mini 手写 selection（`svc_impl.Select`） | 把 export 变成第二个 escape hatch；「哪些行」中可声明的部分（L3/ranges）会失去编译期校验与 conformance 覆盖 |
| `format` 沿用 `formats_ceiling` 家族复数 | 一个导出端点一个格式（sc-mini F1/F2 单值）；家族（interchange/document）是 ceiling 概念，端点要的是具体格式 |
| export 端点引用 Declared Service | 任务问 4 明文：本轮 export 不新增 Service 引用位置；export 是只读投影，service 是副作用能力，两者契约生命周期不同 |

---

## 7. 裁决 5：诊断码

**不另建编号体系**，全部落在 [code-mapping.md](../planning/integrate-sc-mini/code-mapping.md)
已排号的 `CAP-011..020`（F10、F11：CAP 族前 20 号在 WT 代码零出现，未被抢占）。
S5-B 语义定稿（对照映射表 §4.8）：

| 码 | 触发条件（S5 语义） | 对应 sc-mini |
|---|---|---|
| `CAP-011` | `capabilities[].name` 不匹配 `^[a-z][a-z0-9_]*$` | SVC-001 |
| `CAP-012` | 重复 service name | SVC-002 |
| `CAP-013` | capabilities 条目 `kind` 不受支持（本轮仅 `service` 可用） | SVC-003（原 export\|command 之辨随 export 拆出而消失） |
| `CAP-014` | `inputs`/`outputs` 的 `reference.target` 指向未声明实体（原 entity 字段已删，语义修订到引用实体上） | SVC-004 |
| `CAP-015` | export `columns` 项不解析为宿主字段 | SVC-005 |
| `CAP-016` | export `filters` 项不解析为宿主字段 | SVC-006 |
| `CAP-017` | BIR capabilities 条目出现 `implementation` 字段（实现绑定属 Target） | SVC-007 |
| `CAP-018` | 引用未声明的 service（**S5b 消费**：Action effects） | SVC-008 |
| `CAP-019` | export 专属字段非法：`format` ∉ {csv,xlsx} 或 ∉ formats_ceiling 家族；`scope.range.field` 非 date/datetime；param `type` ∉ BIR 字段类型闭集；`required`/`from` 形状非法 | SVC-009 |
| `CAP-020` | service `inputs` 重名 | SVC-010 |

spec 既有码（S5b 消费，本文登记不实现）：`CAP-001`（引用未注册）、`CAP-002`
（`usable_in` 不含 `action_effect`）、`CAP-003`（契约不完整）、`CAP-PROJ-001`
（Service 动作投影降级；**D-47 Q6 后为 error**，与 `EXPR-PROJ-001` 同族）。

**两项新增号位议题**（SC 侧无源码可映射，属父项目新增校验；按 S2a 使用规则
在 CAP 族内追加，**不另起前缀**。S5-B 开工前与映射表确认）：

| 议题码 | 触发条件 | 说明 |
|---|---|---|
| `CAP-021`（议题） | `usable_in` 含本轮闭集之外的取值 | 裁决 2 的执行码 |
| `CAP-022`（议题） | `scope.range.from` 引用未声明的 ranges 名 | S4 交付 ranges 后，优先复核能否直接复用 S4 的 PAT-RPT 码族而废号 |

负例先行：上述每个码在 S5-B 实现时先写触发它的 `negative_patch`（确认改动前
不触发、改动后触发）。

### 拒绝的方案

| 方案 | 拒绝理由 |
|---|---|
| 新建 `SVC-*` 前缀 | 与映射表「不得并行另定命名空间」（00-decisions §11）直接冲突；S2a 已把 SVC 映射进 CAP |
| 沿用 sc-mini 的 SCP-* 给 scope.range 校验 | SCP 段整段「暂不迁移」（F10），其落点（命名切片）归 S5b RFC |
| usable_in 非法值复用 `CAP-013` | CAP-013 的条件是 kind；语义合并会让负例无法精确断言 |

---

## 8. 写给下游的接口要求

- **S5-B**：按 §3–§7 实现；`ServiceCap` 主存放应用级；once 通配条目扩展
  S2b 匹配逻辑并补单测（单层命中、Generated/ 不命中、路径逃逸仍拒绝）；
  T1 场景「改契约 + 重新编译 ⇒ 手写实现逐字节不变 + PHP 静态检查报未实现
  方法」。
- **S5b**：Action effects 引用 service 的校验链 = `CAP-018`（存在）→
  `CAP-002`（usable_in）→ `CAP-PROJ-001`（投影降级 info）；实体侧
  `EntityCapabilities.Services` 作派生引用视图的形状由 S5b RFC 裁决；
  参数 binding（`from: input|selection`）落在 Action `bindings`。
- **T12a**：abi 比较对象 = §5 定义的契约签名（方法集 + errors 码集），
  target 无关、golden 在 TIR 层；`reports/T12a.md` 产生后本文 §5 与其冲突处
  以机制报告为准并回改本文。
- **S2a**：确认 `CAP-021/022` 号位并入映射表（或 CAP-022 复用 PAT-RPT）。

## 9. Spec impact（获批后另行派发，不在 S5-B 顺手做）

- `spec/05-actions-and-capabilities.md`：`usable_in` 闭集本轮登记为
  `{action_effect}`；service 条目形状按 §3 修订 examples。
- `schemas/`：`capabilities` 段 schema（S5-B 交付时随实现登记）。

## 10. 开放议题（不阻塞获批）

1. `CAP-022` 是否并入 S4 的 PAT-RPT 码族（§7）。
2. xlsx 导出的 target 支持矩阵与降级码（S5-B 只接 csv；声明 xlsx 的报错路径
   要在 S4/S7 的 format 体系里复核一次）。
3. `outputs` 结构化（object）何时进闭集——需真实语料（BM-SPEC §4.1）。

---

## 11. Spec 落点与勘误（Informative，D-47 Q1 收口）

> 本节为**追加**记录，不删改 §3–§10 原述。normative 落点已转至 `spec/`；
> 本文 §3/§4/§7 自本节起为 **Informative 摘要**，不得与 spec 并列作第二份 MUST。

### 11.1 声明字段闭集（审计 D-10）

`kind: service` 的唯一条目形状，以 `spec/05-actions-and-capabilities.md` §2.2 为准，
与 `internal/capir/service.go` 的 `ServiceCap` 对齐：

| 层级 | 字段 | 说明 |
|---|---|---|
| 条目 | `name` | `^[a-z][a-z0-9_]*$`（`CAP-011`） |
| 条目 | `title` | 必填 |
| 条目 | `description` | 选填 |
| 条目 | `usable_in` | **闭集 `{action_effect}`**；闭集外 → `CAP-021`（error，不降级） |
| 条目 | `inputs[]` / `outputs[]` | `{name, type, target?, required?}`；`type` ∈ BIR 字段类型闭集；`reference` MUST 带已声明的 `target`（`CAP-014`） |
| 条目 | `errors[]` | `{code, retryable?}` |

- `kind` 固定 `service`；其他取值 → `CAP-013`。
- 禁止 `object` / 嵌套结构类型；`implementation` / `entity` / `from` / `field` 不进 BIR（`CAP-017`）。
- **非当前 Level Profile 符合性要求：** 该形状属 Future Level 3（`spec/05` 章首）；当前
  Level Profile 不因本文增加声明要求。

### 11.2 `once` 勘误（审计 D-11）

- **现行（已交付）：** overlay 注册表**条目式 `once: true`**——`templates/laravel/overlays/registry.yaml:35`
  的 `service_impl` 条目；`internal/render/overlay_registry.go` 的 `Once []string` 顶层列表
  仍被解析，但 service 实现不使用该声明方式。
- **RFC 勘误：** §5「实现 = 顶层 `once:` 列表 + 单层通配 `app/Services/*.php`」与 §5 拒绝表中
  「条目式 `once: true`」一条，均为历史叙述，**不再作为现行契约**；「一次归属，终身归属」
  三条契约（`ARCHITECTURE.md`）不变。
- 顶层 `once:` 列表的解析与通配语义不删除（兼容既有 target），但不得作为新增 service
  声明的推荐写法。

### 11.3 代码映射

- 服务/export 面诊断：`CAP-011..022`（`codes.go` 现行 Active；CAP-021 = `usable_in` 闭集外，
  CAP-022 = export `scope.range.from` 未声明）。
- 行动面消费：`CAP-018`（未声明 service）→ `CAP-002`（`usable_in` 不含 `action_effect`）→
  `CAP-PROJ-001`（error）。
