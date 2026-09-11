<?php

namespace Tests\Acceptance;

use App\Models\User;
use Database\Seeders\AcceptanceTenantSeeder;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Laravel\Sanctum\Sanctum;

/**
 * REALSEE dialect (Track A — POST + `@`-body ModelList protocol).
 *
 * The transport adapter for the handwritten baseline (realsee practice):
 *   list POST /api/{kebab_plural} body {_method:GET, @pageNum, @pageSize,
 *        @keywords, @filter:[[col,op,val]], @sort:"col dir"}
 *   create POST, update POST + _method=PUT, delete DELETE,
 *   transition POST /{id}/transitions/{action}, show GET /{id}
 *   auth = Sanctum::actingAs + Bouncer role assignment (realsee grants live
 *   on Bouncer roles seeded by RolesAndAbilitiesSeeder).
 *
 * Transport discipline: this file only maps URL/method/body/field names
 * (partner → partner_id) and extracts responses. No business judgment, no
 * state inference. specAuthMaterialize(null) maps to the widest fixture
 * creator (manager) because Track A authenticates every module endpoint —
 * seeding identity is a transport decision.
 *
 * @mixin \Illuminate\Foundation\Testing\TestCase
 */
trait RealseeDialect
{
    /** Logical spec field → physical column (FK naming translation). */
    protected array $specFkMap = [
        'partner' => 'partner_id',
        'product' => 'product_id',
        'quotation' => 'quotation_id',
        'sales_order' => 'sales_order_id',
        'delivery_order' => 'delivery_order_id',
        'linkman' => 'linkman_id',
        'category' => 'category_id',
        'tenant' => 'tenant_id',
    ];

    protected function specDialectSetup(): void
    {
        $this->seed(RolesAndAbilitiesSeeder::class);
        $this->seed(AcceptanceTenantSeeder::class);
    }

    protected function specAuthMaterialize(?string $role): ?string
    {
        // null (no `as:` in the spec) → fixtures are created by the widest
        // reader: manager holds every class-level grant + AccessAll.
        if ($role === null) {
            $role = 'manager_ta';
        }
        [$grantedRole, $emailKey, $tenantId] = match ($role) {
            'sales_ta' => ['sales', 'sales_ta', AcceptanceTenantSeeder::tenantAId()],
            'sales_tb' => ['sales', 'sales_tb', AcceptanceTenantSeeder::tenantBId()],
            'manager_ta' => ['manager', 'manager_ta', AcceptanceTenantSeeder::tenantAId()],
            'manager_tb' => ['manager', 'manager_tb', AcceptanceTenantSeeder::tenantBId()],
            'sales_b' => ['sales', 'sales_b', AcceptanceTenantSeeder::tenantBId()],
            'manager' => ['manager', 'manager_ta', AcceptanceTenantSeeder::tenantAId()],
            default => [$role, $role, AcceptanceTenantSeeder::tenantAId()],
        };
        $email = $emailKey.'@acceptance.local';

        $user = User::query()->firstOrCreate(
            ['email' => $email],
            ['name' => ucfirst($emailKey), 'password' => 'password'],
        );
        $user->tenant_id = $tenantId;
        $user->save();
        $user->assign($grantedRole);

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

    private function specUser(?string $actor): ?User
    {
        return $actor === null ? null : User::find((int) $actor);
    }

    private function specDoCreate(string $resource, array $data, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource);
        $response = $this->specRealseeHttp('POST', $path, $this->specToWire($data), $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoUpdate(string $resource, ?int $id, array $data, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id;
        $body = $this->specToWire($data) + ['_method' => 'PUT'];
        $response = $this->specRealseeHttp('POST', $path, $body, $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoDelete(string $resource, ?int $id, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id;
        $response = $this->specRealseeHttp('DELETE', $path, [], $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoTransition(string $resource, ?int $id, ?string $action, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id.'/transitions/'.$action;
        $response = $this->specRealseeHttp('POST', $path, [], $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoDerive(string $resource, ?int $id, ?string $action, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id.'/derive/'.$action;
        $response = $this->specRealseeHttp('POST', $path, [], $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoList(string $resource, array $query, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource);
        $response = $this->specRealseeHttp('POST', $path, $this->specListBody($query), $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    private function specDoGet(string $resource, ?int $id, ?string $actor): array
    {
        $path = '/api/'.$this->specResourcePath($resource).'/'.$id;
        $response = $this->specRealseeHttp('GET', $path, [], $this->specUser($actor));

        return [$response->status(), $this->specDecodeJson($response)];
    }

    protected function specDecodeJson($response): array
    {
        try {
            $decoded = $response->json();

            return is_array($decoded) ? $decoded : [];
        } catch (\Throwable $e) {
            // delete/empty responses carry no JSON body — status is the contract.
            return [];
        }
    }

    protected function specCreatedId(array $payload): ?int
    {
        $id = data_get($payload, 'record.id') ?? data_get($payload, 'data.id') ?? data_get($payload, 'id');

        return $id === null ? null : (int) $id;
    }

    protected function specResourcePath(string $resource): string
    {
        static $map = [
            'partner' => 'partners',
            'linkman' => 'linkmen',
            'product-category' => 'product-categories',
            'product' => 'products',
            'quotation' => 'quotations',
            'quotation-line' => 'quotation-lines',
            'sales-order' => 'sales-orders',
            'order-line' => 'order-lines',
            'delivery-order' => 'delivery-orders',
            'delivery-order-line' => 'delivery-order-lines',
            'receipt' => 'receipts',
            'partner-balance' => 'partner-balances',
        ];

        return $map[$resource] ?? $resource;
    }

    // ---- realsee request assembly (mechanical translations only) ----

    protected function specToWire(array $data): array
    {
        $wire = [];
        foreach ($data as $field => $value) {
            $wire[$this->specFkMap[$field] ?? $field] = $value;
        }

        return $wire;
    }

    protected function specListBody(array $query): array
    {
        $body = ['_method' => 'GET', '@pageNum' => 1, '@pageSize' => 20];
        if (isset($query['keywords'])) {
            $body['@keywords'] = $query['keywords'];
        }
        if (isset($query['sort'])) {
            $dir = $query['sort_dir'] ?? 'asc';
            $body['@sort'] = $query['sort'].' '.$dir;
        }
        foreach ($query['filter'] ?? [] as $field => $value) {
            $body['@filter'][] = [$this->specFkMap[$field] ?? $field, '=', $value];
        }

        return $body;
    }

    protected function specRealseeHttp(string $method, string $uri, array $body = [], ?User $user = null)
    {
        // Same guard-flush rationale as the compiler dialect: switching the
        // acting subject between calls requires forgetting cached guards.
        if (method_exists($this->app['auth'], 'forgetGuards')) {
            $this->app['auth']->forgetGuards();
        }
        if ($user !== null) {
            Sanctum::actingAs($user);
        }

        return $this->json($method, $uri, $body, ['Accept' => 'application/json']);
    }
}
