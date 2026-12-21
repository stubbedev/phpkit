<?php

namespace Checks\InArray;

/**
 * @param list<int> $numbers
 * @param non-empty-list<int> $filled
 * @param array<int, 1|2> $small
 * @param list<int>|list<string> $either
 * @param list<callable> $callables
 * @param list<list<int>> $nested
 * @return list<bool>
 */
function members(array $numbers, array $filled, array $small, array $either, array $callables, array $nested, string $text, ?int $maybe, callable $callable): array
{
    return [
        in_array('a', $numbers, true),
        in_array($text, $numbers, true),
        in_array(null, $numbers, true),
        in_array($maybe, $numbers, true),
        in_array('a', $filled, true),
        in_array(3, $small, true),
        in_array(1, $small, true),
        in_array($text, $either, true),
        in_array('a', $numbers),
        !in_array(1.5, $numbers, true),
        in_array('strlen', $callables, true),
        in_array([], $nested, true),
        in_array(['a'], $nested, true),
        $callable === 'strlen',
        in_array(needle: $text, haystack: $numbers, strict: true),
        in_array(strict: true, haystack: $numbers, needle: $text),
        in_array($text, strict: true, haystack: $numbers),
    ];
}

/**
 * @param list<int> $numbers
 */
function narrowedByName(array $numbers, int|string $value): int
{
    if (in_array(haystack: $numbers, needle: $value, strict: true)) {
        return $value;
    }
    return 0;
}

enum Suit
{
    case Hearts;
    case Spades;
}

/**
 * @param 'a'|'b' $letter
 * @param array{x: 'a', y?: 'b'} $optional
 * @param array{'a'}|array{'b'} $either
 * @param list<int<0, 3>> $small
 * @param int<0, 3> $range
 * @param non-empty-list<int> $numbers
 * @param array{} $empty
 * @param list<Suit> $suits
 * @param non-empty-list<bool> $flags
 * @return list<bool>
 */
function constantHaystacks(string $text, string $letter, int $number, array $optional, array $either, array $small, int $range, array $numbers, array $empty, array $suits, bool $flag, array $flags, Suit $suit): array
{
    return [
        in_array($text, ['a', 'b'], true),
        in_array($letter, ['a', 'b'], true),
        in_array($letter, ['c', 'd'], true),
        in_array($number, ['a', 'b'], true),
        in_array('a', ['a', 'b'], true),
        in_array('a', ['a', 'b']),
        in_array($letter, ['a'], true),
        in_array('a', $optional, true),
        in_array('b', $optional, true),
        in_array($letter, $optional, true),
        in_array('a', $either, true),
        in_array('c', $either, true),
        in_array($range, $small, true),
        in_array(5, $small, true),
        in_array($range, [0, 1, 2, 3], true),
        in_array($range, [0, 1], true),
        in_array(5, $numbers, true),
        in_array('5', $numbers, true),
        in_array(5, $empty, true),
        in_array(Suit::Hearts, $suits, true),
        in_array($suit, [Suit::Hearts, Suit::Spades], true),
        in_array(Suit::Hearts, [Suit::Hearts], true),
        in_array($flag, $flags, true),
        in_array(true, [true, false], true),
        in_array($flag, [true, false], true),
        in_array(null, [null, 1], true),
        in_array(2, [$range], true),
    ];
}

/**
 * @param 'a'|null $maybeLetter
 * @param 'a'|'b' $letter
 * @param 'a'|true $letterOrTrue
 * @return list<bool>
 */
function keywordItems(?string $maybeLetter, string $letter, string|bool $letterOrTrue, bool $flag): array
{
    return [
        in_array($maybeLetter, ['a', null], true),
        in_array($letter, [null, 'a', 'b'], true),
        in_array($letterOrTrue, ['a', true], true),
        in_array($letter, ['c', false], true),
        in_array($flag, [false, true], true),
        in_array($flag, [1, 2], true),
        in_array('x', [true, 'y'], true),
        in_array('y', [true, 'y'], true),
        in_array(null, ['a'], true),
        in_array(null, [null], true),
        in_array(null, ['a', null], true),
        in_array(null, [1, 2], true),
        in_array(true, [true, false], true),
        in_array(true, [false], true),
        in_array('a', ['a', null], true),
    ];
}
