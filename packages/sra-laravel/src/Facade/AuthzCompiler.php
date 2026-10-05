<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Facade;

use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\PropagationGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\ResourceTypedGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\RoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\StakeholderGrantSource;
use SoftwareCompiler\SraLaravel\Matrix\BouncerRoleAbilityMatrix;
use SoftwareCompiler\SraLaravel\Matrix\GovernedRoleAbilityMatrix;
use SoftwareCompiler\SraLaravel\Matrix\StaticRoleAbilityMatrix;
use SoftwareCompiler\SraLaravel\Parent\ControlledByParent;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\CompositeStakeholderResolver;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\Stakeholders\ResolverParentRoleProvider;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\StateConstraints\ResourceTypedStateConstraint;
use SoftwareCompiler\SraLaravel\WriteScope\AttributeWriteScopeBinding;

/**
 * Compiles per-model declarative authz definitions into one SraAuthorizer.
 *
 * @phpstan-type DataRoleDef array{
 *   field: string,
 *   type?: string,
 *   abilities?: list<string>,
 *   admin?: 'off'|'overlay',
 *   floor?: list<string>,
 *   recommend?: list<string>,
 *   ceiling?: list<string>
 * }
 * @phpstan-type OrgScopeDef array{abilities: list<string>, department_column?: string, l1_role?: string}
 * @phpstan-type PropagateRule array{from: class-string, role: string, ability: string, parent_id: string}
 * @phpstan-type ControlledByParentDef array{parent: class-string, parent_id?: string}
 * @phpstan-type WriteScopeDef array{attribute: string, allowed?: string}
 * @phpstan-type ModelDef array{
 *   abilities: list<string>,
 *   listable?: list<string>,
 *   subject_listable?: list<string>,
 *   state?: array<string, array<string, mixed>>,
 *   state_fns?: array<string, string>,
 *   data_roles?: array<string, DataRoleDef>,
 *   org_scope?: OrgScopeDef,
 *   roles?: array<string, list<string>|array{abilities: list<string>, unbounded?: bool}>,
 *   stakeholders?: true|array<string, list<string>>,
 *   propagate?: list<PropagateRule>,
 *   controlled_by_parent?: ControlledByParentDef,
 *   write_scope?: array<string, WriteScopeDef>
 * }
 */
final class AuthzCompiler
{
    private const ALLOWED_KEYS = [
        'abilities',
        'listable',
        'subject_listable',
        'state',
        'state_fns',
        'data_roles',
        'org_scope',
        'roles',
        'stakeholders',
        'propagate',
        'controlled_by_parent',
        'write_scope',
    ];

    public function __construct(
        private readonly AuthzHooks $hooks = new AuthzHooks,
    ) {}

    /**
     * @param  array<class-string, ModelDef>  $definitions
     */
    public function compile(array $definitions): SraAuthorizer
    {
        if ($definitions === []) {
            throw new InvalidAuthzDefinitionException('Authz definitions must not be empty.');
        }

        $abilities = [];
        $listable = [];
        $subjectListable = [];
        $stateConstraints = [];
        $grantSources = [];
        $writeScopeBindings = [];
        $controlledMap = [];
        $propagationRules = [];
        $dataRoleResolvers = [];
        $hasStakeholders = false;
        $stakeholderMatrices = [];

        foreach ($definitions as $model => $def) {
            if (! is_string($model) || ! class_exists($model)) {
                throw new InvalidAuthzDefinitionException("Model key must be an existing class-string, got [{$model}].");
            }

            if (! is_array($def)) {
                throw new InvalidAuthzDefinitionException("Definition for [{$model}] must be an array.");
            }

            $this->validateKeys($model, $def);

            if (! isset($def['abilities']) || ! is_array($def['abilities']) || $def['abilities'] === []) {
                throw new InvalidAuthzDefinitionException("Definition for [{$model}] requires non-empty abilities.");
            }

            $abilities = array_merge($abilities, $def['abilities']);
            $listable = array_merge($listable, $def['listable'] ?? []);
            $subjectListable = array_merge($subjectListable, $def['subject_listable'] ?? []);

            if (! empty($def['state']) || ! empty($def['state_fns'])) {
                $stateConstraints[] = $this->compileState($model, $def);
            }

            if (! empty($def['data_roles'])) {
                [$resolver, $source] = $this->compileDataRoles($model, $def['data_roles']);
                $dataRoleResolvers[$model] = $resolver;
                $grantSources[] = $source;
            }

            if (! empty($def['org_scope'])) {
                $grantSources[] = $this->compileOrgScope($model, $def['org_scope']);
            }

            if (! empty($def['roles'])) {
                $grantSources[] = $this->compileRoles($model, $def['roles']);
            }

            if (! empty($def['stakeholders'])) {
                $hasStakeholders = true;
                $stakeholderMatrices[$model] = $this->normalizeStakeholderMatrix($def['stakeholders']);
            }

            if (! empty($def['propagate'])) {
                foreach ($def['propagate'] as $i => $rule) {
                    $propagationRules[] = $this->normalizePropagateRule($model, $rule, $i);
                }
            }

            if (! empty($def['controlled_by_parent'])) {
                $controlledMap[$model] = $this->compileControlledByParent($model, $def['controlled_by_parent']);
            }

            if (! empty($def['write_scope'])) {
                foreach ($def['write_scope'] as $ability => $wsb) {
                    $writeScopeBindings[] = $this->compileWriteScope($model, (string) $ability, $wsb);
                }
            }
        }

        if ($hasStakeholders) {
            $grantSources[] = $this->compileStakeholders($stakeholderMatrices);
        }

        if ($propagationRules !== []) {
            $grantSources[] = $this->compilePropagation($propagationRules, $dataRoleResolvers, $hasStakeholders);
        }

        $hooks = $this->hooks;

        return new SraAuthorizer(
            stateConstraints: $stateConstraints,
            grantSources: $grantSources,
            writeScopeBindings: $writeScopeBindings,
            registeredAbilities: array_values(array_unique($abilities)),
            subjectListableAbilities: array_values(array_unique($subjectListable)),
            listableAbilities: array_values(array_unique($listable)),
            controlledByParent: $controlledMap === [] ? null : new ControlledByParent($controlledMap),
            // The field axis reads roles from the same hook as the L1 role
            // grant, so record authorization and field authorization cannot
            // disagree about who the subject is.
            userRoles: fn (mixed $user, mixed $resource = null) => $hooks->userRoles($user, $resource),
        );
    }

    /**
     * @param  array<string, mixed>  $def
     */
    private function validateKeys(string $model, array $def): void
    {
        foreach (array_keys($def) as $key) {
            if (! in_array($key, self::ALLOWED_KEYS, true)) {
                throw new InvalidAuthzDefinitionException(
                    "Unknown key [{$key}] in definition for [{$model}]. Allowed: ".implode(', ', self::ALLOWED_KEYS)
                );
            }
        }
    }

    /**
     * @param  ModelDef  $def
     */
    private function compileState(string $model, array $def): ResourceTypedStateConstraint
    {
        $callables = [];
        foreach ($def['state_fns'] ?? [] as $ability => $name) {
            $fn = $this->hooks->callable((string) $name);
            if ($fn === null) {
                throw new InvalidAuthzDefinitionException(
                    "state_fns [{$ability}] references unknown callable [{$name}] for [{$model}]."
                );
            }
            $callables[(string) $ability] = $fn;
        }

        return new ResourceTypedStateConstraint(
            inner: new FieldStateConstraint(
                rules: $def['state'] ?? [],
                callables: $callables,
            ),
            resourceTypes: [$model],
        );
    }

    /**
     * @param  array<string, DataRoleDef>  $dataRoles
     * @return array{0: DataRoleStakeholderResolver, 1: ResourceTypedGrantSource}
     */
    private function compileDataRoles(string $model, array $dataRoles): array
    {
        $slots = [];
        $governance = [];
        $staticByRole = [];
        $usesOverlay = false;

        foreach ($dataRoles as $role => $cfg) {
            if (! isset($cfg['field']) || ! is_string($cfg['field'])) {
                throw new InvalidAuthzDefinitionException(
                    "data_roles.{$role} on [{$model}] requires field."
                );
            }

            $admin = $cfg['admin'] ?? 'off';
            if (! in_array($admin, ['off', 'overlay'], true)) {
                throw new InvalidAuthzDefinitionException(
                    "data_roles.{$role} on [{$model}] admin must be off|overlay."
                );
            }

            $slots[$role] = [
                'field' => $cfg['field'],
                'type' => $cfg['type'] ?? 'scalar',
            ];

            if ($admin === 'off') {
                $abilities = $cfg['abilities'] ?? $cfg['floor'] ?? null;
                if (! is_array($abilities) || $abilities === []) {
                    throw new InvalidAuthzDefinitionException(
                        "data_roles.{$role} on [{$model}] with admin=off requires abilities (or floor)."
                    );
                }
                $list = array_map('strval', $abilities);
                $staticByRole[$role] = array_fill_keys($list, true);
                $governance[$role] = [
                    'admin' => 'off',
                    'floor' => $list,
                    'recommend' => $list,
                    'ceiling' => isset($cfg['ceiling']) && is_array($cfg['ceiling'])
                        ? array_map('strval', $cfg['ceiling'])
                        : null,
                ];
                continue;
            }

            $usesOverlay = true;
            $floor = $cfg['floor'] ?? $cfg['abilities'] ?? null;
            if (! is_array($floor) || $floor === []) {
                throw new InvalidAuthzDefinitionException(
                    "data_roles.{$role} on [{$model}] with admin=overlay requires floor (or abilities)."
                );
            }
            $floorList = array_map('strval', $floor);
            $recommend = isset($cfg['recommend']) && is_array($cfg['recommend'])
                ? array_map('strval', $cfg['recommend'])
                : $floorList;
            $ceiling = isset($cfg['ceiling']) && is_array($cfg['ceiling'])
                ? array_map('strval', $cfg['ceiling'])
                : null;

            $governance[$role] = [
                'admin' => 'overlay',
                'floor' => $floorList,
                'recommend' => $recommend,
                'ceiling' => $ceiling,
            ];
        }

        if ($usesOverlay && ! $this->hooks->hasBouncerRoleAbilities()) {
            throw new InvalidAuthzDefinitionException(
                "data_roles with admin=overlay on [{$model}] require AuthzHooks::bouncerRoleAbilities."
            );
        }

        $resolver = new DataRoleStakeholderResolver($slots);

        if (! $usesOverlay) {
            $matrix = new StaticRoleAbilityMatrix($staticByRole);
            $viaBouncer = false;
        } else {
            $hooks = $this->hooks;
            $adminMatrix = new BouncerRoleAbilityMatrix(
                bouncerRoleAbilities: fn (string $roleName) => $hooks->bouncerRoleAbilities($roleName),
                roleName: fn (string $modelClass, string $roleCode) => $hooks->dataRoleBouncerName($modelClass, $roleCode),
            );
            $matrix = new GovernedRoleAbilityMatrix($model, $governance, $adminMatrix);
            $viaBouncer = true;
        }

        $source = new ResourceTypedGrantSource(
            inner: new DataRoleGrantSource($resolver, $matrix, $model, $viaBouncer),
            resourceTypes: [$model],
        );

        return [$resolver, $source];
    }

    /**
     * @param  OrgScopeDef  $cfg
     */
    private function compileOrgScope(string $model, array $cfg): ResourceTypedGrantSource
    {
        if (! isset($cfg['abilities']) || ! is_array($cfg['abilities']) || $cfg['abilities'] === []) {
            throw new InvalidAuthzDefinitionException("org_scope on [{$model}] requires non-empty abilities.");
        }

        $hooks = $this->hooks;

        return new ResourceTypedGrantSource(
            inner: new OrgScopeGrantSource(
                abilities: array_fill_keys(array_map('strval', $cfg['abilities']), true),
                departmentColumn: $cfg['department_column'] ?? 'department_id',
                managedOrgs: fn (mixed $user) => $hooks->managedOrgs($user),
                l1Role: $cfg['l1_role'] ?? 'org_scope',
            ),
            resourceTypes: [$model],
        );
    }

    /**
     * @param  array<string, list<string>|array{abilities: list<string>, unbounded?: bool}>  $roles
     */
    private function compileRoles(string $model, array $roles): ResourceTypedGrantSource
    {
        $matrix = [];
        $bounded = true;

        foreach ($roles as $role => $cfg) {
            if (is_array($cfg) && array_is_list($cfg)) {
                $matrix[$role] = array_fill_keys(array_map('strval', $cfg), true);
                continue;
            }

            if (! is_array($cfg) || ! isset($cfg['abilities']) || ! is_array($cfg['abilities'])) {
                throw new InvalidAuthzDefinitionException(
                    "roles.{$role} on [{$model}] must be ability list or {abilities, unbounded?}."
                );
            }

            $matrix[$role] = array_fill_keys(array_map('strval', $cfg['abilities']), true);
            if (($cfg['unbounded'] ?? false) === true) {
                $bounded = false;
            }
        }

        $hooks = $this->hooks;

        return new ResourceTypedGrantSource(
            inner: new RoleGrantSource(
                roleAbilities: $matrix,
                userRoles: fn (mixed $user, mixed $resource) => $hooks->userRoles($user, $resource),
                boundedForTypeLevelSubjects: $bounded,
            ),
            resourceTypes: [$model],
        );
    }

    /**
     * @param  true|array<string, list<string>>  $stakeholders
     * @return array<string, array<string, bool>>
     */
    private function normalizeStakeholderMatrix(true|array $stakeholders): array
    {
        if ($stakeholders === true) {
            throw new InvalidAuthzDefinitionException(
                'stakeholders: true is not enough; provide role => abilities map.'
            );
        }

        $matrix = [];
        foreach ($stakeholders as $role => $abilities) {
            if (! is_array($abilities)) {
                throw new InvalidAuthzDefinitionException("stakeholders.{$role} must be an ability list.");
            }
            $matrix[$role] = array_fill_keys(array_map('strval', $abilities), true);
        }

        return $matrix;
    }

    /**
     * @param  array<class-string, array<string, array<string, bool>>>  $matrices
     */
    private function compileStakeholders(array $matrices): StakeholderGrantSource
    {
        $merged = [];
        $dictionary = [];

        foreach ($matrices as $matrix) {
            foreach ($matrix as $role => $abilities) {
                $merged[$role] = array_merge($merged[$role] ?? [], $abilities);
                $dictionary[] = $role;
            }
        }

        return new StakeholderGrantSource(
            resolver: new TableStakeholderResolver,
            roleAbilities: $merged,
            roleDictionary: array_values(array_unique($dictionary)),
        );
    }

    /**
     * @param  array<string, mixed>  $rule
     * @return array{from_entity: class-string, from_role: string, to_entity: class-string, ability: string, parent_id_field: string}
     */
    private function normalizePropagateRule(string $toModel, array $rule, int $index): array
    {
        foreach (['from', 'role', 'ability', 'parent_id'] as $key) {
            if (! isset($rule[$key]) || ! is_string($rule[$key]) || $rule[$key] === '') {
                throw new InvalidAuthzDefinitionException(
                    "propagate[{$index}] on [{$toModel}] requires string {$key}."
                );
            }
        }

        if (! class_exists($rule['from'])) {
            throw new InvalidAuthzDefinitionException(
                "propagate[{$index}] on [{$toModel}] from class [{$rule['from']}] does not exist."
            );
        }

        return [
            'from_entity' => $rule['from'],
            'from_role' => $rule['role'],
            'to_entity' => $toModel,
            'ability' => $rule['ability'],
            'parent_id_field' => $rule['parent_id'],
        ];
    }

    /**
     * @param  list<array{from_entity: class-string, from_role: string, to_entity: class-string, ability: string, parent_id_field: string}>  $rules
     * @param  array<class-string, DataRoleStakeholderResolver>  $dataRoleResolvers
     */
    private function compilePropagation(
        array $rules,
        array $dataRoleResolvers,
        bool $hasStakeholders,
    ): PropagationGrantSource {
        $providers = [];
        if ($dataRoleResolvers !== []) {
            $providers[] = new ResolverParentRoleProvider(
                new CompositeStakeholderResolver($dataRoleResolvers)
            );
        }

        $resolver = $hasStakeholders
            ? new TableStakeholderResolver
            : ($dataRoleResolvers === []
                ? new TableStakeholderResolver
                : new CompositeStakeholderResolver($dataRoleResolvers));

        $hooks = $this->hooks;

        return new PropagationGrantSource(
            rules: $rules,
            resolver: $resolver,
            parentRoleProviders: $providers,
            resolveParent: fn (string $entityClass, string $id) => $hooks->resolveParent($entityClass, $id),
        );
    }

    /**
     * @param  ControlledByParentDef  $cfg
     * @return array{parent: class-string, parent_id_field: string, resolve: \Closure}
     */
    private function compileControlledByParent(string $model, array $cfg): array
    {
        if (! isset($cfg['parent']) || ! is_string($cfg['parent']) || ! class_exists($cfg['parent'])) {
            throw new InvalidAuthzDefinitionException(
                "controlled_by_parent on [{$model}] requires existing parent class-string."
            );
        }

        $parentClass = $cfg['parent'];
        $field = $cfg['parent_id'] ?? 'parent_id';
        $hooks = $this->hooks;

        return [
            'parent' => $parentClass,
            'parent_id_field' => $field,
            'resolve' => function (mixed $resource) use ($parentClass, $field, $hooks): mixed {
                if (! is_object($resource)) {
                    return null;
                }

                $id = $resource->{$field} ?? null;
                if ($id === null || $id === '') {
                    return null;
                }

                return $hooks->resolveParent($parentClass, (string) $id);
            },
        ];
    }

    /**
     * @param  WriteScopeDef  $cfg
     */
    private function compileWriteScope(string $model, string $ability, array $cfg): AttributeWriteScopeBinding
    {
        if (! isset($cfg['attribute']) || ! is_string($cfg['attribute']) || $cfg['attribute'] === '') {
            throw new InvalidAuthzDefinitionException(
                "write_scope.{$ability} on [{$model}] requires attribute."
            );
        }

        $allowed = $cfg['allowed'] ?? 'managed_orgs';
        $hooks = $this->hooks;

        $allowedValues = match ($allowed) {
            'managed_orgs' => fn (mixed $user) => $hooks->managedOrgs($user),
            default => throw new InvalidAuthzDefinitionException(
                "write_scope.{$ability} on [{$model}] unknown allowed [{$allowed}]; use managed_orgs."
            ),
        };

        return new AttributeWriteScopeBinding(
            abilities: [$ability],
            resourceTypes: [$model],
            attribute: $cfg['attribute'],
            allowedValues: $allowedValues,
        );
    }
}
