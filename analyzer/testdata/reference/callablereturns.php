<?php
namespace Callablereturns;
use function PHPStan\dumpType;
/** @template T
 * @param T $v
 * @return T */
function id($v) { return $v; }
/** @template T
 * @param T $v
 * @param callable(T): mixed $c
 * @return T */
function tap($v, $c) { return $v; }
/** @template T
 *  @template R
 *  @param T $v
 *  @param callable(T): R $c
 *  @return R */
function transform($v, callable $c) { return $c($v); }
class A { public int $i = 1; }
/** @template T */
class Coll {
  /** @param list<T> $v */
  function __construct(public array $v = []) {}
  /** @template R
   *  @param callable(T): R $c
   *  @return Coll<R> */
  function map(callable $c) { throw new \Exception; }
  /**
     * @template TI
     * @template TR
     * @param  callable(TI|TR, T): TR  $callback
     * @param  TI  $initial
     * @return TI|TR
   */
  function reduce(callable $callback, $initial = null) { return $initial; }
}
/** @param mixed $m */
function run(A $a, $m, array $arr, ?A $n, A|string $u, int $i, string $s): void {
  id($a->nope());
  id($a->nope);
  id(\Nope\Cls::foo());
  id(\Nope\Cls::foo()->bar());
  id(new \Nope\Cls);
  id(\Nope\X);
  id(\Nope\nofn());
  id($m->foo());
  id($m::class);
  id($arr[0]->foo());
  id($arr[0]);
  id($i[0]);
  id($a[0]);
  id($m[0]);
  id($s->foo());
  id([$a->nope(), 1]);
  id($undefined);
  id($a + 1);
  id($m + 1);
  id(A::NOPE);
  id(A::$nope);
  id($i());
  id($a());
  id($m());
  dumpType($m + 1);
  dumpType($a + 1);
  dumpType($m::class);
  (new Coll($arr))->map(fn ($x) => $x::class);
  (new Coll($arr))->map(fn ($x) => $x->foo());
  (new Coll([$a]))->map(fn ($x) => $x->nope());
}
function run2(A $a, bool $b): void {
  tap($a->nope(), function ($x) { dumpType($x); });
  transform([$a->nope(), $a->nope()], function ($x) { dumpType($x); return 1; });
  transform([$a->nope(), 1], fn ($x) => 1);
  $z = $b ? $a->nope() : 1;
  dumpType($z);
  id($z);
  $q = [$a->nope()];
  dumpType($q);
  id($q);
  $w = $a->nope();
  id($w);
}
/** @param callable(int): float $callback */
function run3(callable $callback): void {
  $c = new Coll([1,2]);
  $r = $c->reduce(static function (&$reduce, $value) use ($callback) {
            dumpType($reduce);
            if (! is_null($resolved = $callback($value))) {
                $reduce[0] += $resolved;
                $reduce[1]++;
            }
            return $reduce;
        }, [0, 0]);
  dumpType($r);
  $r2 = $c->reduce(static function ($reduce, $value) use ($callback) { dumpType($reduce); $reduce[0] += 1.5; return $reduce; }, [0, 0]);
  dumpType($r2);
  $r3 = $c->reduce(function ($reduce, $value) { dumpType($reduce); return $value; }, 'a');
  $r4 = $c->reduce(fn ($reduce, $value) => $reduce + $value, 0);
  dumpType($r4);
}
