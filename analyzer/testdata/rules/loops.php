<?php

namespace Loops;

function next(): bool
{
    return (bool) random_int(0, 1);
}

function endless(): void
{
    while (true) {
        next();
    }
}

function continued(): void
{
    while (true) {
        if (next()) {
            continue;
        }
        next();
    }
}

function broken(): void
{
    while (true) {
        if (next()) {
            break;
        }
    }
}

function returning(): int
{
    while (1) {
        if (next()) {
            return 1;
        }
    }
}

function throwing(): void
{
    while (true) {
        if (next()) {
            throw new \RuntimeException('stop');
        }
    }
}

function exiting(): void
{
    while (true) {
        if (next()) {
            exit(1);
        }
    }
}

function yielding(): \Generator
{
    while (true) {
        yield 1;
    }
}

function never(): never
{
    while (true) {
        next();
    }
}

function nested(): void
{
    while (true) {
        foreach ([1, 2] as $i) {
            if (next()) {
                break;
            }
            if (random_int(0, $i) === 1) {
                break 2;
            }
        }
    }
}

function innerBreak(): void
{
    while (true) {
        foreach (range(1, random_int(1, 3)) as $i) {
            if (next()) {
                break;
            }
        }
    }
}

function outerContinue(): void
{
    foreach (range(1, random_int(1, 3)) as $i) {
        while (true) {
            if (next()) {
                continue 2;
            }
        }
    }
}

function inSwitch(int $n): void
{
    while (true) {
        switch ($n) {
            case 1:
                next();
                break;
            default:
                $n = 1;
        }
    }
}

function skipped(): void
{
    while (false) {
        next();
    }
    $stop = false;
    while ($stop) {
        break;
    }
}

function object(object $o): void
{
    while ($o) {
        next();
    }
}

function first(): void
{
    do {
        next();
    } while (false);
    do {
        if (next()) {
            break;
        }
        next();
    } while (false);
    do {
        if (next()) {
            return;
        }
        next();
    } while (false);
}

function repeated(object $o): void
{
    do {
        next();
    } while ($o);
}

function repeatedBreak(): void
{
    do {
        if (next()) {
            break;
        }
    } while (true);
}

function closed(): \Closure
{
    return function (): void {
        while (true) {
            $f = function (): bool {
                return next();
            };
            $f();
        }
    };
}

function counted(object $o): void
{
    for (; $o;) {
        next();
    }
    for ($i = 0; true; $i++) {
        next();
    }
}
