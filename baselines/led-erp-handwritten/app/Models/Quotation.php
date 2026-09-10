<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * Track A Quotation header (realsee quotation practice).
 *
 * Owner-scoped business document: carries an `owner` (user id) column and a
 * lifecycle `state` (draft → pending_approval → approved | cancelled).
 * applyRoleScope cannot short-circuit here (getTenantIdField() === '' but the
 * model IS owner-scoped) — see QuotationPolicy dataRoles + accessAll.
 */
class Quotation extends Model
{
    protected $table = 'm_quotation';

    protected $fillable = [
        'quote_no',
        'partner_id',
        'owner',
        'state',
    ];

    protected function casts(): array
    {
        return [
            'partner_id' => 'integer',
            'owner' => 'integer',
            'state' => 'string',
        ];
    }

    public function partner(): BelongsTo
    {
        return $this->belongsTo(Partner::class, 'partner_id');
    }

    public function lines(): HasMany
    {
        return $this->hasMany(QuotationLine::class, 'quotation_id');
    }
}
