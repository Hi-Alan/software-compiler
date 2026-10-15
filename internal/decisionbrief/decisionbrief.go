// Package decisionbrief 校验「决策简报」是否符合 AGENTS-02 §6.1 的七段契约。
//
// 设计边界（重要）：本包只做**结构性**检查 —— 段是否存在、是否还被占位符占着、
// 是否带可独立复核的事实。它**不判断简报是否真的可理解**（术语是否展开、代价是否
// 说到点上、D5 的默认路径是否合理）。那一半由 AGENTS-02 §7.4 的人工驳回承担。
//
// 之所以不做启发式术语检查：那类规则假阳性率高，一个会误报的闸门比没有闸门更糟
// （会训练出「无视告警」的习惯），而本项目已有「闸门绿 ≠ 在管这件事」的教训。
package decisionbrief

import (
	"fmt"
	"regexp"
	"strings"
)

// Section 是 AGENTS-02 §6.1 要求的一段。顺序即契约顺序。
type Section struct {
	ID       string
	Title    string
	Skeleton string
}

// Sections 是契约的七段。改动此列表即改动契约，须同步 AGENTS-02 §6.1 与 §6.6。
var Sections = []Section{
	{"D1", "要你判什么", "<一行，动词开头。例：裁定 X 是 A 还是 B>"},
	{"D2", "现在什么状态", "- <事实 1>（`文件:行号`）\n- <事实 2>（`文件:行号`；标注是【实测】还是【推断】）\n- <最多 3 条；只写判此题必需的事实>"},
	{"D3", "各条路通向哪", "| 选项 | 具体做什么 | 代价 | 可逆性 |\n|---|---|---|---|\n| A | <改动点，带 `文件:行号`> | <影响面 / 连带改什么> | <回滚点> |\n| B | … | … | … |"},
	{"D4", "我的推荐", "<A —— 一句理由。证据不足 ⇒ 明写「无推荐」并说明缺哪项证据>"},
	{"D5", "你不判会怎样", "默认：<我会按 A 推进到哪一步就停>\n最迟：<轮次 / 时间点>；过了按默认走"},
	{"D6", "什么现象算我选错了", "<出现 X ⇒ 说明 A 错、回到 B。X 必须【可观测】：某闸门变红 / 某产物字段缺 / 某计数偏移>"},
	{"D7", "回退需要什么", "<回滚点：未提交 / 隔离 worktree / 单点 revert；代价：需重跑哪些闸门>"},
}

// 诊断码。稳定，可被文档与脚本引用。
const (
	CodeNotABrief     = "E-NOT-A-BRIEF"
	CodeMissing       = "E-SECTION-MISSING"
	CodeDuplicate     = "E-SECTION-DUPLICATE"
	CodeOrder         = "E-SECTION-ORDER"
	CodePlaceholder   = "E-PLACEHOLDER"
	CodeEmpty         = "E-EMPTY"
	CodeD2NoEvidence  = "E-D2-NO-EVIDENCE"
	CodeD3NoCost      = "E-D3-NO-COST"
	CodeD5NoDefault   = "E-D5-NO-DEFAULT"
	CodeD5NoDeadline  = "E-D5-NO-DEADLINE"
	CodeFixDuplicates = "E-FIX-DUPLICATE"
)

// Issue 是一条不合规。Code 稳定可引用，Message 面向人。
type Issue struct {
	Code    string
	Section string
	Message string
}

func (i Issue) String() string {
	if i.Section == "" {
		return fmt.Sprintf("%s: %s", i.Code, i.Message)
	}
	return fmt.Sprintf("%s [%s]: %s", i.Code, i.Section, i.Message)
}

var (
	headingRe = regexp.MustCompile(`(?m)^(?:#{1,6}[ \t]*|\*\*)?[ \t]*D([1-7])\*{0,2}(?:[ \t]*[）).:：]|[ \t]+)(.*)$`)
	locRe     = regexp.MustCompile(`[A-Za-z0-9_][A-Za-z0-9_./-]*\.[A-Za-z0-9]+:[0-9]+`)
	holderRe  = regexp.MustCompile(`<[^<>\n]{1,160}>`)
	costRe    = regexp.MustCompile(`(?m)^\|.*代价.*\|`)
)

type block struct {
	id    string
	start int
	end   int
	body  string
}

func split(src string) []block {
	ms := headingRe.FindAllStringSubmatchIndex(src, -1)
	blocks := make([]block, 0, len(ms))
	for i, m := range ms {
		end := len(src)
		if i+1 < len(ms) {
			end = ms[i+1][0]
		}
		blocks = append(blocks, block{
			id:    "D" + src[m[2]:m[3]],
			start: m[0],
			end:   end,
			body:  src[m[1]:end],
		})
	}
	return blocks
}

func orderOf(id string) int {
	for i, s := range Sections {
		if s.ID == id {
			return i
		}
	}
	return -1
}

// Check 校验一份简报。返回全部问题；长度为 0 表示符合 §6.1 结构契约。
func Check(src string) []Issue {
	blocks := split(src)
	if len(blocks) == 0 {
		return []Issue{{Code: CodeNotABrief,
			Message: "未发现任何 D1–D7 段标题；这不是一份决策简报，或标题格式不符合 AGENTS-02 §6.1"}}
	}

	var issues []Issue
	seen := map[string]bool{}
	for i, b := range blocks {
		if seen[b.id] {
			issues = append(issues, Issue{Code: CodeDuplicate, Section: b.id, Message: "同一段出现多次"})
		}
		seen[b.id] = true
		if i > 0 && orderOf(b.id) <= orderOf(blocks[i-1].id) {
			issues = append(issues, Issue{Code: CodeOrder, Section: b.id, Message: "段序与 §6.1 规定顺序不符"})
		}
	}
	for _, s := range Sections {
		if !seen[s.ID] {
			issues = append(issues, Issue{Code: CodeMissing, Section: s.ID, Message: "缺少该段（§6.1 要求七段齐全）"})
		}
	}

	for _, b := range blocks {
		if holderRe.MatchString(b.body) {
			issues = append(issues, Issue{Code: CodePlaceholder, Section: b.id, Message: "仍含未填写的占位符 <…>"})
			continue
		}
		if strings.TrimSpace(b.body) == "" {
			issues = append(issues, Issue{Code: CodeEmpty, Section: b.id, Message: "该段为空"})
			continue
		}
		switch b.id {
		case "D2":
			if !locRe.MatchString(b.body) {
				issues = append(issues, Issue{Code: CodeD2NoEvidence, Section: "D2",
					Message: "D2 未给出任何 `文件:行号`；所述事实不可独立复核"})
			}
		case "D3":
			if !costRe.MatchString(b.body) {
				issues = append(issues, Issue{Code: CodeD3NoCost, Section: "D3",
					Message: "D3 缺少选项表或表中无「代价」列"})
			}
		case "D5":
			if !strings.Contains(b.body, "默认") {
				issues = append(issues, Issue{Code: CodeD5NoDefault, Section: "D5",
					Message: "D5 未写「默认」路径；owner 无法判断不回复的后果"})
			}
			if !strings.Contains(b.body, "最迟") {
				issues = append(issues, Issue{Code: CodeD5NoDeadline, Section: "D5",
					Message: "D5 未写「最迟」何时回复；无时限则默认路径不成立"})
			}
		}
	}
	return issues
}

// Fix 把 src 规整为 §6.1 的形态：补齐缺失段、按契约顺序重排，**原文正文逐字保留**。
// 段标题会统一为 `## D<n> <标题>`。
//
// 若原文存在重复段或段序错乱，Fix 拒绝执行：那两种情形下「保留原样」与「规整」
// 不可兼得，静默丢弃内容比报错更危险。
func Fix(src string) (string, []string, error) {
	blocks := split(src)
	if len(blocks) == 0 {
		return "", nil, fmt.Errorf("%s: 未发现任何 D1–D7 段标题", CodeNotABrief)
	}
	seen := map[string]block{}
	for _, b := range blocks {
		if _, dup := seen[b.id]; dup {
			return "", nil, fmt.Errorf("%s [%s]: 存在重复段，请先人工合并（Fix 不做内容合并）", CodeFixDuplicates, b.id)
		}
		seen[b.id] = b
	}
	for i := 1; i < len(blocks); i++ {
		if orderOf(blocks[i].id) <= orderOf(blocks[i-1].id) {
			return "", nil, fmt.Errorf("%s [%s]: 段序错乱，请先人工排序（Fix 不做重排以免误判归属）", CodeOrder, blocks[i].id)
		}
	}

	var out strings.Builder
	if pre := src[:blocks[0].start]; pre != "" {
		out.WriteString(pre)
		out.WriteString(blankPad(pre))
	}
	var changes []string
	for _, s := range Sections {
		if b, ok := seen[s.ID]; ok {
			seg := src[b.start:b.end]
			out.WriteString(seg)
			out.WriteString(blankPad(seg))
			continue
		}
		changes = append(changes, "补齐 "+s.ID+" "+s.Title)
		fmt.Fprintf(&out, "## %s %s\n%s\n\n", s.ID, s.Title, s.Skeleton)
	}
	return out.String(), changes, nil
}

// blankPad 返回「使 segment 之后恰好隔出一个空行」所需的换行数。
// ⛔ 不修改 segment 自身 —— Fix 只做「补」与「分隔」，不做内容改写。
func blankPad(segment string) string {
	n := 0
	for i := len(segment) - 1; i >= 0 && segment[i] == '\n'; i-- {
		n++
	}
	if n >= 2 {
		return ""
	}
	return strings.Repeat("\n", 2-n)
}

// Skeleton 生成一份空白简报（等同 AGENTS-02 §6.6 模板）。
// ⚠️ 返回值**必然**不通过 Check —— 它含占位符。这正是设计意图：
// 模板不能当作成品提交。
func Skeleton(name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# DECISION-%s\n\n", name)
	for _, s := range Sections {
		fmt.Fprintf(&b, "## %s %s\n%s\n\n", s.ID, s.Title, s.Skeleton)
	}
	return b.String()
}
