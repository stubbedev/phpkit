<?php

namespace App\Providers;

use Illuminate\Database\Migrations\Migrator;

class ModuleServiceProvider extends ServiceProvider
{
    public function boot(Package $package, Migrator $registry, string $dir): void
    {
        $this->loadMigrationsFrom('modules/billing');
        $this->loadMigrationsFrom(paths: ['/one', '/two']);
        $this->loadMigrationsFrom(['/one', $dir]);
        $package->loadMigrationsFrom('/other');
        app('migrator')->path('/three');
        $this->app['migrator']->path('/four');
        $this->app->make(Migrator::class)->path(path: '/five');
        App::make('migrator')->path($dir);
        $registry->path('/six');
        $this->path('/not');
        app('files')->path('/not');
        $package->runsMigrations();
        $package->hasMigration('create_bills_table');
    }
}
