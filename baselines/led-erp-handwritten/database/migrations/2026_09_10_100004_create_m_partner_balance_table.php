<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_partner_balance', function (Blueprint $table) {
            $table->id();
            $table->unsignedBigInteger('partner_id');
            $table->unsignedBigInteger('balance_cents')->default(0);
            $table->unsignedBigInteger('credit_limit_cents')->nullable();
            $table->timestamps();

            $table->unique(['partner_id']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_partner_balance');
    }
};
