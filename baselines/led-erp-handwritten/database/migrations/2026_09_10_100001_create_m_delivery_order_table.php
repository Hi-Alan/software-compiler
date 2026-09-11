<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_delivery_order', function (Blueprint $table) {
            $table->id();
            $table->string('delivery_no')->nullable();
            $table->unsignedBigInteger('sales_order_id');
            $table->unsignedBigInteger('partner_id');
            $table->string('carrier')->nullable();
            $table->string('tracking_no')->nullable();
            $table->unsignedBigInteger('owner');
            $table->string('state')->default('pending');
            $table->timestamps();

            $table->index(['sales_order_id']);
            $table->index(['partner_id']);
            $table->index(['owner']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_delivery_order');
    }
};
