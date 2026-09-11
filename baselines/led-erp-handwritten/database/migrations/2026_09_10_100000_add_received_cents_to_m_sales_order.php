<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('m_sales_order', function (Blueprint $table) {
            $table->unsignedBigInteger('received_cents')->default(0)->after('state');
        });
    }

    public function down(): void
    {
        Schema::table('m_sales_order', function (Blueprint $table) {
            $table->dropColumn('received_cents');
        });
    }
};
