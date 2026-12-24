<?php

namespace App\AssignedReferences;

use function PHPStan\dumpType;

class Point
{
    public ?int $x = null;
}

/** @param array<string, int> $counts */
function indexed(array $counts): int
{
    $key = 'a';
    $other = &$key;
    if (isset($counts[$key])) {
        $other = 'b';
        dumpType($key);

        return $counts[$key];
    }

    return 0;
}

function throughTheReference(Point $point, Point $next): void
{
    $held = &$point;
    if ($point->x === null) {
        return;
    }
    dumpType($point->x);
    $held = $next;
    dumpType($point->x);
    dumpType($held->x);
}

function throughTheVariable(Point $point, Point $next): void
{
    $held = &$point;
    if ($held->x === null) {
        return;
    }
    $point = $next;
    dumpType($point->x);
    dumpType($held->x);
}

/** @return array{Point, Point, Point} */
function several(Point $point, Point $next): array
{
    $first = &$point;
    $second = &$point;
    if ($first->x === null || $second->x === null) {
        return [$first, $second, $point];
    }
    $point = $next;
    dumpType($first->x);
    dumpType($second->x);

    return [$first, $second, $point];
}
