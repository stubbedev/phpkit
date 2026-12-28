<?php

namespace GivenItems;

/** @return array{int, int} */
function besideCopies(int $n): array
{
    $v = 1;
    $b = [&$v];
    $x = $n > 0 ? $b : [];
    $listed = array_values([5 => $b]);
    $merged = array_merge([$b], []);
    $q = &$x[0];
    $q = 'text';
    return [$listed[0][0], $merged[0][0]];
}

function calledLater(): int
{
    $v = 1;
    $b = [&$v];
    $later = function () use ($b): array {
        return $b;
    };
    $v = 'text';
    return $later()[0];
}

function writtenByCallback(): int
{
    $v = 1;
    $b = [&$v];
    array_map(function (array $items): int {
        $items[0] = 'text';
        return 1;
    }, [$b]);
    return $v;
}

function besideOwnItems(int $n): int
{
    $v = 1;
    $b = [$v];
    $x = $n > 0 ? $b : [];
    $listed = array_values([5 => $b]);
    $x[0] = 'text';
    return $listed[0][0];
}

function releasedFirst(int $n): int
{
    $v = 1;
    $b = [&$v];
    unset($v);
    $x = $n > 0 ? array_reverse([1, 2]) : [3];
    $x[0] = 'text';
    return $b[0];
}

function counted(): int
{
    $v = 1;
    $b = [&$v];
    $added = array_map(fn (int $item): int => $item + 1, [2, 3]);
    $added[0] = 'text';
    return $v + count($b);
}
