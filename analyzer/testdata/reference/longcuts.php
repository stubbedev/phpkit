<?php
namespace LongCuts;
use function PHPStan\dumpType;
function cut(): void
{
    dumpType(substr('2024-01-02', 5, PHP_INT_MAX));
    dumpType(mb_substr('1 ', -1, PHP_INT_MAX));
    dumpType(substr('abc', 1, PHP_INT_MIN));
    dumpType(substr('abc', PHP_INT_MIN, 2));
    dumpType(substr('abc', 4, PHP_INT_MAX));
}
