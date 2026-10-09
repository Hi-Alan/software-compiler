#!/usr/bin/env bash
#
# GAP-001:生成应用的 acceptance 测试自动执行入口。
#
# 存在理由:`examples/*/acceptance/*.php` 是 checked-in 的验收源,但仓库长期没有
# 任何自动执行入口(`gap.md` GAP-001)。本文档脚本是那个入口。
#
# 核心纪律:**缺失依赖必须报 skipped(退出码 2),绝不静默通过、绝不把跳过记作通过。**
# `docs/planning/integrate-sc-mini/README.md` §3 的切换规则要求 S3d 之前
# T12a 的四套 target 必需 T1/T2 全部实际执行且 skipped 为零。一个「永远 skipped
# 因为没装 php」的脚本满足不了那道闸门——它只是把问题藏起来。
#
# 退出码:
#   0  全部实际执行且通过
#   1  有失败(环境齐备但断言不通过,或链路执行出错)
#   2  有 skipped(环境缺失,未实际执行)
#
# 优先级:失败(1) > skipped(2) > 通过(0)。有真实失败时不报 2,
# 避免「用 skipped 掩盖失败」。
#
# 用法:
#   scripts/acceptance.sh --check-env              # 只做工具预检,打印报告
#   scripts/acceptance.sh                          # 跑全部已登记样例
#   scripts/acceptance.sh crm                      # 只跑 crm
#   scripts/acceptance.sh crm quote-to-cash        # 跑指定样例
#   scripts/acceptance.sh --backend-only crm       # 只跑后端链路
#   scripts/acceptance.sh --frontend-only crm      # 只跑前端链路
#   scripts/acceptance.sh --no-docker crm          # 强制用原生 php
#   scripts/acceptance.sh --keep crm               # 保留临时产物目录(调试用)
#   scripts/acceptance.sh --pipeline v2 crm        # 用 v2 pipeline 产物跑 acceptance
#
# 编译参数(透传给 scc compile,默认不传 = v1 pipeline + 默认 target):
#   --pipeline v1|v2        编译管线(v2 产物由 templates/*.v2 渲染)
#   --backend <name>        后端 target 名(v2 可选 laravel|laravel-cap)
#   --frontend <name>       前端 target 名(v2 可选 vue-tdesign|vue-cap)
#
# 环境要求(缺失 → skipped + 退出码 2):
#   后端  docker(默认,自动构建 scc-acceptance-php:8.4 镜像)
#         或原生 php >= 8.4 + composer(加 --no-docker)
#   前端  node >= 22 + npm
#
# Docker 是后端链路的默认执行方式:本机通常没有原生 php,而
# `templates/laravel/skeleton/composer.json` 要求 `php: ^8.4`
# (`AGENTS.md` §7 明确警告 `php56-mysql` 的 PHP 5.6 无法运行 Laravel 12)。
# 数据库用 SQLite:骨架 phpunit.xml 已固定 DB_CONNECTION=sqlite + :memory:,
# 且 acceptance 测试用 RefreshDatabase,故 artisan test 不需要 MySQL。
#
# 环境能力与注入逻辑在 scripts/lib/acceptance-env.sh(拆分以守 500 行阈值)。

set -uo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

# shellcheck source=scripts/lib/acceptance-env.sh
. "$ROOT/scripts/lib/acceptance-env.sh"

# ---------------------------------------------------------------- 配置

# 后端链路的容器执行依赖 scc-acceptance-php 镜像(PHP 8.4 + composer +
# bcmath/intl/zip,见 scripts/Dockerfile.acceptance 的原因说明)。
# 官方镜像各缺一半扩展,故自建;脚本在镜像缺失时自动构建。
PHP_IMAGE="${SCC_ACCEPTANCE_PHP_IMAGE:-scc-acceptance-php:8.4}"
PHP_IMAGE_BUILDER="scripts/Dockerfile.acceptance"
PHP_IMAGE_CONTEXT="."
MIN_PHP_MAJOR=8
MIN_PHP_MINOR=4

RUN_BACKEND=1
RUN_FRONTEND=1
USE_DOCKER=""          # 空 = 自动(优先 docker);1 = 强制;0 = 强制不用
KEEP=0
CHECK_ENV=0
SAMPLES=()

# 编译参数:默认空 = v1 pipeline + 编译器默认 target(laravel/vue-tdesign)。
# --pipeline/--backend/--frontend 透传给 scc compile,使原 PHP acceptance
# 能在 v2 产物上执行(T12a 闸门:四套 target v2 产物实跑)。
PIPELINE=""
BE_TARGET=""
FE_TARGET=""

WORK=""
SCC_BIN=""
RUNNER=""

pass=0
fail=0
skip=0
declare -a SKIP_REASONS=()

# ---------------------------------------------------------------- 输出 helpers

if [ -t 1 ]; then
  C_OK=$'\033[32m'; C_BAD=$'\033[31m'; C_SKIP=$'\033[33m'
  C_HEAD=$'\033[1m'; C_OFF=$'\033[0m'
else
  C_OK=""; C_BAD=""; C_SKIP=""; C_HEAD=""; C_OFF=""
fi

step() { printf '\n%s── %s%s\n' "$C_HEAD" "$1" "$C_OFF"; }
ok()   { pass=$((pass + 1)); printf '   %s✓%s %s\n' "$C_OK" "$C_OFF" "$1"; }
bad()  { fail=$((fail + 1)); printf '   %s✗%s %s\n' "$C_BAD" "$C_OFF" "$1"; }
skipped() {
  skip=$((skip + 1))
  SKIP_REASONS+=("$1")
  printf '   %s⊘ SKIPPED%s %s\n' "$C_SKIP" "$C_OFF" "$1"
}
note() { printf '     %s\n' "$1"; }
die()  { printf '%serror:%s %s\n' "$C_BAD" "$C_OFF" "$1" >&2; exit 1; }

cleanup() {
  if [ -n "$WORK" ] && [ -d "$WORK" ]; then
    if [ "$KEEP" = "1" ]; then
      note "临时产物保留在: $WORK"
    else
      # 刻意不 chmod -R:产物里有 vendor/node_modules(数十万文件),
      # 递归 chmod 比删除本身还慢(实测单次清理多花数分钟)。
      # backend_cmd 已用 --user 保证容器产物归当前用户,rm -rf 足够。
      rm -rf "$WORK" 2>/dev/null
      [ -d "$WORK" ] && note "警告:临时目录未能完全清理,请手动删除: $WORK"
    fi
  fi
}
trap cleanup EXIT

usage() {
  sed -n '3,38p' "$0" | sed 's/^# \{0,1\}//'
  exit 0
}

show_log() {
  local log="$1" n="${2:-25}"
  [ -f "$log" ] || return 0
  printf '     --- 日志末尾 ---\n'
  tail -n "$n" "$log" | sed 's/^/     /'
}

# ---------------------------------------------------------------- 参数

while [ $# -gt 0 ]; do
  case "$1" in
    --check-env)     CHECK_ENV=1 ;;
    --backend-only)  RUN_FRONTEND=0 ;;
    --frontend-only) RUN_BACKEND=0 ;;
    --docker)        USE_DOCKER=1 ;;
    --no-docker)     USE_DOCKER=0 ;;
    --keep)          KEEP=1 ;;
    --pipeline)      [ $# -ge 2 ] || die "--pipeline 需要一个值(v1|v2)"
                     PIPELINE="$2"; shift ;;
    --backend)       [ $# -ge 2 ] || die "--backend 需要一个 target 名"
                     BE_TARGET="$2"; shift ;;
    --frontend)      [ $# -ge 2 ] || die "--frontend 需要一个 target 名"
                     FE_TARGET="$2"; shift ;;
    -h|--help)       usage ;;
    -*)              die "未知参数: $1（--help 看用法）" ;;
    *)               SAMPLES+=("$1") ;;
  esac
  shift
done

if [ "${#SAMPLES[@]}" -eq 0 ]; then
  while IFS= read -r s; do
    [ -n "$s" ] && SAMPLES+=("$s")
  done <<EOF
$(discover_samples)
EOF
fi

if [ "${#SAMPLES[@]}" -eq 0 ]; then
  die "没有样例带 acceptance/*.php,无从执行"
fi

# ---------------------------------------------------------------- 预检出口

if [ "$CHECK_ENV" = "1" ]; then
  print_env_report
  if RUNNER=$(backend_runner); then
    printf '后端链路执行后端: %s\n' "$RUNNER"
    [ "$RUNNER" = "docker" ] && \
      printf '数据库:SQLite(phpunit.xml 已固定 DB_CONNECTION=sqlite + :memory:)\n'
    if [ "$RUN_FRONTEND" = "1" ] && ! { have node && have npm; }; then
      printf '前端链路:缺 node/npm → 会 skipped\n'
    fi
    printf '\n结论:环境齐备,可实际执行。\n'
    exit 0
  fi
  printf '后端链路执行后端: 无\n\n'
  printf '结论:环境不齐备。后端链路会被判为 skipped(退出码 2),不是通过。\n\n'
  env_report_exit_hint
  exit 2
fi

# ---------------------------------------------------------------- 准备

if [ "$RUN_BACKEND" = "1" ]; then
  if ! RUNNER=$(backend_runner); then
    print_env_report
    printf '结论:后端链路缺执行环境 → skipped(退出码 2),不是通过。\n\n'
    env_report_exit_hint
    exit 2
  fi
fi

# 临时产物根目录。
# 两个约束在此交汇:
#  1) 必须在**输入目录之外**——否则 compile.Run 的 validateOutputDir 会先以
#     "unsafe output directory" 失败,掩盖真实问题;
#  2) 必须能被 docker 挂载——macOS 的 $TMPDIR 落在 /var/folders/...,OrbStack /
#     Docker Desktop 默认不共享该路径,mount 报 "Brokered host copy requires an
#     available runtime file rule"(实测踩过)。
# 故默认 /tmp(Linux CI 与常规 macOS 均可挂载),不可用时退到 <repo>/output/
# acceptance-run(已在 .gitignore)。可用 SCC_ACCEPTANCE_TMP 覆盖。
#
# 逐个候选**直接试 mktemp -d** 而不先 mkdir:部分受限环境会拦 mkdir 却放行
# mktemp(实测),先 mkdir 反而误判为不可用。
WORK=""
for cand in "${SCC_ACCEPTANCE_TMP:-}" /tmp "$ROOT/output/acceptance-run"; do
  [ -n "$cand" ] || continue
  mkdir -p "$cand" 2>/dev/null
  if WORK=$(mktemp -d "$cand/scc-acceptance.XXXXXX" 2>/dev/null) && [ -d "$WORK" ]; then
    break
  fi
  WORK=""
done
[ -n "$WORK" ] || die "无法创建临时目录(试过 \$SCC_ACCEPTANCE_TMP、/tmp、$ROOT/output/acceptance-run)"

# 镜像缺失就构建。构建失败属「环境不齐」→ skipped,不是失败也不是通过。
if [ "$RUNNER" = "docker" ] && ! ensure_php_image; then
  printf '结论:后端运行镜像构建失败 → skipped(退出码 2),不是通过。\n'
  exit 2
fi

# ---------------------------------------------------------------- 后端链路
#
# 链路:scc compile → 注入 acceptance → (v1) composer install
#       → key:generate → migrate → php artisan test
#       (v2) scripts/lib/v2-acceptance-prepare.sh(鉴权基建装配 + migrate)
#       → php artisan test
#
# v2 产物需要 host-application 装配(SRA provider、Sanctum、api guard、
# users.role 列、HasApiTokens)才能执行带鉴权的 acceptance——与
# templates/laravel.v2/target.v2.yaml 的 runtime: prepare 同一套声明,
# 见 scripts/lib/v2-acceptance-prepare.sh 头注的差异说明(迁移文件 vs tinker)。
#
# 数据库:生成骨架的 phpunit.xml 已固定 DB_CONNECTION=sqlite + :memory:,
# 且注入的测试用 RefreshDatabase,所以 artisan test 不需要 MySQL。
# `migrate --force` 仍要一个连接,这里显式用 SQLite 文件库跑
# (AGENTS.md §7 记的「无 Docker 时用 SQLite」路径),避免为一个 migrate
# 引入 MySQL 容器依赖——测试本身根本不用它。

v2_backend_prepare() {
  local be="$1" log="$2"
  if [ "$RUNNER" = "docker" ]; then
    docker run --rm --pull=never \
      --user "$(id -u):$(id -g)" \
      -v "$ROOT:/src:ro" -v "$be:/app" -w /app \
      -e HOME=/tmp \
      -e COMPOSER_ALLOW_SUPERUSER=1 \
      -e COMPOSER_MEMORY_LIMIT=-1 \
      -e SRA_REPO_DIR=/src \
      "$PHP_IMAGE" sh /src/scripts/lib/v2-acceptance-prepare.sh >"$log" 2>&1
  else
    ( cd "$be" && SRA_REPO_DIR="$ROOT" sh "$ROOT/scripts/lib/v2-acceptance-prepare.sh" ) >"$log" 2>&1
  fi
}

run_backend() {
  local sample="$1"
  local out="$WORK/out/$sample"
  local be="$out/backend"
  local log

  step "后端链路 — $sample"

  if ! build_scc; then
    skipped "后端/$sample: 无 go 工具链,无法编译 scc → 装 Go 1.26+ 后重跑"
    return
  fi

  # 输出目录在输入目录之外(validateOutputDir 会拒绝重叠/包含 cwd 的目录)。
  # 编译参数默认空(v1);--pipeline/--backend/--frontend 透传(v2 实跑闸门)。
  # set -u 下空数组展开用 ${cargs[@]+...} 防御(macOS 自带 bash 3.2)。
  local cargs=()
  [ -n "$PIPELINE" ] && cargs+=(--pipeline "$PIPELINE")
  [ -n "$BE_TARGET" ] && cargs+=(--backend "$BE_TARGET")
  [ -n "$FE_TARGET" ] && cargs+=(--frontend "$FE_TARGET")
  if ! "$SCC_BIN" compile "examples/$sample" -o "$out" ${cargs[@]+"${cargs[@]}"} \
       >"$WORK/$sample-compile.log" 2>&1; then
    bad "后端/$sample: scc compile 失败"
    show_log "$WORK/$sample-compile.log" 25
    return
  fi
  ok "后端/$sample: scc compile"
  note "产物: $out"

  if [ ! -f "$be/artisan" ]; then
    bad "后端/$sample: 产物缺少 artisan,不是有效的 Laravel 后端"
    return
  fi

  inject_acceptance "$sample" "$be"
  case $? in
    1) return ;;
    2) skipped "后端/$sample: examples/$sample/acceptance/ 下没有 *.php,无从注入"
       return ;;
  esac

  log="$WORK/$sample-prepare.log"
  if [ "$PIPELINE" = "v2" ]; then
    if v2_backend_prepare "$be" "$log"; then
      ok "后端/$sample: v2 产物准备(鉴权基建装配 + migrate)"
    else
      bad "后端/$sample: v2 产物准备失败"
      show_log "$log" 30
      return
    fi
  elif backend_sh "$be" "$log" '
      [ -f .env ] || cp .env.example .env
      composer install --no-interaction --prefer-dist --no-progress
    '; then
    ok "后端/$sample: composer install"
  else
    bad "后端/$sample: composer install 失败"
    show_log "$log" 30
    return
  fi

  if [ "$PIPELINE" != "v2" ]; then
    # key:generate + migrate。DB 显式走 SQLite 文件库,migrate 不依赖 MySQL。
    log="$WORK/$sample-migrate.log"
    if backend_sh "$be" "$log" '
        DB_CONNECTION=sqlite
        export DB_CONNECTION
        DB_DATABASE=database/database.sqlite
        export DB_DATABASE
        touch database/database.sqlite
        php artisan key:generate --force
        php artisan migrate --force
      '; then
      ok "后端/$sample: key:generate + migrate (SQLite)"
    else
      bad "后端/$sample: key:generate / migrate 失败"
      show_log "$log" 30
      return
    fi
  fi

  log="$WORK/$sample-test.log"
  if backend_cmd "$be" "$log" php artisan test; then
    ok "后端/$sample: php artisan test"
    grep -Eo 'Tests:.*|OK \([0-9]+ tests?.*' "$log" | tail -2 | sed 's/^/     /'
  else
    bad "后端/$sample: php artisan test 失败"
    show_log "$log" 40
  fi
}

# ---------------------------------------------------------------- 前端链路
#
# 链路:npm ci → npm run typecheck → npm run build
# 依据 templates/vue/skeleton/package.json 的四个 script,取其中三个校验型。

run_frontend() {
  local sample="$1"
  local out="$WORK/out/$sample"
  local fe="$out/frontend"
  local log

  step "前端链路 — $sample"

  if [ ! -d "$fe" ]; then
    if [ "$RUN_BACKEND" = "1" ] && [ -d "$out/backend" ]; then
      skipped "前端/$sample: 产物无 frontend/ 目录(该样例未生成前端)"
      return
    fi
    if ! build_scc; then
      skipped "前端/$sample: 无 go 工具链且无产物,无法编译 scc → 装 Go 1.26+ 后重跑"
      return
    fi
    local fcargs=()
    [ -n "$PIPELINE" ] && fcargs+=(--pipeline "$PIPELINE")
    [ -n "$BE_TARGET" ] && fcargs+=(--backend "$BE_TARGET")
    [ -n "$FE_TARGET" ] && fcargs+=(--frontend "$FE_TARGET")
    if ! "$SCC_BIN" compile "examples/$sample" -o "$out" ${fcargs[@]+"${fcargs[@]}"} \
         >>"$WORK/$sample-compile.log" 2>&1; then
      bad "前端/$sample: scc compile 失败"
      show_log "$WORK/$sample-compile.log" 25
      return
    fi
  fi

  if ! have node || ! have npm; then
    skipped "前端/$sample: 缺 node/npm → 装 Node >= 22 后重跑（brew install node）"
    return
  fi
  local major
  major=$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null || echo 0)
  if [ "$major" -lt 22 ]; then
    skipped "前端/$sample: node $major < 22,骨架的 vue-tsc/vite 需要 Node >= 22"
    return
  fi

  log="$WORK/$sample-npm-ci.log"
  if ( cd "$fe" && npm ci ) >"$log" 2>&1; then
    ok "前端/$sample: npm ci"
  else
    bad "前端/$sample: npm ci 失败"
    show_log "$log" 30
    return
  fi

  log="$WORK/$sample-typecheck.log"
  if ( cd "$fe" && npm run typecheck ) >"$log" 2>&1; then
    ok "前端/$sample: npm run typecheck"
  else
    bad "前端/$sample: npm run typecheck 失败"
    show_log "$log" 30
  fi

  log="$WORK/$sample-build.log"
  if ( cd "$fe" && npm run build ) >"$log" 2>&1; then
    ok "前端/$sample: npm run build"
  else
    bad "前端/$sample: npm run build 失败"
    show_log "$log" 30
  fi
}

# ---------------------------------------------------------------- 主流程

printf '%s生成应用 acceptance 执行 — 样例:%s%s\n' "$C_HEAD" "${SAMPLES[*]}" "$C_OFF"
note "执行后端: ${RUNNER:-（不跑后端）}"
note "临时产物根: $WORK"

for s in "${SAMPLES[@]}"; do
  if [ ! -d "examples/$s" ]; then
    bad "样例不存在: examples/$s"
    continue
  fi
  [ "$RUN_BACKEND" = "1" ] && run_backend "$s"
  [ "$RUN_FRONTEND" = "1" ] && run_frontend "$s"
done

step "汇总"
printf '   %s%d 通过%s,%s%d 失败%s,%s%d skipped%s\n' \
  "$C_OK" "$pass" "$C_OFF" \
  "$C_BAD" "$fail" "$C_OFF" \
  "$C_SKIP" "$skip" "$C_OFF"

if [ "$skip" -gt 0 ]; then
  printf '\n%s以下链路因环境缺失被 SKIPPED(未实际执行,不计入通过):%s\n' "$C_SKIP" "$C_OFF"
  for r in "${SKIP_REASONS[@]}"; do
    printf '     ⊘ %s\n' "$r"
  done
  printf '\n这是%s环境问题%s,不是通过。补齐方式:\n' "$C_SKIP" "$C_OFF"
  env_report_exit_hint
fi

if [ "$fail" -gt 0 ]; then
  printf '\n结论:%s有失败项。%s\n' "$C_BAD" "$C_OFF"
  exit 1
fi
if [ "$skip" -gt 0 ]; then
  printf '\n结论:%s有 skipped 项,闸门「skipped 为零」不满足。%s\n' "$C_SKIP" "$C_OFF"
  exit 2
fi
printf '\n结论:%s全部实际执行且通过。%s\n' "$C_OK" "$C_OFF"
exit 0
