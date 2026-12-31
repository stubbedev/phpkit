<?php

namespace Illuminate\Support\Traits;

trait Macroable
{
    protected static $macros = [];

    public static function macro($name, $macro)
    {
        static::$macros[$name] = $macro;
    }

    public static function hasMacro($name)
    {
        return isset(static::$macros[$name]);
    }

    public function __call($method, $parameters)
    {
        return (static::$macros[$method])->bindTo($this, static::class)(...$parameters);
    }
}
