<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * Track A Tenant (A-only extension — NOT in BIR, counts as model-external
 * extension numerator for the M1-9 migration-cost comparison).
 *
 * M1 subset of realsee's Tenant: id/name/code/descr/is_valid. Real
 * multi-tenant data scoping of the 8 shared entities stays out of scope
 * (capability matrix marks multi-tenant A-only isolated); Tenant here backs
 * the TenantCredit ledger demo and future M2 work.
 */
class Tenant extends Model
{
    protected $table = 'm_tenant';

    protected $fillable = [
        'name',
        'code',
        'descr',
        'is_valid',
    ];

    protected function casts(): array
    {
        return [
            'is_valid' => 'boolean',
        ];
    }

    /** Tenant 根表不参与数据范围过滤（自身即租户）。 */
    public function getTenantIdField()
    {
        return '';
    }

    /** 本租户授出的额度 */
    public function creditsGiven(): HasMany
    {
        return $this->hasMany(TenantCredit::class, 'tenant_id');
    }

    /** 本租户被授予的额度 */
    public function creditsReceived(): HasMany
    {
        return $this->hasMany(TenantCredit::class, 'to_tenant_id');
    }
}
