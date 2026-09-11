<?php

namespace App\Models;

use App\Models\BaseModel as Model;

/**
 * Track A Partner (realsee m_partner practice, M1 shape from BIR).
 * Partitioned master data: records belong to purchaser tenant (M3 multi-company).
 */
class Partner extends Model
{
    protected $table = 'm_partner';

    protected $fillable = [
        'tenant_id',
        'name',
        'code',
        'level',
        'phone',
        'region',
    ];

    public function getTenantIdField()
    {
        return 'tenant_id';
    }

    protected function casts(): array
    {
        return [
            'level' => 'string',
        ];
    }
}
