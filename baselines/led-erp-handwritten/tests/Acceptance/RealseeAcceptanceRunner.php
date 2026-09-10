<?php

namespace Tests\Acceptance;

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
    use RunnerEngine;
    use RealseeDialect;
}
