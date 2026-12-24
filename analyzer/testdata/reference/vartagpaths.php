<?php

namespace Vartagpaths;

class Box
{
    /** @var array<string, list<int>> */
    public array $items = [];

    public ?Box $next = null;
}

function assigned(Box $b): Box
{
    /** @var array<string, non-empty-list<int>> $b->items */
    $b->items = [];
    foreach ($b->items as $list) {
        echo $list[0];
    }

    return clone $b;
}

function read(Box $b): int
{
    /** @var list<string> $b->items */
    return count($b->items);
}

/** @param array<string, mixed> $a */
function offset(array $a): string
{
    /** @var string $a['k'] */
    echo 1;

    return $a['k'];
}

function nested(Box $b): Box
{
    /** @var Box $b->next */
    echo 1;

    return $b->next;
}

function described(Box $b): Box
{
    /** @var Box $b -> next is not part of the name */
    return $b;
}

function renamed(int $x): string
{
    $kept = new \RuntimeException();
    /** @var \RuntimeException $kept */
    echo $kept->getMessage();
    /** @var string $x */
    return $x;
}
