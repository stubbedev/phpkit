<?php

namespace Acme\Billing;

trait RegistersMigrations
{
    protected function registerMigrations(): void
    {
        $this->app->make('migrator')->path(realpath(__DIR__ . '/../database/migrations'));
    }
}
