<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestUser
{
    /**
     * @param  string[]  $roles
     * @param  string[]  $managed_orgs
     * @param  string[]  $org_ids
     */
    public function __construct(
        public readonly string $id,
        public readonly array $roles = [],
        public readonly array $managed_orgs = [],
        public readonly array $org_ids = [],
    ) {}
}
