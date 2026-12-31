<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed get(string $uri, mixed $action = null)
 * @method static mixed name(string $name)
 * @method static mixed middleware(array|string|null $middleware)
 * @method static bool has(string|array $name)
 */
class Route extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'router';
    }
}
