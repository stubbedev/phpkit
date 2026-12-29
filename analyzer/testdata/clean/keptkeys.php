<?php

namespace KeptKeys;

class Keeper
{
    public mixed $first = null;
    private $untyped;

    /** @param array<string, int> $t */
    public function keep(array $t): bool
    {
        $this->first = array_key_first($t);
        return is_int($this->first);
    }

    /** @param array<string, int> $t */
    public function keepUntyped(array $t): void
    {
        $this->untyped = array_key_last($t);
    }

    public function isInt(): bool
    {
        return is_int($this->untyped);
    }
}

/** @param array<string, int> $t */
function kept(array $t): bool
{
    $k = array_key_first($t);
    return is_int($k);
}

/** @param array<string, int> $t */
function coalesced(array $t): bool
{
    $k = array_key_first($t) ?? 'none';
    return is_int($k);
}

/** @param array<string, int> $t */
function chosen(array $t, bool $first): bool
{
    $k = $first ? array_key_first($t) : 'none';
    return is_int($k);
}

/** @param array<string, int> $t */
function matched(array $t, int $which): bool
{
    $k = match ($which) {
        1 => key($t),
        default => 'none',
    };
    return is_int($k);
}

/** @param array<string, int> $t */
function copied(array $t): bool
{
    $found = false;
    foreach ($t as $k => $v) {
        $other = $k;
        $found = is_int($other);
    }
    return $found;
}

/** @param array<string, int> $t */
function afterLoop(array $t): bool
{
    $last = 'none';
    foreach ($t as $k => $v) {
        $last = $k;
    }
    return is_int($last);
}

/** @param array<string, int> $t */
function amongKeys(array $t): bool
{
    $keys = array_keys($t);
    return is_int($keys[0]);
}

/** @param array<string, int> $t */
function eachOfKeys(array $t): bool
{
    $keys = array_keys($t);
    $found = false;
    foreach ($keys as $key) {
        $found = is_int($key);
    }
    return $found;
}

/** @param array<string, int> $t */
function searched(array $t): bool
{
    $k = array_search(1, $t, true);
    return is_int($k);
}

/** @param array<string, int> $t */
function keyOf(array $t)
{
    return array_key_first($t);
}

/** @param array<string, int> $t */
function returned(array $t): bool
{
    return is_int(keyOf($t));
}

/** @param array<string, int> $t */
function compared(array $t): bool
{
    $k = array_key_first($t);
    return $k === 42;
}

/** @param array<string, int> $t */
function switched(array $t): bool
{
    $k = array_key_first($t);
    switch (true) {
        case is_string($k):
            return false;
        default:
            return true;
    }
}

/** @param array<string, int> $t */
function negated(array $t): bool
{
    $k = array_key_first($t);
    if ($k === null || is_string($k)) {
        return false;
    }
    return true;
}

/** @param array<string, int> $t */
function wide(array $t): int|string|null
{
    return array_key_first($t);
}

/** @param array<string, int> $t */
function mapped(array $t): bool
{
    return array_map(fn($k) => is_int($k), array_keys($t))[0];
}

/** @param array<string, int> $t */
function filtered(array $t): bool
{
    return array_filter($t, fn($k) => is_int($k), ARRAY_FILTER_USE_KEY) !== [];
}

/** @param array<string, int> $t */
function keysOf(array $t)
{
    foreach ($t as $k => $v) {
        yield $k;
    }
}

/** @param array<string, int> $t */
function yielded(array $t): bool
{
    $found = false;
    foreach (keysOf($t) as $k) {
        $found = is_int($k);
    }
    return $found;
}

/** @param array<string, int> $t */
function takenOut(array $t): bool
{
    $keys = array_filter(array_keys($t));
    return is_int(end($keys));
}

/** @param array<string, int> $t */
function filteredByName(array $t): bool
{
    return array_filter($t, 'is_int', ARRAY_FILTER_USE_KEY) !== [];
}

/** @param array<string, int> $t */
function filteredKeys(array $t): bool
{
    return array_filter(array_keys($t), 'is_int') !== [];
}

/** @param array<string, string> $t */
function walked(array $t): bool
{
    $found = false;
    array_walk($t, function ($value, $key) use (&$found): void {
        $found = $found || is_int($key);
    });
    return $found;
}

/** @param array<int, array<string, string>> $t */
function walkedWithin(array $t): bool
{
    $found = false;
    array_walk_recursive($t, function ($value, $key) use (&$found): void {
        $found = $found || is_int($key);
    });
    return $found;
}

/** @param array<string, string> $t */
function filteredByBoth(array $t): bool
{
    return array_filter($t, fn($value, $key) => is_int($key), ARRAY_FILTER_USE_BOTH) !== [];
}

/** @param array<string, string> $t */
function sortedByKey(array $t): bool
{
    $found = false;
    uksort($t, function ($x, $y) use (&$found): int {
        $found = $found || is_int($x) || is_int($y);
        return 0;
    });
    return $found;
}

/** @param array<string, string> $t */
function reducedKeys(array $t): bool
{
    return array_reduce(array_keys($t), fn($found, $key) => $found || is_int($key), false);
}
