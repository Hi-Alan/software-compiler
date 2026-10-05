<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Stakeholders;

use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * dataRoles-style fixed slots: scalar FK or array/JSON field on the resource.
 *
 * @example
 * [
 *   'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
 *   'owner'     => ['field' => 'owner_id', 'type' => 'scalar'],
 * ]
 */
final class DataRoleStakeholderResolver implements StakeholderResolver
{
    /**
     * @param  array<string, array{field: string, type?: string}>  $slots
     */
    public function __construct(
        private readonly array $slots,
    ) {}

    public function subjects(mixed $resource, string $roleCode, ?SubjectType $subjectType = null): array
    {
        if ($subjectType === SubjectType::Org) {
            return [];
        }

        $slot = $this->slots[$roleCode] ?? null;

        if ($slot === null) {
            return [];
        }

        $value = $this->readField($resource, $slot['field']);
        $type = $slot['type'] ?? 'scalar';

        return match ($type) {
            'array', 'json' => $this->normalizeArray($value),
            default => $value === null || $value === '' ? [] : [(string) $value],
        };
    }

    public function rolesOn(mixed $user, mixed $resource): array
    {
        $userId = $this->userId($user);
        $roles = [];

        foreach (array_keys($this->slots) as $roleCode) {
            if (in_array($userId, $this->subjects($resource, $roleCode, SubjectType::User), true)) {
                $roles[] = $roleCode;
            }
        }

        return $roles;
    }

    public function orgRolesOn(mixed $resource): array
    {
        return [];
    }

    public function slots(): array
    {
        $normalized = [];

        foreach ($this->slots as $role => $slot) {
            $normalized[$role] = [
                'field' => $slot['field'],
                'type' => $slot['type'] ?? 'scalar',
            ];
        }

        return $normalized;
    }

    /**
     * @return string[]
     */
    private function normalizeArray(mixed $value): array
    {
        if ($value === null) {
            return [];
        }

        if (is_string($value)) {
            $decoded = json_decode($value, true);
            $value = is_array($decoded) ? $decoded : array_filter(array_map('trim', explode(',', $value)));
        }

        if (! is_array($value)) {
            return [(string) $value];
        }

        return array_values(array_map('strval', $value));
    }

    private function readField(mixed $resource, string $field): mixed
    {
        if (is_array($resource)) {
            return $resource[$field] ?? null;
        }

        if (is_object($resource)) {
            return $resource->{$field} ?? null;
        }

        return null;
    }

    private function userId(mixed $user): string
    {
        if (is_string($user) || is_int($user)) {
            return (string) $user;
        }

        if (is_object($user)) {
            return SubjectAttribute::value($user, 'id') ?? '';
        }

        return (string) $user;
    }
}
