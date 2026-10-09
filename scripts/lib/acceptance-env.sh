#!/usr/bin/env bash
# acceptance 共享库：环境预检、镜像就绪、执行后端抽象。
#
# 由 scripts/acceptance.sh source,不单独执行。
# 拆出来的理由:主脚本原本 640+ 行,超过 AGENTS.md 的 500 行阈值。
# 这里只放「与样例无关」的环境能力;链路编排放主脚本。

# ---------------------------------------------------------------- 样例发现

# 已登记样例 = 有 acceptance/*.php 的样例。刻意不硬编码列表:
# 新增样例只要放了 acceptance 测试就自动纳入执行。
#
# 用 glob 而非 `find -path`:调用方给的目录末尾已带 "/",拼出的模式会出现
# "//" 而永不匹配,find 静默返回空(实测踩过)。shell glob 在无匹配时原样返回,
# 故先判目录存在再用 ls 判非空。
discover_samples() {
  local d
  for d in examples/*/; do
    [ -d "$d" ] || continue
    if [ -d "${d}acceptance" ] && [ -n "$(ls "${d}acceptance/"*.php 2>/dev/null)" ]; then
      printf '%s\n' "${d%/}" | sed 's|examples/||'
    fi
  done
}

# ---------------------------------------------------------------- 工具预检

have() { command -v "$1" >/dev/null 2>&1; }

# 原生 php 版本是否 >= 8.4
native_php_ok() {
  have php || return 1
  php -r 'exit(PHP_VERSION_ID >= 80400 ? 0 : 1);' >/dev/null 2>&1
}

docker_ok() {
  have docker || return 1
  docker info >/dev/null 2>&1
}

# 镜像不存在则构建。这是链路的真实前置条件,构建失败 → skipped(而非假通过)。
# 需要 $WORK 已存在(日志落点)。
ensure_php_image() {
  docker image inspect "$PHP_IMAGE" >/dev/null 2>&1 && return 0
  printf '   镜像 %s 不存在,正在构建(首次约需数分钟)…\n' "$PHP_IMAGE"
  if docker build -t "$PHP_IMAGE" -f "$PHP_IMAGE_BUILDER" "$PHP_IMAGE_CONTEXT" \
       >"$WORK/image-build.log" 2>&1; then
    return 0
  fi
  printf '   %s镜像构建失败%s,日志末尾:\n' "$C_BAD" "$C_OFF"
  tail -n 20 "$WORK/image-build.log" | sed 's/^/     /'
  return 1
}

# 后端执行后端(native php 或 docker)决定。
# 打印 "docker" 或 "native";不可用则返回 1。
backend_runner() {
  if [ -z "$USE_DOCKER" ]; then
    # 自动:docker 可用就用 docker(隔离、版本可控),否则退回原生 php。
    if docker_ok; then printf 'docker'; return 0; fi
    if native_php_ok && have composer; then printf 'native'; return 0; fi
    return 1
  fi
  if [ "$USE_DOCKER" = "1" ]; then
    docker_ok && { printf 'docker'; return 0; }
    return 1
  fi
  native_php_ok && have composer && { printf 'native'; return 0; }
  return 1
}

print_env_report() {
  step "环境预检"
  printf '   %-22s %s\n' "go(编译 scc)" "$(have go && echo yes || echo NO)"
  if have go; then
    printf '   %-22s %s\n' "go version" "$(go version 2>/dev/null | awk '{print $3}')"
  fi
  printf '   %-22s %s\n' "node" "$(have node && node --version || echo NO)"
  printf '   %-22s %s\n' "npm" "$(have npm && npm --version || echo NO)"

  if have php; then
    printf '   %-22s %s%s\n' "php (native)" \
      "$(php -r 'echo PHP_VERSION;')" \
      "$(native_php_ok && echo '' || echo "  ← 低于 ${MIN_PHP_MAJOR}.${MIN_PHP_MINOR},不可用")"
  else
    printf '   %-22s %s\n' "php (native)" "NO(未安装)"
  fi
  printf '   %-22s %s\n' "composer (native)" "$(have composer && echo yes || echo NO)"

  if have docker; then
    if docker_ok; then
      printf '   %-22s %s\n' "docker daemon" "yes($(docker version --format '{{.Server.Version}}' 2>/dev/null))"
      printf '   %-22s %s\n' "php 镜像" "$PHP_IMAGE"
      if docker image inspect "$PHP_IMAGE" >/dev/null 2>&1; then
        printf '   %-22s %s\n' "  ↳ 本地已有该镜像" "yes"
      else
        printf '   %-22s %s\n' "  ↳ 本地已有该镜像" "no(首次运行会自动构建)"
      fi
    else
      printf '   %-22s %s\n' "docker daemon" "NO(装了 CLI 但守护进程没跑)"
    fi
  else
    printf '   %-22s %s\n' "docker" "NO(未安装)"
  fi
  printf '\n'
}

env_report_exit_hint() {
  cat <<'EOF'
补齐方式（任选其一即可让后端链路真正执行）：

  方案 A —— 装 Docker 并启动守护进程（推荐，与仓库默认一致）
      macOS:装 OrbStack 或 Docker Desktop,启动后 `docker info` 能出结果即可。
      Linux:装 docker.io + `sudo systemctl start docker`。
      脚本会用 scc-acceptance-php:8.4 镜像执行(自带 php 8.4 + composer +
      bcmath/intl/zip,见 scripts/Dockerfile.acceptance),首次运行自动构建。

  方案 B —— 装原生 PHP >= 8.4 + Composer,然后加 --no-docker
      macOS: brew install php@8.4 composer
             （php@8.4 是 keg-only,需 export PATH="$(brew --prefix php@8.4)/bin:$PATH"）
      Linux: 用发行版包或 php.net 的 tarball,确保 `php -v` >= 8.4 且 `composer -V` 可用。

前端链路只需 node >= 22 + npm(仓库骨架的 vue-tsc/vite 需要)。

验证环境是否齐备：
      scripts/acceptance.sh --check-env
EOF
}

# ---------------------------------------------------------------- scc 二进制

# 优先用环境变量指定的二进制,否则 go build 一个到 $WORK。
build_scc() {
  if [ -n "$SCC_BIN" ] && [ -x "$SCC_BIN" ]; then return 0; fi
  have go || return 1
  SCC_BIN="$WORK/scc"
  go build -o "$SCC_BIN" ./cmd/scc >"$WORK/scc-build.log" 2>&1
}

# ---------------------------------------------------------------- 后端执行抽象

# 在后端目录里跑一条命令。
# native:直接跑;docker:挂载该目录进容器跑。
# 用法:backend_cmd <backend-dir> <log-file> <cmd...>
#
# --user 很关键:容器默认以 root 写产物,会让宿主侧临时目录出现 root 属主文件,
# 导致后续注入 cp 失败、trap 里的 rm -rf 报 "Operation not permitted"(实测踩过)。
# 以宿主 uid/gid 跑则产物始终归当前用户,清理与注入都正常。
backend_cmd() {
  local dir="$1"; shift
  local log="$1"; shift
  if [ "$RUNNER" = "docker" ]; then
    docker run --rm --pull=never \
      --user "$(id -u):$(id -g)" \
      -v "$dir:/app" -w /app \
      -e COMPOSER_ALLOW_SUPERUSER=1 \
      -e COMPOSER_MEMORY_LIMIT=-1 \
      -e HOME=/tmp \
      "$PHP_IMAGE" "$@" >"$log" 2>&1
  else
    ( cd "$dir" && "$@" ) >"$log" 2>&1
  fi
}

# 同 backend_cmd,但跑一条 shell 复合命令(容器内 / 本地都是 sh)。
# 用法:backend_sh <backend-dir> <log-file> <script>
backend_sh() {
  backend_cmd "$1" "$2" sh -c "$3"
}

# ---------------------------------------------------------------- acceptance 注入

# 把 acceptance 测试与(按需)其支撑设施注入**生成产物内**。
# 源在仓库(checked-in,只读),目标是产物:绝不 cp 回 examples/——
# 那是验收源,被污染就分不清「源」与「产物」。
#
# **在容器内执行 cp**(docker 路径):宿主→VM 的文件代理对大量小文件不可靠,
# 宿主侧 cp 会报 "Brokered host copy requires an available runtime file rule"。
# 故把仓库挂到 /src(只读)、产物挂到 /app,注入在容器内一次做完。
# native 路径无此问题,直接在宿主 cp。
#
# 刻意在 composer install 之前调用:此刻产物树全是宿主用户属主,
# 后续容器步骤不会被 root 属主文件挡住。
#
# 用法:inject_acceptance <sample> <backend-dir>
# 成功返回 0;注入受阻返回 1(已报 bad);无测试可注入返回 2(调用方记 skipped)。
inject_acceptance() {
  local sample="$1"
  local be="$2"
  local need_shared=0 f

  [ -d "examples/$sample/acceptance" ] || return 2
  # shell glob 无匹配时原样返回,故先判存在再判非空。
  [ -n "$(ls "examples/$sample/acceptance/"*.php 2>/dev/null)" ] || return 2

  # 部分样例(led-erp-full)的测试 use Tests\Acceptance\AcceptanceRunner,
  # 该 trait 与其引擎/方言/spec 都 checked-in 在 shared/acceptance/,
  # 但从未被拷进生成产物 → 运行期 "Trait not found" 致命错误。
  # 测试自己的 docblock 也写明「alongside the runner and the
  # framework-agnostic spec in tests/Acceptance/」。按需注入:用到才注入。
  for f in "examples/$sample"/acceptance/*.php; do
    [ -f "$f" ] || continue
    if grep -l 'Tests\\Acceptance' "$f" >/dev/null 2>&1; then
      need_shared=1
      break
    fi
  done

  if [ "$RUNNER" = "docker" ]; then
    local script='set -e
mkdir -p /app/tests/Feature
cp /src/examples/'"$sample"'/acceptance/*.php /app/tests/Feature/
if [ '"$need_shared"' = "1" ]; then
  mkdir -p /app/tests/Acceptance
  cp /src/shared/acceptance/*.php /src/shared/acceptance/*.yaml /app/tests/Acceptance/
fi'
    if ! docker run --rm --pull=never \
          --user "$(id -u):$(id -g)" \
          -v "$ROOT:/src:ro" -v "$be:/app" \
          -e HOME=/tmp \
          "$PHP_IMAGE" sh -c "$script" >"$WORK/$sample-inject.log" 2>&1; then
      bad "后端/$sample: 注入 acceptance 失败"
      show_log "$WORK/$sample-inject.log" 15
      return 1
    fi
  else
    local injected=0
    for f in "examples/$sample"/acceptance/*.php; do
      [ -f "$f" ] || continue
      if cp "$f" "$be/tests/Feature/"; then
        injected=$((injected + 1))
      else
        bad "后端/$sample: 注入 $(basename "$f") 失败"
        return 1
      fi
    done
    if [ "$need_shared" = "1" ]; then
      mkdir -p "$be/tests/Acceptance" || return 1
      for f in shared/acceptance/*.php shared/acceptance/*.yaml; do
        [ -f "$f" ] || continue
        cp "$f" "$be/tests/Acceptance/" || {
          bad "后端/$sample: 注入 shared/acceptance/$(basename "$f") 失败"
          return 1
        }
      done
    fi
  fi

  local n
  # 只数本仓注入的测试文件。tests/Feature/ 里还有骨架自带的 ExampleTest.php,
  # 直接 ls 计数会把它算进来(实测 crm 报「2 个」,实为 1 个 + 骨架自带 1 个)。
  n=$(for f in "examples/$sample"/acceptance/*.php; do
        [ -f "$f" ] || continue
        b=$(basename "$f")
        [ -f "$be/tests/Feature/$b" ] && printf 'x\n'
      done | wc -l | tr -d ' ')
  ok "后端/$sample: 注入 $n 个 acceptance 测试到 tests/Feature/"
  if [ "$need_shared" = "1" ]; then
    n=$(ls "$be/tests/Acceptance/" 2>/dev/null | wc -l | tr -d ' ')
    ok "后端/$sample: 注入 $n 个 shared/acceptance 支撑文件到 tests/Acceptance/"
  fi
  return 0
}
