#!/usr/bin/env bash
# D-47 WorkBuddy run 轮询 + 施工单验收（每 INTERVAL 秒，默认 600）
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
cd "$ROOT"

RUN_ID="${D47_RUN_ID:-3cf357dd-65b2-4768-8373-82c376b6146f}"
BASE="${WORKBUDDY_BASE:-http://127.0.0.1:58433}"
INTERVAL="${D47_WATCH_INTERVAL_SEC:-600}"
LOG="${D47_WATCH_LOG:-docs/planning/integrate-sc-mini/reports/D47-q1-watch.log}"
MAX_ROUNDS="${D47_WATCH_MAX_ROUNDS:-0}"  # >0 时最多 N 轮后退出（调试用）；0 = 无上限直到双次确认
CONFIRM_PASSES="${D47_WATCH_CONFIRM:-2}"  # 连续多少次「inactive + 验收 PASS」后停止

SETTINGS="${CODEBUDDY_SETTINGS:-$HOME/.codebuddy/settings.json}"
if [[ ! -f "$SETTINGS" ]]; then
  echo "missing settings: $SETTINGS" >&2
  exit 2
fi
PW="$(python3 -c "import json; print(json.load(open('$SETTINGS'))['gateway']['password'])")"

hdr=(-H "X-CodeBuddy-Request: 1" -H "Authorization: Bearer $PW")

run_acceptance() {
  python3 <<'PY'
from pathlib import Path
import re
root = Path(".")
ok = True

def must(rel, *subs):
    global ok
    t = (root / rel).read_text(encoding="utf-8")
    for s in subs:
        if s not in t:
            print(f"FAIL {rel} missing {s!r}")
            ok = False

must("docs/rfcs/RFC-0020-action-contract.md", "§14.1", "403", "ring 1")
rev = (root / "docs/rfcs/RFC-0020-revision-ownership-ring.md").read_text(encoding="utf-8")
if "待 owner 裁决" in rev:
    print("FAIL revision ring still has 待 owner 裁决")
    ok = False
must("spec/04-expressions.md", "EXPR-PROJ-001` | error")
must("spec/00-conventions.md", "| **`via`** |")
must("docs/rfcs/README.md", "对外口径（D-47 Q1）", "伴随文档（第四档）", "双闸门")
if not (root / "docs/planning/integrate-sc-mini/reports/D47-q1-closeout.md").is_file():
    print("FAIL closeout missing")
    ok = False

spec = (root / "spec/05-actions-and-capabilities.md").read_text()
codes = (root / "internal/diagnostic/codes.go").read_text()
for cap in ("CAP-005", "CAP-006"):
    m1 = re.search(rf"\| `{cap}` \| error \| (.+?) \|", spec)
    m2 = re.search(rf'\{{Code: "{cap}".*?Meaning: "(.+?)", Status:', codes, re.S)
    if not (m1 and m2):
        print(f"FAIL {cap} parse")
        ok = False
        continue
    s = m1.group(1).strip().replace(""", '"').replace(""", '"')
    c = m2.group(1).replace('\\"', '"')
    if s != c:
        print(f"FAIL {cap} meaning mismatch")
        ok = False

print("ACCEPTANCE", "PASS" if ok else "FAIL")
raise SystemExit(0 if ok else 1)
PY
}

round=0
confirmed=0
while true; do
  round=$((round + 1))
  ts="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
  run_json="$(curl -sS "${hdr[@]}" "$BASE/api/v1/runs/$RUN_ID?password=$PW" || echo '{}')"
  active="$(python3 -c "import json,sys; d=json.load(sys.stdin); print(d.get('data',{}).get('active','?'))" <<<"$run_json" 2>/dev/null || echo '?')"

  set +e
  acc_out="$(run_acceptance 2>&1)"
  acc_rc=$?
  set -e

  line="$ts run=$RUN_ID active=$active acceptance_rc=$acc_rc"
  echo "$line" | tee -a "$LOG"
  echo "$acc_out" | tee -a "$LOG"
  echo "---" >> "$LOG"

  if [[ "$acc_rc" -eq 0 && ( "$active" == "False" || "$active" == "false" ) ]]; then
    confirmed=$((confirmed + 1))
    if [[ "$confirmed" -ge "$CONFIRM_PASSES" ]]; then
      echo "$ts monitor: $CONFIRM_PASSES× (inactive + PASS) — stop round $round" | tee -a "$LOG"
      exit 0
    fi
  else
    confirmed=0
  fi

  if [[ "$MAX_ROUNDS" -gt 0 && "$round" -ge "$MAX_ROUNDS" ]]; then
    echo "$ts monitor: max rounds $MAX_ROUNDS reached (acc_rc=$acc_rc active=$active)" | tee -a "$LOG"
    exit "$acc_rc"
  fi

  sleep "$INTERVAL"
done
