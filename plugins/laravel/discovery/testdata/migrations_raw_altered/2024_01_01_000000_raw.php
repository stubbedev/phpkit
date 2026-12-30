<?php

use App\Models\Item;
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('files', function (Blueprint $table) {
            $table->id();
        });
        DB::statement('ALTER TABLE files ADD a INT');
        Schema::table('files', function (Blueprint $table) {
            $table->string('b');
            $table->renameColumn('a', 'c');
            $table->dropColumn('id');
            $table->foreignIdFor(Item::class);
        });
        Schema::rename('files', 'documents');
        Schema::table('documents', function (Blueprint $table) {
            $table->string('d');
        });

        Schema::create('again', function (Blueprint $table) {
            $table->id();
        });
        DB::statement('ALTER TABLE again ADD a INT');
        Schema::drop('again');
        Schema::create('again', function (Blueprint $table) {
            $table->string('b');
        });
    }
};
