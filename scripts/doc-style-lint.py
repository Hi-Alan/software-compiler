#!/usr/bin/env python3
"""实现 docs/governance/doc-style.md §7 的五条机械校验项。

用法:
    python3 scripts/doc-style-lint.py                   # 校验；只有新增违规返回非零
    python3 scripts/doc-style-lint.py --all             # 连基线内违规一并列出
    python3 scripts/doc-style-lint.py --write-baseline  # 重写基线（存量记债动作，须人工确认）
    python3 scripts/doc-style-lint.py --rule R1 --format json
    python3 scripts/doc-style-lint.py --root <dir>

规则编号与 doc-style.md §7 一致:
    R1  A/B/D/E/治理 类文档缺 §2 头部字段
    R2  Doc-status 取值不在 §3 五值内
    R3  §3 禁用词与 §6 禁用写法
    R4  §7-4 S1 黑名单（进行+名词 / 作出+名词 / 予以 / 加以 / 对…实施）
    R5  §7-5 S5 违规链接（指向 output/ / .workbuddy/ / .codebuddy/memory/）

分类来源是 docs/DOC-MAP.md §3 的机器块；本脚本不内置任何分类表。
无第三方依赖（PyYAML 不保证可用），故机器块用受限解析器读取，并由 SELF_TEST 兜底：
解析结果与预期分类不符即退出码 2，避免「解析空转 → 全绿」的假阴性。
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DOC_MAP = os.path.join("docs", "DOC-MAP.md")
BASELINE = os.path.join("docs", "governance", "doc-style-baseline.txt")

STATUS_VALUES = ("living-spec", "snapshot", "plan", "completed-plan", "superseded")

# §3 禁用词
BANNED_WORDS = (
    "基本完成", "大致可用", "基本一致", "初步实现", "未来会",
    "后续支持", "暂时", "大概", "应该是", "差不多",
)

# §6 禁用写法中可机械判定的字面量。`source_entity` / `derive_action` 不纳入：
# 它们在讨论 registry 草案漂移时是合法被引对象，机械判定必然误报。
BANNED_TERMS = ("Domain Model", "i18n Pattern")

# §7-4 S1 黑名单
S1_PATTERNS = (
    ("进行+名词", re.compile(r"进行[\u4e00-\u9fa5]{2,}")),
    ("作出+名词", re.compile(r"作出[\u4e00-\u9fa5]{2,}")),
    ("予以", re.compile(r"予以")),
    ("加以", re.compile(r"加以")),
    ("对…实施", re.compile(r"对[^，。；\n]{2,12}实施")),
)
# 「进行中 / 进行时」是正常用词，不属名词化
S1_ALLOW_PREFIX = ("进行中", "进行时")
# 前置二字词使「作出 / 进行」只是更长单词的一部分（操作+出现、写入+行为），不是名词化
S1_PRECEDE_BLOCK = ("操作", "写入", "写进", "制作", "动作", "工作", "写作", "运作",
                    "当作", "创作", "放进", "走进")
# 「作出的类型断言」「进行了解」中「作出 / 进行」是实义动词，后接助词不构成名词化
S1_FOLLOW_BLOCK = ("的", "了", "着", "过")
S1_FOLLOW_CHECKED = ("进行+名词", "作出+名词")

S5_LINK = re.compile(r"\]\(([^)]*(?:output/|\.workbuddy/|\.codebuddy/memory/)[^)]*)\)")

INLINE_IGNORE = re.compile(r"<!--\s*lint:ignore(?:\s+([A-Z0-9,\s]+))?\s*-->")

NEVER_SCAN_DIRS = ("baselines", "output", "outputs", ".workbuddy", ".codebuddy",
                   ".git", "node_modules", "vendor", ".workbuddy")

# 防假绿的分类自检：路径 → 期望类别。改 DOC-MAP 分类须同步此表，否则脚本拒绝运行。
SELF_TEST = (
    ("spec/README.md", "A"),
    ("docs/rfcs/README.md", "A"),
    ("docs/patterns/crud.md", "B"),
    ("docs/patterns/README.md", "A"),
    ("docs/patterns/pattern-review-2026-08-25.md", "D"),
    ("docs/patterns/pattern-implementation.md", "GOV"),
    ("docs/patterns/schema-prep-open-questions.md", "E"),
    ("theory/README.md", "C"),
    ("docs/abbreviations.md", "C"),
    ("docs/planning/integrate-sc-mini/reports/x.md", "D"),
    ("docs/planning/integrate-sc-mini/PROGRESS.md", "E"),
    ("docs/DOC-MAP.md", "GOV"),
    ("AGENTS.md", "GOV"),
    ("README.md", "A"),
    ("docs/审查-2026-07-28.md", "D"),
    ("docs/governance/doc-style.md", "GOV"),
    ("baselines/demo/README.md", "G"),
)


class DocMapError(RuntimeError):
    pass


# ---------------------------------------------------------------- DOC-MAP 解析

def glob_to_regex(pattern: str) -> re.Pattern:
    """把 DOC-MAP 的 glob 转正则。`*` 不跨 `/`，`**` 跨目录。"""
    out = ""
    i = 0
    while i < len(pattern):
        ch = pattern[i]
        if ch == "*":
            if pattern[i:i + 2] == "**":
                i += 2
                if pattern[i:i + 1] == "/":
                    out += "(?:.*/)?"
                    i += 1
                else:
                    out += ".*"
                continue
            out += "[^/]*"
            i += 1
            continue
        if ch == "?":
            out += "[^/]"
            i += 1
            continue
        out += re.escape(ch)
        i += 1
    return re.compile("^" + out + "$")


def _parse_machine_block(text: str):
    """受限解析器。只认 DOC-MAP §3 的固定形状，形状不符即抛错。"""
    match = re.search(r"```yaml\s*\n(.*?)```", text, re.S)
    if not match:
        raise DocMapError("DOC-MAP 未找到 ```yaml 机器块")
    body = match.group(1)

    rules: list[dict] = []
    file_exempt: list[str] = []
    section = None
    current: dict | None = None
    in_patterns = False

    for raw in body.splitlines():
        line = raw.rstrip()
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        stripped = line.strip()

        if stripped.startswith("schema_version:"):
            continue
        if stripped.startswith("rules:"):
            section = "rules"
            continue
        if stripped.startswith("file_exempt:"):
            section = "file_exempt"
            in_patterns = False
            current = None
            continue

        if section == "file_exempt":
            if stripped.startswith("- "):
                file_exempt.append(stripped[2:].strip().strip("\"'"))
            continue

        if section != "rules":
            continue

        if stripped.startswith("- category:"):
            current = {
                "category": stripped.split(":", 1)[1].strip().strip("\"'"),
                "patterns": [],
                "check_header": True,
            }
            rules.append(current)
            in_patterns = False
            continue
        if current is None:
            continue
        if stripped.startswith("check_header:"):
            current["check_header"] = stripped.split(":", 1)[1].strip() == "true"
            continue
        if stripped.startswith("patterns:"):
            in_patterns = True
            continue
        if in_patterns and stripped.startswith("- "):
            current["patterns"].append(stripped[2:].strip().strip("\"'"))
            continue
        if stripped.startswith("label:") and not in_patterns:
            continue

    if not rules:
        raise DocMapError("DOC-MAP 机器块解析出 0 条规则")
    for rule in rules:
        if not rule["patterns"]:
            raise DocMapError(f"规则 {rule['category']} 无 patterns")

    for rule in rules:
        rule["compiled"] = [glob_to_regex(p) for p in rule["patterns"]]
    return rules, file_exempt


def load_doc_map(root: str):
    path = os.path.join(root, DOC_MAP)
    if not os.path.exists(path):
        raise DocMapError(f"缺少 {DOC_MAP}")
    with open(path, encoding="utf-8") as fh:
        text = fh.read()
    rules, file_exempt = _parse_machine_block(text)

    for rel_path, expected in SELF_TEST:
        got = classify(rules, rel_path)
        if got != expected:
            raise DocMapError(
                f"分类自检失败：{rel_path} 期望 {expected}，实得 {got}。"
                f"DOC-MAP 机器块与 SELF_TEST 不一致。"
            )
    return rules, file_exempt


def classify(rules, rel_path: str):
    for rule in rules:
        for pattern in rule["compiled"]:
            if pattern.match(rel_path):
                return rule["category"]
    return None


def header_required(rules, category) -> bool:
    for rule in rules:
        if rule["category"] == category:
            return bool(rule["check_header"])
    return False


# ---------------------------------------------------------------- 扫描范围

def in_scope(rel_path: str) -> bool:
    """doc-style.md §0 适用面：docs/、spec/、theory/、packages/**/docs、根 *.md。"""
    if not rel_path.endswith(".md"):
        return False
    parts = rel_path.split("/")
    if parts[0] in NEVER_SCAN_DIRS:
        return False
    if len(parts) == 1:
        return True
    if parts[0] in ("docs", "spec", "theory"):
        for part in parts[:-1]:
            if part in NEVER_SCAN_DIRS:
                return False
        return True
    if parts[0] == "packages":
        return bool(re.match(r"^packages/(?:[^/]+/)+docs/", rel_path))
    return False


def iter_markdown(root: str):
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = sorted(d for d in dirnames
                             if d not in NEVER_SCAN_DIRS and not d.startswith(".git"))
        for name in sorted(filenames):
            if not name.endswith(".md"):
                continue
            abs_path = os.path.join(dirpath, name)
            rel_path = os.path.relpath(abs_path, root).replace(os.sep, "/")
            if in_scope(rel_path):
                yield rel_path, abs_path


# ---------------------------------------------------------------- 规则实现

def ignored_lines(lines) -> dict:
    """返回 {行号: 规则集合 或 None(全部)}。`<!-- lint:ignore -->` 作用于同行与下一行。"""
    result: dict[int, set | None] = {}
    for idx, line in enumerate(lines):
        for match in INLINE_IGNORE.finditer(line):
            rules_arg = match.group(1)
            targets = {r.strip() for r in rules_arg.split(",")} if rules_arg else None
            for target_line in (idx + 1, idx + 2):  # 1-based：同行、下一行
                if targets is None:
                    result[target_line] = None
                else:
                    existing = result.get(target_line, set())
                    if existing is None:
                        continue
                    result[target_line] = existing | targets
    return result


def is_ignored(ignores, lineno, rule_id) -> bool:
    if lineno not in ignores:
        return False
    targets = ignores[lineno]
    return targets is None or rule_id in targets


def check_file(rel_path, text, rules, file_exempt):
    violations = []
    lines = text.splitlines()
    ignores = ignored_lines(lines)
    category = classify(rules, rel_path)
    exempt_from_text = rel_path in file_exempt

    # R1 头部字段
    if category and header_required(rules, category):
        head = "\n".join(lines[:25])
        missing = []
        if not re.search(r"\*\*Doc-status:\*\*", head):
            missing.append("Doc-status")
        if not re.search(r"\*\*As-of:\*\*", head):
            missing.append("As-of")
        if not re.search(r"\*\*Authority:\*\*", head):
            missing.append("Authority")
        if missing:
            violations.append((1, "R1",
                               f"[{category}] 头部缺 {'/'.join(missing)}（doc-style §2）"))

    # R2 Doc-status 取值
    status_match = re.search(r"\*\*Doc-status:\*\*\s*([^\n]*)", text)
    if status_match:
        value = status_match.group(1).strip().strip("*").strip()
        value = value.split()[0] if value.split() else ""
        if value not in STATUS_VALUES:
            lineno = text[:status_match.start()].count("\n") + 1
            violations.append((lineno, "R2",
                               f"Doc-status 取值 '{value}' 不在五值内（doc-style §3）"))

    if exempt_from_text:
        return violations

    for idx, line in enumerate(lines):
        lineno = idx + 1
        # R3 禁用词 / 禁用写法
        for word in BANNED_WORDS:
            if word in line and not is_ignored(ignores, lineno, "R3"):
                violations.append((lineno, "R3", f"禁用词 '{word}'（doc-style §3）"))
        for term in BANNED_TERMS:
            if term in line and not is_ignored(ignores, lineno, "R3"):
                violations.append((lineno, "R3", f"禁用写法 '{term}'（doc-style §6）"))
        # R4 S1 黑名单
        for label, pattern in S1_PATTERNS:
            if is_ignored(ignores, lineno, "R4"):
                break
            for match in pattern.finditer(line):
                snippet = match.group(0)
                if any(snippet.startswith(prefix) for prefix in S1_ALLOW_PREFIX):
                    continue
                start, end = match.span()
                # 匹配起点回看一个字符：操作+出现、写入+行为 里「作出/进行」只是词的一部分
                if start >= 1 and line[start - 1:start + 1] in S1_PRECEDE_BLOCK:
                    continue
                # 正则把助词吃进了匹配串，「作出的类型断」的第 3 字是「的」
                if (label in S1_FOLLOW_CHECKED and len(snippet) > 2
                        and snippet[2] in S1_FOLLOW_BLOCK):
                    continue
                violations.append((lineno, "R4", f"S1 硬造动词 '{snippet}'（{label}）"))
        # R5 S5 违规链接
        for match in S5_LINK.finditer(line):
            if not is_ignored(ignores, lineno, "R5"):
                violations.append((lineno, "R5", f"S5 违规链接 '{match.group(1)}'"))

    return violations


# ---------------------------------------------------------------- 基线

def load_baseline(path) -> dict:
    counts: dict[tuple[str, str], int] = {}
    if not os.path.exists(path):
        return counts
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.rstrip("\n")
            if not line or line.startswith("#"):
                continue
            parts = line.split("\t")
            if len(parts) != 3:
                raise SystemExit(f"基线格式错误（应为 rule\\tpath\\tcount）：{line!r}")
            rule_id, rel_path, count = parts
            counts[(rule_id, rel_path)] = int(count)
    return counts


def write_baseline(path, aggregated) -> None:
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as fh:
        fh.write("# doc-style 存量违规基线（doc-style.md §7 棘轮）\n")
        fh.write("# 格式：rule<TAB>path<TAB>count。新增违规才使校验失败。\n")
        fh.write("# 重写：python3 scripts/doc-style-lint.py --write-baseline\n")
        for (rule_id, rel_path), count in sorted(aggregated.items()):
            fh.write(f"{rule_id}\t{rel_path}\t{count}\n")


# ---------------------------------------------------------------- 主流程

def main(argv=None) -> int:
    parser = argparse.ArgumentParser(description="doc-style §7 机械校验")
    parser.add_argument("--root", default=REPO_ROOT)
    parser.add_argument("--baseline", default=None)
    parser.add_argument("--write-baseline", action="store_true")
    parser.add_argument("--all", action="store_true", help="连基线内违规一并列出")
    parser.add_argument("--rule", default=None, help="只跑某条规则，如 R1")
    parser.add_argument("--format", default="text", choices=("text", "json"))
    parser.add_argument("--max-details", type=int, default=40)
    args = parser.parse_args(argv)

    root = os.path.abspath(args.root)
    baseline_path = args.baseline or os.path.join(root, BASELINE)

    try:
        rules, file_exempt = load_doc_map(root)
    except DocMapError as exc:
        print(f"[doc-style-lint] DOC-MAP 错误：{exc}", file=sys.stderr)
        return 2

    all_violations = []
    unclassified = []
    scanned = 0
    for rel_path, abs_path in iter_markdown(root):
        with open(abs_path, encoding="utf-8", errors="replace") as fh:
            text = fh.read()
        scanned += 1
        if classify(rules, rel_path) is None:
            unclassified.append(rel_path)
        all_violations.extend(
            (rel_path, lineno, rule_id, msg)
            for lineno, rule_id, msg in check_file(rel_path, text, rules, file_exempt)
        )

    if args.rule:
        all_violations = [v for v in all_violations if v[2] == args.rule]

    aggregated: dict[tuple[str, str], int] = {}
    for rel_path, _lineno, rule_id, _msg in all_violations:
        aggregated[(rule_id, rel_path)] = aggregated.get((rule_id, rel_path), 0) + 1

    if args.write_baseline:
        write_baseline(baseline_path, aggregated)
        total = sum(aggregated.values())
        print(f"[doc-style-lint] 基线已写入 {os.path.relpath(baseline_path, root)}"
              f"：{len(aggregated)} 条(rule,file) / {total} 处实例")
        return 0

    baseline = load_baseline(baseline_path)
    # 计数级棘轮：同一 (rule, path) 的违规数超过基线计数即算新增。
    # 只做文件级祖父化会让已入基线的文件继续累积违规而不报错。
    seen: dict[tuple[str, str], int] = {}
    new_violations = []
    for violation in all_violations:
        rel_path, _lineno, rule_id, _msg = violation
        key = (rule_id, rel_path)
        seen[key] = seen.get(key, 0) + 1
        if seen[key] > baseline.get(key, 0):
            new_violations.append(violation)

    if args.format == "json":
        payload = {
            "scanned_files": scanned,
            "unclassified_files": len(unclassified),
            "total_violations": len(all_violations),
            "new_violations": len(new_violations),
            "baseline_entries": len(baseline),
            "violations": [
                {"path": p, "line": l, "rule": r, "message": m}
                for p, l, r, m in (all_violations if args.all else new_violations)
            ],
        }
        print(json.dumps(payload, ensure_ascii=False, indent=2))
        return 1 if new_violations else 0

    shown = all_violations if args.all else new_violations
    for rel_path, lineno, rule_id, msg in shown[: args.max_details]:
        print(f"{rel_path}:{lineno}: [{rule_id}] {msg}")
    if len(shown) > args.max_details:
        print(f"… 余下 {len(shown) - args.max_details} 处未显示（--max-details 调整）")

    baseline_total = sum(baseline.values())
    print(f"[doc-style-lint] 扫描 {scanned} 个文件（未归类 {len(unclassified)} 个，不受头部校验）；"
          f"全部违规 {len(all_violations)} 处；"
          f"基线内 {len(all_violations) - len(new_violations)} 处；新增 {len(new_violations)} 处")
    if unclassified and args.all:
        for rel_path in unclassified[: args.max_details]:
            print(f"  未归类：{rel_path}")
    if new_violations:
        print("[doc-style-lint] 失败：存在新增违规（doc-style §7）", file=sys.stderr)
        return 1
    if baseline_total == 0 and len(all_violations) == 0:
        print("[doc-style-lint] 通过：无任何违规")
    else:
        print("[doc-style-lint] 通过：无新增违规（存量债务见基线）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
