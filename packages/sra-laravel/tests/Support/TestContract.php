<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestContract
{
    public function __construct(
        public readonly string $id,
        public readonly string $department_id = 'OrgEast',
        public readonly string $project_id = 'proj_A',
    ) {}
}
