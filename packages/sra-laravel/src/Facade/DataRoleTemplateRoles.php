<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Facade;

/**
 * Lists Bouncer template role names that overlay data_roles expect admins to configure.
 */
final class DataRoleTemplateRoles
{
    /**
     * @param  array<class-string, array<string, mixed>>  $definitions  AuthzCompiler model defs
     * @param  (callable(string, string): string)|null  $roleName
     * @return list<string>
     */
    public static function names(array $definitions, ?callable $roleName = null): array
    {
        $names = [];

        foreach ($definitions as $model => $def) {
            if (! is_array($def) || empty($def['data_roles']) || ! is_array($def['data_roles'])) {
                continue;
            }

            foreach ($def['data_roles'] as $role => $cfg) {
                if (! is_array($cfg)) {
                    continue;
                }

                $admin = $cfg['admin'] ?? 'off';
                if ($admin !== 'overlay') {
                    continue;
                }

                $names[] = $roleName !== null
                    ? $roleName((string) $model, (string) $role)
                    : class_basename((string) $model).'--'.$role;
            }
        }

        return array_values(array_unique($names));
    }
}
