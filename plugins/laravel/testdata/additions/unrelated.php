<?php
namespace Added;

use Illuminate\Routing\ResponseFactory;
use Illuminate\Support\Facades\DB;
use Illuminate\Testing\TestResponse;

class Factory
{
    public static function instance(): Keeps
    {
        return new Keeps;
    }
}

trait Kept
{
    protected static array $macros = [];

    public static function macro(string $name, callable $macro): void
    {
        static::$macros[$name] = $macro;
    }

    public static function mixin(object $mixin): void
    {
        foreach (get_class_methods($mixin) as $name) {
            static::macro($name, $mixin->$name());
        }
    }
}

class Keeps
{
    use Kept;
}

Factory::instance()->mixin(new Keeps);
TestResponse::macro('nothing', fn (): int => 1);
ResponseFactory::mixin(new Keeps);
DB::extend('own', fn (array $config) => null);
