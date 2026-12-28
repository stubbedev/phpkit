<?php

declare(strict_types=1);

namespace HeldCopies;

final class Shared
{
    public static int $n = 0;
}

final class Stamps
{
    public function __destruct()
    {
        Shared::$n = 9;
    }
}

function overwritten(mixed $default): bool
{
    $return = $default;
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

/** @param array<string, Stamps> $default */
function listed(array $default): bool
{
    $return = $default;
    Shared::$n = 0;
    $return = [];

    return Shared::$n === 0;
}

function kept(mixed $value): bool
{
    $old = $value;
    Shared::$n = 0;
    $value = 5;

    return Shared::$n === 0 && $old !== 5;
}

function removed(mixed $default): bool
{
    $return = $default;
    Shared::$n = 0;
    unset($return);

    return Shared::$n === 0;
}

function sourceWritten(mixed $default): bool
{
    $return = $default;
    $default = null;
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function sourceRemoved(mixed $default): bool
{
    $return = $default;
    unset($default);
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

/** @param array<string, mixed> $default */
function itemRemoved(array $default): bool
{
    $return = $default;
    $default['a'] = null;
    Shared::$n = 0;
    $return = [];

    return Shared::$n === 0;
}

/** @param array<string, mixed> $default */
function itemAdded(array $default): bool
{
    $return = $default;
    $return['a'] = new Stamps();
    Shared::$n = 0;
    $return = [];

    return Shared::$n === 0;
}

function itemUnset(mixed $default): bool
{
    $return = $default;
    unset($default['a']);
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function deepUnset(mixed $default, string $k): bool
{
    $return = $default;
    unset($default[$k][$k]);
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function perhaps(mixed $default, bool $copy): bool
{
    $return = new Stamps();
    if ($copy) {
        $return = $default;
    }
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function perhapsWritten(mixed $default, bool $drop): bool
{
    $return = $default;
    if ($drop) {
        $default = null;
    }
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function referred(mixed $default): bool
{
    $return = $default;
    $name = &$default;
    $name = null;
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function captured(mixed $default): bool
{
    $drop = function () use (&$default): void {
        $default = null;
    };
    $return = $default;
    $drop();
    Shared::$n = 0;
    $return = 5;

    return Shared::$n === 0;
}

function both(mixed $default): bool
{
    $return = $default;
    $default = null;
    $return = null;

    return Shared::$n === 0;
}

function again(): bool
{
    $same = true;
    $return = null;
    foreach ([1, 2] as $_) {
        $value = make();
        Shared::$n = 0;
        $return = $value;
        $same = $same && Shared::$n === 0;
    }

    return $same;
}

function make(): mixed
{
    return new Stamps();
}
