<?php
namespace Illuminate\Support\Facades;

/**
 * @method static mixed make(string $abstract, array $parameters = [])
 */
class App extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'app';
    }
}
