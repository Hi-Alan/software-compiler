<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestProject
{
    public function __construct(
        public readonly string $id,
    ) {}
}
