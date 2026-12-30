<?php

use App\Models\Item;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('known', function ($table) {
            $table->id();
        });
        Schema::table(Item::TABLE, function ($table) {
            $table->string('name')->nullable();
        });
    }
};
