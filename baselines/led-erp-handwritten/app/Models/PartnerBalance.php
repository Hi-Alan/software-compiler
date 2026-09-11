<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class PartnerBalance extends Model
{
    protected $table = 'm_partner_balance';

    protected $fillable = [
        'partner_id',
        'balance_cents',
        'credit_limit_cents',
    ];

    protected function casts(): array
    {
        return [
            'partner_id' => 'integer',
            'balance_cents' => 'integer',
            'credit_limit_cents' => 'integer',
        ];
    }

    public function partner(): BelongsTo
    {
        return $this->belongsTo(Partner::class, 'partner_id');
    }
}
