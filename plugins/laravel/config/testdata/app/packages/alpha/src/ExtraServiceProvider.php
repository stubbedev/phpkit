<?php

namespace Alpha;

use Illuminate\Support\Facades\Config;
use Illuminate\Support\ServiceProvider;

class ExtraServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        Config::set('alpha.extra', 'registered');
        \Config::set('alpha.aliased', 'registered');
    }

    public function boot(): void
    {
        config()->set('alpha.extra', Config::get('alpha.extra') . ' and booted');
    }
}
