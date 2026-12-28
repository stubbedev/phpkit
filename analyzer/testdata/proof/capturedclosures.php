<?php

declare(strict_types=1);

namespace CapturedClosures;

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

final class Later
{
    /** @param callable(): mixed $then */
    public function __construct(private mixed $then) {}

    public function wait(): mixed
    {
        return ($this->then)();
    }
}

final class Now
{
    /** @param callable(): mixed $then */
    public function __construct(callable $then)
    {
        $then();
    }
}

function recursive(Stamps $held): bool
{
    Shared::$n = 0;
    $walk = function (int $n) use (&$walk, $held): int {
        return $n === 0 ? 0 : $walk($n - 1);
    };

    return Shared::$n === 0 && $walk(2) === 0;
}

function promised(): bool
{
    Shared::$n = 0;
    $held = new Stamps();
    $later = new Later(function () use (&$later, $held): mixed {
        return $later;
    });

    return Shared::$n === 0;
}

function replaced(): bool
{
    $held = new Stamps();
    $walk = function () use (&$walk, $held): int {
        return 1;
    };
    unset($held);
    Shared::$n = 0;
    $walk = null;

    return Shared::$n === 0;
}

function again(): bool
{
    $same = true;
    foreach ([1, 2] as $_) {
        $held = new Stamps();
        Shared::$n = 0;
        $walk = function () use (&$walk, $held): int {
            return 1;
        };
        $same = $same && Shared::$n === 0;
    }

    return $same;
}

function writtenWithin(): bool
{
    Shared::$n = 0;
    $now = new Now(function () use (&$now): void {
        $now = new Stamps();
    });

    return Shared::$n === 0;
}
