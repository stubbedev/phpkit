<?php

namespace Inspect;

/**
 * @param list<string> $list
 * @param array<string, int> $map
 * @param non-empty-array<string, int> $filled
 * @param \Iterator<string, int> $iterator
 */
function builtins(array $list, array $map, array $filled, \Iterator $iterator, string $text, $unknown): void
{
    $found = array_search('x', $list);
    $decoded = base64_decode($text);
    $strictly = base64_decode($text, true);
    $counted = count_chars($text, 3);
    $counts = count_chars($text);
    $pieces = preg_split('/,/', $text, -1, PREG_SPLIT_NO_EMPTY);
    $offsets = preg_split('/,/', 'a,b', -1, PREG_SPLIT_OFFSET_CAPTURE);
    $ord = mb_ord($text, 'UTF-8');
    $copied = iterator_to_array($iterator);
    $values = iterator_to_array($iterator, false);
    $first = array_key_first($map);
    $last = array_key_last($filled);
    $replaced = str_replace('a', 'b', $unknown);
}

/**
 * @param non-empty-string $name
 * @param non-empty-list<non-empty-string> $parts
 * @param list<string> $words
 */
function strings(string $name, array $parts, array $words, string $text): void
{
    $lower = strtolower($name);
    $upper = strtoupper('Hello');
    $first = ucfirst($name);
    $titled = ucwords('hello big world');
    $split = explode('\\', $name);
    $limited = explode(',', $text, -1);
    $joined = implode('\\', $parts);
    $glued = implode(',', $words);
}

/**
 * @template T of int
 * @param T $value
 * @return T
 */
function defaulted(int $value = 5): int
{
    return $value;
}

function matches(string $text): void
{
    preg_match('/x/', $text, $plain);
    preg_match('/x/', $text, $offsets, PREG_OFFSET_CAPTURE);
    $five = defaulted();
}
