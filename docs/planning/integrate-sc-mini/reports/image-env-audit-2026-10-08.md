# Docker 镜像环境审计与锁定清单

- **日期**：2026-10-08
- **执行**：image-audit-agent（环境审计任务）
- **工作区**：`integrate/sc-mini` 工作树，基线 commit `c865c5c`（审计时工作树干净）
- **背景**：本整合周期内宿主 shell 孵化层三次整体卡死（所有命令含 echo 均被 SIGTERM，exit 137），T12a 与 S4-B 被拖慢数小时。owner 假设「未锁定环境导致每次拉取新 docker image」，要求查证；并已裁决今后一切容器验证只用现有两个镜像。
- **范围**：仅审计与报告，不改任何代码/manifest/schema。

---

## 1. 镜像盘点

### 1.1 与本周期相关的镜像（`docker images`）

| 镜像 | IMAGE ID | CREATED | SIZE | 使用中容器 |
|---|---|---|---|---|
| `scc-acceptance-php:8.4` | `aa01b01ae1a6` | 2026-10-04 08:06 PDT | 883MB | 4 个（q2c-dbg、s3a4-http-03-laravel、s3a4-http-03-cap、s3a4-http-04-laravel，均 Up） |
| `scc-php84:local` | `272237090239` | 2026-10-05 00:21 PDT | 955MB | 0 个 |
| `php:8.4-cli` | `0177c7589c07` | 2026-09-24 12:12 PDT | 757MB | 0（Dockerfile.acceptance 的 base） |
| `mysql:8.0` | `7dcddc01f13b` | 2026-05-04 14:11 PDT | 1.09GB | 1 个（sc-crm-mysql，已 Exited） |
| `composer:2` | `594647633874` | 2026-07-06 | 307MB | 0（Dockerfile.acceptance 的 COPY 源） |

其余镜像与本周期无关（`mysql:5.6`/`mysql:latest`/`php:5.6`/`php:latest`/`node:*`/`laravelsail/*`/`xiaoai-*` 等 19 个，均为数周至数月前留存）。

### 1.2 磁盘占用概要（`docker system df`）

| 类型 | 数量 | 占用 | 可回收 |
|---|---|---|---|
| Images | 24 | 22.51GB | 9.95GB (44%) |
| Containers | 17（7 运行中） | 350MB | 330MB |
| Local Volumes | 17 | 3.03GB | 2.54GB |
| Build Cache | 127 条 | **7.11GB** | 4.42GB |

- **Dangling 镜像**：1 个（`<none>:<none>` ID `cf1d28d27b62`，2 个月前，757MB，被 2 个已退出容器 php-run / sc-led-backend 引用）。非本周期产物。
- **重复 build / pull 判定**：
  - `scc-acceptance-php:8.4` 全周期**仅一个 IMAGE ID**（10-04 build 一次），无同名多 ID、无 <7 天重复 tag。
  - `scc-php84:local` 为 10-05 的一次独立 build（名字不同，非重复 build）。
  - `mysql:8.0` 单一 ID，5 个月未变，本周期**零 pull**。
  - Build cache 中 <7 天的记录全部集中在 10-04 与 10-05 两天（对应上述两次 build）；**本周（137 发生时段）没有任何新 build cache 记录，也没有任何新镜像层产生**。

## 2. 就位性实测（全部 `--pull=never`，零网络动作）

| 命令 | 结果 |
|---|---|
| `docker run --rm --pull=never scc-acceptance-php:8.4 php -v` | **PHP 8.4.26 (cli)** (built: Sep 24 2026, NTS)，Zend Engine v4.4.26 + OPcache v8.4.26 —— exit 0 |
| `docker run --rm --pull=never scc-acceptance-php:8.4 composer --version` | **Composer 2.10.2** (2026-07-01) —— exit 0 |
| `docker run --rm --pull=never -e MYSQL_ROOT_PASSWORD=audit mysql:8.0 mysqld --version` | **Ver 8.0.46 for Linux on aarch64** (MySQL Community Server) —— exit 0 |

两个白名单镜像均在位、可无网络实跑，版本与历史报告记录一致（S4-B / RFC-0017 batch2 记录的 `VERSION() = 8.0.46`、PHP 8.4.26 吻合）。

## 3. 引用面审计（全仓 Grep）

### 3.1 可执行脚本 / manifest 中的引用（下次执行实际生效）

| # | 位置 | 引用 | 本地有 | 判定 |
|---|---|---|---|---|
| 1 | `docker-compose.yml:3` | `mysql:8.0` | ✅ | 固定 tag，安全 |
| 2 | `scripts/acceptance.sh:63` | `scc-acceptance-php:8.4`（`SCC_ACCEPTANCE_PHP_IMAGE` 默认值） | ✅ | 安全 |
| 3 | `scripts/lib/acceptance-env.sh:43-53`（`ensure_php_image`） | 同上；镜像存在即跳过 build，不存在才用 Dockerfile.acceptance 构建 | ✅ | 安全（见下方 build 依赖注） |
| 4 | `scripts/field-authz-run.sh:36,39` | 同模式 | ✅ | 安全 |
| 5 | `scripts/write-path-run.sh:39,42` | 同模式 | ✅ | 安全 |
| 6 | `scripts/document-flow-acceptance.sh:6` | `scc-acceptance-php:8.4`（`SC_DF_PHP_IMAGE` 默认值） | ✅ | 安全 |
| 7 | `scripts/reporting-sql-acceptance.sh:242` | `mysql:8.0`（`docker run -d`，**未带 `--pull=never`**） | ✅ | 本地有不会 pull，但无硬防护 |
| 8 | `scripts/Dockerfile.acceptance:21,34` | `FROM php:8.4-cli` + `COPY --from=composer:2` | ✅ 两者均在 | 仅当本地 base 被清理后重建才会 pull |
| 9 | `templates/laravel.v2/target.v2.yaml:172,194,252` | `scc-acceptance-php:8.4` | ✅ | 安全 |
| 10 | `templates/laravel-cap.v2/target.v2.yaml:111,142` | `scc-acceptance-php:8.4` | ✅ | 安全 |

**结论：可执行链路当前不引用任何本地缺失的镜像，下次执行不会触发任何 pull。** `ensure_php_image` 的「存在即跳过」逻辑（acceptance-env.sh:44 `docker image inspect` 先行）实际起到软锁定作用；唯一残余 pull 路径是镜像被人为删除后重建时的 base（`php:8.4-cli`、`composer:2`，两者本地都在）。

### 3.2 指引/文档层的引用（会引导 agent 选择非白名单镜像）

| # | 位置 | 引用 | 问题 |
|---|---|---|---|
| A | `AGENTS-01.md:148` | `php56-mysql:latest`、`mysql:8.0`、`php:8.4-cli` | **`latest` tag**（语义漂移风险）；php56-mysql 是 PHP 5.6（下文自警不能跑 Laravel 12） |
| B | `AGENTS-01.md:150` | 「如自带的 `php84-mysql` 类镜像」 | **引用了本地不存在的镜像名**（本地实际叫 `scc-php84:local`） |
| C | `AGENTS-01.md:162` | `docker run ... php:8.4-cli bash` | 白名单外镜像（本地有，不触发 pull，但违背「只用两个镜像」裁决） |
| D | `examples/led-erp/README.md:66,78` | `php:8.4-cli`、`node:22` | 白名单外镜像的可执行示例 |
| E | `docs/examples/led-erp-full/freeze.md:71,74,76` | `php:8.4-cli`、`php:8.3-cli`、**`php:latest`** + 容器内 `curl getcomposer.org/installer` | `php:latest` 引用 + 在线安装 composer（与 T12a pint 300s 超时同类网络陷阱） |
| F | `docs/field-type-system.md:45` | 「`php:8.4` 容器」 | 宽松写法，未指名白名单镜像 |
| G | `docs/planning/integrate-sc-mini/reports/S3b-vue.md:67` | `node:22-bookworm` | 历史记录（记录性，不执行） |

其余 `docs/planning/`、`docs/rfcs/` 下约 30 处提及均为历史报告记录性引用（全部写的是 `scc-acceptance-php:8.4` / `mysql:8.0`，tag 固定），不需要修改。

## 4. owner 假设的证据性回答

**问题**：exit 137 卡死是否因「未锁定环境、每次下载新 docker image」？

**回答：证据显示两者无关。**

1. **137 时段零 pull、零 build**：本周期全部镜像活动只有 10-04（build `scc-acceptance-php:8.4`）与 10-05（build `scc-php84:local`）两次本地 build；本周（三次卡死发生的时段）没有任何新镜像、新 build cache 记录或新容器镜像层。
2. **无重复拉取痕迹**：两个白名单镜像各自仅一个 IMAGE ID；`mysql:8.0` 五个月未被重新 pull；不存在同名多 ID 或 7 天内重复 tag。
3. **137 的量级对不上 pull**：镜像 pull/build 属 I/O 型操作，不会让「所有命令含 echo」整体 SIGTERM——那是宿主孵化层级别的进程被杀。
4. **更符合的解释是宿主资源压力**：Docker 层常驻占用 22.5GB 镜像 + **7.11GB build cache（127 条）** + 3.03GB volumes，且 7 个容器常驻运行（含 4 个 scc-acceptance-php acceptance 容器连续 Up 3 天 + 1 个 Up 13 小时的 q2c-dbg 调试容器）。可回收空间合计 ~17GB。建议后续批做一次 `docker system prune` 评估（本任务不改环境）。
5. **历史线索吻合**：T12a 的 pint 15MB 300s 超时是 **composer 下载 GitHub dist**（网络层），非 docker pull，当时已用 `--no-dev` 规避。本周期另两处类似网络陷阱见 §3.2-E。

## 5. 环境锁定清单

### 5.1 白名单（owner 裁决：今后一切容器验证只用这两个）

| 镜像 | 实测版本 | 用途 |
|---|---|---|
| `scc-acceptance-php:8.4` | PHP 8.4.26 + Composer 2.10.2 + bcmath/intl/zip | 全部 PHP/框架行为验证 |
| `mysql:8.0` | MySQL 8.0.46 (aarch64) | 全部 MySQL 行为验证 |

### 5.2 执行约束（写给所有 agent/脚本）

1. 任何 `docker run` 一律带 `--pull=never`。
2. 禁止 `docker pull` 任何镜像；禁止 `docker build`（`ensure_php_image` 的存在即跳过逻辑继续作为软保障）。
3. 引用镜像一律写全 `名:tag`，禁止 `latest`。
4. 需要清理空间时先报告，不自行 prune。

### 5.3 需要修改的引用点（清单，本任务不改，建议 team-lead 派后续批）

| 优先级 | 位置 | 修改建议 |
|---|---|---|
| P1 | `AGENTS-01.md:148,150,162` | 改为白名单镜像（`scc-acceptance-php:8.4` / `mysql:8.0`）；删除 `php56-mysql:latest`、不存在的 `php84-mysql`、`php:8.4-cli` 示例 |
| P1 | `docs/examples/led-erp-full/freeze.md:71-76` | `php:latest`/`php:8.4-cli` 路径改为 `scc-acceptance-php:8.4`，去掉容器内 curl 装 composer |
| P2 | `examples/led-erp/README.md:66,78` | 后端示例改用 `scc-acceptance-php:8.4`；前端 node 链路标注为白名单外例外或交 owner 裁决 |
| P2 | `scripts/reporting-sql-acceptance.sh:242` | `docker run` 加 `--pull=never` |
| P3 | `scripts/lib/acceptance-env.sh:153,217`、`scripts/acceptance.sh:255`、`scripts/field-authz-run.sh:73`、`scripts/write-path-run.sh:76`、`scripts/document-flow-acceptance.sh:17` | 各处 `docker run` 统一加 `--pull=never`（防御性硬约束） |
| P3 | `docs/field-type-system.md:45` | 「php:8.4 容器」措辞改指 `scc-acceptance-php:8.4` |

注：`templates/laravel*/target*.yaml` 与 `docker-compose.yml` 的引用均已是固定 tag 白名单镜像，无需改。
