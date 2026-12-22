<?php
namespace Recursiveclosures;
use function PHPStan\dumpType;
function g(int $x): void {
    $f = []; $f['k'] = $x; dumpType($f);
    if (isset($f['j'])) { dumpType($f); $f['j']++; dumpType($f); } else { $f['j'] = 0; dumpType($f); }
    dumpType($f);
}
/** @param array{}|array{k: int, j: 0} $f */
function h(array $f, int $x): void {
    $f['k'] = $x; dumpType($f);
    if (isset($f['j'])) { dumpType($f); $f['j']++; dumpType($f); } else { dumpType($f); $f['j'] = 0; dumpType($f); }
    dumpType($f);
}
function n(int $x): void {
    if (is_string($x)) { $x['a'] = 1; dumpType($x); $x[] = 1; dumpType($x); $x['b']['c'] = 1; dumpType($x); foreach ($x as $k => $v) { $x[$k] = 1; } dumpType($x); }
}
