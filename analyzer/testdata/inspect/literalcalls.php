<?php

namespace LiteralCalls;

class Service
{
    public function run(): void {}
}

/**
 * @param list<int> $list
 * @param non-empty-list<int> $filled
 * @param list<string> $strings
 * @param positive-int $positive
 * @param non-negative-int $count
 * @param 1|2 $few
 * @param 'a'|'b' $letter
 * @param array{a?: int, b: int} $optional
 * @param array{'a', 'b'}|array{'c', 'd'} $either
 * @return array<mixed>
 */
function arrays(array $list, array $filled, array $strings, int $positive, int $count, int $few, string $letter, array $optional, array $either, string $text, int $number, bool $strictly): array
{
    return [
        array_combine(['a', 'b'], [1, 2]),
        array_combine(['a', 'b', 'a'], [1, 2, 3]),
        array_combine([1.5, 1.0, null, false, '7'], [1, 2, 3, 4, 5]),
        array_combine(['x' => 'a', 'y' => 'b'], [$text, $number]),
        array_combine($either, [1, 2]),
        array_combine([], []),
        array_combine(['a', $text], [1, 2]),
        array_combine([$letter, 'c'], [1, 2]),
        array_combine(['p', 'q'], $optional),
        array_combine(['p'], $optional),
        array_fill(0, 3, 'a'),
        array_fill(5, 2, $text),
        array_fill(-3, 3, 'a'),
        array_fill(0, 0, 'a'),
        array_fill(0, $few, 'a'),
        array_fill(0, $count, 'a'),
        array_fill(3, $positive, 'a'),
        array_fill($number, 2, 'a'),
        array_fill(0, 257, 'a'),
        array_fill(0, 200, [1, 2]),
        array_fill_keys(['a', 'b', 'a', '7'], 0),
        array_fill_keys([1.5, 1.0, null, false], 0),
        array_fill_keys($either, 0),
        array_fill_keys([], 0),
        array_fill_keys(['a', $text], 0),
        array_fill_keys($strings, 0),
        array_chunk([1, 2, 3], 2),
        array_chunk(['a' => 1, 'b' => 2, 5 => 3], 2),
        array_chunk(['a' => 1, 5 => 2, 6 => 3], 2, true),
        array_chunk([1, 2, 3], $few),
        array_chunk([1, 2, 3], $positive),
        array_chunk([1], PHP_INT_MAX),
        array_chunk([], 2),
        array_chunk($optional, 1),
        array_chunk($list, 2, true),
        array_chunk($list, 2, $strictly),
        array_chunk(['a' => 1, 'b' => 2, 5 => 3], 2, $strictly),
    ];
}

arrays([4, 5], [6, 7], ['a', '8'], 2, 0, 2, 'b', ['a' => 1, 'b' => 2], ['c', 'd'], 'a', 9, true);

/**
 * @param list<int> $list
 * @param non-empty-list<int> $filled
 * @param list<string> $strings
 * @param array{0: int, 1?: int} $optional
 * @return array<mixed>
 */
function zipped(array $list, array $filled, array $strings, array $optional): array
{
    return [
        array_map(null, [1, 2], ['a', 'b']),
        array_map(null, ['x' => 1, 'y' => 2], ['a']),
        array_map(null, [], []),
        array_map(null, [], $list),
        array_map(null, $list, $strings),
        array_map(null, $list, $filled),
        array_map(null, $list, ['a', 'b']),
        array_map(null, [1], $optional),
        array_map(null, [1, 2], $optional),
        array_map(null, ['x' => 1]),
        array_map(fn (?int $x, ?int $y): int => (int) $x + (int) $y, $list, $filled),
    ];
}

zipped([1], [4, 5], ['a', 'b', 'c'], [4]);
zipped([], [4], [], [4, 5]);

/**
 * @param array<string, int> $map
 * @param 'a'|'b' $letter
 * @param array{x?: 'a', y: 'a'} $optional
 * @param array{x: 'a', ...<string, 'b'>} $open
 * @return array<mixed>
 */
function searched(array $map, string $text, int $number, string $letter, array $optional, array $open, bool $strictly): array
{
    return [
        array_search('a', ['x' => 'a', 'y' => 'a'], true),
        array_search('b', ['x' => 'a'], true),
        array_search('b', [], true),
        array_search($text, ['x' => 'a', 'y' => 'b'], true),
        array_search('b', ['x' => 'a', 'y' => $text, 'z' => 'b', 'w' => 'b'], true),
        array_search($letter, ['x' => 'a', 'y' => 'c'], true),
        array_search('a', $optional, true),
        array_search('a', $open, true),
        array_search('b', $open, true),
        array_search(1, ['x' => '1']),
        array_search(1, ['x' => '1'], true),
        array_search(1, ['x' => '1'], $strictly),
        array_search('1e1', ['x' => 1, 'y' => '10']),
        array_search(null, ['x' => 'a', 'y' => '']),
        array_search(NAN, ['x' => NAN], true),
        array_search('a', $map, true),
        array_search($number, $map, true),
        array_search($number, [1, 'x' => 'q', 'r' => 5], true),
    ];
}

searched(['k' => 7], 'b', 7, 'b', ['y' => 'a'], ['x' => 'a', 'z' => 'b'], true);
searched(['k' => 7], 'c', 5, 'a', ['x' => 'a', 'y' => 'a'], ['x' => 'a'], false);

/**
 * @param list<int<0, 100>> $list
 * @param list<float> $floats
 * @param non-empty-list<float> $filled
 * @param array<mixed> $called
 * @param int<0, 100> $number
 * @return array<mixed>
 */
function totals(array $list, array $floats, array $filled, array $called, int $number, float $fraction): array
{
    return [
        array_sum([1, 2.5]),
        array_sum([]),
        array_sum(['1', ' 2.5 ', true, null]),
        array_sum([PHP_INT_MAX, 1]),
        array_sum([$fraction, 1]),
        array_sum(['x' => $number, 'y' => 2]),
        array_sum($list),
        array_sum($floats),
        array_sum($filled),
        array_product([2, '3']),
        array_product([]),
        array_product([2, 1.5]),
        array_product([-0.0]),
        array_product([PHP_INT_MAX, 2]),
        array_product($floats),
        is_callable($called) ? count($called) : null,
    ];
}

totals([1, 2], [], [2.5], [new Service(), 'run'], 4, 2.5);

/**
 * @param positive-int $positive
 * @param non-negative-int $count
 * @param int<2, max> $several
 * @param 1|2 $few
 * @param non-empty-string $filled
 * @param numeric-string $numeric
 * @param lowercase-string $lower
 * @return array<mixed>
 */
function repeated(int $positive, int $count, int $several, int $few, string $filled, string $numeric, string $lower, string $text): array
{
    return [
        str_repeat('ab', 3),
        str_repeat('ab', 0),
        str_repeat('', 100000),
        str_repeat('', $count),
        str_repeat('a', $few),
        str_repeat('a', 1025),
        str_repeat('a', $positive),
        str_repeat('0', $positive),
        str_repeat('0', $several),
        str_repeat('1.5', $several),
        str_repeat('a', $count),
        str_repeat($text, 3),
        str_repeat($text, 0),
        str_repeat($filled, $positive),
        str_repeat($filled, $several),
        str_repeat($filled, $count),
        str_repeat($numeric, 2),
        str_repeat($lower, 2),
    ];
}

repeated(1, 0, 2, 2, '0', '1.5', 'a', 'B');

/** @return array<mixed> */
function decoded(string $text, bool $associative): array
{
    return [
        json_decode('{"a":{"b":[]},"7":null}', true),
        json_decode('{"a":1,"b":2,"a":3}', true),
        json_decode('{"a":1}'),
        json_decode('{"a":1}', null, 512, JSON_OBJECT_AS_ARRAY),
        json_decode('{"a":1}', false, 512, JSON_OBJECT_AS_ARRAY),
        json_decode('{"a":1}', $associative),
        json_decode('[1, 2.5, "x\u00e9", true, false, null, {}]'),
        json_decode('-0'),
        json_decode('-0.0'),
        json_decode('1e999'),
        json_decode('-9223372036854775808'),
        json_decode('9223372036854775808'),
        json_decode('9223372036854775808', false, 512, JSON_BIGINT_AS_STRING),
        json_decode('TRUE'),
        json_decode(''),
        json_decode('[1,]'),
        json_decode('"\ud800"'),
        json_decode('"\udc00\ud800"'),
        json_decode('"\ud83d\u0041"'),
        json_decode('"\ud83dx"'),
        json_decode('{"\ud83d":1}', true),
        json_decode('"\ud83d\ude00"'),
        json_decode('"\\\\ud800"'),
        json_decode('"\ufffd"'),
        json_decode('"\"\u00e9"'),
        json_decode('{"\u0000a":1}'),
        json_decode('{"\u0000a":1}', true),
        json_decode('[[1]]', true, 2),
        json_decode('[[1]]', true, 3),
        json_decode('1', true, 1),
        json_decode($text, true),
        json_decode($text),
    ];
}

decoded('{"a":1}', true);
decoded('x', false);

function refused(int $case): mixed
{
    return match ($case) {
        0 => array_combine(['a'], [1, 2]),
        1 => array_fill(0, -1, 'a'),
        2 => array_chunk([1], 0),
        3 => str_repeat('a', -1),
        default => json_decode('"\ud800"', false, 512, JSON_THROW_ON_ERROR),
    };
}

for ($case = 0; $case < 5; $case++) {
    try {
        refused($case);
    } catch (\ValueError | \JsonException) {
    }
}
