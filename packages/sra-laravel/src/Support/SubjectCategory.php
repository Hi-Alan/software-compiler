<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Support;

final class SubjectCategory
{
    public function __construct(
        public readonly ReasonCode $path,
        public readonly ?string $roleCode = null,
        public readonly ?string $ruleId = null,
        public readonly ?string $l1Role = null,
        public readonly ?string $orgRel = null,
        public readonly ?string $description = null,
    ) {}

    public function toArray(): array
    {
        return array_filter([
            'path' => $this->path->value,
            'role_code' => $this->roleCode,
            'rule_id' => $this->ruleId,
            'l1_role' => $this->l1Role,
            'org_rel' => $this->orgRel,
            'description' => $this->description,
        ], fn ($v) => $v !== null);
    }
}
