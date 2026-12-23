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

function calling(callable $made): string
{
    return $made();
}

class Calling extends Names
{
    private string $kept = '';

    public static function called(string $meta): string
    {
        return __NAMESPACE__ . '\\' . \array_map(static fn(string $part): string => $part, [$meta])[0];
    }

    public static function callable(string $meta, callable $made): string
    {
        return __NAMESPACE__ . '\\' . $made($meta);
    }

    public function own(string $meta, callable $made): string
    {
        return __NAMESPACE__ . '\\' . $this->kept . \call_user_func($made, $meta) . $this->kept;
    }
}
