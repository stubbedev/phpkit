<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;

class LateProvider extends ServiceProvider
{
    public function boot(): void
    {
        config(['alpha.extra' => 'last', 'late' => ['a' => ['b' => 1]]]);
        config(['late.a.c' => 2]);
        if (PHP_SAPI === 'cli' && ! $this->app->runningUnitTests()) {
            return;
        }
        config(['late.returned' => true]);
    }
}
