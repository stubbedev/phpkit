<?php

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        if (! Schema::hasTable('users')) {
            Schema::create('users', function (Blueprint $table) {
                $table->string('a');
                $table->string('b');
                $table->string('c');
            });
        }
        if (! Schema::hasTable('users')) {
            Schema::create('users', fn (Blueprint $table) => $table->id());
        }
        Schema::table('users', function (Blueprint $table) {
            if (! Schema::hasColumn('users', 'added')) {
                $table->integer('added');
                $table->integer('added_too');
            }
            if (Schema::hasColumn('users', 'b')) {
                $table->dropColumn('b');
            } else {
                $table->integer('b');
            }
            if (config('app.wide')) {
                $table->integer('c')->change();
                $table->integer('wide');
            }
        });
        if (config('app.audit')) {
            Schema::create('audits', fn (Blueprint $table) => $table->string('a'));
            Schema::dropIfExists('users_old');
        }
        if (Schema::hasTable('audits')) {
            Schema::table('audits', fn (Blueprint $table) => $table->integer('b'));
        }
        if (Schema::hasColumn('users', 'missing')) {
            return;
        }
        Schema::create('reached', fn (Blueprint $table) => $table->string('a'));
        if (config('app.stop')) {
            return;
        }
        Schema::table('reached', fn (Blueprint $table) => $table->integer('a')->change());
    }
};
