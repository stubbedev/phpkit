<?php

namespace Store\Providers;

use Illuminate\Support\Facades\Gate;
use Illuminate\Support\ServiceProvider;

class StoreProvider extends ServiceProvider
{
    public $singletons = ['store.clock' => \DateTimeImmutable::class];

    public function register()
    {
        $this->app->bind('store.till', fn () => new \stdClass());
        $this->app->alias('store.till', 'till');
        $this->app->singleton(\Store\Names::class);
        config(['store.runtime' => ['on' => true]]);
    }

    public function boot()
    {
        Gate::define('open-store', fn () => true);
        Gate::resource('shelves', 'ShelfPolicy');
    }
}
