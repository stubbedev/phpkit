<?php

enum Suit
{
    case Hearts;
    case Spades;
}

final class Card
{
    public function __construct(public ?Suit $suit, public ?Card $next)
    {
    }

    public function over(Card $other): ?string
    {
        return $other->next?->next?->suit?->name;
    }
}

function skipped(array $rows): int
{
    foreach ($rows as $row) {
        if (!$row) {
            continue;
        }
        return 1;
    }
    return $rows ? 2 : 3;
}

function empties(array $rows): int
{
    $found = false;
    foreach ($rows as $row) {
        $found = true;
    }
    return $found ? 1 : 2;
}

function counts(int $from): int
{
    for ($i = $from; $i < 3; $i++) {
        if ($i === 2) {
            break;
        }
    }
    while (true) {
        if ($i > 2) {
            return $i;
        }
        $i++;
    }
}

function again(int $n): int
{
    do {
        $n--;
    } while ($n > 0);
    return $n;
}

function nested(array $rows): ?string
{
    $last = null;
    foreach ($rows as $row) {
        foreach ($row as $item) {
            if ($item === 'stop') {
                break 2;
            }
            $last = $item;
        }
    }
    return $last;
}

function guarded(?string $path): string
{
    if ($path === null) {
        throw new InvalidArgumentException();
    }
    return $path ?? 'none';
}

function handled(?int $n): int
{
    try {
        $n = $n ?? throw new RuntimeException();
    } catch (RuntimeException | LogicException) {
        return 0;
    } finally {
        $n ??= 1;
    }
    return $n;
}

function around(array $rows): int
{
    foreach ($rows as $row) {
        try {
            if ($row) {
                continue;
            }
            break;
        } finally {
            $n = $row ? 1 : 2;
        }
    }
    return 0;
}

function falls(int $k): int
{
    $n = 0;
    switch ($k) {
        case 1:
            $n = 1;
        case 2:
        case 3:
            $n = $k === 1 ? 2 : 3;
            break;
        default:
            $n = 4;
        case 5:
            $n = $k === 5 ? 6 : 7;
    }
    return $n;
}

function unmatched(Suit $suit): int
{
    $n = $suit === Suit::Hearts ? 1 : 2;
    return match ($suit) {
        Suit::Hearts => $n,
        Suit::Spades => -$n,
    };
}

function either(bool $a, bool $b): int
{
    if ($a || $b) {
        return $a || $b ? 1 : 2;
    }
    $c = $a && $b;
    return $c ? 3 : 4;
}

function listed(array $pair): int
{
    $a = null;
    [$a, $b] = $pair;
    return isset($a, $b) ? 1 : ($a === null ? 2 : 3);
}

function read(string $text): int
{
    $match = null;
    if (preg_match('/a/', $text, $match)) {
        return $match ? 1 : 2;
    }
    return isset($match) ? 3 : 4;
}

function kept(?int $n): int
{
    $none = !$n;
    $copy = $none;
    if ($none) {
        return $copy ? 1 : 2;
    }
    $n = 0;
    return $copy ? 3 : ($n ? 4 : 5);
}

function jumps(int $n): int
{
    start:
    if ($n > 3) {
        return $n;
    }
    $n++;
    goto start;
}

$early = static fn (?Card $card) => $card?->suit === null && $card === null;

function perhaps(bool $a): ?int
{
    if ($a) {
        $n = 1;
    }
    $m = $n ?? null;
    unset($a);
    return isset($a) ? 0 : ($m === null ? 1 : 2);
}

function latest(array $rows): int
{
    foreach ($rows as $row) {
        $last ??= $row;
    }
    try {
        $id = rand();
    } finally {
        $n = isset($id) ? 1 : 2;
    }
    return isset($last) ? $n : 0;
}

function overflows(int $page): int
{
    $offset = $page * 20;
    if (!is_int($offset)) {
        return 1;
    }
    return is_int($page) ? 2 : 3;
}

function present(array $of): bool
{
    return isset($of['a'], $of['b'], $of['c']);
}
