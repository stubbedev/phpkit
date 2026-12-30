<?php

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        foreach (['ignored'] as $name) {
            Schema::create($name, fn (Blueprint $table) => $table->id());
        }
        Schema::create('kept', fn (Blueprint $table) => $table->string('a'));
        Schema::create('named', fn (Blueprint $table) => $table->string('a'));
        Schema::create('closure', fn (Blueprint $table) => $table->string('a'));
        Schema::create('passed', fn (Blueprint $table) => $table->string('a'));
        Schema::create('assigned', fn (Blueprint $table) => $table->string('a'));
        Schema::create('built', fn (Blueprint $table) => $table->string('a'));
        Schema::create('pdo', fn (Blueprint $table) => $table->string('a'));
        Schema::create('macro', fn (Blueprint $table) => $table->string('a'));
        Schema::create('dropped', fn (Blueprint $table) => $table->string('a'));
        $this->helpers();
        DB::transaction(function () {
            Schema::create('committed', fn (Blueprint $table) => $table->string('a'));
        });
        $column = 'a';
        Schema::table('named', fn (Blueprint $table) => $table->integer($column)->change());
        $callback = function (Blueprint $table) {
            $table->integer('a')->change();
        };
        Schema::table('closure', $callback);
        Schema::table('passed', function (Blueprint $table) {
            $this->change($table);
        });
        Schema::table('assigned', function (Blueprint $table) {
            $c = $table->integer('a');
            $c->change();
        });
        DB::connection()->getSchemaBuilder()->table('built', function (Blueprint $table) {
            $table->integer('a')->change();
        });
        DB::connection()->getPdo()->exec('ALTER TABLE pdo MODIFY a INT');
        Schema::table('macro', fn (Blueprint $table) => $table->audited());
        Schema::table('dropped', function (Blueprint $table) {
            $table->string('b');
            $table->string('c');
            $table->dropColumn('a', 'b');
            $table->engine('InnoDB');
        });
    }

    private function helpers(): void
    {
        Schema::create('helped', fn (Blueprint $table) => $table->string('a'));
    }

    private function change(Blueprint $table): void
    {
        $table->integer('a')->change();
    }

    private function uncalled(): void
    {
        Schema::create('uncalled', fn (Blueprint $table) => $table->string('a'));
    }
};
