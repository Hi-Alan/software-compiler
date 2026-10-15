package decisionbrief

import (
	"regexp"
	"strings"
	"testing"
)

// badJoin 匹配「非标题行」紧跟「D 段标题」的形态，即缺少空行分隔。
var badJoin = regexp.MustCompile(`(?m)^[^\n#][^\n]*\n## D[1-7]`)

const (
	secD1 = "## D1 要你判什么\n裁定内部包的拆分采用方案 A 还是方案 B。\n\n"
	secD2 = "## D2 现在什么状态\n" +
		"- internal/pass 同时承载两条路径（internal/pass/split.go:41）\n" +
		"- 方案 B 新增一次跨包调用（internal/pass/split.go:88）\n\n"
	secD3 = "## D3 各条路通向哪\n" +
		"| 选项 | 具体做什么 | 代价 | 可逆性 |\n" +
		"|---|---|---|---|\n" +
		"| A | 原地保留（internal/pass/split.go:41） | 无连带改动 | 单点 revert |\n" +
		"| B | 拆新包（internal/pass/split.go:88） | 需改 3 处调用点 | 单点 revert |\n\n"
	secD4 = "## D4 我的推荐\nA —— 拆包收益本轮不可验证，而调用点变更会牵连 golden。\n\n"
	secD5 = "## D5 你不判会怎样\n默认：按 A 推进并停在提交前\n最迟：R61 收口前；过了按默认走\n\n"
	secD6 = "## D6 什么现象算我选错了\n出现 A 相关闸门变红（TestSplitPathA）⇒ 说明 A 错，回到 B。\n\n"
	secD7 = "## D7 回退需要什么\n回滚点：未提交，单点 revert。代价：重跑 internal/pass 全部测试。\n\n"
)

const preamble = "# DECISION-R61-示例\n\n"

func goodBrief() string {
	return preamble + secD1 + secD2 + secD3 + secD4 + secD5 + secD6 + secD7
}

func hasCode(issues []Issue, code string) bool {
	for _, i := range issues {
		if i.Code == code {
			return true
		}
	}
	return false
}

func countCode(issues []Issue, code string) int {
	n := 0
	for _, i := range issues {
		if i.Code == code {
			n++
		}
	}
	return n
}

// TestCheckAcceptsCompliantBrief 是「闸门不能永远绿」的对照面：
// 必须先证明它对合规输入真的放行，否则后面的拒绝可能是假红。
func TestCheckAcceptsCompliantBrief(t *testing.T) {
	if issues := Check(goodBrief()); len(issues) != 0 {
		t.Fatalf("合规简报被拒，共 %d 条：\n%s", len(issues), join(issues))
	}
}

// TestCheckRejectsEachDefect 是本包的核心：每注入一处缺陷，必须出现对应的诊断码。
func TestCheckRejectsEachDefect(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"缺 D4", preamble + secD1 + secD2 + secD3 + secD5 + secD6 + secD7, CodeMissing},
		{"段序错乱（D5 提到 D4 前）", preamble + secD1 + secD2 + secD3 + secD5 + secD4 + secD6 + secD7, CodeOrder},
		{"D3 重复", preamble + secD1 + secD2 + secD3 + secD3 + secD4 + secD5 + secD6 + secD7, CodeDuplicate},
		{"D7 仍是占位符", preamble + secD1 + secD2 + secD3 + secD4 + secD5 + secD6 + "## D7 回退需要什么\n<回滚点>\n\n", CodePlaceholder},
		{"D6 为空", preamble + secD1 + secD2 + secD3 + secD4 + secD5 + "## D6 什么现象算我选错了\n" + secD7, CodeEmpty},
		{"D2 无可复核事实", preamble + secD1 + "## D2 现在什么状态\n- 大家都觉得应该拆包\n\n" + secD3 + secD4 + secD5 + secD6 + secD7, CodeD2NoEvidence},
		{"D3 无代价列", preamble + secD1 + secD2 + "## D3 各条路通向哪\n| 选项 | 说明 |\n|---|---|\n| A | 原地保留 |\n| B | 拆新包 |\n\n" + secD4 + secD5 + secD6 + secD7, CodeD3NoCost},
		{"D5 无默认路径", preamble + secD1 + secD2 + secD3 + secD4 + "## D5 你不判会怎样\n最迟：R61 收口前\n\n" + secD6 + secD7, CodeD5NoDefault},
		{"D5 无最迟时限", preamble + secD1 + secD2 + secD3 + secD4 + "## D5 你不判会怎样\n默认：按 A 推进\n\n" + secD6 + secD7, CodeD5NoDeadline},
		{"整篇不是简报", "# 某份报告\n\n这段没有任何 D 段标题，也没有 D1 这样的行首标记。\n", CodeNotABrief},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			issues := Check(c.src)
			if !hasCode(issues, c.want) {
				t.Fatalf("缺陷未被拦下：期望 %s，实得 %s", c.want, join(issues))
			}
		})
	}
}

// TestSkeletonMustNotPass 锁死模板：§6.6 的骨架含占位符，因此**必然**被拒。
// 这条断言防的是「把模板原样当成品提交」。
func TestSkeletonMustNotPass(t *testing.T) {
	issues := Check(Skeleton("R61-示例"))
	if got := countCode(issues, CodePlaceholder); got != len(Sections) {
		t.Fatalf("骨架应有 %d 处占位符告警，实得 %d：\n%s", len(Sections), got, join(issues))
	}
	if hasCode(issues, CodeMissing) {
		t.Fatalf("骨架不该缺段：\n%s", join(issues))
	}
}

// TestFixScaffoldsMissingSectionsButNeverGreens 锁两条属性：
//  1. Fix 补齐缺失段，使简报不再缺段；
//  2. 🔴 Fix **不得**把不合格的简报变成合格 —— 新补的段带占位符，必须继续红。
//     若 Fix 能让 Check 通过，它就成了一件「用工具掩盖缺陷」的东西。
func TestFixScaffoldsMissingSectionsButNeverGreens(t *testing.T) {
	src := preamble + secD1 + secD2 + secD4 + secD6
	fixed, changes, err := Fix(src)
	if err != nil {
		t.Fatalf("Fix 报错：%v", err)
	}
	if len(changes) != 3 {
		t.Fatalf("应补齐 3 段，实得 %d：%v", len(changes), changes)
	}
	issues := Check(fixed)
	if hasCode(issues, CodeMissing) {
		t.Fatalf("补齐后仍缺段：\n%s", join(issues))
	}
	if !hasCode(issues, CodePlaceholder) {
		t.Fatalf("Fix 使不合格简报变绿，等于用工具掩盖缺陷：\n%s", join(issues))
	}
	if !strings.Contains(fixed, strings.TrimSpace(secD1)) {
		t.Fatalf("原有 D1 正文未逐字保留：\n%s", fixed)
	}
	if !strings.HasPrefix(fixed, preamble) {
		t.Fatalf("段外前言未保留：\n%s", fixed)
	}
}

// TestFixKeepsSectionsBlankLineSeparated 防的是补齐后段标题紧贴上一行正文
// （末段原本紧贴文件尾时最容易出现），那会让某些 Markdown 解析器把标题吞进段落。
func TestFixKeepsSectionsBlankLineSeparated(t *testing.T) {
	src := preamble + secD1 + secD2 + secD4 + secD6 // D6 是末段，正文紧贴文件尾
	fixed, _, err := Fix(src)
	if err != nil {
		t.Fatalf("Fix 报错：%v", err)
	}
	if badJoin.MatchString(fixed) {
		t.Fatalf("段标题紧贴上一行，缺少空行分隔：\n%s", fixed)
	}
}

func TestFixRefusesWhenContentWouldBeLost(t *testing.T) {
	t.Run("重复段", func(t *testing.T) {
		src := preamble + secD1 + secD2 + secD3 + secD3 + secD4 + secD5 + secD6 + secD7
		if _, _, err := Fix(src); err == nil || !strings.Contains(err.Error(), CodeFixDuplicates) {
			t.Fatalf("重复段应被拒绝，实得 err=%v", err)
		}
	})
	t.Run("段序错乱", func(t *testing.T) {
		src := preamble + secD1 + secD2 + secD3 + secD5 + secD4 + secD6 + secD7
		if _, _, err := Fix(src); err == nil || !strings.Contains(err.Error(), CodeOrder) {
			t.Fatalf("段序错乱应被拒绝，实得 err=%v", err)
		}
	})
}

func join(issues []Issue) string {
	if len(issues) == 0 {
		return "（无）"
	}
	var b strings.Builder
	for _, i := range issues {
		b.WriteString("  ")
		b.WriteString(i.String())
		b.WriteString("\n")
	}
	return b.String()
}
