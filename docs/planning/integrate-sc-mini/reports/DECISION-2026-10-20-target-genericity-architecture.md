# DECISION-2026-10-20 — Target 通用性四项架构裁决（A1–A4）

- 状态：**已随 D-48 落盘生效**（2026-10-20；D-48 见 `docs/planning/integrate-sc-mini/DECISION-JOURNAL.md` §4）
- 日期：2026-10-20
- 基线：`820a067`
- 关联：整改台账 [target-genericity-remediation-2026-10-20.md](target-genericity-remediation-2026-10-20.md)；计划 `/Users/edo/.workbuddy/plans/cosmic-pulse-turing-an1IbIl-.md`
- **本裁决授权来源：owner 2026-10-20 对改进计划的执行授权与原话** —— 授权按计划执行 B0–B5，并明确「允许推翻旧的不合理决定」；原话以 owner 2026-10-20 消息为准，本文件不代拟、不改写。D-48 是落盘凭据。

> 本文件是 A1–A4 的**完整裁决草案**：每条含现状（file:line）、裁决、理由三条、可证伪实验、`spec/10` 规范落点、影响批次、重开条件。B0 不改任何 `.go` / `.jet` / `.yaml` / `spec`；条文文本是**拟改稿**，由对应批次落盘。

---

## A1 路由语法属模板，不设 `transport` 词汇键

### 1. 现状（file:line）

- `spec/10-target-vocabulary.md:58`（MUST 级）：「**路由语法**（`:id` vs `:customer`）由 target 在 `transport` 词汇中声明映射规则」；同文件 §2 表格 `transport` 行（:25）写「API 前缀、**成员槽语法**」。
- `internal/render/v2/target.go:289-294` 的 `TransportDesc` **只有** `APIPrefix string`。
- `schemas/target.manifest.schema.yaml:119-123` 的 `transport` 只允许 `api_prefix`，且 `additionalProperties: false`；`LoadTarget` 用 `KnownFields(true)`（`target.go:448`）⇒ **照规范加键会加载失败**。
- 范式已在仓库跑通：`internal/render/v2/context.go:104-114` 的 `SearchRouteEntry{Path, Param bool, Suffix, Method}` 不携标点；gin 模板写 `/:viewId`（`templates/gin/overlays/handler.go.jet:131`），laravel 写 `{viewId}`（`templates/laravel/overlays/scc_api.php.jet:32`）。
- 最深违例：`internal/projection/wire/wire.go:632-638` 把 `"/:id"` 当作 `routeActions` 的 map 键，`wire.go:788-790` 用 `strings.HasSuffix(rest, "/:id")` 匹配。路由**语法**被当成匹配谓词。

### 2. 裁决

1. **IR / CapIR 只携带逻辑成员槽名与成员位标记**（该段是不是成员位、槽名是什么），MUST NOT 携带路由标点。
2. **路由标点由各 target 的模板拼写**：gin `:slot`，laravel/vue `{slot}`；模板可选择任何本 target 路由器的写法。
3. **词汇表不承载路由语法**：`transport` 的闭集保持只有 `api_prefix`；不新增 `member_slot` / `path_param_style` / `route_syntax` 一类键。
4. `spec/10:58` 第二条被**推翻**，§2 表格 `transport` 行的「成员槽语法」四字删除。

### 3. 理由三条

1. **本仓 Jet 没有模板内函数**（`pipeline.go:80-87` 只有 6 个 global），词汇键声明了也无法把 `%s` 与槽名合成 segment，拼写仍会回到 Go——加键买到的是假外置。
2. **范式已被 `SearchRouteEntry` 证明**：gin 与 laravel 已用同一视图模型拼出两种标点，零词汇键；B3 只需把它升格为唯一路径载体，不必发明机制。
3. **加键会立刻产生两套成员槽表达**（`Param bool` vs `member_slot`），且 schema 当前会拒绝新键；先改 schema 再改规范，成本高于直接推翻。

### 4. 可证伪实验

把 `templates/gin/overlays/handler.go.jet:131` 的 `:{{ .Param }}` 段改成 `{{ "{" }}viewId{{ "}" }}` 形态（laravel 已如此）⇒ **gin 全部路由串改变**，而 `internal/` 与五份 `target.yaml` 一字不动、全部测试绿。若必须改任何 Go 文件才能完成该切换，A1 错。

反向负例：向任一 `target.yaml` 的 `transport:` 塞 `member_slot: colon` ⇒ `LoadTarget` 必须报 unknown field。

### 5. 规范落点（`spec/10` 具体条文）

- §2 表格 `transport` 行改为：`| transport | MUST | 部分 | API 前缀 |`。
- §5 整节改为：

```markdown
## 5. Member slot (R9)

- Target IR / CapIR 携带**逻辑成员槽名**（如实体 snake_case 或字面量 `id`）与**成员位标记**；MUST NOT 携带路由标点。
- **路由标点**（`:id`、`{id}`、`<id>`）由各 target 的模板拼写；`transport` 词汇 MUST NOT 承载路由语法，加载器 MUST 拒绝此类键。
- `transport` 的闭集只有 `api_prefix`。成员槽的语义由 `RoutePath` 载体（B3a）与模板共同消费。
- `spec/11 §4.1` 的 `:id` 是 PS 声明面的历史拼写；其与本节的关系在 B3b 落规范时复核，本节不据此改 `spec/11`。
```

- 删除现 §5 第 3 条（「规则落地前以 CAP-TARGET-VOCAB 审计为准；本代只立法」）——B3b 落地后它失效。

### 6. 影响批次

- **B3a**：`RoutePath{Base, Member, Slot, Suffix}` 进 CapIR/TIR；改 `wire.go:632-638/788` 的匹配表；goldens 只允许载体字段变。
- **B3b**：三个后端模板拼标点；`tsPath` 移入 `js.go`；消 `context.go:506` 新违例；落 `spec/10 §5`。
- **B5**：registry 路由占位符统一为中立 `{name}`，补「naming 路径禁 `:`」元数据测试。

### 7. 重开条件

- 出现一个 target，其路由器**无法**用模板文本表达成员位标点（必须在运行期做正则/映射），且该 target 必须被支持。
- `spec/11:131`（edit 页路径 MUST 恰含一个 `:id` 段）被判定必须约束**非 PS 声明面**的路由，而不只是 presentation 额外页。
- B3b 完成后五 target 路由串不能保持逐字节不变，或 `grep '"/:id"' internal/render/v2`（排除测试）不能归零。

---

## A2 命名词汇只要 5 个键，其余四类各归其位

### 1. 现状（file:line）

- `internal/render/v2/context.go:421`（RouteView）、`:506`（search route）、`:737`（ControllerView.Name）、`context_export.go:89`、`context_reporting.go:515` 都写 `Resource/Entity + "Controller"`。
- `context_service.go:83`：`ContractClass: class + "Contract"`。
- `context_frontend.go:706/710/720`：`statsFetchName` / `breakdownFetchName` / `relatedFetchName` 三个函数名配方在 Go。
- `onceabi.go:159`：`ServiceSignature{Method: "execute", Returns: "array"}` 硬编码；overlay registry 的 `abi.service_signature` 今天只有 `"*"`。
- `context.go:776-779`：`_invariant` 是 Go 自造协议键。
- `context_frontend_action.go:155-167`：六个 search 调用名前缀与 gin registry 的 `action_methods` 逐字重复；注释称与后端「named alike」，但 laravel registry 是 `savedViews`/`storeSavedView`（失实）。
- `templates/*/target.yaml`：五份均**没有**任何 `naming:` 键（Grep 五键零命中）。

### 2. 裁决

1. **`naming:` 只要 5 个键**，值 = 今日字面量，产物零 diff：
   - `controller_suffix`（默认 `Controller`）
   - `service_contract_suffix`（默认 `Contract`）
   - `stats_fetch` / `breakdown_fetch` / `related_fetch`（默认即当前函数名配方）
2. **不进 `naming` 的四类，各有正确落点**：
   - once 的 `Method`/`Returns` ⇒ 扩 **overlay registry 的 `abi.service_signature`**（从 `"*"` 扩为 `{services, method, returns}`），不进 `target.yaml`——`ExtractOnceAbi` 不读 target.yaml，今天「已外置但消费端硬编码」的真因在 registry。
   - `_invariant` ⇒ **留 Go**，提升为具名常量；补「同一 IR 两后端 422 键集相等」断言。外置会让两后端返回不同错误键，是兼容性破坏。
   - 六个 search 调用名前缀 ⇒ 让 `templates/{vue,vue-cap}/overlays/registry.yaml` 声明 `action_methods`，改读 `OverlayRegistry.ActionMethod`（`registry.go:340` 已存在）；同时把 `context_frontend_action.go:158-159` 的失实注释改成事实陈述。
   - `ActionController` 类名 ⇒ **留模板**（Go 没有第二处）。
3. **资源命名（pluralize/snake_case）不在本裁决内**：它对应 B-P-04 的残余，见 §5.3 缺口表；本代不假装它已被 5 键覆盖。

### 3. 理由三条

1. 这 5 个是**唯一必须同时被 Go 与模板知道的标识符配方**；其余标识符要么只活在模板（`ActionController`），要么是编译器协议（`_invariant`）。
2. once ABI 已经在 registry 有键位（`"*"`），消费端却硬编码——扩 registry 是**接通既有机制**，不是新造词汇；放 target.yaml 会脱离 `ExtractOnceAbi` 的读取路径。
3. `_invariant` 是跨后端兼容面：同一 IR 的 422 键集必须相等。外置会把 target 差异带进错误协议，违背「换 target 不改行为契约」。

### 4. 可证伪实验

- gin 的 `controller_suffix: Handler` ⇒ gin 的类名、文件名、import **同变**，laravel 产物逐字节不变。
- `naming` 下加 `typo_key` ⇒ schema 与 loader **双红**。
- 删 vue 的 `related_fetch` 且 fixture 含 related 区域 ⇒ 构建红灯（不是静默默认）。
- 若只改 laravel 的 `controller_suffix` 而 gin 产物也变，说明键没有按 target 隔离，A2 错。

### 5. 规范落点（`spec/10` 具体条文）

- §2 新增一行：`| naming | MAY | MAY | 标识符配方：controller_suffix / service_contract_suffix / stats_fetch / breakdown_fetch / related_fetch |`。
- §3「覆盖契约」新增：

```markdown
- `naming.*` — 当 target 渲染消费该配方的产物（后端 controller / service contract、前端 api client）时 MUST 声明；缺键 = 构建失败，禁止静默默认。
```

- §1 末句补：「标识符配方属 target 词汇；`_invariant` 是编译器协议键，不属 target 词汇。」
- `spec/10 §2` 的 `service` 行注：「`service_contract` 槽读 `naming.service_contract_suffix`，禁止 Go 与模板双写」。

### 6. 影响批次

- **B2**：5 键 schema+struct+五份 yaml；`context_service.go:83` 改读 `.ContractClass` 消双写；search 前缀改读 `OverlayRegistry.ActionMethod`；修失实注释。
- **B4**：`abi.service_signature` 扩 `{services, method, returns}`，`onceabi.go:159` 改读 registry。
- **B2 附带**：`_invariant` 提为具名常量 + 两后端键集断言（不是词汇键）。

### 7. 重开条件

- 某个 target 必须改**资源命名**（复数化/大小写）才能工作 ⇒ 重新裁 B-P-04，不要塞进这 5 键。
- `_invariant` 被证明必须按后端不同（出现真实兼容性要求）。
- once ABI 需要 per-target 签名，而 overlay registry 的结构无法承载。

---

## A3 页大小拆成「列表 caps」与「选项页大小」

### 1. 现状（file:line）

- 五份 `templates/*/target.yaml` 都声明 `pagination.default_size` / `max_size`（gin 218-219、laravel 264-265、laravel-cap 200-201、vue 72-73、vue-cap 82-83）。
- `internal/render/v2/target.go:314-323` 的 `PaginationDesc` 同时承载 `SizeKey/PageKey/DefaultSize/MaxSize`。
- 列表 caps 的真值在 DP：`internal/projection/requests.go:59` 的 `RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100}`；`internal/lower/endpoint.go:115-121` 对带 `list` 的端点**强制要求** DP caps，缺则显式报错。
- `context.go:903-928` 的 `buildPager` 仍有 target 回落（916-926）；因上一条，真实 IR 走不到，只影响手搓 IR 的测试。
- **`max_size` 另有活消费者**：`context_frontend.go:1457-1460` 的 reference 选项页大小 `OptionPageSize`，缺失即构建失败。⇒ 一个键混装两个事实。
- `spec/10:53` 称唯一落点是「crud 文档位 + conformance 一致性断言」；该断言不存在（见整改台账 §2.3）。

### 2. 裁决

1. **列表 caps 唯一真值 = DP**（`projection/requests.go:59`）。删除 `PaginationDesc.DefaultSize/MaxSize`、五份 yaml 的两行、schema 的两行。
2. `buildPager` 改为：IP 缺 caps ⇒ **报 producer 违约**（显式错误），不回落 target 默认值。
3. **新增 `pagination.options_size`**（仅 vue / vue-cap，值 100）；`context_frontend.go:1460` 的 `OptionPageSize` 改读它。
4. 补 `internal/pattern` 一致性断言：`crud.yaml` 的默认值 == DP 常量；registry 的 `mode: offset` ≡ IR 的 `page`。
5. 改写 `spec/10:53`，使其描述真实落点。

### 3. 理由三条

1. `max_size` 有活消费者（选项加载），直接删会破坏 reference 字段的构建；拆成两个键才能既删列表默认值又保留选项页大小。
2. 列表端点的 DP caps 是**已强制的**（`lower/endpoint.go:115-121`），所以 target 侧的列表默认值对真实 IR 不可达；保留它只会制造第三份真值。
3. 页大小看起来像「三份真值」，根因是一个键混装两个事实；拆开后每份事实只有一个落点，`spec/10:53` 的不存在断言才有东西可断言。

### 4. 可证伪实验

- `pagination.default_size` 塞回任一 `target.yaml` ⇒ `LoadTarget` 红（schema/struct 已删）。
- `crud.yaml` 默认值 20→21 ⇒ 新增的 pattern 一致性断言红。
- 手搓一个无 caps 的 `tir.Pagination` ⇒ 显式报错，而不是静默 20/100。
- 删 vue 的 `pagination.options_size` 且 fixture 含 reference 字段 ⇒ 构建红。

### 5. 规范落点（`spec/10` 具体条文）

- §2 `pagination` 行说明改为：「列表请求 envelope 键名 + 选项页大小」。
- §3「覆盖契约」新增：

```markdown
- `pagination.options_size` — 当 target 渲染 reference 字段的选项加载器时 MUST 声明；缺键 = 构建失败。
```

- §4 第 3 条改为：

```markdown
- `pagination.size_key` / `page_key` MUST 只承载 HTTP 参数名。列表默认页大小唯一落点 = Data Projection（`projection/requests.go` 的 `RequestPagination`）；`target.yaml` MUST NOT 声明 `default_size` / `max_size`（加载器拒绝）。选项页大小是独立事实，落 `pagination.options_size`（仅前端 target）。
```

- §4 中「conformance 一致性断言」改为：「Pattern registry 一致性断言（`internal/pattern`，校验 `crud.yaml` 默认值 == DP 常量、`offset` ≡ `page`）」。

### 6. 影响批次

- **B1**：`target.go`、`context.go`（`buildPager`）、`context_frontend.go`、`schemas/target.manifest.schema.yaml`、五份 `target.yaml`、`internal/pattern/*_test.go`、`spec/10`。
- **B5**：registry 默认值/模式的一致性断言落点（与 B-P-08 同批）。
- **禁改**：`projection/requests.go` 的语义、所有 `.jet`、`transport` 段。

### 7. 重开条件

- 出现真实 target 需要在 `target.yaml` 声明列表 caps（例如服务端有与 DP 不同的硬上限），且该差异不能用 DP 参数表达。
- `options_size` 被证明必须随列表 caps 联动（不能独立取值）。
- 手搓 IR 被正式声明为受支持输入（当前只服务测试）。

---

## A4 六环接回视图模型，删模板两份 `GATE`

### 1. 现状（file:line）

- `internal/render/v2/actiongate.go:63-79` 的 `SixRingSpec` 是环序/码/HTTP 状态的唯一权威，`EvaluateActionGate`（225）与 `RunAction`（320）使用它；但**非测试消费者为零**。
- `templates/laravel/overlays/action_controller.php.jet:39-46` 与 `templates/laravel-cap/overlays/action_controller.php.jet` 同行号、同内容各写一份 `private const GATE`；运行时在 `:245` `foreach (self::GATE as $step)`。
- gin 侧没有六环实现，只有 `SCC_UNSUPPORTED` 声明（`templates/gin/overlays/routes.go.jet:27-35`）。

### 2. 裁决

1. 环序/码/状态进 `ActionGateView`（Go 视图模型），模板 `range` 渲染。
2. 删除 laravel 与 laravel-cap 两份 `private const GATE`。
3. 补负例：「Go 环表删一行 ⇒ 生成物少一环且测试红」。
4. gin 维持 `SCC_UNSUPPORTED`，本批不新造六环，只登记。

### 3. 理由三条

1. `SixRingSpec` 自称「single authority」，却零生产消费者；真正被执行的权威是两份模板常量——双轨且无机械联动。
2. 环序、码、HTTP 状态是编译器契约（RFC-0020 §11），不是 target 策略：不允许某 target 自行重排或改状态。
3. `range` 能保持生成物逐字节不变，同时把「一份真值」兑现；成本仅为视图模型加字段与模板替换。

### 4. 可证伪实验

- 从 `SixRingSpec` 删一行 `RingBindingComplete` ⇒ laravel 与 laravel-cap 的生成物 `GATE` 数组各少一环，相关测试红。
- **改动前**做同一删除 ⇒ 生成物**无任何变化**（证明双轨）。两条实验必须成对执行；若改动前生成物也变，说明模板并非独立权威，A4 的现状判断错。

### 5. 规范落点（`spec/10` 具体条文）

- §2 `action` 行说明改为：「`cel_types` 等（RFC-0020 gate）；六环序/码/状态为编译器契约，不由 target 声明」。
- 新增 §6（仍在 `spec/10` 内，不开新规范章节）：

```markdown
## 6. Action gate view

- 六环的环序、码与 HTTP 状态由编译器视图模型（`ActionGateView`）提供；target 模板 MUST 只 range 渲染，MUST NOT 重述环表。
- `action.cel_types` 仍是 gate 的唯一 target 拼写面。
- gin 一类未实现六环的 target MUST 以 `SCC_UNSUPPORTED` 显式拒绝，不得静默跳过。
```

> B4 的允许改清单当前不含 `spec/10`；若要把上述条文随 B4 落盘，lead 需在派发令里补上该文件，否则条文留到下一轮文档批。

### 6. 影响批次

- **B4**：`render/v2/{actiongate,context_actions,onceabi}.go`；两份 `action_controller.php.jet`；三份 `overlays/registry.yaml`；`analytics/window.go`。
- **登记不派**：gin 六环实现（保持 `SCC_UNSUPPORTED`）。

### 7. 重开条件

- 出现 target 需要**不同的环序或状态码**（例如合并环、把某环降为 403），且被证明是合法策略而非缺陷。
- gate 评估整体迁到 target 运行时，Go 的 `SixRingSpec` 变成第二份真值。

---

## 附：四条裁决的共同边界

1. 都遵守「机制进编译器、策略进 target、拼写进模板」三层；没有一条把 target 身份带进 IR。
2. 都不新增诊断码、不开 `spec/10` 之外的新规范章节（A4 的 §6 在 `spec/10` 内）。
3. 都以「产物逐字节不变」为第一验收；任何标识符或数字变化即回退（计划 §6 停止条件 1）。
4. A1 与 `spec/11:131` 的成员槽措辞关系**只登记、不裁决**：待 B3b 落 `spec/10 §5` 时复核 `:id` 是否仅约束 PS 额外页。
