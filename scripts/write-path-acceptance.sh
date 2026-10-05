#!/usr/bin/env bash
#
# Write-path field-authorization acceptance: does a value submitted for a
# cropped field survive, and is the client told?
#
# WHY THIS EXISTS, and why it is not a PHP unit test
# --------------------------------------------------
# A field the declaration does not admit is cropped out of the resource shape,
# and the model's $fillable is derived from that shape. So before the fix, a
# POST carrying that field passed validation, returned success, and lost the
# value at insert — a silent round-trip that a package-level test cannot see,
# because the loss happens between the FormRequest and the database. Only a
# request that crosses the HTTP kernel and then a read of the stored row can
# answer "did it actually persist".
#
# So this runs `artisan serve` and drives it with curl, for BOTH laravel
# targets, over three subjects and the two halves of the rule:
#
#   * sales on Customer.ssn   — cropped (readable_by names a role the entity's
#                                rbac table does not declare). Must be refused,
#                                and nothing may reach the column.
#   * sales on Vendor.tax_id  — reachable (readable_by names a declared role).
#                                Must be accepted and stored. This is the half
#                                that keeps the fix from becoming a blanket
#                                denial, and it is the half a
#                                presence-only assertion never checks.
#
# It also refuses to report a pass over an empty dataset: if the fixture rows
# were never created, "the value is absent" would be true of every field.
#
# Usage: scripts/write-path-acceptance.sh <compiled-backend-dir> <sra-dir> <label>
#   The compiled `backend` dir comes from:
#     scc compile scripts/fixtures/write-path -o <out> --backend <target>
#
# Exit codes: 0 all scenarios behaved as declared, 1 a scenario did not,
#             2 the environment could not run the acceptance at all.

set -eu


APP_SRC="$1"
SRA_DIR="$2"
LABEL="$3"

WORK=/tmp/wpacc-$LABEL
PORT="${WP_PORT:-8941}"

rm -rf "$WORK"
mkdir -p "$WORK"
cp -R "$APP_SRC" "$WORK/app"
cd "$WORK/app"

# --- wire the SRA runtime into the generated app ---------------------------
# The compiler emits the *call* to the SRA field filter; the runtime assembly
# (composer package, service provider, container binding, role source) is the
# application's own wiring.
#
# Sanctum is required explicitly because the laravel target depends on no auth
# package at all. This is the same scheme laravel-cap already ships, and it is
# also why the laravel results below are a statement about the compiler plus
# this harness, not about a stock laravel skeleton: the skeleton ships session
# auth only, with no api guard, no HasApiTokens, no role column and no
# personal_access_tokens table. Every one of those is added here.
php -r '
$f = "composer.json";
$j = json_decode(file_get_contents($f), true);
$j["repositories"] = [["type" => "path", "url" => $argv[1]]];
$j["require"]["software-compiler/sra-laravel"] = "@dev";
$j["require"]["laravel/sanctum"] = "^4.0";
file_put_contents($f, json_encode($j, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES));
' "$SRA_DIR"

cat > app/Providers/SraFieldAuthProvider.php <<'PHP'
<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;

/**
 * Application-side SRA assembly: the role vocabulary is a fact about the host's
 * user table, so the compiler cannot generate it.
 */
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
                    $role = $user->getAttribute('role');

                    return $role === null || $role === '' ? [] : [(string) $role];
                },
            );
        });
    }
}
PHP

php -r '
$f = "bootstrap/providers.php";
$s = file_get_contents($f);
$s = str_replace(
    "    App\Providers\AppServiceProvider::class,",
    "    App\Providers\AppServiceProvider::class,\n    Laravel\Sanctum\SanctumServiceProvider::class,\n    SoftwareCompiler\SraLaravel\SraServiceProvider::class,\n    App\Providers\SraFieldAuthProvider::class,",
    $s
);
file_put_contents($f, $s);
'

php -r '
$f = "config/auth.php";
$s = file_get_contents($f);
$s = str_replace(
    "    \x27guards\x27 => [\n        \x27web\x27 => [",
    "    \x27guards\x27 => [\n        \x27api\x27 => [\x27driver\x27 => \x27sanctum\x27, \x27provider\x27 => \x27users\x27],\n        \x27web\x27 => [",
    $s
);
$s = str_replace("env(\x27AUTH_GUARD\x27, \x27web\x27)", "env(\x27AUTH_GUARD\x27, \x27api\x27)", $s);
file_put_contents($f, $s);
'

touch database/database.sqlite

echo "### composer install (app + sra-laravel path repository)"
# The skeleton ships a composer.lock that does not know about the path
# repository, and `install` refuses to add a repository the lock has never seen.
rm -f composer.lock
composer install --no-interaction --no-progress --quiet 2>&1 | tail -20

cp .env.example .env 2>/dev/null || true
php artisan key:generate --force --no-interaction >/dev/null
php -r '
$s = file_get_contents(".env");
$s = preg_replace("/^DB_CONNECTION=.*$/m", "DB_CONNECTION=sqlite", $s);
$s = preg_replace("/^# ?DB_DATABASE=.*$/m", "DB_DATABASE=".__DIR__."/database/database.sqlite", $s);
$s = preg_replace("/^AUTH_GUARD=.*$/m", "AUTH_GUARD=api", $s);
file_put_contents(".env", $s);
'
php artisan config:clear --no-interaction >/dev/null

echo "### migrate"
php artisan migrate --force --no-interaction 2>&1 | tail -3

echo "### seed subjects and issue tokens"
php -r '
$f = "app/Models/User.php";
$s = file_get_contents($f);
if (!str_contains($s, "HasApiTokens")) {
    $s = str_replace(
        "use Illuminate\Notifications\Notifiable;",
        "use Illuminate\Notifications\Notifiable;\nuse Laravel\Sanctum\HasApiTokens;",
        $s
    );
    $s = str_replace("use HasFactory, Notifiable;", "use HasApiTokens, HasFactory, Notifiable;", $s);
    $s = str_replace("\x27name\x27, \x27email\x27, \n        \x27password\x27,", "\x27name\x27, \x27email\x27, \n        \x27password\x27, \n        \x27role\x27,", $s);
    $s = str_replace("\x27password\x27,\n    ];", "\x27password\x27,\n        \x27role\x27,\n    ];", $s);
    file_put_contents($f, $s);
}
'

php artisan tinker --execute='
use Illuminate\Support\Facades\Schema;
use Illuminate\Database\Schema\Blueprint;

// Host facts, not compiler facts: the subject table and the token table belong
// to the application, which is why the acceptance supplies them.
if (!Schema::hasColumn("users", "role")) {
    Schema::table("users", function (Blueprint $table) { $table->string("role")->nullable(); });
}
if (!Schema::hasTable("personal_access_tokens")) {
    Schema::create("personal_access_tokens", function (Blueprint $table) {
        $table->id();
        $table->morphs("tokenable");
        $table->string("name");
        $table->string("token", 64)->unique();
        $table->text("abilities")->nullable();
        $table->timestamp("last_used_at")->nullable();
        $table->timestamp("expires_at")->nullable();
        $table->timestamps();
    });
}
' 2>&1 | tail -2

php artisan tinker --execute='
use App\Models\User;
use Illuminate\Support\Facades\Hash;
foreach ([["sales@example.test", "sales"], ["finance@example.test", "finance"]] as [$email, $role]) {
    $u = User::factory()->create(["email" => $email]);
    $u->forceFill(["role" => $role, "password" => Hash::make("secret1234")]);
    $u->save();
    file_put_contents("/tmp/wpacc-".getenv("WP_LABEL")."-".$role.".token", $u->createToken("wp")->plainTextToken);
}
' 2>&1 | tail -3

echo "### artisan serve on port $PORT"
php artisan serve --host=127.0.0.1 --port="$PORT" > "$WORK/serve.log" 2>&1 &
SERVE_PID=$!
trap 'kill $SERVE_PID 2>/dev/null || true' EXIT

# Wait for the port rather than sleeping a fixed amount: a fixed sleep is either
# slow or flaky, and a flaky acceptance is worse than none.
i=0
while [ $i -lt 60 ]; do
    # Any HTTP status proves the kernel is up. `curl -f` would treat the 401 an
    # unauthenticated probe gets as "not ready" and the wait would never end.
    if curl -s -o /dev/null "http://127.0.0.1:$PORT/api/customers"; then break; fi
    if ! kill -0 $SERVE_PID 2>/dev/null; then
        echo "artisan serve died:"; cat "$WORK/serve.log"; exit 1
    fi
    i=$((i + 1))
    sleep 0.5
done
if [ $i -ge 60 ]; then
    echo "server never became ready:"; cat "$WORK/serve.log"; exit 1
fi

echo
echo "================================================================"
echo " write-path acceptance — target: $LABEL"
echo "================================================================"

CHECKS=0
FAILURES=0

expect() {
    # expect <description> <expected> <actual>
    CHECKS=$((CHECKS + 1))
    if [ "$2" = "$3" ]; then
        printf '   \033[32mPASS\033[0m %s (%s)\n' "$1" "$3"
    else
        FAILURES=$((FAILURES + 1))
        printf '   \033[31mFAIL\033[0m %s: expected %s, got %s\n' "$1" "$2" "$3"
    fi
}

SALES_TOKEN=$(cat "/tmp/wpacc-$LABEL-sales.token")
AUTH="Authorization: Bearer $SALES_TOKEN"

post() {
    # post <path> <json> -> writes body to $WORK/last.json, echoes http code
    curl -s -o "$WORK/last.json" -w '%{http_code}' -X POST "http://127.0.0.1:$PORT$1" \
        -H 'Content-Type: application/json' -H 'Accept: application/json' \
        -H "$AUTH" -d "$2"
}

# ---------------------------------------------------------------------------
# [1] The defect itself: Customer.ssn is cropped, so submitting it must be
#     refused with 422 rather than accepted and dropped.
# ---------------------------------------------------------------------------
echo "[1] POST /api/customers with ssn (cropped field) — expect 422"
CODE=$(post "/api/customers" '{"name":"Acme Lighting","ssn":"SHOULD-NEVER-PERSIST"}')
echo "    http=$CODE"
echo "    body: $(head -c 300 "$WORK/last.json")"
expect "cropped field write is refused" "422" "$CODE"

# The refusal is only half the contract. A 422 that still wrote the row would
# satisfy every assertion above while losing nothing, which is the opposite
# defect; so both the row count and the column are read back directly.
STORED=$(php artisan tinker --execute='
use App\Models\Customer;
echo App\Models\Customer::where("name", "Acme Lighting")->value("ssn") ?? "<null>";
' 2>/dev/null | tr -d '\r\n' | tail -c 40)
echo "    stored ssn: $STORED"
REFUSED_ROWS=$(php artisan tinker --execute='
use App\Models\Customer;
echo App\Models\Customer::where("name", "Acme Lighting")->count();
' 2>/dev/null | tr -d '\r\n' | tail -c 20)
echo "    rows named 'Acme Lighting': $REFUSED_ROWS"
expect "no row was created at all for the refused request" "0" "$REFUSED_ROWS"
expect "the refused value reached no column" "<null>" "$STORED"

# ---------------------------------------------------------------------------
# [2] The same field on the same subject must be writable when it is NOT
#     cropped. Customer has only `name` left, so the counterpart entity Vendor
#     (readable_by names the declared role sales) is where an accepted write of
#     a restricted field has to land.
# ---------------------------------------------------------------------------
echo
echo "[2] POST /api/vendors with tax_id (reachable restricted field) — expect the value stored"
CODE=$(post "/api/vendors" '{"name":"Acme Supply","tax_id":"TAX-0001"}')
echo "    http=$CODE"
echo "    body: $(head -c 300 "$WORK/last.json")"
expect "reachable restricted field write is accepted" "201" "$CODE"
expect "reachable restricted value actually persisted" "TAX-0001" "$(php artisan tinker --execute='
use App\Models\Vendor;
echo Vendor::where("name", "Acme Supply")->value("tax_id") ?? "<null>";
' 2>/dev/null | tr -d '\r\n' | tail -c 40)"

# ---------------------------------------------------------------------------
# [3] An unrestricted field on the cropped entity must still work, or the fix
#     would have broken ordinary CRUD rather than closing one hole.
# ---------------------------------------------------------------------------
echo
echo "[3] POST /api/customers without ssn — expect 201 and a readable row"
CODE=$(post "/api/customers" '{"name":"Beta Lighting"}')
echo "    http=$CODE"
expect "unrestricted write still accepted on a cropped entity" "201" "$CODE"
expect "unrestricted value persisted" "Beta Lighting" "$(php artisan tinker --execute='
use App\Models\Customer;
echo Customer::where("name", "Beta Lighting")->value("name") ?? "<null>";
' 2>/dev/null | tr -d '\r\n' | tail -c 40)"

# ---------------------------------------------------------------------------
# [4] The refusal must also apply to update, not only create: the rule is
#     emitted into both rule sets, and a create-only fix would leave the same
#     silent loss one endpoint over.
#
#     The body carries `name` deliberately. `name` is required, so a PATCH that
#     omitted it would be rejected for that reason alone and this check would
#     report the fix as working on the pre-fix compiler too — which is exactly
#     what it did when first written: the check passed against a compiler that
#     had no prohibition at all, because the 422 it saw was about `name`.
#     Every other field this request could be rejected for is now present, so a
#     422 can only come from ssn.
# ---------------------------------------------------------------------------
echo
echo "[4] PATCH /api/customers with ssn + a valid name — expect 422"
CUST_ID=$(php artisan tinker --execute='
use App\Models\Customer;
echo App\Models\Customer::where("name", "Beta Lighting")->value("id") ?? "";
' 2>/dev/null | tr -d '\r\n' | tail -c 10)
CODE=$(curl -s -o "$WORK/last.json" -w '%{http_code}' -X PATCH "http://127.0.0.1:$PORT/api/customers/$CUST_ID" \
    -H 'Content-Type: application/json' -H 'Accept: application/json' \
    -H "$AUTH" -d '{"name":"Beta Lighting Renamed","ssn":"SHOULD-NEVER-PERSIST-EITHER"}')
echo "    http=$CODE"
echo "    body: $(head -c 300 "$WORK/last.json")"
expect "cropped field write is refused on update too" "422" "$CODE"
expect "the 422 names the prohibited field, not a missing required one" "yes" \
    "$(grep -q 'ssn' "$WORK/last.json" && echo yes || echo no)"
# The row must be untouched: a rejection that still applied the rename would
# satisfy the status check while writing through it.
expect "the refused update left the stored row alone" "Beta Lighting" "$(php artisan tinker --execute='
use App\Models\Customer;
echo App\Models\Customer::where("name", "Beta Lighting")->value("name") ?? "<null>";
' 2>/dev/null | tr -d '\r\n' | tail -c 40)"

echo "================================================================"
if [ "$FAILURES" -ne 0 ]; then
    echo " RESULT: $FAILURES of $CHECKS checks FAILED for $LABEL"
    echo "================================================================"
    exit 1
fi
echo " RESULT: all $CHECKS checks passed for $LABEL"
echo "================================================================"