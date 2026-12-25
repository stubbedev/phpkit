<?php

declare(strict_types=1);

namespace SkippedArguments;

final class Shop
{
    public function open(int $day = 1, bool $late = false): bool
    {
        return $day > 5 && $late;
    }
}

/**
 * @param array<int, string> $a
 * @return list<list<int>>
 */
function keys(array $a): array
{
    return [
        array_keys($a, strict: true),
        array_keys($a, strict: true, filter_value: 'a'),
        array_keys($a, filter_value: 'a'),
        array_keys($a),
        array_keys($a, 'a', strict: true),
    ];
}

/**
 * @param array<int, string> $a
 * @param array{strict: true} $named
 * @return list<list<int>>
 */
function spread(array $a, array $named): array
{
    return [array_keys($a, ...$named), array_keys(array: $a, strict: false)];
}

/**
 * @return list<int>
 */
function random(): array
{
    return [mt_rand(max: 3), mt_rand(min: 1, max: 3), mt_rand()];
}

function known(Shop $shop): string
{
    $shop->open(late: true);
    setlocale(LC_ALL, '0');
    return implode(array: ['a'], separator: ',') . json_encode(1, depth: 3) . number_format(1.5, thousands_separator: '');
}
