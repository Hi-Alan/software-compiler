<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('users', function (Blueprint $table) {
            $table->unsignedBigInteger('tenant_id')->nullable()->after('password')->index();
        });

        foreach ([
            'm_partner',
            'm_linkman',
            'm_quotation',
            'm_quotation_line',
            'm_sales_order',
            'm_sales_order_line',
            'm_delivery_order',
            'm_delivery_order_line',
            'm_receipt',
            'm_partner_balance',
        ] as $tableName) {
            Schema::table($tableName, function (Blueprint $table) {
                $table->unsignedBigInteger('tenant_id')->nullable()->after('id')->index();
            });
        }
    }

    public function down(): void
    {
        Schema::table('users', function (Blueprint $table) {
            $table->dropColumn('tenant_id');
        });

        foreach ([
            'm_partner',
            'm_linkman',
            'm_quotation',
            'm_quotation_line',
            'm_sales_order',
            'm_sales_order_line',
            'm_delivery_order',
            'm_delivery_order_line',
            'm_receipt',
            'm_partner_balance',
        ] as $tableName) {
            Schema::table($tableName, function (Blueprint $table) {
                $table->dropColumn('tenant_id');
            });
        }
    }
};
