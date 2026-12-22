<?php

namespace Features\Matches;

use function PHPStan\dumpType;

enum Suit
{
    case Hearts;
    case Spades;
    case Clubs;
}

function types(int $i, string|int $u, Suit $suit, ?string $n, mixed $m, bool $b): void
{
    dumpType(match ($i) { 1, 2 => 'a', 3 => 5, default => null });
    dumpType(match (true) { $i > 5 => 'big', default => 'small' });
    dumpType(match ($suit) { Suit::Hearts => 1, Suit::Spades, Suit::Clubs => 2 });
    dumpType(match (true) { is_int($u) => $u, is_string($u) => strlen($u) });
    dumpType(match ($n) { null => 'none', default => $n });
    dumpType(match ($i) { 1 => $i, default => throw new \Exception() });
    dumpType(match (true) { is_array($m) => $m, $m instanceof Suit => $m, default => false });
    dumpType(match ($b) { true => 1, false => 0 });
    $r = match ($i) { 1 => $x = 'one', 2 => $x = 'two', default => $x = 'other' };
    dumpType($x);
    dumpType($r);
}

function errors(int $i, Suit $suit, bool $b, ?int $n, string $s): void
{
    echo match ($suit) { Suit::Hearts => 1, Suit::Spades => 2 };
    echo match ($i) { 1 => 'a', 2 => 'b' };
    echo match ($b) { true => 1 };
    echo match ($n) { null => 1 };
    echo match ($i) { 'a' => 1, default => 2 };
    echo match ($suit) { Suit::Hearts => 1, Suit::Spades => 2, Suit::Clubs => 3, default => 4 };
    echo match ($i) { 1 => 'a', 1 => 'b', default => 'c' };
    echo match (true) { default => 1 };
    echo match (true) { is_int($i) => 1, default => 2 };
    echo match (true) { is_string($i) => 1, default => 2 };
    echo match (true) { $i > 5 => 1 };
    match ($i) { 1 => 1, default => 2 };
    echo match ($s) { };
}

/** @param 'a'|'b' $x */
function literals(string $x): int
{
    return match ($x) {
        'a' => 1,
        'b' => 2,
        'c' => 3,
    };
}

function never(int $i): string
{
    return match ($i) {
        1 => 'a',
        default => exit(),
    };
}
