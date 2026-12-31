<?php

namespace Shop;

class ShopServiceProvider extends Provider
{
    public function register()
    {
        $this->mergeConfigFrom(__DIR__.'/../config/shop.php', 'shop');
        $this->app->singleton(static::$basket, fn () => null);
        $this->app['router']->aliasMiddleware('basket', Basket::class);
    }

    public function boot()
    {
        $this->loadRoutesFrom(__DIR__.'/../routes/shop.php');
    }
}
