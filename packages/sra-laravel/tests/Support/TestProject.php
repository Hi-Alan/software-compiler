<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestProject
{
    /**
     * @param  string[]  $assistant_ids
     */
    public function __construct(
        public readonly string $id,
        public readonly array $assistant_ids = [],
        public readonly ?string $doc_admin_id = null,
        public readonly ?string $type = null,
        public readonly ?string $department_id = null,
    ) {}
}
