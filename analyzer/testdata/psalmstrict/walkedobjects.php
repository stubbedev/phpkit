<?php

namespace PsalmStrict\WalkedObjects;

final class Point
{
    public int $x = 1;
}

final class Walks
{
    /** @param array<string, int> $list */
    public function walk(Point $point, object $any, array $list): void
    {
        array_walk($point, static function (int $value, string $name): void {
            echo $value, $name;
        });
        array_walk($any, static function (int $value, string $name): void {
            echo $value, $name;
        });
        array_walk($list, static function (string $value, string $name): void {
            echo $value, $name;
        });
    }
}
