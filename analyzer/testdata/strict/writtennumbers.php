<?php

declare(strict_types=1);

namespace WrittenNumbers;

function exact(float $amount): string
{
    return bcadd(number_format($amount, 2, '.', ''), '1', 2);
}

function whole(int $amount): string
{
    return bcadd(number_format($amount, 0, '', ''), '1');
}

function grouped(float $amount): string
{
    return bcadd(number_format($amount, 2), '1');
}

function local(float $amount): string
{
    return bcadd(number_format($amount, 2, ',', ''), '1');
}

function chosen(float $amount, string $point): string
{
    return bcadd(number_format($amount, 2, $point, ''), '1');
}

echo exact(1234.5), ' ', whole(1234), "\n";
foreach ([grouped(...), local(...), static fn (float $amount): string => chosen($amount, ';')] as $call) {
    try {
        echo $call(1234.5), "\n";
    } catch (\ValueError $error) {
        echo $error->getMessage(), "\n";
    }
}
