<?php

namespace Tests\Acceptance;

use App\Models\User;
use Illuminate\Support\Facades\Hash;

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
 * specAuthMaterialize(null) keeps fixtures anonymous (compiled endpoints are
 * public for master data) — a deliberate, documented dialect decision.
 *
 * @mixin \Illuminate\Foundation\Testing\TestCase
 */
trait CompilerDialect
{
    protected function specDialectSetup(): void
    {
        // Compiler app needs no seeder: role column + token auth suffice.
    }

    protected function specAuthMaterialize(?string $role): ?string
    {
        if ($role === null) {
            return null;
        }
        // Actors are spec vocabulary, not the compiled app's roles: "sales_b"
        // is a *second salesperson* (distinct user for ownership isolation),
        // so it maps to the compiled 'sales' role while keeping its own
        // identity/email.
        $grantedRole = $role === 'sales_b' ? 'sales' : $role;
        $user = User::query()->firstOrCreate(
            ['email' => $role.'@acceptance.local'],
            ['name' => ucfirst($role), 'password' => Hash::make('password'), 'role' => $grantedRole],
        );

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
