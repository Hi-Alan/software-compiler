<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

/**
 * Resolves L2-E stakeholder subjects for a resource (dataRoles slots or tables).
 */
interface StakeholderResolver
{
    /**
     * @return string[] subject ids holding the given role on the resource
     */
    public function subjects(mixed $resource, string $roleCode): array;

    /**
     * @return string[] role codes the user holds on the resource
     */
    public function rolesOn(mixed $user, mixed $resource): array;

    /**
     * Slot definitions for scope compilation (field / type).
     *
     * @return array<string, array{field: string, type: string}>
     */
    public function slots(): array;
}
