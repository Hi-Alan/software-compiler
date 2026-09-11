<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\Acceptance\AcceptanceRunner;
use Tests\TestCase;

class AcceptanceOtcTest extends TestCase
{
    use RefreshDatabase;
    use AcceptanceRunner;

    public function test_otc_spec_track_b(): void
    {
        $this->specLoad(__DIR__.'/../Acceptance/led-erp-otc.yaml');
        $this->specRunAll();
    }
}
