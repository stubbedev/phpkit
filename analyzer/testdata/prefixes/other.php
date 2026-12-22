<?php

namespace App\Other;

trait Traited
{
    public static function traited(string $meta): string
    {
        return 'App\\Trait\\' . $meta;
    }
}

class Names
{
    use Traited;

    public static function of(string $meta): string
    {
        return __NAMESPACE__ . '\\' . $meta;
    }

    public static function late(string $meta): string
    {
        return static::of($meta);
    }
}

function made(string $meta): string
{
    return __NAMESPACE__ . '\\made\\' . $meta;
}
