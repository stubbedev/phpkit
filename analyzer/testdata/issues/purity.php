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
