<?php

namespace App\CoalescedOffsetValues;

/**
 * @implements \ArrayAccess<int, int>
 */
final class Counts implements \ArrayAccess
{
    /** @param int $offset */
    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    /** @param int $offset */
    public function offsetGet(mixed $offset): int
    {
        return 1;
    }

    /**
     * @param int|null $offset
     * @param int $value
     */
    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    /** @param int $offset */
    public function offsetUnset(mixed $offset): void
    {
    }
}

function wrongValue(Counts $counts): void
{
    $counts[0] ??= 'none';
}

function rightValue(Counts $counts): void
{
    $counts[0] ??= 5;
}
