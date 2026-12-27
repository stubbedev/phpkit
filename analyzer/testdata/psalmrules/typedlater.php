<?php

declare(strict_types=1);

namespace TypedLater;

final class Statements
{
    /** @psalm-assert int $value */
    private static function number(mixed $value): void
    {
        if (!is_int($value)) {
            throw new \InvalidArgumentException('no number');
        }
    }

    public function asserted(mixed $value): void
    {
        $tested = $value;
        assert(is_int($tested));
        $declared = $value;
        self::number($declared);
        $left = $value;
        strlen('a');
    }

    public function either(mixed $value): void
    {
        $either = $value;
        is_int($either) || assert(is_string($either));
        $neither = $value;
        is_int($neither) || strlen('a');
    }

    public function rederived(mixed $value, bool $on, string $text): void
    {
        if (!$value) {
            return;
        }
        $a = 1;
        $b = 2;
        $c = 3;
        $d = 4;
        $e = 5;
        $f = 6;
        $g = 7;
        $h = 8;
        $truthy = $value;
        $i = 9;
        $j = 10;
        $k = 11;
        $l = 12;
        $m = 13;
        $n = 14;
        $o = 15;
        $p = 16;
        if (!$on || !($made = strlen($text))) {
            return;
        }
        echo $made;
    }

    public function untouched(mixed $value, bool $on, string $text): void
    {
        if (!$value) {
            return;
        }
        $truthy = $value;
        if (!$on || !strlen($text)) {
            return;
        }
        echo $text;
    }

    /** @param list<int> $rows */
    public function walked(array $rows): void
    {
        foreach ($rows as &$row) {
            $row++;
        }
        $other = 1;
        $row = $other;
    }
}
