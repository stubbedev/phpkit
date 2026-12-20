<?php

namespace App\LambdaThrows;

final class L
{
    public static function arrowThrown(): int
    {
        $f = fn (): int => throw new \RuntimeException();
        return $f();
    }

    public static function closureThrown(): int
    {
        $f = function (): int {
            throw new \RuntimeException();
        };
        return $f();
    }

    public static function callsThrowing(): int
    {
        $f = fn (): int => self::thrower();
        return $f();
    }

    /** @throws \RuntimeException */
    public static function thrower(): int
    {
        return 1;
    }

    /** @param pure-Closure(): int $f */
    public static function docClosure(\Closure $f): int
    {
        return $f();
    }
}

function run(): void
{
    L::arrowThrown();
    L::closureThrown();
    L::callsThrowing();
    L::docClosure(fn (): int => 1);
}
