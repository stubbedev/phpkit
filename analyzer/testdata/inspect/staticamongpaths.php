<?php

namespace Inspect\StaticAmongPaths;

final class Counter
{
    /** @var array<int, int>|null */
    private static ?array $seen = null;

    /** @param array<int, int|string> $items */
    public function count(array $items): void
    {
        if (self::$seen === null || !isset(self::$seen[1]) || !is_int($items[0]) || !is_int($items[1]) || !is_int($items[2])
            || !is_int($items[3]) || !is_int($items[4]) || !is_int($items[5]) || !is_int($items[6]) || !is_int($items[7])
            || !is_int($items[8]) || !is_int($items[9]) || !is_int($items[10]) || !is_int($items[11]) || !is_int($items[12])
            || !is_int($items[13]) || !is_int($items[14]) || !is_int($items[15]) || !is_int($items[16])) {
            return;
        }
        $before = self::$seen;
        $this->forget();
        $after = self::$seen;
        $item = $items[16];
    }

    private function forget(): void
    {
        self::$seen = self::$seen === null ? [1 => 1] : null;
    }

    public static function fill(): void
    {
        self::$seen = [1 => 1];
    }
}

Counter::fill();
(new Counter())->count(range(0, 16));
