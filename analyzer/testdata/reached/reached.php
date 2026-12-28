<?php

namespace Reached;

final class Halt extends \Exception {}

/** @return never */
function halts()
{
    throw new Halt();
}

function after(int $i): int
{
    if ($i > 0) {
        return 1;
        echo 'after return';
    }
    if (is_string($i)) {
        echo 'never a string';
    }
    foreach ([] as $none) {
        echo 'no item';
    }
    while (true) {
        if ($i++ > 9) {
            break;
        }
        continue;
        echo 'after continue';
    }
    halts();
    echo 'after never';
}

trait Idle
{
    public function idle(): void
    {
        echo 'in an unused trait';
    }
}

trait Busy
{
    public function busy(): void
    {
        echo 'in a used trait';
    }
}

final class User
{
    use Busy;
}

/** @param int $tagged */
function branches(int $native, $tagged, bool $any): void
{
    if (is_string($native)) {
        echo 'never by a type';
    } elseif ($any) {
        echo 'may be';
    } else {
        echo 'may be not';
    }
    if (is_int($native)) {
        echo 'always';
    } else {
        echo 'never the else';
    }
    if (is_string($tagged)) {
        echo 'never by a tag';
        if ($any) {
            echo 'never by a tag either';
        }
    }
    if (false) {
        echo 'never';
    }
    while (is_string($tagged)) {
        echo 'never looped by a tag';
    }
    while (is_string($native)) {
        echo 'never looped';
    }
    for (; false;) {
        echo 'never in a for';
    }
    do {
        echo 'once';
    } while (false);
    echo 'end';
}

function cases(int $i): void
{
    $kind = $i > 0 ? 'a' : 'b';
    switch ($kind) {
        case 'c':
            echo 'no such value';
        case 'd':
            echo 'nor this';
            break;
        case 'a':
            echo 'one of them';
        case 'e':
            echo 'fallen into';
            break;
        case 'b':
            echo 'the other';
            break;
        default:
            echo 'none left';
    }
}

/** @param list<int> $items */
function later(array $items, $any): void
{
    $found = false;
    foreach ($items as $item) {
        if ($found) {
            echo 'in a later turn';
        }
        $found = $item > 3;
    }
    $flag = false;
    $set = function () use (&$flag): void {
        $flag = true;
    };
    $set();
    if ($flag) {
        echo 'set by the closure';
    }
    if (false) {
        $inner = function (): void {
            echo 'in a closure by itself';
        };
    }
}

function guarded(int $i, $any): int
{
    if (!is_int($i)) {
        throw new Halt();
    }
    try {
        halts();
    } catch (Halt) {
        echo 'caught';
    } finally {
        echo 'finally';
    }

    return $i;
}
