<?php
namespace Illuminate\Database\Eloquent\Casts;

class AsCollection
{
    /**
     * @param  class-string  $class
     * @param  string|null  $map
     * @return string
     */
    public static function using($class, $map = null)
    {
        return static::class.':'.implode(',', [$class, $map]);
    }
}
