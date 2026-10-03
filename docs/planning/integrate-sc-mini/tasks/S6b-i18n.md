# S6b：i18n——与父项目 RFC-0007 对齐后落地

- **依赖**：S3b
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
2. 动态轨（每个实体一列 JSON）与 `localized_string`（每个字段一个类型）是**两种不同的方案**，必须二选一或给出明确的组合方案，不能并存。
3. 父项目 SRA 的字段授权与多语言列如何交互，例如被裁掉的字段的译文是否也要裁掉。

## 必读

- `WT/docs/rfcs/RFC-0007-i18n-localization.md`（全文）
- `WT/patterns/registry/lookup.yaml` 中 `unspecified.localization` 的部分
- `WT/spec/02-kernel.md` §2.4
- `SC/docs/i18n.md`、`SC/docs/archive/plans/phase-4-i18n.md`
- `SC/internal/pass/i18n_*.go`、`lower_i18n.go`、`SC/internal/tir/i18n.go`
- `SC/templates/gin/overlays/i18n_validate.go.tmpl`、`SC/templates/vue3/overlays/i18n_script.inc.tmpl`
- `reports/S2a` 映射表中的 `I18N-*`

## 阶段 A：修订 RFC-0007

在 RFC-0007 中增加一节"与 sc-mini 实现的整合"，内容包括：

1. 静态轨：
   - key 体系，例如 `Entity.label`、`Entity.field.label`、`ui.action.*`、校验消息；
   - 语料文件位置；
   - `locales` 放在哪里。可选位置有 BIR 顶层、应用配置、target 配置，按"薄 BIR"原则论证选择。
   - 不再保留"源语言没有语料文件"、"文件内的 `locale:` 才是权威"这两条 sc-mini 规则的理由（如果要保留，也给出理由）。
2. 动态轨：比较 `localized_string` 和"每实体一列 JSON"，比较维度为 schema 演化、查询、DP 投影、SRA 字段授权、导入导出，然后做出裁决。
3. "编译器诊断不做 i18n"：保持。
4. 两个 target 的产物形态：vue-cap 和 laravel-cap 分别生成什么。

写完后**停下等人审**。

## 阶段 B：代码（按获批的 RFC）

1. 新增 i18n Pass：key 发现，以及语料缺失或多余时的诊断。
2. v2 TIR 增加 i18n 承载结构，不含语言拼写。
3. vue-cap：生成 `src/i18n/*.json`，模板中的文案改用 `t(key)`；laravel-cap：生成 `lang/<locale>/*.php`，校验消息用 key。
4. 动态轨按 RFC 的裁决实现，并接入 DP 和 SRA。
5. `scc i18n scaffold`：只写一次（once 语义）。

## 不做

- 让 locale 进入 SQL（与 sc-mini 4e 相同，是绑定的取舍）。
- 诊断信息的 i18n。

## 验收

- 阶段 A：RFC 修订覆盖 4 点；动态轨的裁决附有比较表。
- 阶段 B：
  - 缺失 key 的负例触发诊断；
  - scaffold 重复执行时，不覆盖已经翻译的语料；
  - T2：切换语言后，校验消息使用对应语言；
  - 被字段授权裁掉的字段，其译文同样不出现；
  - conformance 全绿。

## 交付物

- RFC 修订、代码、`reports/S6b-A.md`、`reports/S6b-B.md`
