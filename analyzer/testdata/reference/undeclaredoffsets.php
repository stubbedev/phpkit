<?php

namespace UndeclaredOffsets;

function reads(Missing $u): mixed
{
    return $u['a'];
}

function writes(Missing $u): void
{
    $u['a'] = 1;
}

function appends(Missing $u): void
{
    $u[] = 1;
}

function tests(Missing $u): bool
{
    return isset($u['a']);
}

/** @param Missing|array<string, int> $u */
function beside(Missing|array $u): mixed
{
    return $u['a'];
}

/** @param Missing&\ArrayAccess<string, int> $u */
function also(object $u): mixed
{
    return $u['a'];
}

function guarded(object $u): mixed
{
    if (class_exists(Missing::class) && $u instanceof Missing) {
        return $u['a'];
    }
    return null;
}

/** @param Missing|array<int, int> $u */
function spreads(Missing|array $u): int
{
    return count([...$u]) + total(...$u);
}

/** @return array<mixed> */
function spreadsOnly(Missing $u): array
{
    return [...$u];
}

function total(int ...$numbers): int
{
    return array_sum($numbers);
}
