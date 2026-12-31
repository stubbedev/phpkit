<?php

use Symfony\Component\Routing\Loader\Configurator\RoutingConfigurator;

return static function (RoutingConfigurator $routes): void {
    $routes->import('../src/Controller/', 'attribute');
    $routes->import('extra/admin.php')->prefix('/admin')->namePrefix('admin_');
    $routes->import('@ShopBundle/config/routes.xml')->namePrefix('shop_');
    $routes->import('.', 'made')->namePrefix('made_');
    $routes->add('home', '/')->add('contact', '/contact');
    $routes->alias('start', 'home');
    $routes->collection('blog_')->add('list', '/blog')->add('show', '/blog/{id}');
};
