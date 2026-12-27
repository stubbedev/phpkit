<?php

namespace Agreed\MappedKeys;

/**
 * @param array<string, int> $numbers
 * @return array<string, string>
 */
function mapped(array $numbers): array
{
    return array_map(static fn (int $number): string => (string) $number, $numbers);
}

/**
 * @param array<string, array<string, int>> $rows
 * @return array<string, array<string, int>>
 */
function nested(array $rows): array
{
    return array_map(static fn (array $row): array => array_map(static fn (int $number): int => $number + 1, $row), $rows);
}

/**
 * @param array<int, int> $numbers
 * @return array<string, string>
 */
function numbered(array $numbers): array
{
    return array_map(static fn (int $number): string => 'a', $numbers);
}
