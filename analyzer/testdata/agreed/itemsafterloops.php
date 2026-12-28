<?php

namespace ItemsAfterLoops;

final class Row
{
    public function __construct(public string $name, public int $size)
    {
    }
}

/**
 * @param list<string> $names
 * @return list<string>
 */
function trimmed(array $names): array
{
    foreach ($names as &$name) {
        $name = trim($name);
    }

    return array_values(array_filter($names, fn (string $held): bool => $held !== ''));
}

/**
 * @param array<string, int> $sizes
 * @return array<string, int>
 */
function doubled(array $sizes): array
{
    foreach ($sizes as $key => &$size) {
        $size *= 2;
    }
    unset($size);
    $large = array_filter($sizes, fn (int $held): bool => $held > 10);
    foreach ($large as $key => $size) {
        $sizes[$key] = $size - 1;
    }

    return $large === [] ? $sizes : array_merge($sizes, $large);
}

/** @param list<Row> $rows */
function longest(array $rows): ?Row
{
    $found = null;
    foreach ($rows as &$row) {
        $row = new Row(strtolower($row->name), $row->size);
    }
    $sorted = $rows;
    usort($sorted, fn (Row $x, Row $y): int => $y->size <=> $x->size);
    foreach ($sorted as $candidate) {
        if ($candidate->name !== '') {
            $found = $candidate;
            break;
        }
    }

    return $found;
}

/**
 * @param array<string, list<string>> $groups
 * @return array<string, list<string>>
 */
function grouped(array $groups, string $key, string $value): array
{
    $group = &$groups[$key];
    $group[] = $value;
    $merged = array_merge($groups, ['all' => array_merge(...array_values($groups))]);
    $merged['all'][] = $value;

    return $merged;
}

/**
 * @param list<int> $numbers
 * @return array{int, list<int>}
 */
function summed(array $numbers): array
{
    $total = 0;
    array_walk($numbers, function (int &$number) use (&$total): void {
        $total += $number;
        $number = $total;
    });
    $copy = $numbers ?: [0];
    $last = &$copy[count($copy) - 1];
    $last += 1;
    [$first] = [$copy];

    return [$total, array_slice($first, 1)];
}

/** @param array<string, mixed> $tree */
function descended(array $tree, string ...$path): mixed
{
    $at = &$tree;
    foreach ($path as $step) {
        if (!is_array($at) || !array_key_exists($step, $at)) {
            return null;
        }
        $at = &$at[$step];
    }

    return $at;
}
