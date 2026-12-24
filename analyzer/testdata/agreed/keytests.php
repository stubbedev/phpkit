<?php
namespace KeyTests;
/**
 * @param array{a: int, b?: int} $shape
 * @param array{a: int, ...} $open
 * @param array<string, int> $byName
 * @param array{a: int}|array{a: int, c: int} $either
 * @param array{a: int}|array{b: int} $one
 * @param 'a'|'b' $name
 * @param array{0: int} $first
 * @param list<int> $list
 */
function f(array $shape, array $open, array $byName, array $either, array $one, string $name, array $first, array $list): void {
    if (array_key_exists('a', $shape)) { echo 1; }
    if (array_key_exists('b', $shape)) { echo 1; }
    if (array_key_exists('z', $shape)) { echo 1; }
    if (!array_key_exists('a', $open)) { echo 1; }
    if (array_key_exists('z', $open)) { echo 1; }
    if (array_key_exists(1, $byName)) { echo 1; }
    if (array_key_exists('a', $either)) { echo 1; }
    if (array_key_exists('a', $one)) { echo 1; }
    if (array_key_exists($name, $shape)) { echo 1; }
    if (array_key_exists('0', $first)) { echo 1; }
    if (array_key_exists('x', $list)) { echo 1; }
    if (key_exists('a', $shape)) { echo 1; }
    while (array_key_exists('z', $shape)) { echo 1; }
}
