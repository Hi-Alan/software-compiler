<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Parent;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use InvalidArgumentException;

/**
 * L3-C: child entities have no independent auth surface; reduce to parent.
 *
 * @phpstan-type ChildConfig array{
 *   parent: class-string,
 *   resolve?: Closure(mixed): mixed,
 *   parent_id_field?: string,
 *   parent_table?: string,
 *   parent_key?: string
 * }
 */
final class ControlledByParent
{
    /**
     * @param  array<class-string, ChildConfig>  $map
     */
    public function __construct(
        private readonly array $map,
    ) {}

    public function isControlled(mixed $resource): bool
    {
        return $this->configFor($resource) !== null;
    }

    public function parentOf(mixed $resource): mixed
    {
        $config = $this->configFor($resource);

        if ($config === null) {
            throw new InvalidArgumentException('Resource is not controlled by parent.');
        }

        if (isset($config['resolve'])) {
            return ($config['resolve'])($resource);
        }

        $field = $config['parent_id_field'] ?? 'parent_id';
        $parentId = is_object($resource) ? ($resource->{$field} ?? null) : null;
        $parentClass = $config['parent'];

        if ($parentId === null || ! class_exists($parentClass)) {
            return null;
        }

        if (method_exists($parentClass, 'query')) {
            return $parentClass::query()->find($parentId);
        }

        return null;
    }

    public function parentLabel(mixed $parent): string
    {
        if (! is_object($parent)) {
            return (string) $parent;
        }

        $short = class_basename($parent::class);
        $id = property_exists($parent, 'id')
            ? (string) $parent->id
            : (method_exists($parent, 'getKey') ? (string) $parent->getKey() : '');

        return $short.'/'.$id;
    }

    /**
     * SQL semi-join: child.whereIn(parent_id, scoped parent keys).
     *
     * @param  Closure(Builder): Builder  $applyParentScope
     */
    public function applyScopeVisible(Builder $childQuery, Closure $applyParentScope): Builder
    {
        $modelClass = $childQuery->getModel()::class;
        $config = $this->map[$modelClass] ?? null;

        if ($config === null) {
            throw new InvalidArgumentException("[{$modelClass}] is not registered as controlled-by-parent.");
        }

        $parentIdField = $config['parent_id_field'] ?? 'parent_id';
        $parentClass = $config['parent'];
        $parentKey = $config['parent_key'] ?? 'id';

        $parentQuery = $parentClass::query();
        $applyParentScope($parentQuery);

        $childQuery->whereIn($parentIdField, $parentQuery->select($parentKey));

        return $childQuery;
    }

    /**
     * @return ChildConfig|null
     */
    public function configFor(mixed $resource): ?array
    {
        if (is_string($resource)) {
            return $this->map[$resource] ?? null;
        }

        if (is_object($resource)) {
            return $this->map[$resource::class] ?? null;
        }

        return null;
    }
}
