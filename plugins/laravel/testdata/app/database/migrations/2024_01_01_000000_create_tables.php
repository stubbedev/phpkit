<?php

use App\Models\User;
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('users', function (Blueprint $table) {
            $table->id();
            $table->string('email');
            $table->boolean('active');
            $table->integer('logins')->nullable();
            $table->dateTime('seen_at')->nullable();
            $table->json('tags');
            $table->text('secret');
            $table->string('status')->nullable();
            $table->decimal('balance');
            $table->string('nickname')->nullable();
            $table->enum('role', ['admin', 'member']);
            $table->string('method_cast');
            $table->timestamps();
        });
        Schema::create('posts', function (Blueprint $table) {
            $table->id();
            $table->foreignIdFor(User::class);
            $table->timestamp('published_at')->nullable();
        });
        Schema::create('legacy', function (Blueprint $table) {
            $table->bigIncrements('legacy_id');
            $table->json('payload')->nullable();
            $table->timestamps();
        });
        Schema::create('invoices', function (Blueprint $table) {
            $table->id();
            $table->string('number');
            $table->string('total');
            $table->string('price')->nullable();
            $table->string('named');
            $table->string('inferred');
            $table->string('status');
            $table->string('lines');
            $table->string('paid_at');
        });
    }
};
