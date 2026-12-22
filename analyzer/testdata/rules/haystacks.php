<?php

namespace Rules\Haystacks;

enum Suit: string
{
    case Hearts = 'h';
    case Spades = 's';
}

enum Other
{
    case One;
}

/** @param 'a'|'b' $ab */
function haystacks(int $i, string $s, ?int $n, Suit $suit, string $ab, bool $b, mixed $m): void
{
    var_dump(in_array($i, [1, 'a'], true));
    var_dump(in_array($i, ['a', 'b'], true));
    var_dump(in_array($i, [1, null], true));
    var_dump(in_array($n, [1, null, 'x'], true));
    var_dump(in_array($suit, [Suit::Hearts, Other::One], true));
    var_dump(in_array($suit, [Suit::Hearts, 'h'], true));
    var_dump(in_array($suit, [Suit::Hearts, 'h']));
    var_dump(in_array($ab, ['a', 'c'], true));
    var_dump(in_array($ab, ['a', 1], true));
    var_dump(in_array($ab, ['c', 'd'], true));
    var_dump(array_search($i, ['a', 'b'], true));
    var_dump(array_search($ab, ['c', 'd'], true));
    var_dump(array_search($i, [1, 'a'], true));
    var_dump(array_keys([1, 'a'], $i, true));
    var_dump(array_keys(['x' => 'a'], $i, true));
    var_dump(in_array($i, [1, 'a']));
    var_dump(in_array($s, [1, 'a'], true));
    var_dump(in_array($s, ['a', $i], true));
    var_dump(in_array($s, ['a', 1], $b));
    var_dump(in_array($m, ['a', 1], true));
    var_dump(in_array($i, [1.0, 2], true));
    var_dump(in_array(needle: $i, strict: true, haystack: [1, 'z']));
}
