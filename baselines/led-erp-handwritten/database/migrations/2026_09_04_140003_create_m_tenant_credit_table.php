<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_tenant_credit', function (Blueprint $table) {
            $table->id();
            $table->unsignedBigInteger('tenant_id')->nullable()->comment('授信方租户');
            $table->unsignedBigInteger('to_tenant_id')->nullable()->comment('被授信租户');
            $table->decimal('credit_amount', 15, 2)->default(0)->comment('授信额度');
            $table->boolean('is_valid')->default(true)->comment('是否有效');
            $table->timestamps();

            $table->index(['tenant_id', 'to_tenant_id']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_tenant_credit');
    }
};
