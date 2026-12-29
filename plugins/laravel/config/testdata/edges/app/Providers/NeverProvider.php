<?php

namespace Edges\Providers;

use Illuminate\Support\ServiceProvider;

class NeverProvider extends ServiceProvider
{
    public function register(): void
    {
        config(['never.registered' => true]);
    }
}
