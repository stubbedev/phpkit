<?php

namespace App\CompoundOffsetKeys;

/**
 * @param array<int>|\ArrayAccess<string, int> $either
 */
function maybeHeld($either): void
{
    $either[0] += 1;
}

/**
 * @param array<string, int>|\ArrayAccess<string, int> $either
 */
function neverHeld($either): void
{
    $either[0] += 1;
}

/**
 * @param \ArrayAccess<string, int> $only
 */
function objectOnly($only): void
{
    $only[0] += 1;
}

/**
 * @param list<int>|\ArrayAccess<string, int> $either
 */
function listHeld($either, string $name): void
{
    $either[0] += 1;
    $either[$name] += 1;
}
