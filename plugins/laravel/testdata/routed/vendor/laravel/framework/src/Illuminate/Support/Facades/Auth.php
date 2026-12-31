<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed guard(\UnitEnum|string|null $name = null)
 */
class Auth extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'auth';
    }
}
