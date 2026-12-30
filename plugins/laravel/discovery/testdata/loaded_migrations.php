<?php

namespace App\Providers;

use Illuminate\Database\Migrations\Migrator;
use Illuminate\Support\Facades\Artisan;

class ModuleServiceProvider extends ServiceProvider
{
    public function boot(Package $package, Migrator $registry, string $dir): void
    {
        $this->loadMigrationsFrom('modules/billing');
        $this->loadMigrationsFrom(paths: ['one', 'two']);
        $this->loadMigrationsFrom(['one', $dir]);
        $package->loadMigrationsFrom('other');
        app('migrator')->path('three');
        $this->app['migrator']->path('four');
        $this->app->make(Migrator::class)->path(path: 'five');
        App::make('migrator')->path($dir);
        $registry->path('six');
        $this->path('not');
        app('files')->path('not');
        $package->runsMigrations();
        $package->hasMigration('create_bills_table');
    }
}

class TenantCommand extends Command
{
    public function handle(string $dir): void
    {
        Artisan::call('migrate', ['--path' => 'database/migrations/tenant']);
        Artisan::call('migrate:fresh', ['--path' => ['seven', '/abs/eight'], '--force' => true]);
        \Illuminate\Support\Facades\Artisan::call('migrate', ['--path' => '/abs/nine', '--realpath' => true]);
        Artisan::call('migrate', ['--path' => [$dir]]);
        Artisan::call('migrate', ['--path' => 'ten', '--realpath' => $dir]);
        Artisan::call('migrate --path=eleven --path twelve --realpath');
        Artisan::call('migrate --path="quoted"');
        Artisan::call('migrate --path=ignored', ['--force' => true]);
        Artisan::call('migrate', ['--force' => true]);
        Artisan::call('migrate', ['--path' => '']);
        Artisan::call('migrate', $dir);
        Artisan::call('migrate:rollback', ['--path' => 'not']);
        Artisan::call('cache:clear');
        Artisan::queue('migrate', ['--path' => 'thirteen']);
        $this->call('migrate', ['--path' => 'fourteen']);
        $this->call('migrate --path=fifteen');
        $this->artisan('migrate --path=sixteen');
        Other::call('migrate', ['--path' => 'not']);
    }
}
