<?php

namespace Undeclared\DeclaredUnions;

final class Unions
{
    public static function handed($a, $ok)
    {
        return $ok ? $a : false;
    }

    public static function same($a)
    {
        return $a;
    }

    public static function wrapped($a)
    {
        return ['held' => $a];
    }

    private static function declared(bool $some): array|string
    {
        return $some ? 'words' : [];
    }

    public static function through($some)
    {
        return self::declared($some > 0);
    }

    public static function chosen($some)
    {
        if ($some) {
            return 1;
        }

        return null;
    }

    /** @param array<string>|string $x */
    public function one(array|string $x): string|false
    {
        return self::handed($x, true);
    }

    /** @param array<string>|string $x */
    public function two(array|string $x): string
    {
        return self::same($x);
    }

    public function three(): string
    {
        return self::through(1);
    }

    /** @param array<string>|string $x */
    public function four(array|string $x): string
    {
        return $x;
    }

    /** @param array<string>|string $x */
    public function five(array|string $x): string
    {
        return self::wrapped($x)['held'];
    }

    public function six(int $x): int
    {
        return self::handed($x, true);
    }

    public function seven(): int
    {
        return self::chosen(1);
    }
}

function returnsUnions()
{
    $one = (new Unions())->one('a');
    $two = (new Unions())->two('a');
    $three = (new Unions())->three();
    $five = (new Unions())->five('a');
    $six = (new Unions())->six(1);
    $seven = (new Unions())->seven();
}
