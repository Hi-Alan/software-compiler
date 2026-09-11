<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_receipt', function (Blueprint $table) {
            $table->id();
            $table->string('receipt_no')->nullable();
            $table->unsignedBigInteger('sales_order_id');
            $table->unsignedBigInteger('partner_id');
            $table->unsignedBigInteger('amount_cents');
            $table->string('payment_method');
            $table->unsignedBigInteger('operator');
            $table->string('state')->default('pending');
            $table->timestamps();

            $table->index(['sales_order_id']);
            $table->index(['partner_id']);
            $table->index(['operator']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_receipt');
    }
};
