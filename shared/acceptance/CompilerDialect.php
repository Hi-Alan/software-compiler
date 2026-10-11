<?php

namespace Tests\Acceptance;

use App\Models\Tenant;
use App\Models\User;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Schema;

/**
 * COMPILER dialect (Track B — laravel-cap REST).
 *
 * The transport adapter for compiler-generated output:
 *   list GET /api/{snake_plural}?search=&filter[]=&sort=&per_page=
 *   （spec 的 `keywords` 在 specDoList 里映射为契约键 `search`）
 *   all CRUD verbs are plain REST; auth = Sanctum bearer token on a user
 *   whose `role` column drives the generated role×action policies.
 *
 * Transport discipline: this file only maps URL/method/body/field extraction.
 * No business judgment, no state inference, no default-value filling.
 * Fixture ASSEMBLY (host wiring the spec subjects need) is in the setup hook
 * below; it reads host capabilities, never spec/business semantics.
 *
 * On a partitioned host (laravel-cap) the compiled create injects the
 * authenticated subject's tenant and refuses without one, and every read is
 * scoped to that tenant — so the harness materializes a real, shared tenant
 * and puts it on every fixture subject. A host without the tenant axis (the
 * plain laravel target) keeps the older anonymous-fixture transport.
 *
 * @mixin \Illuminate\Foundation\Testing\TestCase
 */
trait CompilerDialect
{
    /**
     * The shared tenant every fixture subject carries on a partitioned host.
     * null on a host whose users table has no tenant axis.
     *
     * @var string|null
     */
    protected $specHostTenant = null;

    protected function specDialectSetup(): void
    {
        // A partitioned host exposes the tenant axis on `users` (the skeleton
        // migration adds users.tenant_id; LaravelCurrentSubject::tenantId
        // reads it). Its absence means this host enforces no tenant scope and
        // needs no assembly — the dialect then keeps null as the anonymous
        // fixture creator (compiled master-data endpoints are public there).
        if (! Schema::hasColumn('users', 'tenant_id')) {
            return;
        }
        // The tenant must (a) exist in `tenants`, or the create-injected
        // tenant_id violates the entity tables' FK, and (b) be SHARED by every
        // actor: reads are tenant-scoped, so cross-actor assertions (manager
        // sees all, sales sees own) only hold when both live in one tenant.
        $tenant = Tenant::query()->firstOrCreate(
            ['code' => 'HOST-TENANT'],
            ['name' => 'Acceptance host tenant'],
        );
        $this->specHostTenant = (string) $tenant->getKey();
    }

    protected function specAuthMaterialize(?string $role): ?string
    {
        // On a partitioned host even the default fixture creator must be an
        // authenticated, tenant-bearing subject: master-data creates there
        // inject the subject tenant and 422 without one.
        if ($role === null && $this->specHostTenant === null) {
            return null;
        }
        // Actors are spec vocabulary, not the compiled app's roles: "sales_b"
        // is a *second salesperson* (distinct user for ownership isolation),
        // so it maps to the compiled 'sales' role while keeping its own
        // identity/email. The default fixture creator maps to 'manager'
        // (the same identity the Realsee track paints its fixture creator).
        $grantedRole = $role === 'sales_b' ? 'sales' : ($role ?? 'manager');
        $attrs = [
            'name' => ucfirst($role ?? 'fixture'),
            'password' => Hash::make('password'),
            'role' => $grantedRole,
        ];
        if ($this->specHostTenant !== null) {
            $attrs['tenant_id'] = $this->specHostTenant;
        }
        $user = User::query()->firstOrCreate(
            ['email' => ($role ?? 'fixture').'@acceptance.local'],
            $attrs,
        );
        // firstOrCreate never updates an existing row: backfill the tenant so
        // a user created before this assembly still carries it.
        if ($this->specHostTenant !== null && $user->getAttribute('tenant_id') === null) {
            $user->forceFill(['tenant_id' => $this->specHostTenant])->save();
        }

        return (string) $user->getKey();
    }

    /**
     * @return array{0:int,1:array}
     */
    protected function specCall(string $call, string $resource, ?int $id, ?string $action, array $query, array $data, ?string $actor): array
    {
        return match ($call) {
            'create' => $this->specDoCreate($resource, $data, $actor),
            'update' => $this->specDoUpdate($resource, $id, $data, $actor),
            'delete' => $this->specDoDelete($resource, $id, $actor),
            'transition' => $this->specDoTransition($resource, $id, $action, $actor),
            'list' => $this->specDoList($resource, $query, $actor),
            'get' => $this->specDoGet($resource, $id, $actor),
            'derive' => $this->specDoDerive($resource, $id, $action, $actor),
            default => throw new \RuntimeException("unknown call {$call}"),
        };
    }

    private function specToken(?string $actor): ?string
    {
        return $actor === null ? null : User::find((int) $actor)?->createToken('acceptance')->plainTextToken;
    }

    private function specDoCreate(string $resource, array $data, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource);
        $response = $this->specHttp('POST', $path, $data, $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoUpdate(string $resource, ?int $id, array $data, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id;
        $response = $this->specHttp('PUT', $path, $data, $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoDelete(string $resource, ?int $id, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id;
        $response = $this->specHttp('DELETE', $path, [], $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoTransition(string $resource, ?int $id, ?string $action, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id.'/transitions/'.$action;
        $response = $this->specHttp('POST', $path, [], $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoDerive(string $resource, ?int $id, ?string $action, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id.'/derive/'.$action;
        $response = $this->specHttp('POST', $path, [], $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoList(string $resource, array $query, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource);
        // Query-key renaming is the dialect's job, same as field renaming:
        // the spec's business vocabulary says `keywords`, while the compiler
        // targets' wire contract spells that intent `search`
        // (internal/projection/wire/wire.go, listSource). Mapping it here keeps
        // the templates reading contract keys only — an artifact that also
        // answers to `keywords` would accept a key its own L4 contract never
        // declared. (The Realsee dialect maps the same spec key to its own
        // `@keywords` transport; each track asserts against its own contract.)
        if (array_key_exists('keywords', $query)) {
            $query['search'] = $query['keywords'];
            unset($query['keywords']);
        }
        $uri = $query === [] ? $path : $path.'?'.http_build_query($query);
        $response = $this->specHttp('GET', $uri, [], $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoGet(string $resource, ?int $id, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id;
        $response = $this->specHttp('GET', $path, [], $this->specToken($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    protected function specDecodeJson($response): array
    {
        try {
            $decoded = $response->json();

            return is_array($decoded) ? $decoded : [];
        } catch (\Throwable $e) {
            // delete/204 responses carry no JSON body — status is the contract.
            return [];
        }
    }

    protected function specCreatedId(array $payload): ?int
    {
        $id = data_get($payload, 'data.id') ?? data_get($payload, 'id');

        return $id === null ? null : (int) $id;
    }

    protected function specResourcePath(string $resource): string
    {
        static $map = [
            'tenant' => 'tenants',
            'partner' => 'partners',
            'linkman' => 'linkmans',
            'product-category' => 'product_categories',
            'product' => 'products',
            'quotation' => 'quotations',
            'quotation-line' => 'quotation_lines',
            'sales-order' => 'sales_orders',
            'order-line' => 'order_lines',
            'delivery-order' => 'delivery_orders',
            'delivery-order-line' => 'delivery_order_lines',
            'receipt' => 'receipts',
            'partner-balance' => 'partner_balances',
        ];

        return $map[$resource] ?? $resource;
    }

    protected function specHttp(string $method, string $uri, array $data = [], ?string $token = null)
    {
        // Each spec call carries its own actor (as: role). Laravel feature
        // tests share one application instance across kernel->handle() calls,
        // and the RequestGuard caches the first authenticated user per guard
        // instance — without flushing, every subsequent call would run as the
        // first token's subject, silently breaking role-switch scenarios.
        if (method_exists($this->app['auth'], 'forgetGuards')) {
            $this->app['auth']->forgetGuards();
        }
        $headers = ['Accept' => 'application/json'];
        if ($token !== null) {
            $headers['Authorization'] = 'Bearer '.$token;
        }
        $server = $this->transformHeadersToServerVars($headers);

        return $this->call($method, $uri, $data, [], [], $server);
    }
}
