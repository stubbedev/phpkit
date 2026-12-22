<?php

namespace App\UnionCalls;

class A { public function s(\Countable $c): void {} public function i(int $c): void {} public static function st(int $c): void {} public function two(int $a, int $b = 1): void {} public function p(int $a): void {} }
class B { public function s(\Countable $c): void {} public function i(string $c): void {} public static function st(string $c): void {} public function two(string $a): void {} public function p(): void {} }
class C { public function s(\Countable&\Traversable $c): void {} }
/** @param int|array<int> $ia
 * @param class-string<A>|class-string<B> $cs */
function unionCalls(A|B $u, A|C $v, $m, mixed $e, int $i, string $st, array $a, $ia, int|string $is, $cs): void {
    $u->s($m);
    $u->s($i);
    $u->i($m);
    $u->i($a);
    $u->i($i);
    $u->i($st);
    $u->i($ia);
    $u->i($is);
    $v->s($m);
    $v->s($i);
    $v->s(new \ArrayObject());
    $u->two($i, $st);
    $u->two($a, $st);
    $u->p($a);
    $u::st($a);
    $u::st($i);
    $cs::st($i);
    $cs::st($a);
    $u->i(...$a);
    $u->p();
    $u->i();
    $u->i(1, 2);
}

function arrayArguments(A $a, array $arr): void {
    $a->i($arr);
    \strlen($arr);
    $a->i([]);
    $a->i([1]);
}
