package pattern

// registry_yaml_params_test.go — 机器断言：patterns/registry/*.yaml 与 Go expander
// 的双向一致性（注册完整性 + 参数面词汇一致性）。
//
// 背景：文档纪律要求 registry YAML 是「机器形状草案」、Go 是「唯一执行真相」。
// 历史事故（crud-behaviors / notification / org-scope 曾实现却未注册 → BIR PAT-001；
// 参数词汇分裂如 PAT-004 双义）证明纯靠 review 拦不住漂移。
// 本文件把「草案与真相一致」变成 CI 硬约束；豁免项必须写明理由（新增豁免 = 新增债务）。
//
// 与 status_index_test.go 的关系：那边断言 README 索引 ↔ DefaultRegistry；
// 这边断言 registry YAML ↔ Go 参数面。两侧正交，共同兜住「YAML 写全了假装已 Expand」。

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// registryYAMLDir 是 patterns/registry 相对包目录（internal/pattern）的路径。
func registryYAMLDir() string {
	return filepath.Join("..", "..", "patterns", "registry")
}

// noGoRegistryPatterns 是只有语义契约、尚无 Go expander 的 registry 条目。
// 豁免理由：proposal-draft，未纳入当前执行波次（docs/patterns/README.md 索引为权威）。
var noGoRegistryPatterns = map[string]string{
	"assignment":  "无 Go 实现（proposed L2）",
	"sharing":     "无 Go 实现（RFC-0009 accepted，未纳入 Profile）",
	"stakeholder": "无 Go 实现（Expand，含 L2-D 子形态）",
}

// TestRegistryYAMLNamesMatchRegisteredPatterns — 注册完整性（双向）。
// 1) 每个 registry YAML 必须对应 DefaultRegistry 已注册 pattern 或进入 noGo 豁免；
// 2) DefaultRegistry 每个已注册 pattern 必须有一份 registry YAML。
// 防「实现了未注册」（BIR PAT-001）与「注册了无契约」两类事故。
func TestRegistryYAMLNamesMatchRegisteredPatterns(t *testing.T) {
	dir := registryYAMLDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	known := map[string]bool{}
	for _, n := range DefaultRegistry().KnownNames() {
		known[n] = true
	}

	haveYAML := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".yaml")
		haveYAML[name] = true
		if known[name] {
			continue
		}
		if _, ok := noGoRegistryPatterns[name]; !ok {
			t.Errorf("registry %s.yaml 无对应 Go expander 且不在豁免清单（历史事故：实现了未注册 → BIR PAT-001）", name)
		}
	}

	for name := range known {
		if !haveYAML[name] {
			t.Errorf("DefaultRegistry 注册了 %q 但缺少 patterns/registry/%s.yaml", name, name)
		}
	}
}

// goParamSource 描述一个 pattern 的 Go 接受面来源。
type goParamSource struct {
	typ    reflect.Type // 类型化配置结构体（decodeParams 严格解码），反射其 json/yaml tag
	manual []string     // 手工维护的接受面（lookup/validation/crud 无类型化顶层配置）
}

// goConfigTypes 覆盖所有带参数面的 pattern。新增 expander 时必须在此登记，
// 否则本测试会断言「配置结构体存在但未注册」。
var goConfigTypes = map[string]goParamSource{
	"approval":               {typ: reflect.TypeOf(approvalParams{})},
	"attachment":             {typ: reflect.TypeOf(attachmentConfig{})},
	"audit-log":              {typ: reflect.TypeOf(auditLogConfig{})},
	"crud-behaviors":         {typ: reflect.TypeOf(crudBehaviorsConfig{})},
	"document-flow":          {typ: reflect.TypeOf(documentFlowConfig{})},
	"field-security":         {typ: reflect.TypeOf(fieldSecurityConfig{})},
	"import-export":          {typ: reflect.TypeOf(importExportConfig{})},
	"ledger":                 {typ: reflect.TypeOf(ledgerConfig{})},
	"lifecycle":              {typ: reflect.TypeOf(lifecycleConfig{})},
	"master-detail":          {typ: reflect.TypeOf(masterDetailConfig{})},
	"multi-company":          {typ: reflect.TypeOf(multiCompanyConfig{})},
	"notification":           {typ: reflect.TypeOf(notificationConfig{})},
	"org-scope":              {typ: reflect.TypeOf(orgScopeConfig{})},
	"ownership":              {typ: reflect.TypeOf(ownershipConfig{})},
	"permission-propagation": {typ: reflect.TypeOf(propagationConfig{})},
	"rbac":                   {typ: reflect.TypeOf(rbacConfig{})},
	"reporting":              {typ: reflect.TypeOf(reportConfig{})},
	"search":                 {typ: reflect.TypeOf(searchConfig{})},
	"sequence":               {typ: reflect.TypeOf(sequenceConfig{})},
	"snapshot":               {typ: reflect.TypeOf(snapshotConfig{})},
	"tree":                   {typ: reflect.TypeOf(treeConfig{})},
	"webhook":                {typ: reflect.TypeOf(webhookConfig{})},
	"lookup":                 {manual: []string{"display_field", "on_delete", "sentinel_field", "sort_field", "allow_inactive"}},
	"validation":             {manual: []string{"unique_constraint", "range_check", "format_pattern", "cross_field_dependency", "enum_check"}},
	"crud":                   {manual: []string{}}, // 无参数（params: {}）
}

// goParamExemptions — Go expander 接受但 registry YAML 未登记的参数（方向 1 豁免）。
// 每一项都是确认的词汇分歧 / legacy 形式；理由必须写清，新增豁免 = 新增词汇债务，
// 应在 pattern-review 时推动收口（RFC-0013 统一词汇纪律）。
var goParamExemptions = map[string]map[string]string{
	"approval": {
		"approver_role": "Go 用扁平 approver_role（L2 路由挂点）；YAML 为判别联合 approver{kind,role}（proposal-draft），词汇待收口",
	},
	"attachment": {
		"file_types":           "YAML 未登记（proposal-draft，词汇待收口）",
		"thumbnail_generation": "YAML 未登记（proposal-draft，词汇待收口）",
		"access_inheritance":   "YAML 未登记（proposal-draft，词汇待收口）",
	},
	"crud-behaviors": {
		"optimistic_lock_field": "YAML 登记 version_field；Go 用 optimistic_lock_field，命名待裁决",
	},
	"document-flow": {
		"from":        "YAML 已改 source_entity 词汇；Go 为旧词汇（proposal-draft，词汇待收口）",
		"action":      "YAML 已改 derive_action 词汇；Go 为旧词汇（proposal-draft，词汇待收口）",
		"preserve":    "YAML 已改 copy_refs 词汇；Go 为旧词汇（proposal-draft，词汇待收口）",
		"trace_field": "YAML 已改 trace_ref_field 词汇；Go 为旧词汇（proposal-draft，词汇待收口）",
		"source_gate": "YAML 已改 source_state_gate 词汇；Go 为旧词汇（proposal-draft，词汇待收口）",
	},
	"permission-propagation": {
		"from":  "legacy 单源形式，由 loader 归一化；新 BIR 直写被拒（spec §3.2.2）",
		"via":   "legacy 单源形式，由 loader 归一化；新 BIR 直写被拒（spec §3.2.2）",
		"rules": "legacy 单源形式，由 loader 归一化；新 BIR 直写被拒（spec §3.2.2）",
	},
	"search": {
		"enabled": "saved_views.enabled；YAML 未登记（proposal-draft）",
	},
	"webhook": {
		"allowed_events":      "YAML 未登记（proposal-draft，词汇待收口）",
		"delivery_strategy":   "YAML 未登记（proposal-draft，词汇待收口）",
		"dead_letter_queue":   "YAML 未登记（proposal-draft，词汇待收口）",
	},
	"validation": {
		"unique_constraint":      "规则键开放词汇（ruleCount），YAML 仅登记 host（proposal-draft）",
		"range_check":            "规则键开放词汇（ruleCount），YAML 仅登记 host（proposal-draft）",
		"format_pattern":         "规则键开放词汇（ruleCount），YAML 仅登记 host（proposal-draft）",
		"cross_field_dependency": "规则键开放词汇（ruleCount），YAML 仅登记 host（proposal-draft）",
		"enum_check":             "规则键开放词汇（ruleCount），YAML 仅登记 host（proposal-draft）",
	},
}

// TestRegistryYAMLParamVocabularyConsistentWithGo — 参数面词汇一致性（双向）。
// 方向 1（硬断言）：Go 接受面 ⊆ registry 声明面（params ∪ proposed_params）∪ 豁免。
//   —— 防止 Go expander 静默接受未登记参数（词汇分裂 / 契约外扩展）。
// 方向 2（软报告）：registry 声明但 Go 未处理 = 已知缺口或未来参数，
//   —— 必须在 docs/patterns/README.md 索引记录；发现未记录的新缺口应补记。
func TestRegistryYAMLParamVocabularyConsistentWithGo(t *testing.T) {
	dir := registryYAMLDir()

	for name := range goConfigTypes {
		if !DefaultRegistry().IsKnown(name) {
			t.Errorf("goConfigTypes 登记了 %q 但 DefaultRegistry 未注册（配置写了不注册 → BIR PAT-001）", name)
		}
	}

	for name, src := range goConfigTypes {
		t.Run(name, func(t *testing.T) {
			declared, proposed, status := loadRegistryEntry(t, dir, name)

			goAccepted := map[string]bool{}
			if src.typ != nil {
				for _, k := range structKeys(src.typ) {
					goAccepted[k] = true
				}
			}
			for _, k := range src.manual {
				goAccepted[k] = true
			}

			declaredSet := map[string]bool{}
			for k := range declared {
				declaredSet[k] = true
			}
			for k := range proposed {
				declaredSet[k] = true
			}

			// 方向 1（硬）。
			exempt := goParamExemptions[name]
			var undeclared []string
			for k := range goAccepted {
				if declaredSet[k] {
					continue
				}
				if _, ok := exempt[k]; ok {
					continue
				}
				undeclared = append(undeclared, k)
			}
			sort.Strings(undeclared)
			if len(undeclared) > 0 {
				t.Errorf("%s: Go 接受未在 registry 声明的参数 %v（新增参数必须先在 patterns/registry/%s.yaml 的 params/proposed_params 登记；确属词汇分歧则进 goParamExemptions 写明理由）",
					name, undeclared, name)
			}

			// 方向 2（软报告）。
			var unhandled []string
			for k := range declared {
				if !goAccepted[k] {
					unhandled = append(unhandled, k)
				}
			}
			sort.Strings(unhandled)
			if len(unhandled) > 0 {
				t.Logf("%s (status=%s): registry 声明但 Go 未处理 %v —— 已知缺口/待实现，须在 docs/patterns/README.md 索引记录",
					name, status, unhandled)
			}
		})
	}
}

// structKeys 反射结构体的顶层 json/yaml tag（json 优先，其次 yaml，兜底小写字段名）。
// 与 decodeParams 的编码路径一致：params map 先 json.Marshal 再 json.Decode。
func structKeys(typ reflect.Type) []string {
	var keys []string
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.PkgPath != "" { // 未导出字段不参与解码
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "" {
			tag = f.Tag.Get("yaml")
		}
		if tag == "" {
			keys = append(keys, strings.ToLower(f.Name))
			continue
		}
		name := strings.Split(tag, ",")[0]
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	return keys
}

// loadRegistryEntry 读取并解析一份 registry YAML 的 params / proposed_params / status。
// 兼容两种元信息头：__metadata（多数条目）与 metadata（sequence.yaml）。
func loadRegistryEntry(t *testing.T, dir, name string) (params, proposed map[string]bool, status string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name+".yaml"))
	if err != nil {
		t.Fatalf("read %s.yaml: %v", name, err)
	}
	var e struct {
		Metadata       map[string]any `yaml:"metadata"`
		UnderscoreMeta map[string]any `yaml:"__metadata"`
		Params         map[string]any `yaml:"params"`
		ProposedParams any            `yaml:"proposed_params"`
	}
	if err := yaml.Unmarshal(b, &e); err != nil {
		t.Fatalf("%s.yaml 解析失败（YAML 语法错误会先在这里暴露）: %v", name, err)
	}
	meta := e.Metadata
	if len(meta) == 0 {
		meta = e.UnderscoreMeta
	}
	if v, ok := meta["status"].(string); ok {
		status = v
	}

	params = map[string]bool{}
	for k := range e.Params {
		params[k] = true
	}
	proposed = map[string]bool{}
	switch v := e.ProposedParams.(type) {
	case map[string]any: // 多数条目：proposed_params 为 map
		for k := range v {
			proposed[k] = true
		}
	case []any: // attachment.yaml：proposed_params 为条目列表
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				if n, ok := m["name"].(string); ok {
					proposed[n] = true
				}
			}
		}
	}
	return params, proposed, status
}
