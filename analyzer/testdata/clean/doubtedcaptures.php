<?php

namespace Clean\DoubtedCaptures;

final class Keeper
{
    /** @var list<\Closure(): bool> */
    public array $kept = [];

    /** @param \Closure(): bool $closure */
    public function keep(\Closure $closure): void
    {
        $this->kept[] = $closure;
    }

    public function first(): bool
    {
        return $this->kept[0]();
    }
}

function inAnArray(): bool
{
    $number = 1;
    $closures = [function () use (&$number): bool {
        return $number === 1;
    }];
    $number = 2;

    return $closures[0]();
}

function passedOn(Keeper $keeper): bool
{
    $number = 1;
    $keeper->keep(function () use (&$number): bool {
        return $number === 1;
    });
    $number = 2;

    return $keeper->first();
}

/** @return \Closure(): bool */
function returned(): \Closure
{
    $number = 1;
    $closure = function () use (&$number): bool {
        return $number === 1;
    };
    $number = 2;

    return $closure;
}

function writtenByAnother(Keeper $keeper): bool
{
    $number = 1;
    $keeper->keep(function () use (&$number): bool {
        return $number === 1;
    });
    $write = function () use (&$number): void {
        $number = 2;
    };
    $write();

    return $keeper->first();
}

function countedByItself(Keeper $keeper): bool
{
    $number = 0;
    $keeper->keep(function () use (&$number): bool {
        $number++;

        return $number === 1;
    });
    $keeper->first();

    return $keeper->first();
}

function ofAGenerator(): bool
{
    $number = 1;
    $generate = function () use (&$number): \Generator {
        yield $number === 1;
    };
    $values = $generate();
    $number = 2;

    return $values->current();
}
