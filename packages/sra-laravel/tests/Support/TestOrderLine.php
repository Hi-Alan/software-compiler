<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Support;

final class TestOrderLine
{
    public function __construct(
        public readonly string $id,
        public readonly string $order_id,
        public readonly ?TestOrder $order = null,
    ) {}
}
