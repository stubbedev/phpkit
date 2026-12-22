<?php

namespace Features\Generators;

class Yields
{
    public function int_(): int
    {
        yield 1;
    }

    public function array_(): array
    {
        yield 1;
    }

    public function void_(): void
    {
        yield 1;
    }

    public function self_(): self
    {
        yield from [1];
    }

    public function nullable(): ?\Generator
    {
        yield 1;
    }

    public function iterable_(): iterable
    {
        yield 1;
    }

    public function iterator(): \Iterator
    {
        yield 1;
    }

    /** @return int */
    public function documented()
    {
        yield 1;
    }
}

function closures(): void
{
    $long = function (): int { yield 1; };
    $short = fn (): int => yield 1;
    $untyped = function () { yield 1; };
    $long();
    $short();
    foreach ($untyped() as $v) { echo $v; }
}

function overwritten(int $i): int
{
    try {
        if ($i > 1) {
            throw new \LogicException();
        }
        return 1;
    } finally {
        return 2;
    }
}

function leaves(int $i): void
{
    while ($i--) {
        try {
            if ($i > 1) {
                continue;
            }
            break;
        } finally {
            return;
        }
    }
}

function keeps(int $i): int
{
    try {
        return 1;
    } finally {
        while ($i--) {
            break;
        }
    }
}

function &reference(): array
{
    static $x = [];
    return $x;
}

/** @param array<mixed> $a */
function byReference(array &$a): void
{
    $a = [];
}

function references(array $l): void
{
    byReference([1]);
    byReference(reference());
    byReference($l);
    byReference($l + $l);
    byReference($l['a']);
    array_push([1], 2);
    array_multisort([1, 2], SORT_ASC);
    extract(['z' => 1]);
}
