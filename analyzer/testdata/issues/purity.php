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
