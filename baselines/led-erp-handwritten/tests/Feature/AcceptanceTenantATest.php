<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\Acceptance\RealseeAcceptanceRunner;
use Tests\TestCase;

class AcceptanceTenantATest extends TestCase
{
    use RefreshDatabase;
    use RealseeAcceptanceRunner;

    public function test_tenant_spec_track_a(): void
    {
        $this->specLoad(__DIR__.'/../Acceptance/led-erp-tenant.yaml');
        $this->specRunAll();
    }
}
