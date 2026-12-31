<?php

namespace Illuminate\Support\Facades;

/**
 * @method static mixed channel(\UnitEnum|string|null $channel = null)
 * @method static mixed stack(array $channels, string|null $channel = null)
 */
class Log extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'log';
    }
}
