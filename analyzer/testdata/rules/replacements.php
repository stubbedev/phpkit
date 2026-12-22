<?php

namespace Rules\Replaces;

/**
 * @param array{string, string} $two
 * @param array{0: string, 1?: string} $some
 * @param list<string> $list
 * @param non-empty-list<string> $full
 */
function replaces(string $s, array $two, array $some, array $list, array $full): void
{
    echo str_replace(['a', 'b'], ['c'], $s);
    echo str_replace(['a', 'b'], [], $s);
    echo str_replace(['a', 'b'], 'c', $s);
    echo str_replace(['a', 'b'], ['c', 'd'], $s);
    echo str_ireplace($two, ['c'], $s);
    echo preg_replace(['/a/', '/b/', '/c/'], ['c', 'd'], $s);
    echo preg_filter(['/a/', '/b/'], ['c'], $s);
    echo str_replace($some, ['c'], $s);
    echo str_replace($two, $some, $s);
    echo str_replace(['a', 'b', 'c'], $some, $s);
    echo str_replace($list, ['c'], $s);
    echo str_replace(replace: ['c'], search: ['a', 'b'], subject: $s);
    echo str_replace($full, ['a'], $s);
}
