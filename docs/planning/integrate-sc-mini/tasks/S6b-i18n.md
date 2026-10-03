# S6b：i18n——与父项目 RFC-0007 对齐后落地

- **依赖**：阶段 A 依赖 S3b（经 S3a 已间接依赖 S1）；阶段 B 另依赖 T12a，且阶段 A 获批
- **性质**：先修订 RFC-0007（**写完停下等人审**），获批后写代码
- **规模**：M–L

## 背景（重要：父项目已有一份 i18n RFC）

父项目已有 `WT/docs/rfcs/RFC-0007-i18n-localization.md`（draft）。它的裁决是：

- i18n **不是 Pattern**；
- Kernel 新增 `localized_string` 字段类型；
- Presentation 层使用结构标签 i18n。

sc-mini 的 i18n（R6 已交付，见 `SC/docs/i18n.md`）分两条轨：

- **静态轨（界面文案）**：BIR 顶层 `locales:`；编译期发现 key；每种语言一个语料文件；产物是前端 JSON 和服务端 bundle；`scc i18n scaffold`。
- **动态轨（业务多语言字段）**：每个实体一列 `i18n` JSON；默认语言留在真列；locale 不进入 SQL。

两边需要对齐的点：

1. 静态轨与 RFC-0007 的"结构标签 i18n"大概率是同一件事。需要核对 key 体系和语料位置，以及 `locales` 放在 BIR 顶层是否违背"薄 BIR"。
2. 动态轨统一以 `localized_string` 声明字段的多语言内容语义，不采用 `i18n: true` 作者面。BIR 不声明 JSON 列名或存储策略；sc-mini 的每实体一列 JSON 是物理实现候选，与字段类型不构成二选一，也不作为约束或默认实现。
3. 父项目 SRA 的字段授权与多语言列如何交互，例如被裁掉的字段的译文是否也要裁掉。

## 必读

- `WT/docs/rfcs/RFC-0007-i18n-localization.md`（全文）
- `WT/patterns/registry/lookup.yaml` 中 `unspecified.localization` 的部分
- `WT/spec/02-kernel.md` §2.4
- `SC/docs/i18n.md`、`SC/docs/archive/plans/phase-4-i18n.md`
- `SC/internal/pass/i18n_*.go`、`lower_i18n.go`、`SC/internal/tir/i18n.go`
- `SC/templates/gin/overlays/i18n_validate.go.tmpl`、`SC/templates/vue3/overlays/i18n_script.inc.tmpl`
- `reports/S2a.md` 及 `../code-mapping.md` 中的 `I18N-*`
- S1 报告、`WT/internal/projection/` 与 `WT/packages/sra-laravel/`：动态轨必须理解 L1 授权和运行时字段过滤；这些上下文已经由间接依赖提供，不新增重复依赖边

## 阶段 A：修订 RFC-0007

在 RFC-0007 中增加一节"与 sc-mini 实现的整合"，内容包括：

1. 静态轨：
   - key 体系，例如 `Entity.label`、`Entity.field.label`、`ui.action.*`、校验消息；
   - 语料文件位置；
   - `locales` 放在哪里。可选位置有 BIR 顶层、应用配置、target 配置，按"薄 BIR"原则论证选择。
   - 不再保留"源语言没有语料文件"、"文件内的 `locale:` 才是权威"这两条 sc-mini 规则的理由（如果要保留，也给出理由）。
2. 动态轨：先定义 `localized_string` 的语义契约，再独立评估物理实现：
   - 语言集合、回退、缺失/空值/删除、校验、查询与比较、读写更新契约；尚未确定的规则显式列为待审，不由存储方式反向决定。
   - 比较每实体集中 JSON、每字段 JSON、翻译表等候选，覆盖 schema 演化、查询、DP 投影、SRA 字段授权、导入导出与并发更新。
   - 按 target 能力与应用需求显式选择实现，记录选择依据与配置归属；不在 BIR 或业务规范中指定存储策略，也不预设集中 JSON 为默认。
   - 不沿用 sc-mini 4e 的“locale 不进 SQL”、仅默认语言引用显示或 PUT 全量替换作为规范限制。目标无法满足已声明语义时须显式诊断，不得静默降级。
3. "编译器诊断不做 i18n"：保持。
4. 两个 target 的产物形态：vue-cap 和 laravel-cap 分别生成什么。

写完后**停下等人审**。

## 阶段 B：代码（按获批的 RFC）

1. 新增 i18n Pass：key 发现，以及语料缺失或多余时的诊断。
2. v2 TIR 增加 i18n 承载结构，不含语言拼写。
3. vue-cap：生成 `src/i18n/*.json`，模板中的文案改用 `t(key)`；laravel-cap：生成 `lang/<locale>/*.php`，校验消息用 key。
4. 动态轨按获批的 `localized_string` 语义契约与显式选定的 target 实现落地，并接入 DP 和 SRA；存储选择留在实现层，BIR 不承载物理策略。
5. `scc i18n scaffold`：只写一次（once 语义）。

## 不做

- 将集中 JSON、locale 不进 SQL、仅默认语言查询/引用显示或 PUT 全量替换设为统一约束或默认；是否需要 locale 参与查询由获批语义契约决定。
- 提前建设全部存储策略；本任务只实现获批范围，其他候选保留为设计选项。
- 诊断信息的 i18n。

## 验收

- 阶段 A：RFC 修订覆盖 4 点；分别给出语义契约与存储候选比较表，明确实现选择与尚未确定项，不混淆字段类型与物理布局。
- 阶段 B：
  - 缺失 key 的负例触发诊断；
  - scaffold 重复执行时，不覆盖已经翻译的语料；
  - T2：切换语言后，校验消息使用对应语言；
  - 被字段授权裁掉的字段，其译文同样不出现；
  - BIR 以 `localized_string` 声明，未引入 JSON 列名或存储策略；
  - 按获批契约验证回退、缺失/空值、查询/引用显示和更新行为；目标不支持的已声明能力触发显式诊断；
  - 一致性断言以语义行为为准，不将特定物理布局作为跨 target 验收条件；
  - conformance 全绿。

## 交付物

- RFC 修订、代码、`reports/S6b-A.md`、`reports/S6b-B.md`
