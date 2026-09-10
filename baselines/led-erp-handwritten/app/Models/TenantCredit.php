<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * Track A TenantCredit (A-only extension, NOT in BIR).
 *
 * Mirrors realsee: tenant A grants tenant B a virtual credit ceiling
 * (credit_amount). Distinct from a real-money balance — this is ledger-only
 * credit management, backing purchase-side credit evaluation in future
 * milestones.
 */
class TenantCredit extends Model
{
    protected $table = 'm_tenant_credit';

    protected $fillable = [
        'tenant_id',
        'to_tenant_id',
        'credit_amount',
        'is_valid',
    ];

    protected function casts(): array
    {
        return [
            'tenant_id' => 'integer',
            'to_tenant_id' => 'integer',
            'credit_amount' => 'decimal:2',
            'is_valid' => 'boolean',
        ];
    }

    public function tenant(): BelongsTo
    {
        return $this->belongsTo(Tenant::class, 'tenant_id');
    }

    public function toTenant(): BelongsTo
    {
        return $this->belongsTo(Tenant::class, 'to_tenant_id');
    }
}
