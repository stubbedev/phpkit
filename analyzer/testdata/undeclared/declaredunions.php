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

    public static function throughEither($some)
    {
        return $some ? self::declared(true) : null;
    }

    public static function throughVariable($some)
    {
        $held = self::declared($some > 0);

        return $held;
    }

    public static function chosenVariable($some)
    {
        $held = null;
        if ($some) {
            $held = 1;
        }

        return $held;
    }

    public static function chosenTernary($some)
    {
        return $some ? 1 : null;
    }

    public static function chosenMatch($some)
    {
        return match (true) {
            $some > 0 => 1,
            default => null,
        };
    }

    public static function replaced($text)
    {
        return str_replace('a', 'b', $text);
    }

    public static function opened()
    {
        return fopen('php://memory', 'r');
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

    public function eight(): ?string
    {
        return self::throughEither(1);
    }

    public function nine(): string
    {
        return self::throughVariable(1);
    }

    public function ten(): int
    {
        return self::chosenVariable(1) + self::chosenTernary(1) + self::chosenMatch(1);
    }

    public function eleven(): string
    {
        return self::replaced('a');
    }

    public function twelve(): int
    {
        return ftell(self::opened());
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
    $eight = (new Unions())->eight();
    $nine = (new Unions())->nine();
    $ten = (new Unions())->ten();
    $eleven = (new Unions())->eleven();
    $twelve = (new Unions())->twelve();
}
