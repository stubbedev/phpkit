<?php

namespace App\Http;

use Illuminate\Contracts\Container\Container;
use Illuminate\Contracts\Foundation\Application;

function container(Application $app, Container $container): void
{
    $type1 = $app->make('cache');
    $type2 = app()['cache'];
    $type3 = $app['cache'];
    $type4 = $container['cache'];
    $type5 = $container['unbound'];
    $type6 = isset($container['cache']);
}
