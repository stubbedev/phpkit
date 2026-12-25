<?php

namespace Checks\ListTests;

/** @param list<int> $values */
function listed(array $values): string
{
    return array_is_list($values) ? 'list' : 'map';
}

/** @param array{name: string} $values */
function named(array $values): string
{
    return array_is_list($values) ? 'list' : 'map';
}

/** @param array{name?: string} $values */
function perhapsNamed(array $values): string
{
    return array_is_list($values) ? 'list' : 'map';
}

/** @param array<int> $values */
function open(array $values): string
{
    return array_is_list($values) ? 'list' : 'map';
}

/** @param array{0: int, 1: int} $values */
function numbered(array $values): string
{
    return array_is_list($values) ? 'list' : 'map';
}

/** @param list<int>|array{name: string} $values */
function either(array $values): string
{
    return array_is_list($values) ? 'list' : 'map';
}
