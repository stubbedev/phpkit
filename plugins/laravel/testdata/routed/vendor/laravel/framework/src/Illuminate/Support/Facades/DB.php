<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed connection(\UnitEnum|string|null $name = null)
 */
class DB extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'db';
    }
}
