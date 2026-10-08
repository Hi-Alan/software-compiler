#!/bin/sh
# v2 产物 acceptance 准备（T12a）——幂等。
#
# 用法：cwd = v2 产物的 backend/ 子树，SRA_REPO_DIR = 仓库根（容器内 /src，
# 原生模式 $ROOT）。由 scripts/acceptance.sh 在 --pipeline v2 时调用。
#
# 与 templates/laravel.v2/target.v2.yaml 的 runtime: prepare 同构（同一套
# host-application 装配：SRA provider、Sanctum、api guard、role 列、
# HasApiTokens），差异只在鉴权基建的落点：行为层 prepare 用 tinker 运行期
# 建列/建表，这里必须用迁移文件——acceptance 测试的 RefreshDatabase 会
# 完整重放迁移，tinker 建的表会被清掉。
set -e

test -f .env || cp .env.example .env

# 1) composer.json：path repository + sra-laravel + sanctum（幂等）
php -r '
$f = "composer.json";
$j = json_decode(file_get_contents($f), true);
if (!isset($j["require"]["software-compiler/sra-laravel"])) {
    $j["repositories"] = [["type" => "path", "url" => getenv("SRA_REPO_DIR")."/packages/sra-laravel", "options" => ["symlink" => false]]];
    $j["require"]["software-compiler/sra-laravel"] = "@dev";
    $j["require"]["laravel/sanctum"] = "^4.0";
    file_put_contents($f, json_encode($j, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES));
    @unlink("composer.lock");
}
'

# 2) SraFieldAuthProvider 写入 + providers 注册（幂等）
php -r '
if (!file_exists("app/Providers/SraFieldAuthProvider.php")) {
    file_put_contents("app/Providers/SraFieldAuthProvider.php", <<<'"'"'PHP'"'"'
<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;

final class SraFieldAuthProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton(Authorizer::class, function () {
            return new SraAuthorizer(
                userRoles: function (mixed $user): array {
                    if ($user === null) {
                        return [];
                    }
                    $role = $user->getAttribute('"'"'role'"'"');

                    return $role === null || $role === '"'"''"'"' ? [] : [(string) $role];
                },
            );
        });
    }
}
PHP);
}
$s = file_get_contents("bootstrap/providers.php");
if (!str_contains($s, "SraFieldAuthProvider::class")) {
    $s = str_replace(
        "    App\\Providers\\AppServiceProvider::class,",
        "    App\\Providers\\AppServiceProvider::class,\n    Laravel\\Sanctum\\SanctumServiceProvider::class,\n    SoftwareCompiler\\SraLaravel\\SraServiceProvider::class,\n    App\\Providers\\SraFieldAuthProvider::class,",
        $s
    );
    file_put_contents("bootstrap/providers.php", $s);
}
'

# 3) auth.php：api guard = sanctum，AUTH_GUARD=api（幂等）
php -r '
$f = "config/auth.php";
$s = file_get_contents($f);
if (!str_contains($s, "\x27driver\x27 => \x27sanctum\x27")) {
    $s = str_replace(
        "    \x27guards\x27 => [\n        \x27web\x27 => [",
        "    \x27guards\x27 => [\n        \x27api\x27 => [\x27driver\x27 => \x27sanctum\x27, \x27provider\x27 => \x27users\x27],\n        \x27web\x27 => [",
        $s
    );
    $s = str_replace("env(\x27AUTH_GUARD\x27, \x27web\x27)", "env(\x27AUTH_GUARD\x27, \x27api\x27)", $s);
    file_put_contents($f, $s);
}
'

# 4) User.php：HasApiTokens + role fillable（幂等）
php -r '
$f = "app/Models/User.php";
$s = file_get_contents($f);
if (!str_contains($s, "HasApiTokens")) {
    $s = str_replace(
        "use Illuminate\\Notifications\\Notifiable;",
        "use Illuminate\\Notifications\\Notifiable;\nuse Laravel\\Sanctum\\HasApiTokens;",
        $s
    );
    $s = str_replace("use HasFactory, Notifiable;", "use HasApiTokens, HasFactory, Notifiable;", $s);
}
if (!str_contains($s, "\x27role\x27,")) {
    $s = str_replace("\x27password\x27,\n    ];", "\x27password\x27,\n        \x27role\x27,\n    ];", $s);
}
file_put_contents($f, $s);
'

# 5) harness 迁移文件注入（幂等：文件已存在则跳过）
for f in "$SRA_REPO_DIR"/scripts/lib/v2-acceptance-migrations/*.php; do
  base=$(basename "$f")
  [ -f "database/migrations/$base" ] || cp "$f" "database/migrations/$base"
done

# 6) 安装与初始化
for i in 1 2 3; do
  composer install --no-interaction --prefer-dist --no-progress && break
  echo "composer install attempt $i failed, retrying"
  sleep 5
  [ "$i" -eq 3 ] && exit 1
done
php artisan key:generate --force
touch database/database.sqlite
DB_CONNECTION=sqlite DB_DATABASE=database/database.sqlite php artisan migrate --force
php artisan route:list --json >/dev/null
