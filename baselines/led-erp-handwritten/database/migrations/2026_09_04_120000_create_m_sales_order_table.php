<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_sales_order', function (Blueprint $table) {
            $table->id();
            $table->string('order_no')->nullable();
            $table->unsignedBigInteger('partner_id');
            $table->unsignedBigInteger('source_quote_id')->nullable();
            $table->unsignedBigInteger('owner');
            $table->string('state')->default('draft');
            $table->timestamps();

            $table->index(['order_no']);
            $table->index(['owner']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_sales_order');
    }
};
