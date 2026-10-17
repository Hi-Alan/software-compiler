<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests\Support;

/**
 * Test subject. A plain object (not an array) because sra-laravel's
 * SubjectAttribute reads attributes off objects only.
 */
final class ProbeUser
{
    public function __construct(
        public string $id = 'u_probe',
        public array $roles = ['analyst'],
        public array $managed_customers = [],
    ) {}
}
