<?php

namespace Illuminate\Support\Facades;

/**
 * @method static bool has(string $key, string|null $locale = null, bool $fallback = true)
 */
class Lang extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'translator';
    }
}
