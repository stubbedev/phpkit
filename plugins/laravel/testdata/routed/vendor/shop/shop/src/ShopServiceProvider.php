<?php

namespace Shop;

use Illuminate\Support\ServiceProvider;

class ShopServiceProvider extends ServiceProvider
{
    public function register()
    {
        $this->mergeConfigFrom(__DIR__.'/../config/shop.php', 'shop');
        $this->app->singleton('shop.basket', fn () => null);
        $this->app['router']->aliasMiddleware('basket', Basket::class);
    }

    public function boot()
    {
        $this->loadRoutesFrom(__DIR__.'/../routes/shop.php');
    }
}
