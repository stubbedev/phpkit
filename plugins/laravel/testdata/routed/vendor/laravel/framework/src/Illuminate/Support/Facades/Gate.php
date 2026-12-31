<?php

namespace Illuminate\Support\Facades;

/**
 * @method static bool allows(iterable|\UnitEnum|string $ability, mixed $arguments = [])
 */
class Gate extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'gate';
    }
}
