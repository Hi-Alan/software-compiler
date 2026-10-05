<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Stakeholders;

use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * L2-E resolver backed by sra_stakeholders table.
 */
final class TableStakeholderResolver implements StakeholderResolver
{
    public function __construct(
        private readonly string $table = 'sra_stakeholders',
    ) {}

    public function subjects(mixed $resource, string $roleCode, ?SubjectType $subjectType = null): array
    {
        [$entityType, $entityId] = $this->entityKey($resource);

        $query = Stakeholder::query()
            ->from($this->table)
            ->where('entity_type', $entityType)
            ->where('entity_id', $entityId)
            ->where('role_code', $roleCode);

        if ($subjectType !== null) {
            $query->where('subject_type', $subjectType->value);
        }

        return $query->pluck('subject_id')->map(fn ($id) => (string) $id)->all();
    }

    public function rolesOn(mixed $user, mixed $resource): array
    {
        [$entityType, $entityId] = $this->entityKey($resource);
        $userId = $this->userId($user);

        return Stakeholder::query()
            ->from($this->table)
            ->where('entity_type', $entityType)
            ->where('entity_id', $entityId)
            ->where('subject_type', SubjectType::User->value)
            ->where('subject_id', $userId)
            ->pluck('role_code')
            ->unique()
            ->values()
            ->all();
    }

    public function orgRolesOn(mixed $resource): array
    {
        [$entityType, $entityId] = $this->entityKey($resource);

        return Stakeholder::query()
            ->from($this->table)
            ->where('entity_type', $entityType)
            ->where('entity_id', $entityId)
            ->where('subject_type', SubjectType::Org->value)
            ->pluck('role_code')
            ->unique()
            ->values()
            ->all();
    }

    public function slots(): array
    {
        return [];
    }

    /**
     * @return array{0: string, 1: string}
     */
    public function entityKey(mixed $resource): array
    {
        if (is_string($resource) && class_exists($resource)) {
            return [$resource, ''];
        }

        if (is_object($resource)) {
            $type = $resource::class;
            $id = property_exists($resource, 'id')
                ? (string) $resource->id
                : (method_exists($resource, 'getKey') ? (string) $resource->getKey() : '');

            return [$type, $id];
        }

        return [(string) $resource, ''];
    }

    private function userId(mixed $user): string
    {
        if (is_object($user)) {
            return SubjectAttribute::value($user, 'id') ?? '';
        }

        return (string) $user;
    }
}
