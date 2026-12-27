<?php

namespace Agreed\ClosureStatics;

return [
    'unwritten' => static function (int $number): string {
        static $words = [0 => 'a', 1 => 'b'];
        return $words[$number % 2] ?? 5;
    },
    'nested' => static function (string $case, int $index): ?string {
        static $words = ['one' => ['x', 'y'], 'two' => ['z']];
        return $words[$case][$index] ?? null;
    },
    'written' => static function (int $number): string {
        static $seen = [];
        $seen[$number] = 'a';
        return $seen[$number];
    },
    'counted' => static function (): string {
        static $count = 0;
        $count++;
        return $count;
    },
];
