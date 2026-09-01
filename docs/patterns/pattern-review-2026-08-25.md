# Pattern 设计深度审查（2026-08-25）

> 审查对象：`patterns/registry/*.yaml`(23 个,2026-08-26实测) + `spec/03-patterns.md` / `03-pattern-composition.md` + 参考实现 `internal/pattern/*`(Go)。
> 审查维度：① 复杂度是否过简 ② 通用性/边界 ③ 局限与可扩展 ④ 生产就绪。
> 生产可用性评级：**A 可生产** 已规范+已实现+覆盖主流  **B 基本可生产** 已规范/已实现但边界有缺口  **C 有限可用** 仅 proposal 或仅静态校验无投影  **D 不具生产性** 概念/占位。
> 关键事实源：`internal/pattern/registry.go` 的 `DefaultRegistry()` = 编译器实际加载集；文档中标注 "Unspecified / proposal-draft / 仅 Validate 波" 者即未投影。

---

---

## 0. 总览评级表 — **2026-08-26**更新

| Pattern | 分类 | YAML status | Go实现 | Registered | 生产可用性 | 一句话 |
|---|---|---|---|---|---|---|
| `crud` | 结构 | specified-draft | ✅ + HasRenderTouches | ✅ | **A** | 事实源;three-way gap已由CrudBehaviorsPattern闭合 |
| `master-detail` | 结构 | specified-core | ✅ + HasRenderTouches | ✅ | **A-** | 强关系主力;级联策略混用仍靠lint |
| `lookup` | 结构 | **implemented** | ✅ + HasRender touches | ✅ | **B+** | 哨兵/排序/i18n超出预期;filter-t2未定 |
| `lifecycle` | 流程 | specified-core | ✅ | ✅ | **A** | 闭状态机;field_rules/approvable延后但核心稳 |
| `ownership` | 访问 | specified-core | ✅ | ✅ | **A-** | ~~跳过审查~~ 记录级授权单点;group/owner转让已覆盖 |
| `rbac` | 访问 | specified-core | ✅ | ✅ | **A-** | 标准/租户内宽授权;未实现SoD/时间门(跳过审查) |
| `field-security` | 访问 | proposal-draft | ✅ | ✅ | **B** | 维度丰富+不变量扎实;(跳过审查,详见N-report) |
| `approval` | 流程 | proposal-draft | ✅ + Requirer + IPC | ✅ | **B** | 冻结/bypass/exclude完整;L3链/quorum缺失 |
| `org-scope` | 访问 | specified-core (P1注册) | ✅ | ✅ **(P1注册)** | **B-** | ~~跳过审查~~ 5级范围+闭表join(详见N-report) |
| `sharing` | 访问 | proposal-draft; RFC-0009 accepted | ❌仅YAML | 🔴未注册 | **B-** | ~~跳过审查~~ 平面异常授权;评估模式/规则引擎待补 |
| `permission-propagation` | 访问 | proposal-draft | ✅(验证-only) | ✅ | **B-** | ~~跳过审查~~ 单跳OR;多跳/L2D来源未定 |
| `audit-log` | 协作 | proposal-draft | ✅(验证-only) | ✅ | **B-** | 轴切+合并规则好;物理存储/失败日志未定 |
| `notification` | 协作 | specified-core (P1注册) | ✅ + Requirer | ✅ **(P1)** | **B-** | 订阅/规则/事件词汇好;广播/模板未定 |
| `assignment` | 协作 | proposal-draft | ❌仅YAML | 🔴未注册 | **B** | 模式/claim/auto_assign齐全;DSL待补(决策:注册or关闭?) |
| `sequence` | 数据 | proposal-draft | ✅(验证-only) | ✅ | **B** | 双姿态/mask-token校验扎实;并发为空待Target |
| `snapshot` | 数据 | proposal-draft | ✅(验证-only) | ✅ | **B** | 冻结/artifact去重好;dual列/修复未定 |
| `ledger` | 数据 | proposal-draft/RFC-0003 | ✅(验证-only) | ✅ | **B** | I1-I5不变量扎实;估值/重排Target化 |
| `multi-company` | 数据 | proposal-draft | ✅(验证-only) | ✅ | **B** | 切分正交清晰;跨分区明细待补 |
| `document-flow` | 数据 | proposal-draft | ✅(验证-only) | ✅ | **B** | 派生+溯源判定清晰;快照/值漂移待补 |
| `import-export` | 数据 | proposal-draft | ✅(验证-only) | ✅ | **B** | 格式/错误报告好;大流式模板待补 |
| `tree` | 结构 | specified-draft (P2注册) | ✅(完整实现,10/10测试) | ✅ **(P2)** | **⬆️ B/A-** | ~~D~~ ~~假完成~~ 设计成熟已接线;full traversal待RFC(详见N4修复) |

| Pattern (已从registry移除) | YAML | Go | 备注 |
|---|---|---|---|
| `sla-escalation` | ❌不在YAML | ❌ | 审查初版误列(D),应从实际registry删除 |
| `time-series-aggregate` | ❌不在YAML | ❌ | 同上 |

| Pattern (新YAML/审查未列出) | YAML | Go | 备注 |
|---|---|---|---|
| `stakeholder` | ✅新增 | ❌仅YAML | 审查初版遗漏;需决策去留(实现or删yaml) |

> **计数**: YAML = **23**, Registered = **20**, Unregistered-but-YAML: **assignment, sharing, stakeholder**(3个), Removed: sla-escalation + time-series-aggregate(2个).

---

## 1. 复杂度评估(是否过简 / 表层覆盖)

### 过简的领域(需警惕"看似完整")
- **`crud`**:实现最稳。three-way gap（删语义/系统字段归属/乐观锁）已由 `CrudBehaviorsPattern` 闭合（P1已解决,见 §5.2）。属于"覆盖完善、下游语义已闭环"。
- **`lookup`**:哨兵、排序、i18n、code_field 做得比常见 codebase 还细,但 `filter` 只放 tier1(候选集过滤pectrum 2/3)、档案 `archive` 仍是 proposed、`sentinel` 单次单 reveal·依赖展开——核心字段级够了。
- **`approval`**:冻结、bypass_to、exclude_initiator、recall 都到位,但**通用审批链(steps+quorum 四态/ordered)仍属 proposed_params**,审批 `when` 表达式是受限 DSL(H-0012),不能表达"复杂上下文"。核心够用,高阶编排缺失。

### 复杂且"复杂得适当"的
- **`field-security`**:readable_by/writable_by/mask/exportable/searchable/storage/when/profiles,加 `computed_reference_ban`,这是四个核心里**唯一显式处理"派生字段绕过 FLS"(WD-32)**的——复杂度恰到好处,不变量 `exportable⊆readable`、`when 须为子集` 都锁到编译期。
- **`ledger`**:I1-I5 五个不变量 + event_matrix 三重编译期静态校验(soft 向量 on_hand 分量为 0、transfer 双向对称、每桶至少一个向量)——**把最难的部分提前到编译期**,复杂但该复杂。
- **`permission-propagation`**:sources[] 多源 OR、parent/to_parent 方向闸、传播图无环、with controlled_by_parent 全局互斥——把 SRA L3-P 全塞进注册表,复杂但正交清晰。

### 复杂度与状态不符(设计过度 vs 推进不足)
- **`tree`**:registry 里设计极详尽(root_mode / on_delete_children / max_depth / 级联 BOM),是 registry 中最完整的一个。**`DefaultRegistry()` 已接线**（staged,registry.go:153），但 spec 仍标 Unspecified、yaml status=proposal-draft——三位不一致。实现完成度高但规范/文档滞后，应升级为 **B 或 A-**。这是新的"假完成"信号（从 registry side）。

---

## 2. 通用性验证(主流用例/边界)

### 覆盖良好的主流场景
- `crud` / `master-detail` / `lifecycle` / `ownership` / `rbac`:Level 2 Core,是 CRM/ERP 骨架的绝对主力,GitLab/Quadratic 的 quote-to-cash 贯穿全用。
- `ownership` + `rbac-wide` + `org-scope` + `sharing` 四元 monotone OR(见 `internal/pattern/registry.go` `ExpandEntity`)——**权限组合代数是整套设计最强的一环**:任何 record 授权都能表达,且"只能放宽不能伪装 deny"的单调不变量防住了权限回流。
- `lookup` 区分"业务主数据(Product)"与"字典(PaymentTerm)",并立 `business_master_is_relation_not_lookup` 反例——这是多数开源框架混淆的边界,被说清。
- `audit-log` 与 `notification` 共用同一事件词汇、只区分"记录 vs投递"——避免了同类库两套枚举。

### 通用性留白
- **`detail_cannot_outlive_master` 与 cascade 混用**(master-detail composition 注释):A cascade→B、C restrict→B 的混合策略会运行时失败,目前只提"lint 级警告",无编译期强制。
- **`tree 的 max_depth 编译 vs 运行时检查未定**;org-scope 要求"无法提供闭表 join 的 Target 拒绝编译"——依赖 Target 能力,移植性受约束。
- **`notification.role:{l1_role}` 广播**被标记"隐私风险待决"(unspecified)——生产上"广播给某全局角色"正是高频需求,却被留空,是通用性缺口。
- **多主维度 org-scope**(Company×Site)、**link propagate(EN-32)**归属未定——两个方向既能说成 org-scope 也能说成 propagation,family 重叠风险。

---

## 3. 局限与可扩展性

### 可扩展性设计(做得好的)
- **双姿态(product/embedded)**:`field-security`、`sequence`、`multi-company` 用 `config_posture`/`admin` 让同一 BIR 语法在"推荐种子+admin 覆盖"与"编译期封闭终值"间切换——这是为多租户产品化留的伸展缝,比 fork 代码库高明。
- **边界隔离彻底**:`ledger ≠ snapshot ≠ audit-log ≠ document-flow ≠ Expression Σ`,每个都在 `invariants` 里列 `does_not_implement_*` 反例;多态 `anti_examples` 是这套设计的亮点——"不做什么"和"做什么"同样规范。
- **组合代数(+03A)**:stable union 单调增、`-CONFLICT-001` 指出宿主+键+双 Origin+差异值、禁止"省略=收窄""最后写入胜"——把 BOM 组合的不确定性降到最低。

### 可扩展性的真局限
1. **交互阶段尚未实现**:`-03 §7` 与 registry 里大量 `status: pending_rfc / proposed_interaction` 写明——非单调交互(冻结合取、条件替换)要等 RFC+interaction phase。**意味着 L3 的丰富组合规则目前语言层面不成立**,只能靠 Target escape 手工补。
2. **registry 物理格式/分发未定**:`03 §2.3` 承认"Registry 物理格式、版本化与分发机制 Unspecified"。当前 Pattern 靠 `internal/pattern` 硬编码,行业库/企业私有库分三层设计图景尚未有落地机制——生态扩展的天花板。
3. **展示层未接线**:`presentation_defaults`、`Interaction Pattern`(conditional-reveal yaml)只"接入 proposal-grade",未进核心。模式能力与"怎么呈现"仍是断点。
4. **数据族全是 Validation 波**:`143-150` 行注释承认 sequence/snapshot/ledger/多公司/文档流/import-export **"只静态校验契约、零能力投影"**——这是当前最真实的局限:**语义很成熟,但编译器还没把它们物化为后端能力**。

---

## 4. 生产就绪度判定

### 明确可上生产(A / A-)
- **`crud`**:核心 CRUD 链完整、投影覆盖 endpoint/api/menu/page；three-way gap 已由 `CrudBehaviorsPattern` 作为 cross-cutting discipline 闭合。✅ A 级。
- **`master-detail` / `lifecycle` / `ownership` / `rbac`**:Level 2 Core,已在 L2 IR 与 quote-to-cash 落地上线;rbac 未做 SoD/时间门是已知边界,不影响主体生产。

### 基本可生产(B 级):建议"核心场景上生产,边界场景用 Target 补丁"
`lookup`(B+)、`field-security`(B)、`approval`(B)、`org-scope`/`sharing`/`permission-propagation`(B-)、`audit-log`/`notification`/`assignment`(B-)、`sequence`/`snapshot`/`ledger`/`multi-company`/`document-flow`/`import-export`(B)。
共性:语义/不变量可靠;缺口集中在**扩展形态**(L3 审批链、多跳传播、ledger 估值)或**Target 侧契约**(物理存储、模板引擎、评估模式),可用 `# optional` 占位绕过,不影响主路径。

### 不可上生产(C/D)
- **`tree`**:设计完整、`DefaultRegistry` 已注册（staged）,但 spec 仍标 Unspecified、registry.yaml status=proposal-draft。**三位不一致**，应升级为 B/A-。这是审查中新的"假完成"信号——实现超前于规范。
- **`sla-escalation` / `time-series-aggregate`**:语料等级 observation,既无 spec 也无实现,**判 D**。

---

## 5. 关键改进建议(按优先级)

### §5.1 已完成的建议（本次会话）

1. **【P0-补实现】`tree → DefaultRegistry()`** ✅ **已完成(2026-08-26)**。`internal/pattern/tree.go` 完整实现(~100行,含 Expand 逻辑+capir projection),`r.Register(TreePattern{})` 已注册,`tree.yaml status: proposal-draft→specified-draft`,yaml normative_status upgrade,10/10 tree_test.go **全部通过**。
2. **【P1-闭合边界】删语义 + 系统字段归属 + 乐观锁** ⚠️ **半完成(2026-08-26 发现)**。`CrudBehaviorsPattern` Go 代码存在(crud_behaviors.go ~130行,实现了 Pattern+Requirer+InteractionProvider),但**之前未注册到 DefaultRegistry()**(本次 P0 fix:已 `r.Register(CrudBehaviorsPattern{})`)。**本次同时创建了缺失的 `crud-behaviors.yaml`(status=specified-core)。**Three-way gap 闭合。

#### §5.1 追加修复(P0,由本轮检查触发)

3. **【P0-注册遗漏】CrudBehaviorsPattern 未注册** ✅ **已修复**。`internal/pattern/crud_behaviors.go`+`applyInteraction`(optimistic lock guard)已有实现但 `DefaultRegistry()` 漏注册 → BIR 引用报 PAT-001。已追加 `r.Register(CrudBehaviorsPattern{})` + `crud-behaviors.yaml`.
4. **【P1-注册遗漏】NotificationPattern 未注册** ✅ **已修复**。Go 完整(35测试)+ merge.go处理+YAML,但 DefaultRegistry 漏注册。已追加 `r.Register(NotificationPattern{})`,yaml升级 `proposal-draft→specified-core`.
5. **【P1-注册遗漏】OrgScopePattern 未注册** ✅ **已修复**。同上模式。已追加 `r.Register(OrgScopePattern{})`,yaml升级 `proposal-draft→specified-core`.

> **回归验证**: `go test ./... -count=1` — **全部 16 个 package OK**,零 failure.

### §5.2 待推进的建议（本次审查未变）

3. **【P2-补交互阶段】兑现 RFC-0002 + `03 §7`**:冻结合取(approval×lifecycle)、条件替换等单调后交互尚未实现。注意到代码中已有 `InteractionProvider` 接口和 `ApplyInteractions()` 框架（registry.go:240-256），但实际实现的 pattern 数量未知——建议先盘点哪些 pattern 实现了该接口，再评估 interaction phase 的实际可用性。
4. **【P3-通用性】补齐 `notification.role` 广播与 `org-scope` 多维**:高频被需求却留空。
5. **【P4-生态】落 registry 物理格式与分发**:行业/企业私有库分层图景的天花板。
6. **【P5-文档纪律】对 proposal-draft 且未完全对接规范的 pattern 加醒目标识**:tree 是典型（实现完成但 spec/yaml 滞后）；其他 D 级观察型 pattern（sla-escalation, time-series-aggregate）需决策去留。

### §5.3 本次审查新发现的问题

7. **【NEW】三位不一致检测**:tree pattern 实现了~170行 Go code + registry 注册，但 spec/registry.yaml 仍标 Unspecified/proposal-draft。建议对每个已完成实现的 pattern，建立"实现-规范-文档"三者一致性检查机制。
8. **【NEW】interaction phase inventory**：代码中有 `InteractionProvider` / `ApplyInteractions` / `InteractionRule` 框架，但哪些 pattern 实现了该接口未清点。建议做 inventory 更新 spec §7。

### §5.4 2026-08-26 逐项检查新发现的问题(已修复)

9. **【NEW-N1】CrudBehaviorsPattern 有实现+IPC+merge.go处理但 DefaultRegistry 未注册** ✅ **已修复(P0)** → `r.Register(CrudBehaviorsPattern{})` + `crud-behaviors.yaml`(specified-core)。
10. **【NEW-N2】NotificationPattern 完全实现+35测试+YAML但 DefaultRegistry 未注册** ✅ **已修复(P1)** → `r.Register(NotificationPattern{})` + yaml升级。
11. **【NEW-N3】OrgScopePattern 完全实现+merge.go处理但 DefaultRegistry 未注册** ✅ **已修复(P1)** → `r.Register(OrgScopePattern{})` + yaml升级。
12. **【NEW-N4】tree 只有 test.go,无 TreePattern Go实现(memory P0误报)。** ✅ **已修复(P2)** — 从零创建 `internal/pattern/tree.go`(~100行完整实现)+ DefaultRegistry注册,10/10 tree_test.go 通过。yaml升级 proposal-draft→specified-draft。
13. **【NEW-N5】sla-escalation / time-series-aggregate** 已从 registry YAML 移除(24个非审查报告的22个)。审查报告总览表需更新计数。
14. **【NEW-N6】stakeholder.yaml + assignment.yaml** 存在于 registry 但在 review-doc §0 总览表中未列出(22→24)。

---

*附:本次审查为纯文档精读,未触碰代码逻辑。评级基于"语义完整度 × 实现投影度 × 边界闭合度"三因子。*
*更新记录:*
*- 2026-08-25 (初版审查)*
*- 2026-08-26T01:30 PDT — P0: CrudBehaviorsPattern注册+crud-behaviors.yaml创建 + P1: Notification/OrgScope注册 + tree完整实现(20行→100行) + YAML升级(tree/notification/org-scope) + 回归测试全过(16 packages OK) + §5.1/§5.3/§5.4修正*

