<?php

namespace App\ArrayAccessReads;

/** @implements \ArrayAccess<int, int> */
final class Counts implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetGet(mixed $offset): int
    {
        return 1;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

function takes(int $count): void
{
    echo $count;
}

/** @param \ArrayAccess<int, int> $counts */
function read(\ArrayAccess $counts): void
{
    takes($counts[0]);
    echo $counts[0][1];
    $counts[0][1] = 3;
}

/**
 * @param \ArrayAccess<int, int> $counts
 * @param \ArrayAccess<int, array<int, int>> $rows
 */
function written(\ArrayAccess $counts, \ArrayAccess $rows, Counts $own): void
{
    $counts[0] = 3;
    if (isset($counts[0])) {
        echo 1;
    }
    echo $counts[0] ?? 'x';
    $rows[0][1] = 3;
    if (isset($rows[0])) {
        echo 1;
    }
    if (isset($rows[0][1])) {
        echo 1;
    }
    $own[0] = 3;
    if (isset($own[0])) {
        echo 1;
    }
    echo $own[0] ?? 2;
}
