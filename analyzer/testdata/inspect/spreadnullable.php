<?php

namespace Inspect\SpreadNullable;

/** @template T
 *  @param T ...$each
 *  @return T */
function first(mixed ...$each): mixed
{
    return $each[0];
}

/** @param list<int>|null $list */
function literals(?array $list): void
{
    $copied = [...$list];
    $behind = ['a', ...$list];
}

/** @param list<int>|int $list */
function numberOrList(array|int $list): void
{
    $copied = [...$list];
}

/** @param array<string, int>|null $map
 *  @param \ArrayObject<int, string>|null $object */
function otherIterables(?array $map, ?\ArrayObject $object): void
{
    $keyed = [...$map];
    $unpacked = [...$object];
}

/** @param array{int, string}|null $pair */
function shapes(?array $pair): void
{
    $three = [...$pair, 1.5];
}

/** @param list<int>|null $more
 *  @param list<string> $list */
function added(?array $more, array $list): void
{
    $front = $list;
    array_push($list, ...$more);
    $pushed = $list;
    array_unshift($front, ...$more);
    $unshifted = $front;
    $given = first(...$more);
}

literals([1, 2]);
literals([]);
numberOrList([1]);
otherIterables(['a' => 1], new \ArrayObject(['b']));
shapes([1, 'b']);
added([1], ['a']);
