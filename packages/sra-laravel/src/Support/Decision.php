<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Support;

final class Decision
{
    /**
     * @param  ExplainPath[]  $paths
     */
    public function __construct(
        public readonly bool $allowed,
        public readonly array $paths = [],
        public readonly ?ReasonCode $denyReason = null,
    ) {}

    public function toArray(): array
    {
        return [
            'allowed' => $this->allowed,
            'paths' => array_map(fn (ExplainPath $p) => $p->toArray(), $this->paths),
            'deny_reason' => $this->denyReason?->value,
        ];
    }
}
