<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestUser
{
    /**
     * @param  string[]  $roles
     */
    public function __construct(
        public readonly string $id,
        public readonly array $roles = [],
    ) {}
}
