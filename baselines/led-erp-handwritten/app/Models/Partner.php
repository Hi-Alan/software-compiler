<?php

namespace App\Models;

use App\Models\BaseModel as Model;

/**
 * Track A Partner (realsee m_partner practice, M1 shape from BIR).
 * Public master-data model: no tenant field (M1 multi-tenant is A-only), so
 * BaseModel::getTenantIdField() returns '' and applyRoleScope short-circuits.
 */
class Partner extends Model
{
    protected $table = 'm_partner';

    protected $fillable = [
        'name',
        'code',
        'level',
        'phone',
        'region',
    ];

    protected function casts(): array
    {
        return [
            'level' => 'string',
        ];
    }
}
