<?php
namespace App\Inherited;
class P { /** @phpstan-pure */ public function __construct() {} /** @phpstan-pure */ public function a(): int { return 1; } public function c(): int { return 1; } /** @phpstan-pure */ private function p(): int { return 1; }
 /** @phpstan-pure */ public static function make(int $a): int { return $a; } public static function dirty(int $a): int { return $a; } }
final class C extends P { public function __construct() { echo 1; } public function a(): int { echo 1; return 1; } public function p(): int { echo 1; return 1; } }
class E extends \Exception { public function __construct() { echo 1; } }
class O extends \ArrayObject { public function count(): int { echo 1; return 1; } }
class N extends P { /** Text. */ public function a(): int { echo 1; return 1; } }
class NN extends N { public function a(): int { echo 1; return 1; } }
/** @phpstan-pure
 * @param list<int> $l
 * @param \ArrayAccess<string, int> $aa */
function f(C $c, O $o, N $n, NN $nn, array $l, \ArrayAccess $aa): int {
    $c->a();
    $c->p();
    $o->count();
    $n->a();
    $nn->a();
    new C();
    new E();
    $c->c();
    array_map(P::make(...), $l);
    array_map(P::dirty(...), $l);
    array_map([P::class, 'make'], $l);
    array_map([P::class, 'dirty'], $l);
    array_map('App\Inherited\P::make', $l);
    array_map($c->c(...), $l);
    array_map(strlen(...), ['a']);
    array_map(g(...), $l);
    array_map(h(...), $l);
    array_map(time(...), $l);
    P::make(...)(1);
    $f = P::make(...);
    $f(1);
    $aa['x'];
    isset($aa['x']);
    count($o);
    return 1;
}
/** @phpstan-pure */
function g(int $i): int { return $i; }
function h(int $i): int { return $i; }
