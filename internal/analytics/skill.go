package analytics

import (
	"fmt"
	"path"
	"strings"
)

// This file is the per-app skill projection (S7a-2b, task goal 5): the
// `.agents/skills/<app>-analytics/SKILL.md` document that `scc analytics -o`
// seeds beside the compiled artifacts.
//
// # Why it names no field
//
// The task's acceptance rule is that "catalog / run cannot leak a forbidden
// field". A skill is an authoring surface handed to an agent, so it is under
// that same rule — and it has a second, independent reason to name no field.
// The catalog's field table forks by SUBJECT: one app compiled for finance and
// for sales yields two different queryable-field sets, while this skill is ONE
// file per app. Inlining a table here would have to pick one subject and then
// lie to every other, or publish their union and so hand a subject a field it
// may not read. So the skill names no field at all: it teaches the static
// vocabulary and the usage, and sends the reader to `catalog.json`, which is
// projected per subject and rewritten on every compile.
//
// # Why the closed sets are still here
//
// The closed sets (agg, period, filter op, …) are GLOBAL — they do not fork by
// subject — so quoting them is not the subject-dependent leak the field table
// would be. They are not re-listed as literals either: they are read through
// the same accessors specVocabulary() feeds to catalog.json, so the two
// artifacts still quote one definition and there is still no second copy.
//
// # Once, not every build
//
// The bytes below are static for a given app, and the file is seeded through
// the S2b writer's WriteOnce (cmd/scc/analytics.go): an existing SKILL.md is
// preserved byte for byte so a developer's edits survive a recompile. The
// consequence — a vocabulary change does not reach an already-seeded file — is
// the deliberate cost of "once" and is recorded in R64-s7a2b-skill-once.md.

// SkillDirName is the per-app skill directory: "<app>-analytics". It is the
// same naming the reference implementation uses (sc-mini's
// analytics_session.go sets SkillName to App.Name + "-analytics").
func SkillDirName(app string) string {
	return app + "-analytics"
}

// SkillRelPath is the skill's path relative to the compile output root, in
// slash form so it is one string on every platform and can be used directly as
// an artifact name by the conformance runner.
func SkillRelPath(app string) string {
	return path.Join(".agents", "skills", SkillDirName(app), "SKILL.md")
}

// BuildSkill renders the SKILL.md bytes for one app.
//
// The output is a pure function of `app` and the shared closed sets: no
// subject, no snapshot field, and no BIR fact enters it. That is what lets the
// conformance runner compare it byte for byte against a golden while the file
// on disk stays a once-seeded, developer-owned document.
func BuildSkill(app string) []byte {
	var b strings.Builder
	writeSkill(&b, app, specVocabulary())
	return []byte(b.String())
}

func writeSkill(b *strings.Builder, app string, v SpecVocabulary) {
	// Frontmatter. `name` is the skill's own directory name, so a runtime can
	// resolve one from the other.
	fmt.Fprintf(b, "---\n")
	fmt.Fprintf(b, "name: %s\n", SkillDirName(app))
	fmt.Fprintf(b, "description: 为 %s 编写 analysis.yaml 分析查询（统计、分布、排行、时间窗口对比）。写 spec 前先按 subject 读 catalog.json，只引用其中列出的字段与闭集取值；不要写 SQL。\n", app)
	fmt.Fprintf(b, "---\n\n")

	fmt.Fprintf(b, "# %s 分析查询（analysis.yaml）\n\n", app)

	fmt.Fprintf(b, "## 这份 skill 是什么\n\n")
	fmt.Fprintf(b, "`analysis.yaml` 是**会话级查询 spec**：由 `scc analytics` 在编译期编译成\n")
	fmt.Fprintf(b, "`sql/*.sql`、`analytics.json`（下游消费契约）和 `catalog.json`。编译器**不执行**\n")
	fmt.Fprintf(b, "查询，也不发射 UI 事件；执行是部署侧运行时的事，不是写 spec 时的步骤。\n\n")

	fmt.Fprintf(b, "## 字段与词汇的权威来源是 catalog.json（按 subject 取）\n\n")
	fmt.Fprintf(b, "本文件**故意不列字段表**：字段可见性随调用主体（subject）而变，而这份 skill 每个\n")
	fmt.Fprintf(b, "应用只有一份。请读取编译产物 `catalog.json`：\n\n")
	fmt.Fprintf(b, "- `fields` —— **当前 subject 可读**的字段（实体 / 字段 / 类型 / 引用目标 / 枚举 / 授权依据）。\n")
	fmt.Fprintf(b, "  **未列出的实体或字段一律不可用**，不要按猜测写名字。\n")
	fmt.Fprintf(b, "- `spec_vocabulary` —— 下方「闭集词汇」的权威取值；两者同源，冲突时以 `catalog.json` 为准。\n")
	fmt.Fprintf(b, "- `metrics` —— 该应用自身的 reporting 指标投影，用来对齐看板口径\n")
	fmt.Fprintf(b, "  （**不是** analysis.yaml 的键名）。\n\n")
	fmt.Fprintf(b, "顺序：**先按 subject 读 `catalog.json`，再写 spec。**\n\n")

	fmt.Fprintf(b, "## 禁止\n\n")
	fmt.Fprintf(b, "- 不要写、不要执行 SQL，也不要假设数据库的表名或列名。\n")
	fmt.Fprintf(b, "- 不要引用 `catalog.json` 中未列出的实体或字段。\n")
	fmt.Fprintf(b, "- 不要编造闭集外的取值（agg / period / filter op / order 等）。\n")
	fmt.Fprintf(b, "- 不要从界面（UI）反推可用字段；可用字段只以 `catalog.json` 为准。\n\n")

	fmt.Fprintf(b, "## 闭集词汇（与 `catalog.json` 的 `spec_vocabulary` 同源）\n\n")
	writeSkillVocabLine(b, "version", v.Version)
	writeSkillVocabLine(b, "agg", v.Agg)
	writeSkillVocabLine(b, "period", v.Period)
	writeSkillVocabLine(b, "range_kind", v.RangeKind)
	writeSkillVocabLine(b, "bucket", v.Bucket)
	writeSkillVocabLine(b, "filter_op", v.FilterOp)
	writeSkillVocabLine(b, "order", v.Order)
	writeSkillVocabLine(b, "compare_kind", v.CompareKind)
	writeSkillVocabLine(b, "require_link_kind", v.RequireLinkKind)
	writeSkillVocabLine(b, "numeric_field_types", v.NumericFieldTypes)
	writeSkillVocabLine(b, "temporal_field_types", v.TemporalFieldTypes)
	writeSkillVocabLine(b, "system_date_fields", v.SystemDateFields)
	fmt.Fprintf(b, "- max_via_depth: %d\n\n", v.MaxViaDepth)

	fmt.Fprintf(b, "## analysis.yaml 结构（摘要）\n\n")
	fmt.Fprintf(b, "- 顶层键只有 `version` / `app` / `queries`；`app` 必须是 `%s`。\n", app)
	fmt.Fprintf(b, "- query 键：`id`、`entity`（必填）；`label`、`date_field`、`window`、`dimensions`、\n")
	fmt.Fprintf(b, "  `measures`、`requires`、`order`、`limit`、`compare`（可选）。\n")
	fmt.Fprintf(b, "- 取值一律来自上表闭集；实体名与字段名一律来自 `catalog.json`。\n")
}

// writeSkillVocabLine renders one closed set as a single backticked line, so a
// reader can diff the skill against catalog.json's spec_vocabulary by eye.
func writeSkillVocabLine(b *strings.Builder, key string, vals []string) {
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		if v == "" {
			// Some closed sets carry the empty string as a deliberate member
			// (pattern.ReportRangeKinds: an omitted window.kind means calendar,
			// and "" is the arm that spells it). Rendering it as nothing would
			// produce an empty ``, so it is spelled as an explicit "" — the
			// same token catalog.json's array carries.
			parts = append(parts, `""`)
			continue
		}
		parts = append(parts, "`"+v+"`")
	}
	fmt.Fprintf(b, "- %s: %s\n", key, strings.Join(parts, " "))
}
