<?php
namespace ObjectParts;

/** @implements \ArrayAccess<int, int> */
final class Stack implements \ArrayAccess
{
    public function offsetGet(mixed $offset): int
    {
        echo 'read';

        return 1;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

interface Named
{
}

/**
 * @param \ArrayObject<int, string>&Named $names
 * @param \ArrayAccess<int, mixed>&Named $rows
 */
function intersected($names, $rows): void
{
    \PHPStan\dumpType($names[0]);
    \PHPStan\dumpType($rows[0]);
    [$name] = $names;
    \PHPStan\dumpType($name);
}

function called(callable $given): string
{
    if ($given[0] instanceof \Countable) {
        return "{$given[1]}";
    }

    return '';
}

/** @param array<mixed> $given */
function destructured(Stack $stack, array $given): void
{
    [$first, $second] = $stack;
    \PHPStan\dumpType($first + $second);
    [[$first]] = [$stack];
    \PHPStan\dumpType($first);
    foreach ([$stack] as [$first]) {
        \PHPStan\dumpType($first);
    }
    if (is_callable($given)) {
        [$first, $second] = $given;
        \PHPStan\dumpType($first);
        \PHPStan\dumpType($second);
    }
}
