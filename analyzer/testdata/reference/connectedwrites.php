<?php
namespace ConnectedWrites;
/** @param array<string, mixed>|null $error */
function f(?array $error, mixed $m, bool $z, int $q, int $i, int $j, int $k): void {
    if ($z && $m &= 5) { \PHPStan\dumpType($m); }
    if ($q && $q &= 5) { \PHPStan\dumpType($q); }
    if ($error && $error['type'] &= 5) { \PHPStan\dumpType($error['type']); }
    if ($error && ($error['r'] &= 5) > 2) { \PHPStan\dumpType($error['r']); }
    if ($i === 1 && $i++ < 3) { \PHPStan\dumpType($i); }
    if ($j === 1 && ++$j < 3) { \PHPStan\dumpType($j); }
    if ($k !== 1 || $k++ > 3) { return; }
    \PHPStan\dumpType($k);
}
