<?php

namespace App\StaticKeys;

final class Cursor
{
    public const FIRST = 0;

    public static int $at = 0;

    public static int $seen = 0;

    public static function advance(): void
    {
        self::$at++;
    }
}

final class Reader
{
    public static int $at = 0;

    /** @param array<int, int|string> $items */
    public function assigned(array $items): int
    {
        if (is_int($items[self::$at])) {
            self::$at = 4;

            return $items[self::$at];
        }

        return 0;
    }

    /** @param array<int, int|string> $items */
    public function elsewhere(array $items): int
    {
        if (is_int($items[Cursor::$at])) {
            Cursor::$at = 4;

            return $items[Cursor::$at];
        }

        return 0;
    }

    /** @param array<int, int|string> $items */
    public function own(array $items): int
    {
        if (is_int($items[self::$at])) {
            self::move();

            return $items[self::$at];
        }

        return 0;
    }

    /** @param array<int, int|string> $items */
    public function kept(array $items): int
    {
        if (is_int($items[self::$at])) {
            return $items[self::$at];
        }

        return 0;
    }

    /** @param array<int, int|string> $items */
    public function besides(array $items): int
    {
        if (is_int($items[Cursor::$at])) {
            Cursor::$seen = 4;

            return $items[Cursor::$at];
        }

        return 0;
    }

    /** @param array<int, int|string> $items */
    public function constant(array $items): int
    {
        if (is_int($items[Cursor::FIRST])) {
            Cursor::advance();

            return $items[Cursor::FIRST];
        }

        return 0;
    }

    private static function move(): void
    {
        self::$at++;
    }
}
