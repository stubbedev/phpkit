<?php

namespace Inspect;

/**
 * @param \ArrayAccess<string, int> $bag
 * @param list<array{int, array{string}}> $rows
 */
function written(\ArrayAccess $bag, array $rows): void
{
    $bag['a'] = 1;
    $bag[] = 2;
    $list = [1];
    $list[] = 2;
    [$a, [$b]] = [1, ['x']];
    foreach ($rows as [$n, [$s]]) {
        echo $n, $s;
    }
    ['k' => $k] = ['k' => true];
}
