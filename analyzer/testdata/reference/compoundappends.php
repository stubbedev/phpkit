<?php

namespace CompoundAppends;

/** @param list<string>|false $e */
function onFalse(array|false $e): mixed
{
    $e[] .= 'x';
    return $e;
}

/** @param list<string>|false $e */
function coalesced(array|false $e): mixed
{
    $e[] ??= 'x';
    return $e;
}

/** @param list<string>|string $e */
function onString(array|string $e): mixed
{
    $e[] .= 'x';
    return $e;
}

/** @param list<int>|int $e */
function onInt(array|int $e): mixed
{
    $e[] += 1;
    return $e;
}

/** @param array<string, list<string>|false> $e */
function nested(array $e): mixed
{
    $e['a'][] .= 'x';
    return $e;
}

/** @param list<string> $e */
function onArray(array $e): mixed
{
    $e[] .= 'x';
    return $e;
}

/** @param list<string>|null $e */
function onNull(?array $e): mixed
{
    $e[] .= 'x';
    return $e;
}

/** @param \ArrayAccess<int, string> $e */
function onObject(\ArrayAccess $e): mixed
{
    $e[] .= 'x';
    return $e;
}

function perhaps(object $e, \stdClass $s): mixed
{
    $e[] .= 'x';
    $s[] .= 'x';
    return $e;
}
