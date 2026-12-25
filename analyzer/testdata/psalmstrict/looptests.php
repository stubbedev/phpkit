<?php

namespace LoopTests;

function wraps(?string $s, bool $b): void
{
    while (($s) && $b) {
        $b = random_int(0, 1) === 1;
    }
    while ($b && ($s)) {
        $b = random_int(0, 1) === 1;
    }
    while (($s && $b)) {
        $b = random_int(0, 1) === 1;
    }
    while ($b && ($s && $b)) {
        $b = random_int(0, 1) === 1;
    }
    do {
        $b = random_int(0, 1) === 1;
    } while (($s) && $b);
}

function alternatives(?string $s, bool $b): void
{
    while (($s) || $b) {
        $b = random_int(0, 1) === 1;
    }
}

function counted(?string $s): void
{
    for (; ($s) && random_int(0, 1) === 1;) {
        echo 1;
    }
}

function branches(?string $s): void
{
    if (($s) && random_int(0, 1) === 1) {
        echo 1;
    }
}

function nested(?string $s): void
{
    while (random_int(0, 1) === 1 && (($s) || random_int(0, 1) === 1)) {
        echo 1;
    }
}

/** @param list<string> $items */
function counterAfter(array $items): int
{
    for ($i = 0; $i < count($items); ++$i) {
        if ($items[$i] === '') {
            break;
        }
    }

    return $i;
}

/** @param list<string> $items */
function definedInside(array $items): string
{
    for ($i = 0; $i < count($items); ++$i) {
        $last = $items[$i];
    }

    return $last;
}

function filled(int $size): Counted
{
    if ($size < 2) {
        throw new \RangeException();
    }
    $held = new Uncounted();
    for ($i = 1; $i < $size; ++$i) {
        $held = new Counted($i);
    }

    return $held;
}

class Uncounted
{
}

class Counted
{
    public function __construct(public int $count)
    {
    }
}
