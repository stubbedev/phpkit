<?php

namespace PsalmStrict\NullOffsets;

/** @param array{string}|null $pair */
function first(?array $pair): string
{
    return $pair[0];
}

/** @param array{string}|null $pair */
function defaulted(?array $pair): string
{
    return $pair[0] ?? '';
}

/** @param array{string}|null $pair */
function tested(?array $pair): string
{
    if ($pair === null) {
        return '';
    }

    return $pair[0];
}

function separator(string $pattern): string
{
    $pattern = preg_replace('#a#', '', $pattern);

    return $pattern[0];
}

/** @param list<string>|null $lines */
function appended(?array $lines): string
{
    $lines[] = 'a';

    return $lines[0];
}

/** @param array<string, list<int>>|null $groups */
function nested(?array $groups): int
{
    return $groups['a'][0] ?? 0;
}
