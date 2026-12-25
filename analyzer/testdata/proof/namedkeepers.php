<?php

namespace NamedKeepers;

final class Keeper
{
    private static ?int $held = null;

    public static function keep(int &$value): void
    {
        self::$held = &$value;
    }

    public static function raise(int &$value): void
    {
        $value = 2;
    }

    public static function clear(): void
    {
        self::$held = null;
    }

    public static function held(): ?int
    {
        return self::$held;
    }
}

function keep(int &$value): void
{
    Keeper::keep($value);
}

function byText(): int
{
    $n = 1;
    'NamedKeepers\Keeper::keep'($n);
    Keeper::clear();
    return $n;
}

function byPair(): int
{
    $n = 1;
    [Keeper::class, 'keep']($n);
    Keeper::clear();
    return $n;
}

function byObject(): int
{
    $n = 1;
    [new Keeper(), 'keep']($n);
    Keeper::clear();
    return $n;
}

function byFunction(): int
{
    $n = 1;
    'NamedKeepers\keep'($n);
    Keeper::clear();
    return $n;
}

function notKept(): int
{
    $n = 1;
    [Keeper::class, 'raise']($n);
    Keeper::clear();
    return $n;
}

function untouched(): int
{
    $n = 1;
    'NamedKeepers\Keeper::keep'($n);
    $n = 3;
    return $n;
}
