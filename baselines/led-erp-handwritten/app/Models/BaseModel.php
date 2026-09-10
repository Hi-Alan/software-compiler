<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

/**
 * Track A base model (realsee practice, M1-trimmed).
 *
 * M1 contract subset of realsee's 605-line BaseModel. Deferred to M2 (see
 * capability-matrix.md deferrals): SoftDeletes / media (InteractsWithMedia) /
 * translatable helpers / fill* object helpers. Only what the ported
 * ModelList + PolicyBase machinery depends on is kept here.
 *
 * HasFactory lives on BaseModel so every M1 entity model can use
 * `Model::factory()` (plan M1-4 acceptance: one Factory per entity).
 *
 * getTenantIdField(): realsee defaults to 'tenant_id' because every business
 * table carries the tenant column. M1's 8 shared entities are public data
 * (no tenant_id column, multi-tenant is A-only isolated), so the default is
 * '' and applyRoleScope() short-circuits to access-all. Models that opt into
 * tenant scoping in M1-4 A-only work override this method.
 */
class BaseModel extends Model
{
    use HasFactory;

    /**
     * Default table name: snake_case of the class basename unless $table is
     * explicitly set (realsee convention: entities set `protected $table =
     * 'm_partner'` themselves).
     */
    public function getTable()
    {
        return $this->table ?? \Illuminate\Support\Str::snake(class_basename($this));
    }

    /**
     * Tenant column of this model; '' means public data (no tenant scoping).
     * Subclasses that are tenant-scoped override and return their column.
     */
    public function getTenantIdField()
    {
        return '';
    }

    /**
     * Owner user-id columns of this model. Kept as a static contract mirror
     * of realsee; runtime checks read these from the Policy instance instead
     * (see PolicyBase::getOwnerUserIdField / getActorUserIdFields).
     *
     * @return array<int, string>
     */
    public static function getOwnerUserIdField()
    {
        return [];
    }

    /**
     * Actor (participant) user-id columns of this model; empty means public
     * data treatable as accessible by everyone.
     *
     * @return array<int, string>
     */
    public static function getActorUserIdFields()
    {
        return [];
    }

    /**
     * Tenant scope guard (kept for M1-4 A-only usage; no-op unless the model
     * declares a tenant field).
     */
    public function scopeTenant(Builder $query, $tenantId): Builder
    {
        $field = $this->getTenantIdField();
        if ($field) {
            return $query->where($field, $tenantId);
        }

        return $query;
    }
}
