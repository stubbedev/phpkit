<?php

namespace App\Proof;

/**
 * @param list<int|\Closure> $mixed
 * @param list<\Closure> $closures
 * @param list<int|\GMP> $numbers
 * @param list<int|\RoundingMode> $modes
 * @param list<string|\Closure> $texts
 */
function compared(array $mixed, array $closures, array $numbers, array $modes, array $texts, \Closure $closure, int $flags): void
{
    $sorted = [$mixed, $mixed, $mixed, $closures, $numbers, $modes, $texts];
    sort($sorted[0]);
    asort($sorted[1], SORT_REGULAR);
    rsort($sorted[2], $flags);
    sort($sorted[3]);
    sort($sorted[4]);
    sort($sorted[5]);
    sort($sorted[6]);
    $unique = [array_unique($mixed, SORT_REGULAR), array_unique($closures, SORT_REGULAR)];
    $found = [
        in_array(1, $closures),
        in_array(1, $closures, true),
        in_array('a', $closures),
        array_search($closure, $mixed),
        array_keys($closures, 1.5),
        array_keys($closures),
    ];
    $extremes = [max(1, $closure), min('a', $closure), max([1, $closure])];
}

/**
 * @param array<mixed> $items
 * @param non-empty-list<\ArrayObject<int, int>> $objects
 */
function unknown(mixed $any, array $items, array $objects, int $number, string $text, ?\DateTimeInterface $at, \GMP $large, int|bool $either): array
{
    sort($items);
    rsort($items, SORT_ASC);
    asort($objects, SORT_NUMERIC);
    return [
        $any == 1, $any === 1, $any == null, $any == 'a', $any < $number, $any == $any,
        [$any] == [1], [[1]] == [$objects], $objects == [], $text == $number,
        $at == null, $at < new \DateTimeImmutable(), $large > 1, $either == $at,
        max([[1], $objects]), min($number, $any), in_array($text, $items), in_array($number, $items),
    ];
}
