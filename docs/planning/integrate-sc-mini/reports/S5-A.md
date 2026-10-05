# S5-A 交付报告：RFC-0019（Declared Service 与 export 导出投影）

- **结论**：✅ 阶段 A 完成。RFC-0019 已写完，**停下等人审**（任务文件明文要求，未进入阶段 B）。
- **性质**：只新增文档（RFC + 本报告）+ README 状态表 S5 行更新；未改任何 Go 代码、模板、golden。

## 改动文件

| 文件 | 类型 | 说明 |
|---|---|---|
| `docs/rfcs/RFC-0019-declared-service-export.md` | 新增 | S5 阶段 A RFC，裁决任务文件 5 个问题 |
| `docs/planning/integrate-sc-mini/reports/S5-A.md` | 新增 | 本报告 |
| `docs/planning/integrate-sc-mini/README.md` | 修改 | 状态表仅动 S5 行（先重读后改，未触碰其他 agent 的行） |

## 5 项裁决一览

| # | 问题 | 决定 | 关键理由 | 拒绝的方案 |
|---|---|---|---|---|
| 1 | capabilities 注册表 BIR 写法 | 应用级顶层 `capabilities:` 段；条目 `{name, kind: service, title, description, usable_in, inputs, outputs, errors}`；类型只用 BIR 字段类型闭集（以 schema 为权威）；禁止 object/嵌套输出；**不设 entity / implementation 字段**；CapIR 新增应用级 `Services []ServiceCap`（实体侧留作 S5b 派生引用视图） | 对齐 BM-SPEC §3 能力目录模型；实现绑定属 Target（BCT §2.4 词法边界）；本轮无 Action ⇒ 实体侧存放是零消费字段 | sc-mini 的 `entity` 字段随服务走；`returns.type: object`；放 `EntityCapabilities.Services` 作主存放 |
| 2 | usable_in 闭集 | 本轮仅 `{action_effect}`，单元素；闭集外取值 = 编译错误（议题码 CAP-021），不解析、不预留死枚举；引用侧校验（CAP-018 / spec CAP-002 / CAP-PROJ-001）登记给 S5b | BM-SPEC §3.1 分层失守警告；每扩一个取值须连运行时与投影降级一起交付；单元素闭集可直接注册 CheckClosedSetCoverage | 闭集含 computed/validation 但报 warning（死枚举）；照抄 BM-SPEC 示例的 workflow_step/entity_action/agent_tool |
| 3 | overlay 注册表写法 | **复用 S2b 已交付的顶层 `once:` 路径列表**（WT `internal/render/overlay_registry.go`，非 sc-mini 条目式）；契约 `app/Services/Generated/XxxContract.php` generated（无需声明）；实现 `app/Services/Xxx.php` once，经新增**单层通配条目** `"app/Services/*.php"` 声明（S5-B 对 S2b 的最小扩展，不命中 Generated/ 子目录）；abi 比较对象 = 契约签名（方法集 + errors 码集，target 无关，golden 在 TIR 层），比较实现归 T12a（ADR D-exec-2） | README 速查表明确 S5 复用该机制；服务集合动态、顶层列表静态 ⇒ 需要通配桥接；S5-B 依赖不含 S3b，不能等条目式注册表 | 条目式 `once: true`（依赖未交付的 S3b）；逐服务静态路径（不可预知）；递归目录前缀（会误伤 Generated/ 下的契约）；S5 自带 abi 比较（越界） |
| 4 | export 声明 | 扩展 `ImportExportCapabilities`：`export: {format(csv\|xlsx), columns, filters, scope.range{field,from,required}}`；列 = columns ∩ L1 读投影 ∩ 字段授权；过滤归 L3；scope.range.from 引用 ranges 名（S4 交付前声明即报错，不空转）；**不迁移手写 selection 钩子，选择闭集 scope**（D-expr 判据：过滤要进 list 与 export 两处 SQL、要进 conformance 闭集覆盖）；本轮 export 不新增 Service 引用位置；`scope.set` 不在本轮（命名切片归 S5b RFC） | 00-decisions §3 原文落形；sc-mini 的 scope 分发实测已是编译期闭集（service_scope_test.go 的拒绝分支）；export 不该是第二个 escape hatch | CEL 过滤；迁移手写 selection；format 沿用 formats_ceiling 复数；export 端点引用 Declared Service |
| 5 | 诊断码 | 全部落映射表已排号的 **CAP-011..020**（逐码触发条件见 RFC §7，含两处语义修订：CAP-013 只管 kind、CAP-014 修订为 reference.target 校验）；新增两项**议题**号位 CAP-021（usable_in 非法）/ CAP-022（range 名不存在，可能并入 S4 的 PAT-RPT 族），S5-B 前与映射表确认；负例先行 | 00-decisions §11「不得并行另定命名空间」；CAP 前 20 号在 WT 代码零出现（已 Grep 确认未被抢占） | 新建 SVC-* 前缀；沿用 SCP-*（整段暂不迁移，落点归 S5b）；usable_in 复用 CAP-013 |

## 发现（任务外，未处理）

1. **格式差异实证**：任务文件问 3 与 errata（00-errata §T12 机制第 2 条）用的是 sc-mini 条目式 `once: true` / 「`once: true` 条目声明的 `abi:` 字段」措辞，而 WT S2b 已交付的是顶层 `once:` 路径列表。RFC 按「服从已交付事实」裁决，T12a 启动时需以其机制报告为准对齐（RFC §8 已写明冲突时以 T12a 报告为准并回改）。
2. **`ImportExportCapabilities.StreamExport`**（`internal/capir/types.go:565`）：注释写「Recommended as default」，但整结构零消费。本轮扩展未触及该字段；S5-B 接线 columns/filters/format/scope.range 时应一并决定其去留（接通或删除），已在 RFC 验收「每个新增字段都有消费方」范围之外，登记提醒。
3. **`formats_ceiling` 与 `export.format` 的家族校验**：csv/xlsx 均属 interchange 家族，校验逻辑简单；但若后续 document 家族格式（pdf/word）要作为 export format，需先过 formats_ceiling 闭集扩展，RFC §7 CAP-019 的条件式已预留形状。
4. **S5-B 若先于 S4 实施**，`scope.range.from` 的 ranges 引用必然报错（设计如此，不空转）；若希望样例先用上时间窗，需 S4 的 ranges 声明先行，或接受样例不含 scope.range。这属于派发顺序决策，不在 RFC 裁决范围。
5. **SC 侧 `bir.Service.Entity` 的删除影响**：映射表 SVC-004 原语义（service.entity 未声明）随之消失，RFC 已将 CAP-014 语义修订为 `reference.target` 校验——这是对映射表描述的**语义修订**（号位不变），S2a 维护者更新映射表时应把该行说明同步。

## 未完成项

- RFC 处于 `review` 状态，**等人审**；获批后 S5-B 才能开工（依赖：A 获批、S3c、S2b、T12a）。
- `CAP-021/022` 号位待 S2a 映射表确认（RFC §7、§8 已登记）。
- `reports/T12a.md` 未产生（按任务文件要求，接口要求已写进 RFC §8，不依赖该报告）。
- 阶段 B 全部未开始（含 once 通配条目实现、schema 登记、spec 修订——后者获批后另行派发）。

## 验收对照（任务文件阶段 A）

| 要求 | 状态 |
|---|---|
| RFC 覆盖 5 个问题，每项有决定+理由+拒绝方案 | ✅ RFC §3–§7 |
| 文档风格与 docs/rfcs/ 既有 RFC 一致 | ✅ 对齐 RFC-0017 的表头/证据/裁决结构 |
| 不改任何 Go 代码、模板、golden；只新增 RFC + 报告 | ✅ `git status` 仅两个新文件 + README 编辑 |
| 写完停下等人审，不继续阶段 B | ✅ |
| 报告写至 reports/S5-A.md | ✅ 本文件 |
| README 状态表先重读再改，只动 S5 行 | ✅ |
