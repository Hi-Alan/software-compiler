<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\Acceptance\RealseeAcceptanceRunner;
use Tests\TestCase;

/**
 * LED-ERP-FULL M1 shared acceptance spec (Track A).
 *
 * Runs the SAME framework-agnostic spec as Track B (led-erp-m1.yaml) through
 * the Realsee transport dialect (POST + `@`-body, Sanctum acting-as + Bouncer
 * roles). Per P1/P3 the spec owns business state; HTTP shape is Track A's own
 * realsee protocol and is intentionally not compared with Track B here —
 * comparison happens at the acceptance.{a,b}.json report level.
 */
class AcceptanceM1ATest extends TestCase
{
    use RefreshDatabase;
    use RealseeAcceptanceRunner;

    public function test_m1_spec_track_a(): void
    {
        $this->specLoad(__DIR__.'/../Acceptance/led-erp-m1.yaml');
        $this->specRunAll();
    }
}
