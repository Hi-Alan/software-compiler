<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * Track A Linkman (contact of a Partner).
 *
 * Public master data with a required partner reference (its parent record).
 * No owner/tenant dimension — accessAll policy short-circuits scope.
 */
class Linkman extends Model
{
    protected $table = 'm_linkman';

    protected $fillable = [
        'name',
        'phone',
        'email',
        'is_primary',
        'partner_id',
    ];

    protected function casts(): array
    {
        return [
            'is_primary' => 'boolean',
            'partner_id' => 'integer',
        ];
    }

    public function partner(): BelongsTo
    {
        return $this->belongsTo(Partner::class, 'partner_id');
    }
}
