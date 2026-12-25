<?php

declare(strict_types=1);

namespace ReadKeys;

function shown(int|string $key): string
{
    return (string) $key;
}

/**
 * @template K
 * @template V
 * @param array<K, V> $values
 * @return list<string>
 */
function walked(array $values): array
{
    $shown = [];
    foreach ($values as $key => $value) {
        $shown[] = shown($key) . $key . "$key" . gettype($value);
        if (is_string($key)) {
            $shown[] = str_repeat('a', strlen($key));
        } else {
            $shown[] = shown($key + 1);
        }
    }
    foreach (array_keys($values) as $key) {
        $shown[] = shown($key);
    }
    $first = array_key_first($values);
    if ($first !== null) {
        $shown[] = shown($first);
    }
    $found = array_search(1, $values, true);
    if ($found !== false) {
        $shown[] = shown($found);
    }

    return $shown;
}

/**
 * @template K
 * @template V
 * @param array<K, V> $values
 * @param callable(V, K): bool $keep
 * @return array<K, V>
 */
function kept(array $values, callable $keep): array
{
    $kept = [];
    foreach ($values as $key => $value) {
        if ($keep($value, $key)) {
            $kept[$key] = $value;
        }
    }

    return $kept;
}

/**
 * @template K
 * @param array<K, int> $values
 * @return \Generator<K, int>
 */
function yielded(array $values): \Generator
{
    foreach ($values as $key => $value) {
        yield $key => $value;
    }
}

/**
 * @template K
 * @param array<K, int> $values
 */
function impossible(array $values): void
{
    foreach ($values as $key => $value) {
        if (is_object($key)) {
            echo $value;
        }
        if ($key === null) {
            echo $value;
        }
    }
}

/**
 * @template K
 * @param iterable<K, int> $values
 */
function unread(iterable $values): void
{
    foreach ($values as $key => $value) {
        echo shown($key), $value;
    }
}
