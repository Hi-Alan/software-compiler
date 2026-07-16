<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * Resolves L2-E stakeholder subjects for a resource (dataRoles slots or tables).
 */
interface StakeholderResolver
{
    /**
     * @return string[] subject ids holding the given role on the resource
     */
    public function subjects(mixed $resource, string $roleCode, ?SubjectType $subjectType = null): array;

    /**
     * @return string[] role codes the user holds on the resource (user edges only)
     */
    public function rolesOn(mixed $user, mixed $resource): array;

    /**
     * Org-edge role codes present on the resource (Phase 2; user expansion in Phase 4).
     *
     * @return string[]
     */
    public function orgRolesOn(mixed $resource): array;

    /**
     * Slot definitions for scope compilation (field / type). Empty for table resolvers.
     *
     * @return array<string, array{field: string, type: string}>
     */
    public function slots(): array;
}
