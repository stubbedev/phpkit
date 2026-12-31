<?php

use Symfony\Component\Routing\Loader\Configurator\RoutingConfigurator;

return function (RoutingConfigurator $r): void {
    $r->add('users', '/users');
    $r->add('greeting', ['en' => '/hello', 'da' => '/hej']);
    $r->import('listed.php')->namePrefix('listed_');
    $r->import(__DIR__ . '/deep.yaml')->namePrefix('deep_');
};
