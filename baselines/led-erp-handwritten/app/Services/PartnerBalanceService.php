<?php

namespace App\Services;

use App\Models\PartnerBalance;

/**
 * Track A 经销商余额服务（裁剪版 realsee PartnerBalanceService）。
 */
class PartnerBalanceService
{
    public function addBalanceAmount(int $partnerId, int $amountCents): PartnerBalance
    {
        $balance = PartnerBalance::firstOrCreate(
            ['partner_id' => $partnerId],
            ['balance_cents' => 0]
        );
        $balance->increment('balance_cents', $amountCents);

        return $balance->refresh();
    }

    public function deductBalance(int $partnerId, int $amountCents): PartnerBalance
    {
        $balance = PartnerBalance::where('partner_id', $partnerId)->lockForUpdate()->firstOrFail();
        if ($balance->balance_cents < $amountCents) {
            throw new \RuntimeException('Insufficient partner balance.');
        }
        $balance->decrement('balance_cents', $amountCents);

        return $balance->refresh();
    }
}
