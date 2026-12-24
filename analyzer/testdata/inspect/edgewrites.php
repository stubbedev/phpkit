<?php

namespace EdgeWrites;

/**
 * @param list<bool> $flags
 * @return list<array{flag: bool, places: list<int>}>
 */
function grouped(array $flags): array
{
    $groups = [];
    foreach ($flags as $place => $flag) {
        if (empty($groups) || $groups[array_key_last($groups)]['flag'] !== $flag) {
            $groups[] = ['flag' => $flag, 'places' => []];
        }
        $groups[array_key_last($groups)]['places'][] = $place;
    }
    return $groups;
}

/** @param non-empty-array<string, array{flag: bool, places: list<int>}> $groups */
function first(array $groups): void
{
    $groups[array_key_first($groups)]['places'][] = 1;
    $filled = $groups;
}

/** @param array<string, array{flag: bool, places: list<int>}> $groups */
function maybeEmpty(array $groups): void
{
    $groups[array_key_first($groups)]['places'][] = 1;
    $filled = $groups;
}

/**
 * @param non-empty-array<string, array{flag: bool, places: list<int>}> $groups
 * @param non-empty-array<string, int> $others
 */
function otherKey(array $groups, array $others): void
{
    $groups[array_key_first($others)]['places'][] = 1;
    $filled = $groups;
}

grouped([true, false, false]);
first(['a' => ['flag' => true, 'places' => []]]);
maybeEmpty([]);
otherKey(['a' => ['flag' => true, 'places' => []]], ['b' => 1]);
