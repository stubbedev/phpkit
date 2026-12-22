<?php
namespace Objectunions;
class R { public int $p = 1; function f(): int { return 1; } }
class A {
  public function a(object $o, ?object $on, object|string $os, object|int|null $oi, R|string $rs, ?R $rn, bool $b): void {
    $o->f(); $o->p;
    $on->f();
    echo $on->p;
    $os->f();
    echo $os->p;
    $oi->f();
    echo $oi->p;
    $rs->f();
    echo $rs->p;
    $on?->f();
    echo $on?->p;
    $on?->f()->g();
    echo $o->p ?? 1;
    echo $on->p ?? 1;
    echo $os->p ?? 1;
    $oi?->f();
  }
}
/** @param class-string|object $o
 * @param class-string<R>|R $r
 * @param object|array<int> $a
 * @param object|callable $c
 * @param object&callable $d */
function b($o, $r, $a, $c, $d): void {
    $o->f();
    echo $o->p;
    $r->f();
    echo $r->p;
    $a->f();
    echo $a->p;
    $c->f();
    echo $c->p;
    $o->p = 1;
    $a->p = 1;
    if (method_exists($a, 'f')) { $a->f(); echo $a->p; $a->g(); }
    if (\is_object($a)) { $a->f(); }
}
