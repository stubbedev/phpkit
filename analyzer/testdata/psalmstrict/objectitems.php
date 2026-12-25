<?php

namespace ObjectItems;

/**
 * @template T
 * @param array<string, T>|\ArrayAccess<string, T>|null $items
 * @return list<T>
 */
function item(array|\ArrayAccess|null $items, string $key): array
{
    if (!isset($items[$key])) {
        return [];
    }

    return [$items[$key]];
}

/** @param array<string, int>|null $items */
function plain(?array $items, string $key): int
{
    return isset($items[$key]) ? $items[$key] : 0;
}

/** @param \ArrayObject<string, int|null> $items */
function counted(\ArrayObject $items, string $key): int
{
    return isset($items[$key]) ? $items[$key] : 0;
}

/** @param \ArrayObject<string, int|string> $items */
function typed(\ArrayObject $items, string $key): int
{
    if (is_int($items[$key])) {
        return $items[$key];
    }

    return 0;
}

class Keyed implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool
    {
        return $offset === 'a';
    }

    public function offsetGet(mixed $offset): ?int
    {
        return random_int(0, 1) === 0 ? null : 1;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

function own(Keyed $items): int
{
    return isset($items['a']) ? $items['a'] : 0;
}
