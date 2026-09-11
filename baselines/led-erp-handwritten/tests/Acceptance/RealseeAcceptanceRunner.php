<?php

namespace Tests\Acceptance;

use Database\Seeders\AcceptanceTenantSeeder;

/**
 * Acceptance runner — TRACK A composition (handwritten baseline, realsee
 * POST + `@`-body protocol).
 *
 * Engine (RunnerEngine, protocol-free) + Realsee dialect (RealseeDialect).
 * Executes the same framework-agnostic spec (led-erp-m1.yaml) as Track B;
 * only the transport differs. Per P1 (self-consistency first), no cross-track
 * HTTP shape is asserted — the spec owns business state only.
 *
 * @mixin \Illuminate\Foundation\Testing\TestCase
 */
trait RealseeAcceptanceRunner
{
    use RunnerEngine {
        specResolveRefs as protected specResolveRefsEngine;
        specRefValue as protected specRefValueEngine;
    }
    use RealseeDialect;

    protected function specResolveRefs(array $data): array
    {
        foreach ($data as $k => $v) {
            if ($v === '$tenant_a') {
                $data[$k] = AcceptanceTenantSeeder::tenantAId();
            } elseif ($v === '$tenant_b') {
                $data[$k] = AcceptanceTenantSeeder::tenantBId();
            }
        }

        return $this->specResolveRefsEngine($data);
    }

    protected function specRefValue(string $ref): int
    {
        $name = substr($ref, 1);
        if ($name === 'tenant_a') {
            return AcceptanceTenantSeeder::tenantAId();
        }
        if ($name === 'tenant_b') {
            return AcceptanceTenantSeeder::tenantBId();
        }

        return $this->specRefValueEngine($ref);
    }
}
