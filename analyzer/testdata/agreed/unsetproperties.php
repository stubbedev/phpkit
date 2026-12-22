<?php
namespace Agreed\Unsetproperties;
class A { public int $x = 1; protected int $y = 1; public int $z; static function mk(): static { return new static; } }
class B extends A { public int $w = 1; }
function u(string $cs, bool $z): void {
 $n = new B; \Agreed\shown($n); unset($n->x);
 $n = new B; unset($n->w);
 $c = clone new B; unset($c->w);
 $k = new B; if ($z) { $k = new B; } unset($k->w);
 $k = new B; if ($z) { $k = new A; } unset($k->x);
 $m = A::class; $q = new $m; unset($q->x);
 /** @var class-string<A> $cs */ $r = new $cs; unset($r->x);
 $l = [new A]; unset($l[0]->x);
 $f = fn() => new A; $g = $f(); unset($g->x);
 $n = new B; if ($n instanceof B) { unset($n->w); }
 $n = new B; if ($n instanceof A) { unset($n->w); }
 foreach ([new B, new B] as $j) { unset($j->w); }

 $t = $z ? new B : null; if ($t) { unset($t->w); }
 $h = A::mk(); unset($h->x);
 $n = new A; if ($n instanceof B) { echo 1; }
 if ($n instanceof \Countable) { echo 1; }
 if (method_exists($n, 'nope')) { echo 1; }
 if (get_class($n) === B::class) { echo 1; }
 if ($n::class === A::class) { echo 1; }
 echo $n->nope;
 if (isset($n->nope)) { echo 1; }
}
function mx(object &$o): void {}
