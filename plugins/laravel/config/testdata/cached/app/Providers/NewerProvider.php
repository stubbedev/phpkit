<?php

namespace Cached\Providers;

use Illuminate\Support\ServiceProvider;

class NewerProvider extends ServiceProvider
{
    public function register(): void
    {
        config(['newer.registered' => true]);
    }
}
