<?php
namespace SplicedKeys;
use function PHPStan\dumpType;
/**
 * @param array<string, int> $rows
 * @param array<string, float> $others
 */
function spliced(array $rows, array $others, int $at): void
{
    $joined = $rows;
    array_splice($joined, $at, 0, $others);
    dumpType($joined);
    $joined = $rows;
    array_splice($joined, $at, 0, 'x');
    dumpType($joined);
    $joined = $rows;
    array_splice($joined, $at);
    dumpType($joined);
    $joined = ['a' => -5];
    array_splice($joined, PHP_INT_MIN, PHP_INT_MIN, ['a' => 1, 'b' => null]);
    dumpType($joined);
}
