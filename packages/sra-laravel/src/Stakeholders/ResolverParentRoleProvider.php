<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Stakeholders;

use SoftwareCompiler\SraLaravel\Contracts\ParentRoleProvider;
use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * Exposes StakeholderResolver roles to L3-P PropagationGrantSource.
 */
final class ResolverParentRoleProvider implements ParentRoleProvider
{
    public function __construct(
        private readonly StakeholderResolver $resolver,
    ) {}

    public function hasRole(mixed $user, mixed $parent, string $roleCode): bool
    {
        return in_array($roleCode, $this->resolver->rolesOn($user, $parent), true);
    }

    public function explainRole(mixed $user, mixed $parent, string $roleCode): ?ExplainPath
    {
        if (! $this->hasRole($user, $parent, $roleCode)) {
            return null;
        }

        return new ExplainPath(
            path: ReasonCode::L2eUser,
            roleCode: $roleCode,
            description: 'dataRoles / resolver on parent',
        );
    }

    public function subjectsWithRole(mixed $parent, string $roleCode): array
    {
        return $this->resolver->subjects($parent, $roleCode, SubjectType::User);
    }
}
