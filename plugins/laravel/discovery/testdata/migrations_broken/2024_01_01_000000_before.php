<?php

use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('before', fn ($table) => $table->id());
    }
};
