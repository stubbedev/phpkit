<?php
namespace Classstringoffsets;
use function PHPStan\dumpType;
interface I {} class C {} enum E { case A; } trait T {}
/** @param array<interface-string, int> $i
 * @param array<class-string, int> $c
 * @param array<class-string<\Exception>, int> $e
 * @param array<enum-string, int> $n
 * @param array<numeric-string, int> $u
 * @param array<non-empty-string, int> $s */
function f($i, $c, $e, $n, $u, $s): void {
 echo $i[\stdClass::class]; echo $i[I::class]; echo $i['zz zz']; echo $i[E::class];
 echo $c[C::class]; echo $c['zz zz']; echo $c['Nope'];
 echo $e[C::class]; echo $e[\RuntimeException::class]; echo $e['x'];
 echo $n[C::class]; echo $n[E::class];
 echo $u['x']; echo $s[''];
 echo $i['stdClass'];
}
