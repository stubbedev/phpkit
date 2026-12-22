<?php
namespace NativeNullsafe;
class A { /** @var A */ public $a; public A $b; function m(): void {} /** @return A */ function g() { return $this; } }
/** @param A $x @param list<int> $l @param array{} $e */
function f($x, A $y, array $l, array $e, ?A $z): void {
  echo $x?->b->a; $x?->m(); $y->a?->m(); $x->b?->m(); $y->g()?->m(); $y->b?->a?->m(); 
  echo count(array_values($l)); echo count(array_values([1, 2])); echo count(array_values($e)); echo count(array_values([]));
}
