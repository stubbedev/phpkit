<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed store(\UnitEnum|string|null $name = null)
 */
class Cache extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'cache';
    }
}
