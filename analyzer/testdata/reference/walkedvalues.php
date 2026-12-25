<?php

namespace WalkedValues;

use function PHPStan\dumpType;

/**
 * @param array<string, int> $map
 * @param list<string> $list
 * @param array{a: int, b?: string} $shape
 * @param non-empty-array<int, int> $some
 */
function literals(array $map, array $list, array $shape, array $some): void
{
    $a = $map;
    array_walk($a, function (&$v): void { $v = (string) $v; });
    dumpType($a);

    $a = $list;
    array_walk($a, function (&$v, $k): void { $v = $k; });
    dumpType($a);

    $a = $shape;
    array_walk($a, function (&$v): void { $v = 1.5; });
    dumpType($a);

    $a = $some;
    array_walk($a, static function (int &$v): void {
        if ($v > 3) {
            $v = 'x';
        }
    });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void {
        if ($v > 3) {
            $v = 'big';
            return;
        }
        $v = null;
    });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v, $k, $extra): void { $v = $extra; }, 2.5);
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $r = &$v; $r = 'z'; });
    dumpType($a);

    $a = $map;
    array_walk(callback: function (&$v): void { $v = true; }, array: $a);
    dumpType($a);

    $a = $map;
    array_walk($a, function ($v): void { $v = 'copy'; });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { echo $v; });
    dumpType($a);

    $a = [];
    array_walk($a, function (&$v): void { $v = 1; });
    dumpType($a);
}

/** @param array<string, array{n: int}> $rows */
function nested(array $rows): void
{
    array_walk($rows, function (&$row, string $name): void { $row['name'] = $name; });
    dumpType($rows);
}
