<?php

namespace App\Models;

use Silber\Bouncer\Database\Role as BaseRole;

/**
 * Track A role model (realsee practice, M1-trimmed).
 *
 * Provides the management-scope role constants referenced by PolicyBase and
 * ModelList (Role::AccessTentant / Role::AccessAll ...). M1 only seeds the
 * business roles `sales` / `manager` (see RolesAndAbilitiesSeeder); the
 * access-* constants below are vocabulary placeholders kept so the ported
 * policy/list machinery stays source-compatible with realsee. They become
 * meaningful in M1-4 A-only work (Tenant / applyRoleScope data scope).
 *
 * Translatable / Searchable / media traits from realsee's original are not
 * ported in M1 (deferred to M2, see capability-matrix.md deferrals).
 */
class Role extends BaseRole
{
    // 用户类型角色（realsee vocabulary，M1 不启用）
    const SUPER_ADMIN = 'admin';
    const TenantAdmin = 'tenant-admin';
    const User = 'regular';
    const BlockUser = 'block-user';
    const Guest = 'guest';

    // 数据范围角色：本人参与
    const AccessInvolved = 'access-involved';

    // 数据范围角色：本人及下属
    const AccessSubordinates = 'access-subordinates';

    // 数据范围角色：本部门
    const AccessDepartment = 'access-department';

    // 数据范围角色：租户
    const AccessTentant = 'access-tentant';

    // 数据范围角色：全部
    const AccessAll = 'access-across-tenant';

    /**
     * This matters to Bouncer: keep the morph class stable so role->ability
     * lookups resolve against the same entity type regardless of role model.
     */
    public function getMorphClass()
    {
        return 'roles';
    }
}
