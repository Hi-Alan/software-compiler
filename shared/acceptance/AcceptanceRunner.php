<?php

namespace Tests\Acceptance;

/**
 * Acceptance runner — TRACK B composition (compiler output, laravel-cap).
 *
 * Engine (RunnerEngine, protocol-free) + Compiler dialect (CompilerDialect).
 * Executes the framework-agnostic spec (shared/acceptance/led-erp-m1.yaml)
 * against the compiled REST protocol. The runner performs NO business logic:
 * it only maps spec vocabulary to HTTP and extracts fields.
 *
 * @mixin \Illuminate\Foundation\Testing\TestCase
 */
trait AcceptanceRunner
{
    use RunnerEngine;
    use CompilerDialect;
}
