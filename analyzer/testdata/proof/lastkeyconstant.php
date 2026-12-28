<?php

namespace LastKeyConstant;

function idle(): void
{
    $items = [PHP_INT_MAX => 'a'];
    $items[] = 'b';
}

/** @return array<int, string> */
function returned(): array
{
    $items = [];
    $items[PHP_INT_MAX] = 'a';
    $items[] = 'b';

    return $items;
}

function pushed(): int
{
    $items = [PHP_INT_MAX => 'a'];

    return array_push($items, 'b');
}

/** @return array<int, string> */
function inOne(): array
{
    return [PHP_INT_MAX => 'a', 'b'];
}

/** @return array<int, string> */
function caught(): array
{
    $items = [PHP_INT_MAX => 'a'];
    try {
        $items[] = 'b';
    } catch (\Error) {
        return [];
    }

    return $items;
}

/** @return array<int, string> */
function first(): array
{
    return ['b', PHP_INT_MAX => 'a'];
}

/** @return array<int, string> */
function replaced(): array
{
    $items = [PHP_INT_MAX => 'a'];
    $items[PHP_INT_MAX] = 'b';
    $items[PHP_INT_MIN] = 'c';

    return $items;
}

/** @return array<int, string> */
function countedAnew(): array
{
    $items = array_values([PHP_INT_MAX => 'a']);
    $items[] = 'b';

    return $items;
}

/** @return array<int, string> */
function spread(): array
{
    return [...[PHP_INT_MAX => 'a'], 'b'];
}

/** @return list<int> */
function asValue(): array
{
    $items = [PHP_INT_MAX];
    $items[] = PHP_INT_MAX;

    return $items;
}

/**
 * @param list<int> $given
 * @param list<int> $more
 */
function pushedMany(array $given, array $more): int
{
    return array_push($given, ...$more);
}
