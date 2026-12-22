<?php
namespace MixedSums;
use function PHPStan\dumpType;
/** @param array<int> $a
 * @param array<int>|int $ai */
function f(mixed $m, int $i, array $a, float $f, string $s, $ai): void {
 $r = $m + $m;
 dumpType($r + $i); dumpType($i + $r); dumpType($r + $a); dumpType($a + $r);
 dumpType($r + $f); dumpType($r + '1'); dumpType($r + $ai); dumpType($r + $r);
 dumpType($r + $s);
 dumpType($r - $i); dumpType($r + null);
 $r += 1; dumpType($r); $r++; dumpType($r); $q = $m + $m; $q += $a; dumpType($q);
 $t = $m + $m; $t++; dumpType($t); $t = $m + $m; dumpType(-$t); dumpType($t[0]);
}
