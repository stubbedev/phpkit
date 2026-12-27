<?php

namespace DivergingOperands;

function stops(): never
{
    throw new \LogicException('stop');
}

function maybe(int $i): ?int
{
    return $i > 1 ? $i : null;
}

function thrown(bool $b, int $i): void
{
    $b || throw new \LogicException('a');
    $i > 5 && throw new \LogicException('b');
    $i > 4 and throw new \LogicException('c');
    $i > 3 or throw new \LogicException('d');
    maybe($i) ?? throw new \LogicException('e');
}

function called(bool $b, int $i): void
{
    $b || stops();
    $i > 5 && stops();
    $i > 4 and exit(1);
    $i > 3 or die();
    maybe($i) ?? stops();
    $i === 4 ? stops() : maybe($i);
}

function leftIsNoBoolean(int $i, string $s): void
{
    $i || throw new \LogicException('a');
    $s && throw new \LogicException('b');
    $i || exit(1);
}

function shortTernary(int $i): void
{
    maybe($i) ?: throw new \LogicException('c');
}

function neverFirst(): void
{
    if (!stops()) {
        echo 1;
    }
}
