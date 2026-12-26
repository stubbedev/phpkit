<?php
namespace DsMapKeys;

use Ds\Map;

function literal(): array
{
    return (new Map([-5 => 'a', 4294967299 => 'b', 'c' => 'd']))->toArray();
}

/** @param array<int, string> $a */
function ints(array $a): array
{
    return (new Map($a))->toArray();
}

/** @param array<negative-int, string> $a */
function negative(array $a): array
{
    return (new Map($a))->toArray();
}

/** @param array<int<0, 9>, string> $a */
function small(array $a): array
{
    return (new Map($a))->toArray();
}

/** @param Map<string, int> $m */
function merged(Map $m): array
{
    return $m->merge([-1 => 2])->toArray();
}

/** @param Map<negative-int, int> $m */
function put(Map $m): array
{
    $m->put(-1, 2);
    return $m->toArray();
}
