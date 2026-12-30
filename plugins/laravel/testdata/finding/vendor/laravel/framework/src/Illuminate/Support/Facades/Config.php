<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed get(array|string $key, mixed $default = null)
 *
 * @see \Illuminate\Config\Repository
 */
class Config extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'config';
    }
}
