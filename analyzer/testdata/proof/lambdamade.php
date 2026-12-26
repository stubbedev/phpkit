<?php

declare(strict_types=1);

namespace LambdaMade;

function run(\Closure $made, int $later): void
{
    $made();
    echo $later;
}

function undefined(): void
{
    run(function () use ($late): void {
        echo gettype($late);
    }, $late = 1);
    run(fn(): string => gettype($other), $other = 1);
}

function takesInt(int $value): void
{
    echo $value;
}

function changed(int $value): void
{
    run(function () use ($value): void {
        takesInt($value);
    }, strlen($value = 'text'));
}

function decided(int $value): void
{
    run($value === 1 ? function (): void {
    } : function (): void {
    }, strlen($value = 'text'));
}
