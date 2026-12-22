<?php

namespace App\Implicit\NestedOffsetWrites;

/**
 * @param array<string, int> $ints
 * @param array{a: int, b?: array{c: int}} $shape
 * @param array<string, array<string, int>> $nested
 */
function write(array $ints, array $shape, array $nested, string $key, string $text): void
{
    $x = $ints; $x['k']['z']['y'] = 1;
    $x = []; $x['a']['b'] = 1;
    $x = []; $x[$key]['b'] = 1;
    $x = []; $x['a'][] = 1;
    $x = $shape; $x['q']['b'] = 1;
    $x = $shape; $x['b']['c'] = 1;
    $x = $nested; $x[$key]['b'] = 1;
    $x = ['a' => []]; $x['a']['b'] = 1;
    $x = null; $x['a']['b'] = 1;
    $x = 5; $x['a']['b'] = 1;
    $x = $text; $x['a']['b'] = 1;
    $created['a']['b'] = 1;
}
