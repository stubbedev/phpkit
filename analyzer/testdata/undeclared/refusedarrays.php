<?php

namespace Undeclared\RefusedArrays;

/** @param list<int>|null $list
 *  @param array<string, float>|int|null $map */
function computed($list, $map)
{
    $reversed = array_reverse($list);
    $values = array_values($map);
    $keys = array_keys($map);
    $last = array_pop($list);
}

/** @param list<int>|null $list */
function caught($list)
{
    try {
        $reversed = array_reverse($list);
    } catch (\TypeError $e) {
        $left = $list;
    }
}

computed([1, 2], ['a' => 1.5]);
caught(null);
