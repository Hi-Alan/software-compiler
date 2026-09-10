<?php

namespace Database\Seeders;

use App\Models\AutoCodeRule;
use App\Models\Quotation;
use App\Models\SalesOrder;
use Illuminate\Database\Seeder;

/**
 * A-only AutoCode rules (Track A extension — rule-driven order numbers).
 *
 * Number format: <prefix>-{Y}{m}{d}-<zero-padded counter>, counter restarts
 * per day (unique_expr = {Y}{m}{d} partitions the AutoCodeExpr counter).
 */
class AutoCodeRuleSeeder extends Seeder
{
    public function run(): void
    {
        $rules = [
            [
                'for_model' => Quotation::class,
                'for_field' => 'quote_no',
                'unique_expr' => '{Y}{m}{d}',
                'part_prefix' => 'QT-{Y}{m}{d}-',
                'start' => 1,
                'min_length' => 4,
                'descr' => '报价单号：QT-日期-序',
            ],
            [
                'for_model' => SalesOrder::class,
                'for_field' => 'order_no',
                'unique_expr' => '{Y}{m}{d}',
                'part_prefix' => 'SO-{Y}{m}{d}-',
                'start' => 1,
                'min_length' => 4,
                'descr' => '销售订单号：SO-日期-序',
            ],
        ];

        foreach ($rules as $rule) {
            AutoCodeRule::updateOrCreate(
                ['for_model' => $rule['for_model'], 'for_field' => $rule['for_field']],
                $rule
            );
        }
    }
}
