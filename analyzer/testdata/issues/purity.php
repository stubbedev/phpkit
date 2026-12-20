<?php

namespace App\Purity;

class Money
{
    /** @phpstan-pure */
    public function add(int $amount): int
    {
        return $amount + 1;
    }

    public function log(string $line): void
    {
    }
}

function pure_calls(Money $money, string $text): void
{
    strlen($text);
    str_pad($text, 10);
    $length = strlen($text);
    $money->add(1);
    $money->log($text);
    strlen(trim($text));
    sort($list);
}

/**
 * @param list<int> $items
 * @return list<int>
 * @pure-unless-callable-is-impure $callback
 */
function mapped(callable $callback, array $items): array
{
    return array_map($callback, $items);
}

/**
 * @param array<int, string>|null $matches
 * @pure-unless-parameter-passed $matches
 */
function matched(string $text, ?array &$matches = null): int
{
    return strlen($text);
}

/**
 * @param pure-callable $pure
 * @param list<int> $items
 */
function conditional_calls(callable $impure, callable $pure, array $items, string $text): void
{
    mapped($impure, $items);
    mapped($pure, $items);
    matched($text);
    matched($text, $found);
}

class Rates
{
    /** @phpstan-pure */
    public static function rate(int $base): int
    {
        return $base * 2;
    }

    public function own(): void
    {
        $this::rate(1);
    }
}

/** @param class-string<Rates> $rates */
function dynamic_static_calls(Rates $object, string $rates): void
{
    $object::rate(1);
    $rates::rate(1);
    $object::rate('high');
    echo $rates::rate('high');
}

/**
 * @param list<int> $items
 */
function lambda_calls(Money $money, Wallet $wallet, array $items, int $offset): void
{
    mapped(fn (int $item): int => $item + $offset, $items);
    mapped(static function (int $item): int {
        return strlen((string) $item);
    }, $items);
    mapped(fn (int $item): int => $money->add($item), $items);
    mapped(function (int $item): int {
        echo $item;
        return $item;
    }, $items);
    mapped(fn (int $item): int => $item + $GLOBALS['offset'], $items);
    mapped(function (int $item) use ($money): int {
        $money->log('mapped');
        return $item;
    }, $items);
    mapped(function (int $item) use (&$offset): int {
        return $item + $offset;
    }, $items);
    mapped(fn (int &$item): int => $item, $items);
    mapped(function (int $item) use ($wallet): int {
        $wallet->total = $item;
        return $item;
    }, $items);
    mapped(fn (int $item): int => strlen("{$wallet}"), $items);
}

class Wallet
{
    public int $total = 0;

    public function __toString(): string
    {
        return (string) $this->total;
    }
}
