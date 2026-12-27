<?php

namespace Issues\UnpackedDefaults;

/**
 * @template T
 * @param T $x
 * @return T
 */
function first(mixed $x = null): mixed
{
    return $x;
}

/** @return ($x is null ? string : int) */
function which(?int $x = null)
{
    return $x ?? 'none';
}

/** @param list<int> $list */
function mayBeEmpty(array $list): bool
{
    return first(...$list) === null;
}

/** @param list<int> $list */
function mayBeNone(array $list): bool
{
    return which(...$list) === 'none';
}

/** @param array{x?: int} $named */
function mayBeUnnamed(array $named): bool
{
    return first(...$named) === null;
}

/** @param non-empty-list<int> $list */
function neverEmpty(array $list): bool
{
    return first(...$list) === null;
}

/** @param list<int> $list */
function givenBefore(array $list): bool
{
    return first(1, ...$list) === null;
}

/**
 * @template T
 * @param T $x
 * @return T
 */
function second(mixed $first = null, mixed $x = null): mixed
{
    return $x;
}

/** @param list<int> $list */
function mayReachSecond(array $list): bool
{
    return second(...$list) === null;
}

/** @param non-empty-list<int> $list */
function mayLackSecond(array $list): bool
{
    return second(...$list) === null;
}

var_dump(mayBeEmpty([]), mayBeNone([]), mayBeUnnamed([]), neverEmpty([1]), givenBefore([]));
var_dump(mayReachSecond([]), mayReachSecond([1, 2]), mayLackSecond([1]), mayLackSecond([1, 2]));
