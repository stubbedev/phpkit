<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;

class RouteProvider extends ServiceProvider
{
    public function register(): void
    {
        config(['alpha.order' => 'route']);
    }

    public function boot(): void
    {
        config(['alpha.order' => config('alpha.order') . ', booted']);
    }
}
