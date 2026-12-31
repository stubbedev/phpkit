<?php

use Symfony\Component\Routing\Loader\Configurator\RoutingConfigurator;

return function (RoutingConfigurator $r): void {
    $r->add('users', '/users');
    $r->import(__DIR__ . '/deep.yaml')->namePrefix('deep_');
};
