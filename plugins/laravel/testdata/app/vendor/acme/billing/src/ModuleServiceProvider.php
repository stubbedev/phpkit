<?php

namespace Acme\Billing;

use Illuminate\Support\ServiceProvider;

abstract class ModuleServiceProvider extends ServiceProvider
{
    use RegistersMigrations;

    public function boot(): void
    {
        $this->registerMigrations();
    }
}
