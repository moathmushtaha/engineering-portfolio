<?php
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('items', function (Blueprint $table) {
            $table->string('sku', 64)->primary();
            $table->unsignedInteger('available');
        });
        Schema::create('reservations', function (Blueprint $table) {
            $table->string('request_id', 100)->primary();
            $table->string('sku',64);
            $table->unsignedInteger('quantity');
            $table->foreign('sku')->references('sku')->on('items');
            $table->index('sku');
        });
    }
    public function down(): void
    {
        Schema::dropIfExists('reservations');
        Schema::dropIfExists('items');
    }
};
