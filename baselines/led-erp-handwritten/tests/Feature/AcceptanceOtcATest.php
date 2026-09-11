<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\Acceptance\RealseeAcceptanceRunner;
use Tests\TestCase;

class AcceptanceOtcATest extends TestCase
{
    use RefreshDatabase;
    use RealseeAcceptanceRunner;

    public function test_otc_spec_track_a(): void
    {
        $this->specLoad(__DIR__.'/../Acceptance/led-erp-otc.yaml');
        $this->specRunAll();
    }
}
