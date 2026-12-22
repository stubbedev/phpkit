<?php
namespace Callableoffsets;
use function PHPStan\dumpType;
class A { /** @var callable */ private $c; 
 function f(): void { $this->c[0]->m(); echo $this->c[0]->p; } }
function f(callable $c, ?callable $n): void { $c[0]->m(); $x = $c[0]; dumpType($x); $x->m(); $c[0]->p; $c[0](1); new $c[0]; foreach ($c[0] as $v) { } echo $c[0]; if ($n) { $n[0]->m(); } }
function g(callable $c): void { $c[1] = 2; dumpType($c); }
function h(\Closure $c, int $i): void { $c[0]->m(); $i[0]->m(); dumpType($c[0]); }
class C { } final class D {}
/** @param iterable<int> $i */
function i(object $o, C $c, D $d, iterable $i): void { $o[0]->m(); $c[0]->m(); $d[0]->m(); $i[0]->m(); dumpType($o[0]); dumpType($c[0]); dumpType($i[0]); }
