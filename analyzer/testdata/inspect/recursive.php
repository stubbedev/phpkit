<?php

namespace Inspect\Recursive;

/**
 * @phpstan-type Tree array<string, Tree|int>
 * @phpstan-type Pair array{left: Pair|null, value: int}
 */
final class Trees
{
    /** @param Tree $tree */
    public function read(array $tree): void
    {
        $leaf = $tree['a'];
        foreach ($tree as $key => $value) {
            $each = $value;
        }
        ['a' => $named] = $tree;
        $values = array_values($tree);
        $tree['c'] = 1;
        $written = $tree;
    }

    /** @param Pair $pair */
    public function pair(array $pair): void
    {
        $left = $pair['left'];
        $value = $pair['value'];
    }
}
