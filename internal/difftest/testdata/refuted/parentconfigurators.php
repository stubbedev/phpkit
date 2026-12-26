<?php

declare(strict_types=1);

use Symfony\Component\Config\FileLocator;
use Symfony\Component\Routing\Loader\Configurator\CollectionConfigurator;
use Symfony\Component\Routing\Loader\Configurator\RouteConfigurator;
use Symfony\Component\Routing\Loader\Configurator\RoutingConfigurator;
use Symfony\Component\Routing\Loader\PhpFileLoader;
use Symfony\Component\Routing\RouteCollection;

final class SpecialRouting extends RoutingConfigurator {}

final class SpecialCollection extends CollectionConfigurator {}

final class SpecialRoute extends RouteConfigurator
{
    public static function of(RouteConfigurator $route): self
    {
        return new self($route->collection, $route->route, $route->name, $route->parentConfigurator, $route->prefixes);
    }
}

$parentOf = static fn (RouteConfigurator $route): ?CollectionConfigurator => (new ReflectionProperty(RouteConfigurator::class, 'parentConfigurator'))->getValue($route);
$routes = new RouteCollection();
$loader = new PhpFileLoader(new FileLocator());
$routing = new RoutingConfigurator($routes, $loader, __DIR__, 'routes.php');
$special = new SpecialRouting(new RouteCollection(), $loader, __DIR__, 'routes.php');
$collection = $routing->collection('admin_');
$specialCollection = new SpecialCollection(new RouteCollection(), 'special_');
$route = $collection->add('home', '/');

return $parentOf($routing->add('top', '/top')) === null
    && $parentOf($special->add('top', '/top')) === null
    && $parentOf($route) === $collection
    && $parentOf($route->add('about', '/about')) === $collection
    && $parentOf(SpecialRoute::of($route)->add('contact', '/contact')) === $collection
    && $parentOf($specialCollection->add('home', '/')) === $specialCollection;
