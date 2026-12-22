<?php

/** @param list<array{int, string}> $rows */
function stepsOnce(array $rows, int $j): array
{
    $n = 1;
    $rows[$n++ + $j]['0'] = 1;
    $nested = $n;
    $n = 1;
    $built = [];
    $built['a'][$n++]['r'] = 1;
    $deep = $n;
    $n = 1;
    $built[$n++]['q'] ??= 1;
    $coalesced = $n;
    $n = 1;
    $numbers = [1, 2, 3];
    $numbers[$n++] .= 'a';
    $numbers[$n++]--;
    $compound = $n;
    unset($numbers[$n++]);
    $n = 1;
    $found = isset($numbers[$n++]) ? $n : 0;
    $n = 1;
    $grown = isset($numbers[$n += 2]) ? 0 : $n;
    $n = 1;
    $ordered = [[1], [2], 3];
    $ordered[$n++][] = $n;
    $i = 0;
    while ($i++ < 3) {
    }

    return [$nested, $deep, $coalesced, $compound, $found, $grown, $ordered, $i];
}
