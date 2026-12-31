<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed disk(\UnitEnum|string|null $name = null)
 * @method static mixed fake(\UnitEnum|string|null $disk = null)
 */
class Storage extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'filesystem';
    }
}
