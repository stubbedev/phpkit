<?php

namespace Checks\LentValues;

use function PHPStan\dumpType;

function named(int &$v): void
{
    $v = 1;
}

/** @param array<string, int> $map */
function undecided(array $map, callable $given): void
{
    $a = $map;
    array_walk($a, fn (&$v) => $v = [$v]);
    dumpType($a);

    $a = $map;
    array_walk($a, named(...));
    dumpType($a);

    $a = $map;
    array_walk($a, 'Checks\LentValues\named');
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $v = 'kept'; unset($v); $v = 1; });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $other = 1; $v = 'kept'; $v = &$other; });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $v = 'kept'; foreach ([1] as &$v) { } });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $v = 'kept'; static $v; });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $v = 'kept'; global $v; });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): iterable { $v = 'never'; yield 1; });
    dumpType($a);

    $a = $map;
    array_walk($a, function (&$v): void { $set = function () use (&$v): void { $v = 'inner'; }; $set(); });
    dumpType($a);

    $f = function (&$v): void { $v = 'held'; };
    $a = $map;
    array_walk($a, $f);
    dumpType($a);

    $nested = [$map];
    array_walk_recursive($nested, function (&$v): void { $v = 'leaf'; });
    dumpType($nested);
}

/** @param array{a: array{int}, b: array{string}} $rows */
function sameValues(array $rows): void
{
    foreach ($rows as &$row) {
        $row = $rows['a'];
    }
    unset($row);
    dumpType($rows);
}
