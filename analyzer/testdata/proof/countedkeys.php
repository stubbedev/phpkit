<?php

declare(strict_types=1);

namespace CountedKeys;

/**
 * @param list<string> $words
 *
 * @return array<string, non-empty-list<string>>
 */
function grouped(array $words): array
{
    $groups = [];
    foreach ($words as $word) {
        if (isset($groups[$word])) {
            $groups[$word][] = $word;
        } else {
            $groups[$word] = [$word];
        }
    }

    return $groups;
}

/**
 * @param list<string> $words
 *
 * @return array<string, array{list<string>, list<string>}>
 */
function paired(array $words): array
{
    $pairs = [];
    foreach ($words as $word) {
        if (!isset($pairs[$word])) {
            $pairs[$word] = [[], []];
        }
        $pairs[$word][0][] = $word;
    }

    return $pairs;
}

/**
 * @param list<string> $words
 *
 * @return array<string, string>
 */
function moved(array $words): array
{
    $first = $second = [];
    foreach ($words as $word) {
        if (isset($first[$word])) {
            $second[$word] = $first[$word];
        }
        $first[$word] = $word;
    }

    return $second;
}

/**
 * @param list<string> $words
 *
 * @return array<string, mixed>
 */
function replaced(array $words): array
{
    $held = [];
    foreach ($words as $word) {
        if (isset($held[$word])) {
            $held[$word] = [$held[$word]];
        } else {
            $held[$word] = $word;
        }
    }

    return $held;
}
