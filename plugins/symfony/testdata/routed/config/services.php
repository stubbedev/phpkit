<?php

use Symfony\Component\DependencyInjection\Loader\Configurator\ContainerConfigurator;

use function Symfony\Component\DependencyInjection\Loader\Configurator\param;
use function Symfony\Component\DependencyInjection\Loader\Configurator\service;

return static function (ContainerConfigurator $container): void {
    $container->parameters()->set('store.currency', 'EUR')->set('store.limit', 5);
    $services = $container->services()->defaults()->autowire();
    $services->set('store.cart', Store\Cart::class)
        ->args([service('shop.stock'), param('store.currency')])
        ->alias('store.basket', 'store.cart');
};
