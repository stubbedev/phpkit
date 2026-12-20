<?php

namespace App\Lambdas;

final class L
{
    public static function arrowPure(): int
    {
        $f = fn (): int => 1;
        return $f();
    }

    public static function arrowUnused(): int
    {
        $f = fn (): int => print 'x';
        return 1;
    }

    public static function arrowCalledImpure(): int
    {
        $f = fn (): int => print 'x';
        return $f();
    }

    public static function closureUnused(): int
    {
        $f = function (): int {
            echo 'x';
            return 1;
        };
        return 1;
    }

    public static function closureThrows(): int
    {
        $f = function (): int {
            throw new \RuntimeException();
        };
        return 1;
    }

    public static function arrowThrows(): int
    {
        $f = fn (): int => throw new \RuntimeException();
        return 1;
    }

    public static function byRefUse(): int
    {
        $x = 1;
        $f = function () use (&$x): int {
            return $x;
        };
        return $x;
    }

    public static function staticClosure(): int
    {
        $f = static fn (int $a): int => $a * 2;
        return $f(2);
    }
}

function run(): void
{
    L::arrowPure();
    L::arrowUnused();
    L::arrowCalledImpure();
    L::closureUnused();
    L::closureThrows();
    L::arrowThrows();
    L::byRefUse();
    L::staticClosure();
}
