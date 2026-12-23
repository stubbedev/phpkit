<?php

use App\Enums\Genre;
use App\Models\Author;
use App\Providers\AppServiceProvider;
use Illuminate\Contracts\Console\Kernel;
use Illuminate\Foundation\Application;

$app = Application::configure($root)->withProviders([AppServiceProvider::class])->withExceptions()->create();
$app->useStoragePath($work);
$app->useBootstrapPath($work);
foreach (["$work/cache", "$work/framework/views"] as $writable) {
    if (!is_dir($writable)) {
        mkdir($writable, recursive: true);
    }
}
$app->make(Kernel::class)->bootstrap();
restore_error_handler();
config(['database.default' => 'sqlite', 'database.connections.sqlite.database' => ':memory:', 'cache.default' => 'array', 'session.driver' => 'array', 'queue.default' => 'sync', 'app.key' => 'base64:' . base64_encode(str_repeat('k', 32))]);
(require "$root/database/migrations/2024_01_01_000000_create_library_tables.php")->up();
$first = Author::create(['name' => 'Ada', 'email' => 'ada@example.test']);
Author::create(['name' => 'Bo', 'active' => false]);
$first->books()->create(['title' => 'One', 'pages' => 120, 'rating' => 4.5, 'price' => 12.5, 'tags' => ['a', 'b'], 'genre' => Genre::Fiction, 'published_on' => '2024-02-29']);
$first->books()->create(['title' => 'Two', 'pages' => 80, 'price' => 3, 'genre' => Genre::Science]);
