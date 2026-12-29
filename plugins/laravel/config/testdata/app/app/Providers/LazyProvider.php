<?php

namespace App\Providers;

use Illuminate\Contracts\Support\DeferrableProvider;
use Illuminate\Support\ServiceProvider;

class LazyProvider extends ServiceProvider implements DeferrableProvider
{
    public function register(): void
    {
        config(['lazy.registered' => true]);
    }

    public function provides(): array
    {
        return ['lazy'];
    }
}
