#!/usr/bin/env python3
"""doc-style-lint 的变异探针：逐条塞入已知违规，确认校验脚本确实变红。

用途：回答「R1–R5 是被真正钉住了，还是只是恰好没报警」。只跑 lint 不报错
不能证明规则有效，必须能构造出红。

用法：python3 scripts/doc-style-lint-probe.py
退出码：0 全部探针通过；1 有探针失败（某条规则未受保护）。

副作用：在 spec/ 下临时创建 `_lintprobe.md`，逐案例覆写并在 finally 中删除。
⛔ 本脚本 MUST NOT 与 doc-style-lint.py 并发执行：探针文件在扫描窗口内存在，
会被当成新增违规，得到「校验失败」的假结果。
"""

from __future__ import annotations

import json
import os
import subprocess
import sys

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PYTHON = sys.executable
LINT = os.path.join(REPO_ROOT, "scripts", "doc-style-lint.py")
PROBE_REL = "spec/_lintprobe.md"

HEADER = (
    "> **Doc-status:** living-spec\n"
    "> **As-of:** 2026-10-21\n"
    "> **Authority:** yes（探针文件）\n"
)

# (预期规则, 期望是否变红, 内容, 说明)
CASES = (
    ("R1", True, "# 探针\n\n无头部正文。\n", "R1 缺头部"),
    ("R2", True,
     "# 探针\n\n> **Doc-status:** done\n> **As-of:** 2026-10-21\n"
     "> **Authority:** yes（探针）\n\n正文。\n", "R2 状态值越界"),
    ("R3", True, "# 探针\n\n" + HEADER + "\n该能力暂时不可用。\n", "R3 禁用词"),
    ("R4", True, "# 探针\n\n" + HEADER + "\n对参数进行修改。\n", "R4 S1 硬造动词"),
    ("R5", True, "# 探针\n\n" + HEADER + "\n见 [产物](../output/a.md)。\n", "R5 违规链接"),
    ("R3", False,
     "# 探针\n\n" + HEADER + "\n该能力暂时不可用。<!-- lint:ignore R3 -->\n",
     "行内 lint:ignore 放行"),
)


def run_lint() -> tuple[int, dict]:
    proc = subprocess.run(
        [PYTHON, LINT, "--format", "json", "--max-details", "0"],
        cwd=REPO_ROOT, capture_output=True, text=True,
    )
    payload: dict = {}
    if proc.stdout.strip():
        try:
            payload = json.loads(proc.stdout)
        except json.JSONDecodeError:
            payload = {}
    return proc.returncode, payload


def main() -> int:
    failures = []
    probe_abs = os.path.join(REPO_ROOT, PROBE_REL)

    for index, (rule_id, expect_red, content, label) in enumerate(CASES, start=1):
        try:
            with open(probe_abs, "w", encoding="utf-8") as fh:
                fh.write(content)
            code, payload = run_lint()
            fired = {v["rule"] for v in payload.get("violations", [])}
            new_count = payload.get("new_violations", -1)
        finally:
            if os.path.exists(probe_abs):
                os.remove(probe_abs)

        if expect_red:
            ok = code == 1 and rule_id in fired and new_count >= 1
        else:
            ok = code == 0 and rule_id not in fired and new_count == 0
        print(f"[{'PASS' if ok else 'FAIL'}] 探针{index} {label} "
              f"exit={code} 新违规={new_count} 命中={sorted(fired)}")
        if not ok:
            failures.append(index)

    # 计数级棘轮：已入基线的文件再多一条同类违规必须变红
    target_rel = "docs/blog/theory/05-aac-ai-in-pipeline.md"
    target_abs = os.path.join(REPO_ROOT, target_rel)
    try:
        with open(target_abs, encoding="utf-8") as fh:
            original = fh.read()
        try:
            with open(target_abs, "w", encoding="utf-8") as fh:
                fh.write(original + "\n该能力暂时不可用。\n")
            code, payload = run_lint()
            new_count = payload.get("new_violations", -1)
            ok = code == 1 and new_count == 1
        finally:
            with open(target_abs, "w", encoding="utf-8") as fh:
                fh.write(original)
        print(f"[{'PASS' if ok else 'FAIL'}] 探针{len(CASES) + 1} 基线计数棘轮（R3 计数 1→2） "
              f"exit={code} 新违规={new_count}")
        if not ok:
            failures.append(len(CASES) + 1)
    except FileNotFoundError:
        print(f"[SKIP] 探针{len(CASES) + 1} 棘轮目标 {target_rel} 不存在")

    # 整文件豁免：doc-style.md 正文含全部禁用词，仍须 0 违规
    _, payload = run_lint()
    exempt_ok = not any(v["path"].endswith("governance/doc-style.md")
                        for v in payload.get("violations", []))
    print(f"[{'PASS' if exempt_ok else 'FAIL'}] 探针{len(CASES) + 2} 整文件豁免（doc-style 自指）")
    if not exempt_ok:
        failures.append(len(CASES) + 2)

    print()
    if failures:
        print(f"结论：{len(failures)} 个探针失败 → 规则未受保护：{failures}")
        return 1
    print(f"结论：{len(CASES) + 2}/{len(CASES) + 2} 探针通过；"
          f"R1–R5、基线棘轮、两级豁免均能变红或放行")
    return 0


if __name__ == "__main__":
    sys.exit(main())
