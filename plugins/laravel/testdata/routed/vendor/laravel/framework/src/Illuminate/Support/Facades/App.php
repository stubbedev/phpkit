<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed make(string $abstract, array $parameters = [])
 * @method static bool bound(string $abstract)
 */
class App extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'app';
    }
}
