<?php

use Symfony\Component\Routing\Matcher\Dumper\CompiledUrlMatcherDumper;
use Symfony\Component\Routing\Route;
use Symfony\Component\Routing\RouteCollection;

$routes = new RouteCollection();
$routes->add('one', new Route('/a/{x}', host: '{tenant}.example.com'));
$routes->add('two', new Route('/b/{x}', host: '{tenant}.{zone}.example.com'));
$routes->add('none', new Route('/c/{x}', host: 'www.example.com'));
$routes->add('any', new Route('/d/{x}'));
[, , , $dynamic] = (new CompiledUrlMatcherDumper($routes))->getCompiledRoutes();
$names = [];
foreach ($dynamic as $rows) {
    foreach ($rows as $row) {
        if (is_array($row[1] ?? null)) {
            $names[] = $row[1];
        }
    }
}

return $names === [['tenant', 'tenant', 'x'], ['tenant', 'tenant', 'zone', 'x'], ['x'], ['x']];
