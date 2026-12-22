<?php

namespace Inspect\ArraySets;

final class Keys
{
    public const NINE = ['a' => 1, 'b' => 2, 'c' => 3];
}

/**
 * @param array<string, int> $map
 * @param array<int, 'a'|'z'> $some
 * @param array{a: int, b?: int} $partial
 * @param array{a: int, ...} $open
 */
function compared(array $map, array $some, array $partial, array $open, string $name): void
{
    $keys = array_keys(Keys::NINE);
    $two = ['a' => 1, 'b' => 9];
    $missing = array_diff($keys, array_keys($two));
    $none = array_diff(array_keys($two), $keys);
    $byKey = array_diff_key(Keys::NINE, $two);
    $byBoth = array_diff_assoc(Keys::NINE, $two);
    $shared = array_intersect($keys, ['b', 'c', 'q']);
    $sharedKeys = array_intersect_key(Keys::NINE, $two, ['b' => 0]);
    $sharedBoth = array_intersect_assoc(Keys::NINE, $two);
    $perhaps = array_diff($keys, $some);
    $unknown = array_diff($keys, [$name]);
    $lessPartial = array_diff_key(Keys::NINE, $partial);
    $lessOpen = array_diff_key(Keys::NINE, $open);
    $lessMap = array_diff_key(Keys::NINE, $map);
    $ofMap = array_diff_key($map, $two);
    $ofPartial = array_diff_key($partial, ['a' => 1]);
    $asText = array_diff([1, 2, 1.5, true, null], ['1', '1.5', '']);
    $spread = array_diff($keys, ...[$keys]);
}
