<?php

use function PHPStan\dumpType;

function digits(): void
{
    dumpType(range('1', '3'));
    dumpType(range('a', '5'));
    dumpType(range('5', 'a'));
    dumpType(range('10', '12'));
    dumpType(range(1, '3'));
}

function numbers(): void
{
    dumpType(range('1.5', 3));
    dumpType(range('1.5', '3'));
    dumpType(range(1, 3));
    dumpType(range(1.0, 3));
    dumpType(range(3, 1, 2));
    dumpType(range('5abc', 7));
}

function texts(): void
{
    dumpType(range('a', 5));
    dumpType(range('a', ''));
    dumpType(range(1, 'e'));
    dumpType(range('aa', 'cc'));
    dumpType(range('a', 'e'));
    dumpType(range('e', 'a', 2));
}

function steps(): void
{
    dumpType(range('a', 'e', 2.0));
    dumpType(range('a', 'e', 1.5));
    dumpType(range(1, 5, 2.0));
    dumpType(range(1, 5, 2.5));
    dumpType(range(5, 1, -2));
}

function refused(): void
{
    dumpType(range(1, 5, -2));
}

/**
 * @param numeric-string $number
 */
function numeric(string $number, int $many): void
{
    dumpType(range($number, '5'));
    dumpType(range($number, '15'));
    dumpType(range($number, $many));
}
