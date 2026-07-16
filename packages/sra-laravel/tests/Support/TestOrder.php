<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestOrder
{
    public function __construct(
        public readonly string $id,
        public readonly string $status,
        public readonly string $owner_id,
    ) {}
}
