<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed get(array|string $key, mixed $default = null)
 * @method static bool has(string $key)
 * @method static void set(array|string $key, mixed $value = null)
 */
class Config extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'config';
    }
}
