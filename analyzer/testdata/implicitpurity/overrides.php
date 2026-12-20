<?php

namespace App\Overrides;

class Base
{
    public static function plain(): int
    {
        return 1;
    }

    /** @phpstan-impure */
    public static function marked(): int
    {
        return 1;
    }

    /** @throws \RuntimeException */
    public static function throwing(): int
    {
        return 1;
    }

    /** @return void */
    public static function nothing()
    {
    }
}

interface Shape
{
    /** @phpstan-impure */
    public function area(): int;

    public function side(): int;
}

final class Square extends Base implements Shape
{
    public static function plain(): int
    {
        return 2;
    }

    public static function marked(): int
    {
        return 2;
    }

    public static function throwing(): int
    {
        return 2;
    }

    public static function nothing()
    {
        return 2;
    }

    public function area(): int
    {
        return 4;
    }

    public function side(): int
    {
        return 2;
    }
}

function run(Square $s): void
{
    Square::plain();
    Square::marked();
    Square::throwing();
    Square::nothing();
    $s->area();
    $s->side();
}
