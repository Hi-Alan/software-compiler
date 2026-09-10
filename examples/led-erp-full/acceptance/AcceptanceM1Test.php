<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\Acceptance\AcceptanceRunner;
use Tests\TestCase;

/**
 * LED-ERP-FULL M1 shared acceptance spec (Track B).
 * Injected into generated backend tests/Feature/, alongside the runner and the
 * framework-agnostic spec in tests/Acceptance/.
 */
class AcceptanceM1Test extends TestCase
{
    use RefreshDatabase;
    use AcceptanceRunner;

    public function test_m1_spec(): void
    {
        $this->specLoad(__DIR__.'/../Acceptance/led-erp-m1.yaml');
        $this->specRunAll();
    }
}
