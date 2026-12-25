<?php

use Symfony\Component\Config\FileLocator;
use Symfony\Component\Routing\Loader\Configurator\CollectionConfigurator;
use Symfony\Component\Routing\Loader\Configurator\RouteConfigurator;
use Symfony\Component\Routing\Loader\Configurator\RoutingConfigurator;
use Symfony\Component\Routing\Loader\PhpFileLoader;
use Symfony\Component\Routing\RouteCollection;

$parentOf = new ReflectionProperty(RouteConfigurator::class, 'parentConfigurator');
$routes = new RoutingConfigurator(new RouteCollection(), new PhpFileLoader(new FileLocator()), 'routes.php', 'routes.php');
$first = $routes->add('first', '/first');
$grouped = $routes->collection('group.');
$member = $grouped->add('member', '/member');

return !is_a(RoutingConfigurator::class, RouteConfigurator::class, true)
    && !is_a(RouteConfigurator::class, RoutingConfigurator::class, true)
    && $parentOf->getValue($first) === null
    && $parentOf->getValue($first->add('second', '/second')) === null
    && $grouped instanceof CollectionConfigurator
    && $parentOf->getValue($member) === $grouped
    && $parentOf->getValue($member->add('next', '/next')) === $grouped;
